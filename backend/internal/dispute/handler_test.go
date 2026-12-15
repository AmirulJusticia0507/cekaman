package dispute

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type stubStore struct {
	lastInput CreateInput
	ticket    CreatedTicket
	err       error
}

func (s *stubStore) CreateDispute(_ context.Context, input CreateInput) (CreatedTicket, error) {
	s.lastInput = input
	if s.err != nil {
		return CreatedTicket{}, s.err
	}
	return s.ticket, nil
}

type stubLimiter struct {
	allowed bool
	err     error
}

func (l *stubLimiter) Allow(context.Context, string, int, time.Duration) (bool, error) {
	return l.allowed, l.err
}

func TestCreateDisputeSuccess(t *testing.T) {
	now := time.Date(2026, 12, 15, 2, 0, 0, 0, time.UTC)
	store := &stubStore{
		ticket: CreatedTicket{
			TicketID:        "00000000-0000-0000-0000-000000000001",
			EntityType:      "PHONE_WA",
			NormalizedValue: "6281234567890",
			Status:          "OPEN",
			CreatedAt:       now,
		},
	}
	h := NewHandler(store, &stubLimiter{allowed: true}, 10, time.Minute)

	payload := `{
		"query": "0812-3456-7890",
		"claimantName": "Budi Santoso",
		"claimantContact": "budi@example.id",
		"rebuttalChronology": "Nomor ini milik usaha resmi dan transaksi sudah diselesaikan.",
		"rebuttalProofUrls": ["https://example.id/bukti-resi.png"]
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/disputes", bytes.NewBufferString(payload))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)

	if res.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", res.Code, res.Body.String())
	}
	var out CreatedTicket
	if err := json.Unmarshal(res.Body.Bytes(), &out); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if out.Status != "OPEN" || out.TicketID == "" {
		t.Fatalf("unexpected response: %+v", out)
	}
	if store.lastInput.Entity.NormalizedValue != "6281234567890" {
		t.Fatalf("expected normalized phone 6281234567890, got %s", store.lastInput.Entity.NormalizedValue)
	}
}

func TestCreateDisputeValidationAndErrors(t *testing.T) {
	h := NewHandler(&stubStore{}, &stubLimiter{allowed: true}, 10, time.Minute)

	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/disputes", nil))
	if res.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", res.Code)
	}

	res = httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/disputes", bytes.NewBufferString(`{"query":"invalid","claimantName":"A","claimantContact":"B","rebuttalChronology":"C","rebuttalProofUrls":["https://example.com/1.png"]}`)))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid query, got %d", res.Code)
	}

	res = httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/disputes", bytes.NewBufferString(`{"query":"081234567890","claimantName":"A","claimantContact":"B","rebuttalChronology":"C","rebuttalProofUrls":["ftp://bad.example/1.png"]}`)))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid proof URL, got %d", res.Code)
	}

	hLimited := NewHandler(&stubStore{}, &stubLimiter{allowed: false}, 10, time.Minute)
	res = httptest.NewRecorder()
	hLimited.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/disputes", bytes.NewBufferString(`{"query":"081234567890","claimantName":"A","claimantContact":"B","rebuttalChronology":"C","rebuttalProofUrls":["https://example.com/1.png"]}`)))
	if res.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", res.Code)
	}

	hErr := NewHandler(&stubStore{err: errors.New("db down")}, nil, 10, time.Minute)
	res = httptest.NewRecorder()
	hErr.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/disputes", bytes.NewBufferString(`{"query":"081234567890","claimantName":"A","claimantContact":"B","rebuttalChronology":"C","rebuttalProofUrls":["https://example.com/1.png"]}`)))
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", res.Code)
	}
}
