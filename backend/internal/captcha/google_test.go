package captcha

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestGoogleVerifierSendsTokenAndValidatesHostname(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
			t.Errorf("unexpected content type: %s", r.Header.Get("Content-Type"))
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if r.Form.Get("secret") != "server-secret" || r.Form.Get("response") != "valid-token" {
			t.Errorf("unexpected verification form")
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(verifyResponse{Success: true, Hostname: "cekaman.test"})
	}))
	defer server.Close()

	verifier := NewGoogleVerifier("server-secret", "https://cekaman.test")
	verifier.endpoint = server.URL
	if err := verifier.Verify(context.Background(), "valid-token"); err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
}

func TestGoogleVerifierRejectsInvalidTokenAndHostname(t *testing.T) {
	t.Run("empty token", func(t *testing.T) {
		verifier := NewGoogleVerifier("server-secret", "https://cekaman.test")
		if err := verifier.Verify(context.Background(), " "); !errors.Is(err, ErrRejected) {
			t.Fatalf("expected ErrRejected, got %v", err)
		}
	})

	t.Run("Google rejected token", func(t *testing.T) {
		verifier := testVerifier(t, verifyResponse{Success: false})
		if err := verifier.Verify(context.Background(), "invalid-token"); !errors.Is(err, ErrRejected) {
			t.Fatalf("expected ErrRejected, got %v", err)
		}
	})

	t.Run("unexpected hostname", func(t *testing.T) {
		verifier := testVerifier(t, verifyResponse{Success: true, Hostname: "other.test"})
		if err := verifier.Verify(context.Background(), "valid-token"); !errors.Is(err, ErrRejected) {
			t.Fatalf("expected ErrRejected, got %v", err)
		}
	})
}

func TestGoogleVerifierFailsClosedWhenUnavailableOrUnconfigured(t *testing.T) {
	if err := NewGoogleVerifier("", "https://cekaman.test").Verify(context.Background(), "valid-token"); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("expected ErrNotConfigured, got %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	verifier := NewGoogleVerifier("server-secret", "https://cekaman.test")
	verifier.endpoint = server.URL
	if err := verifier.Verify(context.Background(), "valid-token"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("expected ErrUnavailable, got %v", err)
	}
}

func testVerifier(t *testing.T, result verifyResponse) *GoogleVerifier {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		if _, err := url.ParseQuery(string(body)); err != nil {
			t.Errorf("parse request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	}))
	t.Cleanup(server.Close)

	verifier := NewGoogleVerifier("server-secret", "https://cekaman.test")
	verifier.endpoint = server.URL
	return verifier
}
