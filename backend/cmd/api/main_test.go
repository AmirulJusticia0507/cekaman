package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUnavailableHandlerKeepsProcessHealthyAndExplainsMissingConfig(t *testing.T) {
	handler := unavailableHandler(errors.New("DATABASE_URL is required"))

	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("health endpoint status = %d, want %d", health.Code, http.StatusOK)
	}

	lookup := httptest.NewRecorder()
	handler.ServeHTTP(lookup, httptest.NewRequest(http.MethodGet, "/api/v1/lookup?q=081234567890", nil))
	if lookup.Code != http.StatusServiceUnavailable {
		t.Fatalf("lookup status = %d, want %d", lookup.Code, http.StatusServiceUnavailable)
	}
	if !strings.Contains(lookup.Body.String(), "DATABASE_URL is required") {
		t.Fatalf("lookup error should identify missing configuration, got %q", lookup.Body.String())
	}
}
