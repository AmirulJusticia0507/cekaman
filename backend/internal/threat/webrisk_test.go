package threat

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWebRiskCheckerSkipsProviderWhenNoAPIKey(t *testing.T) {
	checker := NewWebRiskChecker("")
	result := checker.Check(context.Background(), "example.test")
	if result.Status != "NOT_CONFIGURED" {
		t.Fatalf("status = %q; want NOT_CONFIGURED", result.Status)
	}
}

func TestWebRiskCheckerChecksHostOnlyAndReturnsMatchedThreats(t *testing.T) {
	var gotURI string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURI = r.URL.Query().Get("uri")
		if r.URL.Query().Get("key") != "test-key" {
			t.Errorf("API key query = %q; want test-key", r.URL.Query().Get("key"))
		}
		if got := r.URL.Query()["threatTypes"]; len(got) != 3 || got[0] != "SOCIAL_ENGINEERING" || got[2] != "UNWANTED_SOFTWARE" {
			t.Errorf("repeated threatTypes = %v; want all three threat types", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"threat":{"threatTypes":["SOCIAL_ENGINEERING"],"expireTime":"2030-01-01T00:00:00Z"}}`))
	}))
	defer server.Close()

	checker := NewWebRiskChecker("test-key")
	checker.endpoint = server.URL
	result := checker.Check(context.Background(), "example.test")
	if gotURI != "https://example.test/" {
		t.Fatalf("provider received URI %q; want hostname only", gotURI)
	}
	if result.Status != "KNOWN_THREAT" || len(result.ThreatTypes) != 1 || result.ThreatTypes[0] != "SOCIAL_ENGINEERING" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestWebRiskCheckerReportsUnavailableForProviderErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "quota exceeded", http.StatusTooManyRequests)
	}))
	defer server.Close()

	checker := NewWebRiskChecker("test-key")
	checker.endpoint = server.URL
	if result := checker.Check(context.Background(), "example.test"); result.Status != "UNAVAILABLE" {
		t.Fatalf("status = %q; want UNAVAILABLE", result.Status)
	}
}
