package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

type fakeUsers struct {
	user    User
	upserts int
	subject string
	getErr  error
}

func (f *fakeUsers) UpsertGoogle(_ context.Context, subject string) (User, error) {
	f.upserts++
	f.subject = subject
	return f.user, nil
}
func (f *fakeUsers) GetUser(_ context.Context, _ string) (User, error) { return f.user, f.getErr }

type fakeSessions struct {
	values    map[string]string
	savedTTL  time.Duration
	deleteKey string
	err       error
}

func (f *fakeSessions) SaveSession(_ context.Context, key, value string, ttl time.Duration) error {
	if f.err != nil {
		return f.err
	}
	if f.values == nil {
		f.values = map[string]string{}
	}
	f.values[key] = value
	f.savedTTL = ttl
	return nil
}
func (f *fakeSessions) GetSession(_ context.Context, key string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.values[key], nil
}
func (f *fakeSessions) DeleteSession(_ context.Context, key string) error {
	f.deleteKey = key
	delete(f.values, key)
	return f.err
}

func TestLoginCreatesStatePKCEAndNonceCookies(t *testing.T) {
	handler := NewGoogleHandler("client-id", "client-secret", "https://app.example/auth/google/callback", "https://app.example", true, &fakeUsers{}, &fakeSessions{})
	response := httptest.NewRecorder()
	handler.Login(response, httptest.NewRequest("GET", "/auth/google/login", nil))
	if response.Code != 302 {
		t.Fatalf("status=%d", response.Code)
	}
	location, err := url.Parse(response.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	if location.Host != "accounts.google.com" || location.Query().Get("code_challenge_method") != "S256" || location.Query().Get("nonce") == "" || location.Query().Get("state") == "" {
		t.Fatalf("incomplete OAuth redirect: %s", location)
	}
	cookies := response.Result().Cookies()
	if len(cookies) != 3 {
		t.Fatalf("got %d state cookies, want 3", len(cookies))
	}
	for _, cookie := range cookies {
		if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge <= 0 {
			t.Fatalf("unsafe OAuth cookie: %+v", cookie)
		}
	}
	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("OAuth response must not be cached")
	}
}

func TestLoginReturnsServiceUnavailableWithoutGoogleConfiguration(t *testing.T) {
	handler := NewGoogleHandler("", "", "", "https://app.example", false, &fakeUsers{}, &fakeSessions{})
	response := httptest.NewRecorder()
	handler.Login(response, httptest.NewRequest("GET", "/auth/google/login", nil))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d; want 503", response.Code)
	}
}

func TestCallbackRejectsMismatchedStateBeforeExchange(t *testing.T) {
	users := &fakeUsers{}
	sessions := &fakeSessions{}
	handler := NewGoogleHandler("client-id", "client-secret", "https://app.example/auth/google/callback", "https://app.example", false, users, sessions)
	request := httptest.NewRequest("GET", "/auth/google/callback?state=attacker&code=code", nil)
	request.AddCookie(&http.Cookie{Name: stateCookie, Value: "expected"})
	request.AddCookie(&http.Cookie{Name: verifierCookie, Value: "verifier"})
	request.AddCookie(&http.Cookie{Name: nonceCookie, Value: "nonce"})
	response := httptest.NewRecorder()
	handler.Callback(response, request)
	if response.Code != 400 || users.upserts != 0 || len(sessions.values) != 0 {
		t.Fatalf("state mismatch was not rejected: status=%d", response.Code)
	}
}

func TestMeRequiresValidSessionAndReturnsRoleOnly(t *testing.T) {
	users := &fakeUsers{user: User{ID: "user-id", Role: "MODERATOR"}}
	sessions := &fakeSessions{values: map[string]string{sessionKey("opaque-session"): "user-id"}}
	handler := NewGoogleHandler("", "", "", "https://app.example", false, users, sessions)
	request := httptest.NewRequest("GET", "/api/v1/me", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: "opaque-session"})
	response := httptest.NewRecorder()
	handler.Me(response, request)
	body := response.Body.String()
	if response.Code != 200 || !strings.Contains(body, `"role":"MODERATOR"`) || strings.Contains(body, "user-id") || strings.Contains(body, "email") {
		t.Fatalf("unexpected session response: %d %s", response.Code, body)
	}

	unauthenticated := httptest.NewRecorder()
	handler.Me(unauthenticated, httptest.NewRequest("GET", "/api/v1/me", nil))
	if unauthenticated.Code != 401 {
		t.Fatalf("missing session status=%d", unauthenticated.Code)
	}
	degraded := NewGoogleHandler("", "", "", "https://app.example", false, &fakeUsers{}, &fakeSessions{err: errors.New("redis unavailable")})
	serviceUnavailable := httptest.NewRecorder()
	degraded.Me(serviceUnavailable, request)
	if serviceUnavailable.Code != 503 {
		t.Fatalf("session backend failure status=%d; want 503", serviceUnavailable.Code)
	}
}

func TestLogoutInvalidatesRedisSessionAndClearsCookie(t *testing.T) {
	sessions := &fakeSessions{values: map[string]string{sessionKey("opaque-session"): "user-id"}}
	handler := NewGoogleHandler("", "", "", "https://app.example", false, &fakeUsers{}, sessions)
	request := httptest.NewRequest("POST", "/auth/google/logout", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: "opaque-session"})
	response := httptest.NewRecorder()
	handler.Logout(response, request)
	if response.Code != 204 || sessions.deleteKey != sessionKey("opaque-session") || len(sessions.values) != 0 {
		t.Fatalf("logout failed: status=%d", response.Code)
	}
	cleared := false
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == sessionCookie && cookie.MaxAge < 0 {
			cleared = true
		}
	}
	if !cleared {
		t.Fatal("session cookie was not cleared")
	}
}
