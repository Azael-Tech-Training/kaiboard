package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"kaiboard/internal/generator"
	"kaiboard/internal/hub"
	"kaiboard/internal/scraper"
	"kaiboard/internal/store"
)

func main() {
	port := flag.Int("port", 8080, "HTTP server port")
	dataDir := flag.String("dir", "./data", "Directory for user data and state persistence")
	flag.Parse()

	// 1. Initialize Core Services
	dataStore, err := store.NewStore(*dataDir)
	if err != nil {
		log.Fatalf("Failed to initialize user data store: %v", err)
	}

	eventHub := hub.New()
	textGen := generator.New()
	htmlScraper := scraper.New()

	// 2. Build HTTP ServeMux
	mux := buildMux(dataStore, eventHub, textGen, htmlScraper)

	addr := fmt.Sprintf(":%d", *port)
	printStartupBanner(*port, *dataDir)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func buildMux(s *store.Store, h *hub.Hub, gen *generator.Generator, sc *scraper.Scraper) *http.ServeMux {
	mux := http.NewServeMux()

	// 1. Static Web UI files
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		path := r.URL.Path
		if path == "/" || path == "/index.html" {
			http.ServeFile(w, r, "web/index.html")
			return
		}
		cleanPath := filepath.Clean("web" + path)
		if _, err := os.Stat(cleanPath); err == nil {
			http.ServeFile(w, r, cleanPath)
			return
		}
		http.ServeFile(w, r, "web/index.html")
	})

	// 2. Real-Time SSE Hub for Browser UI
	mux.Handle("GET /events", h)

	// Health check endpoint
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// Test isolation reset endpoint (for E2E tests).
	// Disabled unless KAIBOARD_ENABLE_TEST_RESET=1 so deployed instances can't be wiped.
	mux.HandleFunc("POST /api/test/reset", func(w http.ResponseWriter, r *http.Request) {
		if os.Getenv("KAIBOARD_ENABLE_TEST_RESET") != "1" {
			http.NotFound(w, r)
			return
		}
		resetState := s.ResetAll()
		h.Broadcast("lesson:reset", resetState)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "reset",
			"state":  resetState,
		})
	})

	// 3. Practice Mode REST API Endpoints
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(s.GetState())
	})

	mux.HandleFunc("GET /api/lesson", func(w http.ResponseWriter, r *http.Request) {
		st := s.GetState()
		text := gen.GenerateLesson(st.UnlockedKeys, st.CurrentKey, 28)
		resp := map[string]any{
			"text":         text,
			"targetKey":    st.CurrentKey,
			"unlockedKeys": st.UnlockedKeys,
			"allKeys":      generator.KeyUnlockOrder,
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	})

	mux.HandleFunc("POST /api/keystroke", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Key string `json:"key"`
			Hit bool   `json:"hit"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		updatedState := s.RecordKeystroke(req.Key, req.Hit)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"accuracyStreak":  updatedState.AccuracyStreak,
			"bestStreak":      updatedState.BestStreak,
			"comboMultiplier": updatedState.Gamelogy.ComboMultiplier,
		})
	})

	mux.HandleFunc("POST /api/lesson/complete", func(w http.ResponseWriter, r *http.Request) {
		var req store.LessonResult
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		st := s.GetState()
		req.TargetKey = st.CurrentKey

		updatedState, unlockedNew := s.CompleteLesson(req)

		h.Broadcast("lesson:completed", map[string]any{
			"result":         req,
			"state":          updatedState,
			"unlockedNewKey": unlockedNew,
		})

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"state":          updatedState,
			"unlockedNewKey": unlockedNew,
		})
	})

	mux.HandleFunc("POST /api/lesson/reset", func(w http.ResponseWriter, r *http.Request) {
		updatedState := s.ResetCurrentLesson()
		h.Broadcast("lesson:reset", updatedState)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(updatedState)
	})

	// 4. Bookmark Quests, Checkpoints, Folders, Tags & Rabbit Holes API
	mux.HandleFunc("GET /api/bookmarks", func(w http.ResponseWriter, r *http.Request) {
		st := s.GetState()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"bookmarks":        st.Bookmarks,
			"folders":          s.ListFolders(),
			"fileTree":         s.GetFileTree(),
			"activeBookmarkId": st.ActiveBookmarkID,
			"gamelogy":         st.Gamelogy,
			"exampleUrl":       scraper.ExampleURL,
			"exampleXUrl":      scraper.ExampleXURL,
			"examplePdfUrl":    scraper.ExamplePDFURL,
		})
	})

	mux.HandleFunc("POST /api/bookmarks", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			URL          string   `json:"url"`
			HTML         string   `json:"html,omitempty"`
			ParentID     string   `json:"parentId,omitempty"`
			ParentLabel  string   `json:"parentLabel,omitempty"`
			RabbitHoleID string   `json:"rabbitHoleId,omitempty"`
			Folder       string   `json:"folder,omitempty"`
			Tags         []string `json:"tags,omitempty"`
			QueueOnly    bool     `json:"queueOnly,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid JSON payload")
			return
		}

		var article *scraper.ScrapedArticle
		var err error

		if req.HTML != "" {
			article, err = scraper.ParseHTML(req.URL, req.HTML)
		} else if os.Getenv("KAIBOARD_SCRAPE_MODE") == "fixture" {
			if fxArt, ok := scraper.FixtureArticle(req.URL); ok {
				article = fxArt
			} else {
				article, err = sc.FetchAndParse(r.Context(), req.URL)
			}
		} else {
			article, err = sc.FetchAndParse(r.Context(), req.URL)
		}

		if err != nil {
			writeJSONError(w, http.StatusBadGateway, err.Error())
			return
		}

		bm, updatedState, newBadges := s.SaveBookmarkWithOptions(article, store.SaveBookmarkOptions{
			ParentID:     req.ParentID,
			ParentLabel:  req.ParentLabel,
			RabbitHoleID: req.RabbitHoleID,
			Folder:       req.Folder,
			CustomTags:   req.Tags,
			Activate:     !req.QueueOnly,
		})
		_, breadcrumbs, _ := s.GetBookmark(bm.ID)

		payload := map[string]any{
			"bookmark":            bm,
			"breadcrumbs":         breadcrumbs,
			"state":               updatedState,
			"fileTree":            s.GetFileTree(),
			"newlyUnlockedBadges": newBadges,
		}
		h.Broadcast("bookmark:created", payload)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(payload)
	})

	// 5. Folders & VS Code File Tree Output API
	mux.HandleFunc("GET /api/folders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"folders":  s.ListFolders(),
			"fileTree": s.GetFileTree(),
		})
	})

	mux.HandleFunc("POST /api/folders", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid JSON payload")
			return
		}
		folders, createdName, err := s.CreateFolder(req.Name)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		payload := map[string]any{
			"name":     createdName,
			"folders":  folders,
			"fileTree": s.GetFileTree(),
		}
		h.Broadcast("folder:updated", payload)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(payload)
	})

	mux.HandleFunc("DELETE /api/folders/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		folders, updatedState, err := s.DeleteFolder(name)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		payload := map[string]any{
			"folders":  folders,
			"state":    updatedState,
			"fileTree": s.GetFileTree(),
		}
		h.Broadcast("folder:updated", payload)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	})

	mux.HandleFunc("POST /api/bookmarks/{id}/folder", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var req struct {
			Folder string `json:"folder"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid JSON payload")
			return
		}
		bm, updatedState, err := s.MoveBookmarkToFolder(id, req.Folder)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		payload := map[string]any{
			"bookmark": bm,
			"state":    updatedState,
			"fileTree": s.GetFileTree(),
		}
		h.Broadcast("folder:updated", payload)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	})

	mux.HandleFunc("POST /api/bookmarks/{id}/tags", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var req struct {
			Add           string `json:"add,omitempty"`
			Remove        string `json:"remove,omitempty"`
			RerollUseless bool   `json:"rerollUseless,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid JSON payload")
			return
		}
		bm, updatedState, err := s.UpdateBookmarkTags(id, req.Add, req.Remove, req.RerollUseless)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		payload := map[string]any{
			"bookmark": bm,
			"state":    updatedState,
			"fileTree": s.GetFileTree(),
		}
		h.Broadcast("bookmark:updated", payload)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	})

	mux.HandleFunc("POST /api/bookmarks/{id}/image/inspect", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var req struct {
			CheckpointIndex int    `json:"checkpointIndex"`
			ImageID         string `json:"imageId"`
			Note            string `json:"note,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid JSON payload")
			return
		}
		bm, updatedState, newBadges, newlyInspected, err := s.InspectImageArtifact(id, req.CheckpointIndex, req.ImageID, req.Note)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		payload := map[string]any{
			"bookmark":            bm,
			"state":               updatedState,
			"newlyInspected":      newlyInspected,
			"newlyUnlockedBadges": newBadges,
			"fileTree":            s.GetFileTree(),
		}
		h.Broadcast("image:inspected", payload)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	})

	mux.HandleFunc("GET /api/bookmarks/{id}/output", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		outPath, content, err := s.ReadOutputFile(id)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, err.Error())
			return
		}
		bm, _, _ := s.GetBookmark(id)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"path":     outPath,
			"content":  content,
			"bookmark": bm,
		})
	})

	mux.HandleFunc("GET /api/bookmarks/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		bm, breadcrumbs, ok := s.GetBookmark(id)
		if !ok {
			writeJSONError(w, http.StatusNotFound, "bookmark not found")
			return
		}
		st := s.GetState()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"bookmark":    bm,
			"breadcrumbs": breadcrumbs,
			"gamelogy":    st.Gamelogy,
		})
	})

	mux.HandleFunc("DELETE /api/bookmarks/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !s.DeleteBookmark(id) {
			writeJSONError(w, http.StatusNotFound, "bookmark not found")
			return
		}
		st := s.GetState()
		h.Broadcast("bookmark:deleted", map[string]any{"id": id, "state": st})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"deleted": id, "state": st})
	})

	mux.HandleFunc("POST /api/bookmarks/{id}/checkpoint/select", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var req struct {
			Index int `json:"index"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid JSON payload")
			return
		}
		bm, err := s.SelectCheckpoint(id, req.Index)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		_, breadcrumbs, _ := s.GetBookmark(bm.ID)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"bookmark":    bm,
			"breadcrumbs": breadcrumbs,
		})
	})

	mux.HandleFunc("POST /api/bookmarks/{id}/rabbithole/discover", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var req struct {
			CheckpointIndex int    `json:"checkpointIndex"`
			RabbitHoleID    string `json:"rabbitHoleId"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid JSON payload")
			return
		}
		bm, updatedState, newlyDiscovered, err := s.DiscoverRabbitHole(id, req.CheckpointIndex, req.RabbitHoleID)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		payload := map[string]any{
			"bookmark":        bm,
			"state":           updatedState,
			"newlyDiscovered": newlyDiscovered,
			"rabbitHoleId":    req.RabbitHoleID,
		}
		if newlyDiscovered {
			h.Broadcast("rabbithole:discovered", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	})

	mux.HandleFunc("POST /api/bookmarks/{id}/checkpoint/complete", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var req struct {
			Index        int     `json:"index"`
			SpeedWPM     float64 `json:"speedWpm"`
			Accuracy     float64 `json:"accuracy"`
			Errors       int     `json:"errors"`
			DurationSecs float64 `json:"durationSecs"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid JSON payload")
			return
		}
		summary, bm, updatedState, err := s.CompleteCheckpoint(id, req.Index, req.SpeedWPM, req.Accuracy, req.Errors, req.DurationSecs)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		_, breadcrumbs, _ := s.GetBookmark(bm.ID)
		payload := map[string]any{
			"summary":     summary,
			"bookmark":    bm,
			"breadcrumbs": breadcrumbs,
			"state":       updatedState,
		}
		h.Broadcast("checkpoint:completed", payload)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	})

	return mux
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func printStartupBanner(port int, dataDir string) {
	banner := `
╔═══════════════════════════════════════════════════════════════╗
║   KAIBOARD — Touch Typing + Bookmark Quests & Rabbit Holes   ║
║   Real-time Touch Typing Platform · Go + SSE Web Canvas      ║
╚═══════════════════════════════════════════════════════════════╝`
	fmt.Println(banner)
	fmt.Printf(" ▸ Web UI:      http://localhost:%d\n", port)
	fmt.Printf(" ▸ SSE Events:  http://localhost:%d/events\n", port)
	fmt.Printf(" ▸ Data Dir:    %s\n", dataDir)
	fmt.Println("─────────────────────────────────────────────────────────────")
}
