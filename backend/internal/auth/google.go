package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const (
	sessionCookie  = "cekaman_session"
	stateCookie    = "cekaman_oauth_state"
	verifierCookie = "cekaman_oauth_verifier"
	nonceCookie    = "cekaman_oauth_nonce"
	sessionTTL     = 12 * time.Hour
	oauthTTL       = 5 * time.Minute
)

var (
	ErrNotAuthenticated = errors.New("not authenticated")
	ErrAccountDisabled  = errors.New("account disabled")
)

type User struct {
	ID     string
	Role   string
	Banned bool
}

type UserRepository interface {
	UpsertGoogle(context.Context, string) (User, error)
	GetUser(context.Context, string) (User, error)
}

type SessionRepository interface {
	SaveSession(context.Context, string, string, time.Duration) error
	GetSession(context.Context, string) (string, error)
	DeleteSession(context.Context, string) error
}

type GoogleHandler struct {
	config       *oauth2.Config
	verifier     *oidc.IDTokenVerifier
	users        UserRepository
	sessions     SessionRepository
	cookieSecure bool
	frontendURL  string
}

func NewGoogleHandler(clientID, clientSecret, redirectURL, frontendURL string, cookieSecure bool, users UserRepository, sessions SessionRepository) *GoogleHandler {
	if strings.TrimSpace(frontendURL) == "" {
		frontendURL = "/"
	}
	handler := &GoogleHandler{users: users, sessions: sessions, cookieSecure: cookieSecure, frontendURL: strings.TrimRight(frontendURL, "/")}
	if strings.TrimSpace(clientID) == "" || strings.TrimSpace(clientSecret) == "" || strings.TrimSpace(redirectURL) == "" {
		return handler
	}
	ctx := context.Background()
	keySet := oidc.NewRemoteKeySet(ctx, "https://www.googleapis.com/oauth2/v3/certs")
	handler.verifier = oidc.NewVerifier("https://accounts.google.com", keySet, &oidc.Config{ClientID: clientID})
	handler.config = &oauth2.Config{
		ClientID: clientID, ClientSecret: clientSecret, RedirectURL: redirectURL,
		Scopes: []string{oidc.ScopeOpenID, "email"},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
			TokenURL: "https://oauth2.googleapis.com/token",
		},
	}
	return handler
}

func (h *GoogleHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /auth/google/login", h.Login)
	mux.HandleFunc("GET /auth/google/callback", h.Callback)
	mux.HandleFunc("POST /auth/google/logout", h.Logout)
	mux.HandleFunc("GET /api/v1/me", h.Me)
}

func (h *GoogleHandler) Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if h.config == nil {
		writeError(w, http.StatusServiceUnavailable, "oauth_not_configured", "Google sign-in is not configured")
		return
	}
	state, err := randomToken(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "oauth_unavailable", "Sign-in is temporarily unavailable")
		return
	}
	verifier, err := randomToken(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "oauth_unavailable", "Sign-in is temporarily unavailable")
		return
	}
	nonce, err := randomToken(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "oauth_unavailable", "Sign-in is temporarily unavailable")
		return
	}
	setCookie(w, stateCookie, state, "/auth/google/callback", int(oauthTTL.Seconds()), h.cookieSecure)
	setCookie(w, verifierCookie, verifier, "/auth/google/callback", int(oauthTTL.Seconds()), h.cookieSecure)
	setCookie(w, nonceCookie, nonce, "/auth/google/callback", int(oauthTTL.Seconds()), h.cookieSecure)
	url := h.config.AuthCodeURL(state,
		oauth2.AccessTypeOnline,
		oauth2.S256ChallengeOption(verifier),
		oauth2.SetAuthURLParam("nonce", nonce),
	)
	http.Redirect(w, r, url, http.StatusFound)
}

func (h *GoogleHandler) Callback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if h.config == nil || h.verifier == nil {
		writeError(w, http.StatusServiceUnavailable, "oauth_not_configured", "Google sign-in is not configured")
		return
	}
	state, stateErr := r.Cookie(stateCookie)
	verifier, verifierErr := r.Cookie(verifierCookie)
	nonce, nonceErr := r.Cookie(nonceCookie)
	providedState := r.URL.Query().Get("state")
	if stateErr != nil || verifierErr != nil || nonceErr != nil || providedState == "" || len(state.Value) != len(providedState) || subtle.ConstantTimeCompare([]byte(state.Value), []byte(providedState)) != 1 {
		clearOAuthCookies(w, h.cookieSecure)
		writeError(w, http.StatusBadRequest, "invalid_oauth_state", "Sign-in could not be verified. Please try again")
		return
	}
	clearOAuthCookies(w, h.cookieSecure)
	if r.URL.Query().Get("error") != "" {
		http.Redirect(w, r, h.frontendURL+"/?auth=cancelled", http.StatusSeeOther)
		return
	}
	code := r.URL.Query().Get("code")
	if code == "" {
		writeError(w, http.StatusBadRequest, "missing_oauth_code", "Sign-in could not be completed")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	token, err := h.config.Exchange(ctx, code, oauth2.VerifierOption(verifier.Value))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "oauth_exchange_failed", "Google sign-in could not be completed")
		return
	}
	encodedIDToken, ok := token.Extra("id_token").(string)
	if !ok || encodedIDToken == "" {
		writeError(w, http.StatusUnauthorized, "missing_id_token", "Google sign-in could not be completed")
		return
	}
	idToken, err := h.verifier.Verify(ctx, encodedIDToken)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid_id_token", "Google sign-in could not be verified")
		return
	}
	if len(idToken.Nonce) != len(nonce.Value) || subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(nonce.Value)) != 1 {
		writeError(w, http.StatusUnauthorized, "invalid_oauth_nonce", "Google sign-in could not be verified")
		return
	}
	var claims struct {
		Subject       string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
	}
	if err := idToken.Claims(&claims); err != nil || claims.Subject == "" || claims.Email == "" || !claims.EmailVerified {
		writeError(w, http.StatusUnauthorized, "unverified_google_account", "Use a Google account with a verified email address")
		return
	}

	user, err := h.users.UpsertGoogle(ctx, claims.Subject)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "account_unavailable", "Sign-in is temporarily unavailable")
		return
	}
	if user.Banned {
		writeError(w, http.StatusForbidden, "account_disabled", "This account cannot sign in")
		return
	}
	sessionToken, err := randomToken(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "session_unavailable", "Sign-in is temporarily unavailable")
		return
	}
	sessionKey := sessionKey(sessionToken)
	if err := h.sessions.SaveSession(ctx, sessionKey, user.ID, sessionTTL); err != nil {
		writeError(w, http.StatusServiceUnavailable, "session_unavailable", "Sign-in is temporarily unavailable")
		return
	}
	setCookie(w, sessionCookie, sessionToken, "/", int(sessionTTL.Seconds()), h.cookieSecure)
	http.Redirect(w, r, h.frontendURL+"/", http.StatusSeeOther)
}

func (h *GoogleHandler) Me(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	user, err := h.currentUser(r)
	if err != nil {
		if errors.Is(err, ErrNotAuthenticated) {
			writeError(w, http.StatusUnauthorized, "not_authenticated", "Sign in to continue")
		} else if errors.Is(err, ErrAccountDisabled) {
			writeError(w, http.StatusForbidden, "account_disabled", "This account cannot sign in")
		} else {
			writeError(w, http.StatusServiceUnavailable, "session_unavailable", "Session is temporarily unavailable")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": true, "role": user.Role})
}

func (h *GoogleHandler) Logout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if cookie, err := r.Cookie(sessionCookie); err == nil && cookie.Value != "" {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if err := h.sessions.DeleteSession(ctx, sessionKey(cookie.Value)); err != nil {
			writeError(w, http.StatusServiceUnavailable, "logout_unavailable", "Sign-out is temporarily unavailable")
			return
		}
	}
	setCookie(w, sessionCookie, "", "/", -1, h.cookieSecure)
	w.WriteHeader(http.StatusNoContent)
}

func (h *GoogleHandler) CurrentUser(r *http.Request) (User, error) {
	return h.currentUser(r)
}

func (h *GoogleHandler) currentUser(r *http.Request) (User, error) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil || cookie.Value == "" {
		return User{}, ErrNotAuthenticated
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	userID, err := h.sessions.GetSession(ctx, sessionKey(cookie.Value))
	if err != nil {
		if errors.Is(err, ErrNotAuthenticated) {
			return User{}, ErrNotAuthenticated
		}
		return User{}, err
	}
	if userID == "" {
		return User{}, ErrNotAuthenticated
	}
	user, err := h.users.GetUser(ctx, userID)
	if errors.Is(err, ErrNotAuthenticated) {
		return User{}, ErrNotAuthenticated
	}
	if err != nil {
		return User{}, err
	}
	if user.Banned {
		return User{}, ErrAccountDisabled
	}
	return user, nil
}

func randomToken(size int) (string, error) {
	buffer := make([]byte, size)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

func sessionKey(token string) string {
	digest := sha256.Sum256([]byte(token))
	return "auth:session:v1:" + hex.EncodeToString(digest[:])
}

func setCookie(w http.ResponseWriter, name, value, path string, maxAge int, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: value, Path: path, MaxAge: maxAge, Secure: secure,
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

func clearOAuthCookies(w http.ResponseWriter, secure bool) {
	for _, name := range []string{stateCookie, verifierCookie, nonceCookie} {
		setCookie(w, name, "", "/auth/google/callback", -1, secure)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
