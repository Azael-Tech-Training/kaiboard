package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	SessionCookieName    = "kaiboard_session"
	oauthStateCookieName = "kaiboard_oauth_state"

	defaultGoogleAuthURL     = "https://accounts.google.com/o/oauth2/v2/auth"
	defaultGoogleTokenURL    = "https://oauth2.googleapis.com/token"
	defaultGoogleUserInfoURL = "https://openidconnect.googleapis.com/v1/userinfo"

	sessionTTL    = 30 * 24 * time.Hour
	oauthStateTTL = 10 * time.Minute
)

// Config configures Google OAuth 2.0 and signed session cookies.
type Config struct {
	ClientID       string
	ClientSecret   string
	BaseURL        string // e.g. https://kaiboard.alacranium.com (optional; auto-derived from request if empty)
	SessionSecret  string // optional; auto-generated & persisted in DataDir/.session-secret if empty
	DataDir        string
	EnableTestAuth bool

	// Overridable endpoints for unit tests
	AuthURL     string
	TokenURL    string
	UserInfoURL string
	HTTPClient  *http.Client
}

// GoogleProfile represents verified identity claims returned by Google's UserInfo endpoint.
type GoogleProfile struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

// Session is the signed user session stored in the HttpOnly session cookie.
type Session struct {
	AccountID string `json:"uid"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Picture   string `json:"picture,omitempty"`
	IsOwner   bool   `json:"isOwner,omitempty"`
	ExpiresAt int64  `json:"exp"`
}

type oauthStatePayload struct {
	State     string `json:"s"`
	Verifier  string `json:"v"`
	Next      string `json:"n,omitempty"`
	ExpiresAt int64  `json:"exp"`
}

// Service handles Google OAuth 2.0 login/callback and signed session cookies.
type Service struct {
	clientID       string
	clientSecret   string
	baseURL        string
	secret         []byte
	enableTestAuth bool

	authURL     string
	tokenURL    string
	userInfoURL string
	httpClient  *http.Client
}

// NewService constructs a new Auth Service.
func NewService(cfg Config) (*Service, error) {
	secret, err := resolveSessionSecret(cfg.SessionSecret, cfg.DataDir)
	if err != nil {
		return nil, err
	}

	authURL := cfg.AuthURL
	if authURL == "" {
		authURL = defaultGoogleAuthURL
	}
	tokenURL := cfg.TokenURL
	if tokenURL == "" {
		tokenURL = defaultGoogleTokenURL
	}
	userInfoURL := cfg.UserInfoURL
	if userInfoURL == "" {
		userInfoURL = defaultGoogleUserInfoURL
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}

	return &Service{
		clientID:       strings.TrimSpace(cfg.ClientID),
		clientSecret:   strings.TrimSpace(cfg.ClientSecret),
		baseURL:        strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/"),
		secret:         secret,
		enableTestAuth: cfg.EnableTestAuth,
		authURL:        authURL,
		tokenURL:       tokenURL,
		userInfoURL:    userInfoURL,
		httpClient:     client,
	}, nil
}

func resolveSessionSecret(explicit, dataDir string) ([]byte, error) {
	if s := strings.TrimSpace(explicit); s != "" {
		sum := sha256.Sum256([]byte(s))
		return sum[:], nil
	}
	if dataDir != "" {
		secretPath := filepath.Join(dataDir, ".session-secret")
		if raw, err := os.ReadFile(secretPath); err == nil {
			if trimmed := strings.TrimSpace(string(raw)); len(trimmed) >= 32 {
				decoded, decErr := hex.DecodeString(trimmed)
				if decErr == nil && len(decoded) >= 32 {
					return decoded, nil
				}
				sum := sha256.Sum256([]byte(trimmed))
				return sum[:], nil
			}
		}
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err != nil {
			return nil, fmt.Errorf("failed to generate session secret: %w", err)
		}
		if err := os.MkdirAll(dataDir, 0o755); err == nil {
			_ = os.WriteFile(secretPath, []byte(hex.EncodeToString(buf)+"\n"), 0o600)
		}
		return buf, nil
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return nil, fmt.Errorf("failed to generate ephemeral session secret: %w", err)
	}
	return buf, nil
}

// Enabled reports whether authentication is enforced (either Google OAuth or test auth mode).
func (s *Service) Enabled() bool {
	return s.GoogleConfigured() || s.enableTestAuth
}

// GoogleConfigured reports whether Google OAuth client credentials are present.
func (s *Service) GoogleConfigured() bool {
	return s.clientID != "" && s.clientSecret != ""
}

// TestAuthEnabled reports whether the test-only login endpoint is active.
func (s *Service) TestAuthEnabled() bool {
	return s.enableTestAuth
}

// CallbackURL computes the full OAuth redirect URI for a request.
func (s *Service) CallbackURL(r *http.Request) string {
	return s.requestOrigin(r) + "/auth/google/callback"
}

func (s *Service) requestOrigin(r *http.Request) string {
	if s.baseURL != "" {
		return s.baseURL
	}
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https") {
		scheme = "https"
	}
	host := r.Host
	if fwdHost := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); fwdHost != "" {
		host = fwdHost
	}
	return scheme + "://" + host
}

func (s *Service) isSecure(r *http.Request) bool {
	if strings.HasPrefix(strings.ToLower(s.baseURL), "https://") {
		return true
	}
	return r.TLS != nil || strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https")
}

// HandleLogin starts the Google OAuth 2.0 + PKCE (S256) redirect flow.
func (s *Service) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if !s.GoogleConfigured() {
		http.Redirect(w, r, "/?auth_error=oauth_not_configured", http.StatusFound)
		return
	}

	state, err := randomURLToken(24)
	if err != nil {
		http.Error(w, "failed to initialize login state", http.StatusInternalServerError)
		return
	}
	verifier, err := randomURLToken(32)
	if err != nil {
		http.Error(w, "failed to initialize pkce verifier", http.StatusInternalServerError)
		return
	}

	nextPath := sanitizeNextPath(r.URL.Query().Get("next"))
	payload := oauthStatePayload{
		State:     state,
		Verifier:  verifier,
		Next:      nextPath,
		ExpiresAt: time.Now().Add(oauthStateTTL).Unix(),
	}
	signedState, err := s.signJSON(payload)
	if err != nil {
		http.Error(w, "failed to sign oauth state", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookieName,
		Value:    signedState,
		Path:     "/auth/",
		MaxAge:   int(oauthStateTTL.Seconds()),
		HttpOnly: true,
		Secure:   s.isSecure(r),
		SameSite: http.SameSiteLaxMode,
	})

	challengeSum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(challengeSum[:])

	q := url.Values{}
	q.Set("client_id", s.clientID)
	q.Set("redirect_uri", s.CallbackURL(r))
	q.Set("response_type", "code")
	q.Set("scope", "openid email profile")
	q.Set("state", state)
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	q.Set("prompt", "select_account")

	http.Redirect(w, r, s.authURL+"?"+q.Encode(), http.StatusFound)
}

// HandleCallback validates the OAuth state, exchanges the authorization code for tokens,
// fetches the verified Google profile, calls onAuthenticated to resolve the user session,
// sets the signed session cookie, and redirects back to the app.
func (s *Service) HandleCallback(
	w http.ResponseWriter,
	r *http.Request,
	onAuthenticated func(profile GoogleProfile) (Session, error),
) {
	// Always clear the transient state cookie
	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookieName,
		Value:    "",
		Path:     "/auth/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.isSecure(r),
		SameSite: http.SameSiteLaxMode,
	})

	if !s.GoogleConfigured() {
		http.Redirect(w, r, "/?auth_error=oauth_not_configured", http.StatusFound)
		return
	}

	if errParam := r.URL.Query().Get("error"); errParam != "" {
		http.Redirect(w, r, "/?auth_error="+url.QueryEscape(errParam), http.StatusFound)
		return
	}

	stateCookie, err := r.Cookie(oauthStateCookieName)
	if err != nil {
		http.Redirect(w, r, "/?auth_error=invalid_state", http.StatusFound)
		return
	}

	var storedState oauthStatePayload
	if err := s.verifyJSON(stateCookie.Value, &storedState); err != nil {
		http.Redirect(w, r, "/?auth_error=invalid_state", http.StatusFound)
		return
	}
	if time.Now().Unix() > storedState.ExpiresAt {
		http.Redirect(w, r, "/?auth_error=state_expired", http.StatusFound)
		return
	}

	reqState := r.URL.Query().Get("state")
	if reqState == "" || subtle.ConstantTimeCompare([]byte(reqState), []byte(storedState.State)) != 1 {
		http.Redirect(w, r, "/?auth_error=invalid_state", http.StatusFound)
		return
	}

	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" {
		http.Redirect(w, r, "/?auth_error=missing_code", http.StatusFound)
		return
	}

	accessToken, err := s.exchangeCode(r.Context(), code, storedState.Verifier, s.CallbackURL(r))
	if err != nil {
		http.Redirect(w, r, "/?auth_error=token_exchange_failed", http.StatusFound)
		return
	}

	profile, err := s.fetchUserInfo(r.Context(), accessToken)
	if err != nil {
		http.Redirect(w, r, "/?auth_error=userinfo_failed", http.StatusFound)
		return
	}
	if !profile.EmailVerified || strings.TrimSpace(profile.Email) == "" || strings.TrimSpace(profile.Sub) == "" {
		http.Redirect(w, r, "/?auth_error=unverified_email", http.StatusFound)
		return
	}

	sess, err := onAuthenticated(profile)
	if err != nil {
		http.Redirect(w, r, "/?auth_error=account_error", http.StatusFound)
		return
	}

	if err := s.SetSessionCookie(w, r, sess); err != nil {
		http.Redirect(w, r, "/?auth_error=session_error", http.StatusFound)
		return
	}

	next := sanitizeNextPath(storedState.Next)
	http.Redirect(w, r, next, http.StatusFound)
}

func (s *Service) exchangeCode(ctx context.Context, code, verifier, redirectURI string) (string, error) {
	form := url.Values{}
	form.Set("code", code)
	form.Set("client_id", s.clientID)
	form.Set("client_secret", s.clientSecret)
	form.Set("redirect_uri", redirectURI)
	form.Set("grant_type", "authorization_code")
	form.Set("code_verifier", verifier)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("google token endpoint returned %d", resp.StatusCode)
	}

	var tok struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &tok); err != nil {
		return "", err
	}
	if tok.AccessToken == "" {
		return "", errors.New("missing access_token in google response")
	}
	return tok.AccessToken, nil
}

func (s *Service) fetchUserInfo(ctx context.Context, accessToken string) (GoogleProfile, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.userInfoURL, nil)
	if err != nil {
		return GoogleProfile{}, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return GoogleProfile{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return GoogleProfile{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return GoogleProfile{}, fmt.Errorf("google userinfo returned %d", resp.StatusCode)
	}

	var profile GoogleProfile
	if err := json.Unmarshal(body, &profile); err != nil {
		return GoogleProfile{}, err
	}
	return profile, nil
}

// SetSessionCookie signs and writes the HttpOnly session cookie.
func (s *Service) SetSessionCookie(w http.ResponseWriter, r *http.Request, sess Session) error {
	if sess.ExpiresAt == 0 {
		sess.ExpiresAt = time.Now().Add(sessionTTL).Unix()
	}
	signed, err := s.signJSON(sess)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    signed,
		Path:     "/",
		MaxAge:   int(sessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   s.isSecure(r),
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

// ClearSessionCookie clears the user's session cookie.
func (s *Service) ClearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.isSecure(r),
		SameSite: http.SameSiteLaxMode,
	})
}

// SessionFromRequest parses and validates the signed session cookie.
func (s *Service) SessionFromRequest(r *http.Request) (*Session, bool) {
	cookie, err := r.Cookie(SessionCookieName)
	if err != nil || cookie.Value == "" {
		return nil, false
	}
	var sess Session
	if err := s.verifyJSON(cookie.Value, &sess); err != nil {
		return nil, false
	}
	if sess.AccountID == "" || time.Now().Unix() > sess.ExpiresAt {
		return nil, false
	}
	return &sess, true
}

func (s *Service) signJSON(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(raw)
	sig := s.mac(payload)
	return payload + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

func (s *Service) verifyJSON(token string, out any) error {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return errors.New("malformed token")
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return errors.New("invalid signature encoding")
	}
	expected := s.mac(parts[0])
	if !hmac.Equal(sig, expected) {
		return errors.New("invalid signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return errors.New("invalid payload encoding")
	}
	return json.Unmarshal(raw, out)
}

func (s *Service) mac(payload string) []byte {
	h := hmac.New(sha256.New, s.secret)
	_, _ = h.Write([]byte(payload))
	return h.Sum(nil)
}

func randomURLToken(numBytes int) (string, error) {
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func sanitizeNextPath(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") {
		return "/"
	}
	return raw
}
