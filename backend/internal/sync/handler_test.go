package sync

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/normalizer"
)

type stubStore struct {
	items     []Record
	err       error
	lastSince *time.Time
}

func (s *stubStore) ListHighRisk(_ context.Context, since *time.Time) ([]Record, error) {
	s.lastSince = since
	if s.err != nil {
		return nil, s.err
	}
	return s.items, nil
}

type stubLimiter struct {
	allowed bool
	err     error
}

func (l *stubLimiter) Allow(context.Context, string, int, time.Duration) (bool, error) {
	return l.allowed, l.err
}

func TestHandlerFullSnapshot(t *testing.T) {
	now := time.Date(2026, 12, 15, 1, 0, 0, 0, time.UTC)
	reportedAt := now.Add(-2 * time.Hour)
	store := &stubStore{
		items: []Record{{
			EntityType:          normalizer.BankAccount,
			NormalizedValue:     "1234567890",
			ProviderCode:        "BCA",
			RiskLevel:           "RED",
			VerifiedReportCount: 3,
			TotalLossReported:   4500000,
			ScamCategories:      []string{"Marketplace"},
			LastReportedAt:      &reportedAt,
			UpdatedAt:           now.Add(-time.Hour),
		}},
	}
	h := NewHandler(store, &stubLimiter{allowed: true}, 30, time.Minute)
	h.now = func() time.Time { return now }

	req := httptest.NewRequest(http.MethodGet, "/api/v1/sync/high-risk", nil)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.Code)
	}
	var body Response
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if !body.FullSync {
		t.Fatalf("expected fullSync=true")
	}
	if !body.SyncedAt.Equal(now) {
		t.Fatalf("expected syncedAt=%v, got %v", now, body.SyncedAt)
	}
	if len(body.Items) != 1 || body.Items[0].NormalizedValue != "1234567890" {
		t.Fatalf("unexpected items: %+v", body.Items)
	}
	if store.lastSince != nil {
		t.Fatalf("expected nil since for full snapshot")
	}
}

func TestHandlerDeltaSync(t *testing.T) {
	store := &stubStore{items: nil}
	h := NewHandler(store, nil, 30, time.Minute)

	sinceStr := "2026-12-15T00:00:00Z"
	req := httptest.NewRequest(http.MethodGet, "/api/v1/sync/high-risk?since="+sinceStr, nil)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.Code)
	}
	var body Response
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if body.FullSync {
		t.Fatalf("expected fullSync=false")
	}
	if body.Items == nil || len(body.Items) != 0 {
		t.Fatalf("expected empty non-nil items slice, got %+v", body.Items)
	}
	if store.lastSince == nil || !store.lastSince.Equal(time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected since passed to store: %v", store.lastSince)
	}
}

func TestHandlerErrors(t *testing.T) {
	h := NewHandler(&stubStore{}, &stubLimiter{allowed: true}, 30, time.Minute)

	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/sync/high-risk", nil))
	if res.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", res.Code)
	}

	res = httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/sync/high-risk?since=not-a-date", nil))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", res.Code)
	}

	hLimited := NewHandler(&stubStore{}, &stubLimiter{allowed: false}, 30, time.Minute)
	res = httptest.NewRecorder()
	hLimited.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/sync/high-risk", nil))
	if res.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", res.Code)
	}

	hStoreErr := NewHandler(&stubStore{err: errors.New("db down")}, nil, 30, time.Minute)
	res = httptest.NewRecorder()
	hStoreErr.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/sync/high-risk", nil))
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", res.Code)
	}
}
