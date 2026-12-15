package security

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecurityHeadersAndOriginCheck(t *testing.T) {
	inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := Wrap(inner, "https://cekaman.example")

	// Cross-origin POST should be blocked.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/reports", nil)
	req.Header.Set("Origin", "https://evil.example")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-origin POST, got %d", res.Code)
	}
	if res.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing nosniff header")
	}
	if res.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatalf("missing X-Frame-Options header")
	}
	if res.Header().Get("Content-Security-Policy") == "" {
		t.Fatalf("missing Content-Security-Policy header")
	}

	// Same-origin POST should succeed.
	reqSame := httptest.NewRequest(http.MethodPost, "/api/v1/reports", nil)
	reqSame.Header.Set("Origin", "https://cekaman.example")
	resSame := httptest.NewRecorder()
	handler.ServeHTTP(resSame, reqSame)
	if resSame.Code != http.StatusOK {
		t.Fatalf("expected 200 for same-origin POST, got %d", resSame.Code)
	}

	// Cross-origin GET is allowed for public lookup.
	reqGet := httptest.NewRequest(http.MethodGet, "/api/v1/lookup?q=081234567890", nil)
	reqGet.Header.Set("Origin", "https://other.example")
	resGet := httptest.NewRecorder()
	handler.ServeHTTP(resGet, reqGet)
	if resGet.Code != http.StatusOK {
		t.Fatalf("expected 200 for GET, got %d", resGet.Code)
	}
}
