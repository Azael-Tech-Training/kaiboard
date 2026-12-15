package auth

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestGoogleOAuthFlow_EndToEnd(t *testing.T) {
	var seenChallenge string
	var seenVerifier string

	mockGoogle := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			if err := r.ParseForm(); err != nil {
				http.Error(w, "bad form", http.StatusBadRequest)
				return
			}
			if r.FormValue("client_id") != "test-client-id" || r.FormValue("client_secret") != "test-client-secret" {
				http.Error(w, "bad client credentials", http.StatusUnauthorized)
				return
			}
			if r.FormValue("code") != "google-auth-code-123" {
				http.Error(w, "bad code", http.StatusBadRequest)
				return
			}
			seenVerifier = r.FormValue("code_verifier")
			sum := sha256.Sum256([]byte(seenVerifier))
			if got := base64.RawURLEncoding.EncodeToString(sum[:]); got != seenChallenge {
				http.Error(w, "pkce mismatch", http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "mock-access-token",
				"token_type":   "Bearer",
			})
		case "/userinfo":
			if r.Header.Get("Authorization") != "Bearer mock-access-token" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(GoogleProfile{
				Sub:           "sub-999",
				Email:         "galfan18kasec@gmail.com",
				EmailVerified: true,
				Name:          "Gelaz",
				Picture:       "https://lh3.googleusercontent.com/avatar.png",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer mockGoogle.Close()

	svc, err := NewService(Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		BaseURL:      "https://kaiboard.alacranium.com",
		DataDir:      t.TempDir(),
		AuthURL:      mockGoogle.URL + "/auth",
		TokenURL:     mockGoogle.URL + "/token",
		UserInfoURL:  mockGoogle.URL + "/userinfo",
		HTTPClient:   mockGoogle.Client(),
	})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	if !svc.Enabled() || !svc.GoogleConfigured() {
		t.Fatalf("expected auth service to be enabled and google configured")
	}

	// 1. Start login
	loginReq := httptest.NewRequest(http.MethodGet, "http://kaiboard.alacranium.com/auth/google/login", nil)
	loginW := httptest.NewRecorder()
	svc.HandleLogin(loginW, loginReq)

	if loginW.Code != http.StatusFound {
		t.Fatalf("expected 302 redirect, got %d", loginW.Code)
	}
	loc, err := url.Parse(loginW.Header().Get("Location"))
	if err != nil {
		t.Fatalf("parse redirect location: %v", err)
	}
	if loc.Query().Get("redirect_uri") != "https://kaiboard.alacranium.com/auth/google/callback" {
		t.Fatalf("unexpected redirect_uri: %s", loc.Query().Get("redirect_uri"))
	}
	state := loc.Query().Get("state")
	seenChallenge = loc.Query().Get("code_challenge")
	if state == "" || seenChallenge == "" {
		t.Fatalf("expected state and PKCE challenge")
	}

	var stateCookie *http.Cookie
	for _, c := range loginW.Result().Cookies() {
		if c.Name == oauthStateCookieName {
			stateCookie = c
		}
	}
	if stateCookie == nil {
		t.Fatal("expected oauth state cookie")
	}
	if !stateCookie.Secure || !stateCookie.HttpOnly {
		t.Fatalf("expected Secure+HttpOnly oauth state cookie when BaseURL is https")
	}

	// 2. Callback with tampered state must be rejected
	badCbReq := httptest.NewRequest(http.MethodGet, "/auth/google/callback?state=wrong&code=google-auth-code-123", nil)
	badCbReq.AddCookie(stateCookie)
	badCbW := httptest.NewRecorder()
	svc.HandleCallback(badCbW, badCbReq, func(p GoogleProfile) (Session, error) {
		t.Fatal("onAuthenticated must not run on invalid state")
		return Session{}, nil
	})
	if !strings.Contains(badCbW.Header().Get("Location"), "auth_error=invalid_state") {
		t.Fatalf("expected invalid_state redirect, got %s", badCbW.Header().Get("Location"))
	}

	// 3. Valid callback exchanges code, verifies PKCE, fetches profile, sets session cookie
	cbReq := httptest.NewRequest(http.MethodGet, "/auth/google/callback?state="+url.QueryEscape(state)+"&code=google-auth-code-123", nil)
	cbReq.AddCookie(stateCookie)
	cbW := httptest.NewRecorder()

	var authedProfile GoogleProfile
	svc.HandleCallback(cbW, cbReq, func(p GoogleProfile) (Session, error) {
		authedProfile = p
		return Session{
			AccountID: "owner",
			Email:     p.Email,
			Name:      p.Name,
			Picture:   p.Picture,
			IsOwner:   true,
		}, nil
	})
	if cbW.Code != http.StatusFound || cbW.Header().Get("Location") != "/" {
		t.Fatalf("expected redirect to /, got %d %s", cbW.Code, cbW.Header().Get("Location"))
	}
	if authedProfile.Email != "galfan18kasec@gmail.com" || authedProfile.Sub != "sub-999" {
		t.Fatalf("unexpected authed profile: %+v", authedProfile)
	}

	var sessionCookie *http.Cookie
	for _, c := range cbW.Result().Cookies() {
		if c.Name == SessionCookieName {
			sessionCookie = c
		}
	}
	if sessionCookie == nil {
		t.Fatal("expected session cookie to be set")
	}

	// 4. Verify session cookie parses cleanly and tampered cookie fails
	verifyReq := httptest.NewRequest(http.MethodGet, "/api/state", nil)
	verifyReq.AddCookie(sessionCookie)
	sess, ok := svc.SessionFromRequest(verifyReq)
	if !ok || sess.AccountID != "owner" || sess.Email != "galfan18kasec@gmail.com" {
		t.Fatalf("expected valid session, got %+v ok=%v", sess, ok)
	}

	tampered := *sessionCookie
	tampered.Value += "x"
	tamperedReq := httptest.NewRequest(http.MethodGet, "/api/state", nil)
	tamperedReq.AddCookie(&tampered)
	if _, ok := svc.SessionFromRequest(tamperedReq); ok {
		t.Fatal("expected tampered session cookie to be rejected")
	}
}

func TestSessionSecretPersistsAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	svc1, err := NewService(Config{DataDir: dir, EnableTestAuth: true})
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080/", nil)
	if err := svc1.SetSessionCookie(w, req, Session{AccountID: "u-1", Email: "a@b.com"}); err != nil {
		t.Fatal(err)
	}
	cookie := w.Result().Cookies()[0]

	// New service pointing to same DataDir must verify the previously issued cookie
	svc2, err := NewService(Config{DataDir: dir, EnableTestAuth: true})
	if err != nil {
		t.Fatal(err)
	}
	req2 := httptest.NewRequest(http.MethodGet, "http://localhost:8080/", nil)
	req2.AddCookie(cookie)
	sess, ok := svc2.SessionFromRequest(req2)
	if !ok || sess.AccountID != "u-1" {
		t.Fatalf("expected persisted secret to validate session across restarts, got ok=%v sess=%+v", ok, sess)
	}
}
