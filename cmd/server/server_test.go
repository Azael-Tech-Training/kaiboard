package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"kaiboard/internal/auth"
	"kaiboard/internal/generator"
	"kaiboard/internal/hub"
	"kaiboard/internal/scraper"
	"kaiboard/internal/store"
)

func newTestMux(t *testing.T, dataDir string, ownerEmail string, authCfg auth.Config) *http.ServeMux {
	t.Helper()
	mgr, err := store.NewManager(dataDir, ownerEmail)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	if authCfg.DataDir == "" {
		authCfg.DataDir = dataDir
	}
	authSvc, err := auth.NewService(authCfg)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	return buildMux(mgr, authSvc, hub.New(), generator.New(), scraper.New())
}

func TestServer_APIEndpoints(t *testing.T) {
	mux := newTestMux(t, t.TempDir(), "", auth.Config{})

	// 1. GET /api/state
	reqState := httptest.NewRequest("GET", "/api/state", nil)
	wState := httptest.NewRecorder()
	mux.ServeHTTP(wState, reqState)

	if wState.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", wState.Code)
	}

	var stateResp store.UserState
	if err := json.NewDecoder(wState.Body).Decode(&stateResp); err != nil {
		t.Fatalf("failed to decode state response: %v", err)
	}
	if stateResp.CurrentKey != "E" {
		t.Errorf("expected currentKey 'E', got %q", stateResp.CurrentKey)
	}

	// 2. GET /api/lesson
	reqLesson := httptest.NewRequest("GET", "/api/lesson", nil)
	wLesson := httptest.NewRecorder()
	mux.ServeHTTP(wLesson, reqLesson)

	if wLesson.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", wLesson.Code)
	}
	var lessonResp struct {
		Text      string `json:"text"`
		TargetKey string `json:"targetKey"`
	}
	if err := json.NewDecoder(wLesson.Body).Decode(&lessonResp); err != nil {
		t.Fatalf("failed to decode lesson response: %v", err)
	}
	if lessonResp.Text == "" {
		t.Errorf("expected non-empty lesson text")
	}

	// 3. POST /api/keystroke
	body := strings.NewReader(`{"key":"e","hit":true}`)
	reqKey := httptest.NewRequest("POST", "/api/keystroke", body)
	wKey := httptest.NewRecorder()
	mux.ServeHTTP(wKey, reqKey)
	if wKey.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", wKey.Code)
	}
}

func TestServer_BookmarkCheckpointAndRabbitHoleEndpoints(t *testing.T) {
	t.Setenv("KAIBOARD_SCRAPE_MODE", "fixture")

	mux := newTestMux(t, t.TempDir(), "", auth.Config{})

	// 1. POST /api/bookmarks with sockpuppet example URL
	createBody := strings.NewReader(`{"url":"https://sockpuppet.org/blog/2026/08/20/stop-making-tuis/"}`)
	reqCreate := httptest.NewRequest("POST", "/api/bookmarks", createBody)
	wCreate := httptest.NewRecorder()
	mux.ServeHTTP(wCreate, reqCreate)

	if wCreate.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", wCreate.Code, wCreate.Body.String())
	}

	var createResp struct {
		Bookmark store.Bookmark `json:"bookmark"`
	}
	if err := json.NewDecoder(wCreate.Body).Decode(&createResp); err != nil {
		t.Fatalf("failed to decode bookmark create response: %v", err)
	}
	bm := createResp.Bookmark
	if bm.Title != "Stop Making TUIs" {
		t.Errorf("expected title 'Stop Making TUIs', got %q", bm.Title)
	}
	if len(bm.Checkpoints) != 3 {
		t.Fatalf("expected 3 checkpoints, got %d", len(bm.Checkpoints))
	}
	if len(bm.Checkpoints[0].RabbitHoles) == 0 {
		t.Fatalf("expected rabbit hole in checkpoint 0")
	}

	rh := bm.Checkpoints[0].RabbitHoles[0]

	// 2. Discover Rabbit Hole
	discBody := strings.NewReader(`{"checkpointIndex":0,"rabbitHoleId":"` + rh.ID + `"}`)
	reqDisc := httptest.NewRequest("POST", "/api/bookmarks/"+bm.ID+"/rabbithole/discover", discBody)
	wDisc := httptest.NewRecorder()
	mux.ServeHTTP(wDisc, reqDisc)
	if wDisc.Code != http.StatusOK {
		t.Fatalf("expected 200 on discover, got %d: %s", wDisc.Code, wDisc.Body.String())
	}

	// 3. Complete Checkpoint 0
	compBody := strings.NewReader(`{"index":0,"speedWpm":54.0,"accuracy":98.5,"errors":1,"durationSecs":15.0}`)
	reqComp := httptest.NewRequest("POST", "/api/bookmarks/"+bm.ID+"/checkpoint/complete", compBody)
	wComp := httptest.NewRecorder()
	mux.ServeHTTP(wComp, reqComp)
	if wComp.Code != http.StatusOK {
		t.Fatalf("expected 200 on complete, got %d: %s", wComp.Code, wComp.Body.String())
	}

	var compResp struct {
		Summary store.CheckpointCompletionSummary `json:"summary"`
		State   store.UserState                   `json:"state"`
	}
	if err := json.NewDecoder(wComp.Body).Decode(&compResp); err != nil {
		t.Fatalf("failed to decode complete response: %v", err)
	}
	if compResp.Summary.Stars != 3 || compResp.Summary.XPEarned <= 0 {
		t.Errorf("expected 3 stars and positive XP, got %+v", compResp.Summary)
	}

	// 4. Dive into Rabbit Hole -> creates Depth 1 child bookmark
	diveBody := strings.NewReader(`{"url":"` + rh.URL + `","parentId":"` + bm.ID + `","parentLabel":"` + rh.Label + `","rabbitHoleId":"` + rh.ID + `"}`)
	reqDive := httptest.NewRequest("POST", "/api/bookmarks", diveBody)
	wDive := httptest.NewRecorder()
	mux.ServeHTTP(wDive, reqDive)
	if wDive.Code != http.StatusCreated {
		t.Fatalf("expected 201 on dive, got %d: %s", wDive.Code, wDive.Body.String())
	}
	var diveResp struct {
		Bookmark    store.Bookmark         `json:"bookmark"`
		Breadcrumbs []store.BreadcrumbNode `json:"breadcrumbs"`
	}
	if err := json.NewDecoder(wDive.Body).Decode(&diveResp); err != nil {
		t.Fatalf("failed to decode dive response: %v", err)
	}
	if diveResp.Bookmark.Depth != 1 || len(diveResp.Breadcrumbs) != 2 {
		t.Errorf("expected Depth 1 and 2 breadcrumbs, got depth=%d crumbs=%+v", diveResp.Bookmark.Depth, diveResp.Breadcrumbs)
	}
}

func TestServer_FoldersTagsImagesAndOutputEndpoints(t *testing.T) {
	t.Setenv("KAIBOARD_SCRAPE_MODE", "fixture")

	mux := newTestMux(t, t.TempDir(), "", auth.Config{})

	// 1. Create folder
	reqFolder := httptest.NewRequest("POST", "/api/folders", strings.NewReader(`{"name":"Papers"}`))
	wFolder := httptest.NewRecorder()
	mux.ServeHTTP(wFolder, reqFolder)
	if wFolder.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create folder, got %d: %s", wFolder.Code, wFolder.Body.String())
	}

	// 2. Scrape X article into Papers folder
	reqX := httptest.NewRequest("POST", "/api/bookmarks", strings.NewReader(`{"url":"https://x.com/danhollick/status/2126247678971437136","folder":"Papers","tags":["p-vs-np"]}`))
	wX := httptest.NewRecorder()
	mux.ServeHTTP(wX, reqX)
	if wX.Code != http.StatusCreated {
		t.Fatalf("expected 201 on X scrape, got %d: %s", wX.Code, wX.Body.String())
	}
	var xResp struct {
		Bookmark store.Bookmark `json:"bookmark"`
	}
	_ = json.NewDecoder(wX.Body).Decode(&xResp)
	if xResp.Bookmark.SourceType != "x" || xResp.Bookmark.Folder != "Papers" || len(xResp.Bookmark.Checkpoints[0].Images) == 0 {
		t.Fatalf("unexpected X bookmark: %+v", xResp.Bookmark)
	}

	// 3. Inspect image artifact
	imgID := xResp.Bookmark.Checkpoints[0].Images[0].ID
	reqImg := httptest.NewRequest("POST", "/api/bookmarks/"+xResp.Bookmark.ID+"/image/inspect", strings.NewReader(`{"checkpointIndex":0,"imageId":"`+imgID+`","note":"Nice cover diagram"}`))
	wImg := httptest.NewRecorder()
	mux.ServeHTTP(wImg, reqImg)
	if wImg.Code != http.StatusOK {
		t.Fatalf("expected 200 on image inspect, got %d: %s", wImg.Code, wImg.Body.String())
	}

	// 4. Reroll useless tag + add custom tag
	reqTags := httptest.NewRequest("POST", "/api/bookmarks/"+xResp.Bookmark.ID+"/tags", strings.NewReader(`{"add":"crypto","rerollUseless":true}`))
	wTags := httptest.NewRecorder()
	mux.ServeHTTP(wTags, reqTags)
	if wTags.Code != http.StatusOK {
		t.Fatalf("expected 200 on tags update, got %d: %s", wTags.Code, wTags.Body.String())
	}

	// 5. Scrape PDF fixture
	reqPDF := httptest.NewRequest("POST", "/api/bookmarks", strings.NewReader(`{"url":"https://www.cs.unc.edu/techreports/86-020.pdf","folder":"Papers"}`))
	wPDF := httptest.NewRecorder()
	mux.ServeHTTP(wPDF, reqPDF)
	if wPDF.Code != http.StatusCreated {
		t.Fatalf("expected 201 on PDF scrape, got %d: %s", wPDF.Code, wPDF.Body.String())
	}

	// 6. Read written Markdown output file
	reqOut := httptest.NewRequest("GET", "/api/bookmarks/"+xResp.Bookmark.ID+"/output", nil)
	wOut := httptest.NewRecorder()
	mux.ServeHTTP(wOut, reqOut)
	if wOut.Code != http.StatusOK {
		t.Fatalf("expected 200 on output read, got %d: %s", wOut.Code, wOut.Body.String())
	}
	if !strings.Contains(wOut.Body.String(), "Nice cover diagram") {
		t.Errorf("expected image inspection note in written output markdown: %s", wOut.Body.String())
	}
}

func TestServer_EmbeddedUIAndHealth(t *testing.T) {
	mux := newTestMux(t, t.TempDir(), "", auth.Config{})

	// Run from a directory without web/ to prove assets are embedded.
	wd, _ := os.Getwd()
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)

	cases := map[string]string{
		"/":             "/app.js?v=" + version,
		"/app.js":       "",
		"/styles.css":   "",
		"/some/spa/url": "/styles.css?v=" + version,
	}
	for p, want := range cases {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("GET %s: expected 200, got %d", p, w.Code)
		}
		if want != "" && !strings.Contains(strings.ToLower(w.Body.String()), want) {
			t.Fatalf("GET %s: expected body to contain %q", p, want)
		}
	}

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	var health map[string]string
	if err := json.NewDecoder(w.Body).Decode(&health); err != nil || health["status"] != "ok" || health["version"] == "" {
		t.Fatalf("unexpected /health response: %v %v", health, err)
	}
}

func TestServer_TestEndpointsDisabledByDefault(t *testing.T) {
	t.Setenv("KAIBOARD_ENABLE_TEST_RESET", "")
	mux := newTestMux(t, t.TempDir(), "", auth.Config{})

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("POST", "/api/test/reset", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when reset is not enabled, got %d", w.Code)
	}

	wLogin := httptest.NewRecorder()
	mux.ServeHTTP(wLogin, httptest.NewRequest("POST", "/api/test/login", strings.NewReader(`{"email":"a@b.com"}`)))
	if wLogin.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when test auth is not enabled, got %d", wLogin.Code)
	}
}

func TestServer_MultiAccountAuthAndBookmarkIsolation(t *testing.T) {
	t.Setenv("KAIBOARD_SCRAPE_MODE", "fixture")

	dataDir := t.TempDir()

	// Pre-seed legacy bookmark before auth is enabled
	legacyStore, err := store.NewStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	legacyArt, _ := scraper.FixtureArticle(scraper.ExampleURL)
	legacyBM, _, _ := legacyStore.SaveBookmark(legacyArt, "", "", "")

	// Boot server with auth enabled and owner email linked to legacy data
	mux := newTestMux(t, dataDir, "galfan18kasec@gmail.com", auth.Config{
		EnableTestAuth: true,
	})

	// 1. Unauthenticated requests to protected endpoints must return 401
	for _, endpoint := range []string{"/api/state", "/api/bookmarks", "/api/folders", "/events"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", endpoint, nil))
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("GET %s without cookie: expected 401, got %d", endpoint, w.Code)
		}
	}

	// /api/auth/me reports authEnabled=true, authenticated=false
	wMe := httptest.NewRecorder()
	mux.ServeHTTP(wMe, httptest.NewRequest("GET", "/api/auth/me", nil))
	var meResp struct {
		AuthEnabled   bool `json:"authEnabled"`
		Authenticated bool `json:"authenticated"`
	}
	if err := json.NewDecoder(wMe.Body).Decode(&meResp); err != nil {
		t.Fatal(err)
	}
	if !meResp.AuthEnabled || meResp.Authenticated {
		t.Fatalf("unexpected unauthenticated /api/auth/me: %+v", meResp)
	}

	// 2. Sign in as Owner -> sees legacy bookmark!
	ownerLoginW := httptest.NewRecorder()
	mux.ServeHTTP(ownerLoginW, httptest.NewRequest("POST", "/api/test/login", strings.NewReader(`{"sub":"sub-owner","email":"galfan18kasec@gmail.com","name":"Gelaz"}`)))
	if ownerLoginW.Code != http.StatusOK {
		t.Fatalf("owner login failed: %d %s", ownerLoginW.Code, ownerLoginW.Body.String())
	}
	ownerCookie := ownerLoginW.Result().Cookies()[0]

	reqOwnerBMs := httptest.NewRequest("GET", "/api/bookmarks", nil)
	reqOwnerBMs.AddCookie(ownerCookie)
	wOwnerBMs := httptest.NewRecorder()
	mux.ServeHTTP(wOwnerBMs, reqOwnerBMs)
	if wOwnerBMs.Code != http.StatusOK {
		t.Fatalf("owner GET /api/bookmarks: %d", wOwnerBMs.Code)
	}
	var ownerBMsResp struct {
		Bookmarks []store.Bookmark `json:"bookmarks"`
	}
	_ = json.NewDecoder(wOwnerBMs.Body).Decode(&ownerBMsResp)
	if len(ownerBMsResp.Bookmarks) != 1 || ownerBMsResp.Bookmarks[0].ID != legacyBM.ID {
		t.Fatalf("expected owner to inherit legacy bookmark %s, got %+v", legacyBM.ID, ownerBMsResp.Bookmarks)
	}

	// 3. Sign in as Account B -> starts with 0 bookmarks, adds PDF bookmark
	userBLoginW := httptest.NewRecorder()
	mux.ServeHTTP(userBLoginW, httptest.NewRequest("POST", "/api/test/login", strings.NewReader(`{"sub":"sub-b","email":"other@gmail.com","name":"Other User"}`)))
	if userBLoginW.Code != http.StatusOK {
		t.Fatalf("user B login failed: %d", userBLoginW.Code)
	}
	userBCookie := userBLoginW.Result().Cookies()[0]

	reqBBMs := httptest.NewRequest("GET", "/api/bookmarks", nil)
	reqBBMs.AddCookie(userBCookie)
	wBBMs := httptest.NewRecorder()
	mux.ServeHTTP(wBBMs, reqBBMs)
	var bBMsResp struct {
		Bookmarks []store.Bookmark `json:"bookmarks"`
	}
	_ = json.NewDecoder(wBBMs.Body).Decode(&bBMsResp)
	if len(bBMsResp.Bookmarks) != 0 {
		t.Fatalf("expected User B to start with 0 bookmarks, got %d", len(bBMsResp.Bookmarks))
	}

	// User B tries to read or delete Owner's bookmark -> 404
	reqBReadOwner := httptest.NewRequest("GET", "/api/bookmarks/"+legacyBM.ID, nil)
	reqBReadOwner.AddCookie(userBCookie)
	wBReadOwner := httptest.NewRecorder()
	mux.ServeHTTP(wBReadOwner, reqBReadOwner)
	if wBReadOwner.Code != http.StatusNotFound {
		t.Fatalf("User B should get 404 for Owner's bookmark, got %d", wBReadOwner.Code)
	}

	// User B adds a PDF bookmark
	reqBCreate := httptest.NewRequest("POST", "/api/bookmarks", strings.NewReader(`{"url":"https://www.cs.unc.edu/techreports/86-020.pdf","queueOnly":true}`))
	reqBCreate.AddCookie(userBCookie)
	wBCreate := httptest.NewRecorder()
	mux.ServeHTTP(wBCreate, reqBCreate)
	if wBCreate.Code != http.StatusCreated {
		t.Fatalf("User B bookmark create failed: %d %s", wBCreate.Code, wBCreate.Body.String())
	}

	// Owner still sees ONLY their 1 legacy bookmark
	reqOwnerBMs2 := httptest.NewRequest("GET", "/api/bookmarks", nil)
	reqOwnerBMs2.AddCookie(ownerCookie)
	wOwnerBMs2 := httptest.NewRecorder()
	mux.ServeHTTP(wOwnerBMs2, reqOwnerBMs2)
	var ownerBMsResp2 struct {
		Bookmarks []store.Bookmark `json:"bookmarks"`
	}
	_ = json.NewDecoder(wOwnerBMs2.Body).Decode(&ownerBMsResp2)
	if len(ownerBMsResp2.Bookmarks) != 1 || ownerBMsResp2.Bookmarks[0].ID != legacyBM.ID {
		t.Fatalf("expected Owner bookmarks unaffected by User B, got %+v", ownerBMsResp2.Bookmarks)
	}

	// 4. Logout clears cookie
	logoutReq := httptest.NewRequest("POST", "/auth/logout", nil)
	logoutReq.AddCookie(ownerCookie)
	logoutW := httptest.NewRecorder()
	mux.ServeHTTP(logoutW, logoutReq)
	if logoutW.Code != http.StatusOK {
		t.Fatalf("logout expected 200, got %d", logoutW.Code)
	}
	cleared := logoutW.Result().Cookies()
	if len(cleared) == 0 || cleared[0].MaxAge >= 0 {
		t.Fatalf("expected session cookie to be cleared, got %+v", cleared)
	}
}
