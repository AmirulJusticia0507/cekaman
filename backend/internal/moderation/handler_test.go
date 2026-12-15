package moderation

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/auth"
)

type stubAuth struct {
	user auth.User
	err  error
}

func (a *stubAuth) CurrentUser(*http.Request) (auth.User, error) {
	return a.user, a.err
}

type stubStore struct {
	items        []QueueItem
	listStatus   string
	lastDecision DecisionInput
	result       DecisionResult
	err          error
}

func (s *stubStore) ListReportsForModeration(_ context.Context, status string) ([]QueueItem, error) {
	s.listStatus = status
	if s.err != nil {
		return nil, s.err
	}
	return s.items, nil
}

func (s *stubStore) ModerateReport(_ context.Context, input DecisionInput) (DecisionResult, error) {
	s.lastDecision = input
	if s.err != nil {
		return DecisionResult{}, s.err
	}
	return s.result, nil
}

func TestListReportsAuthorizationAndQueue(t *testing.T) {
	hUser := NewHandler(&stubAuth{user: auth.User{ID: "u1", Role: "USER"}}, &stubStore{})
	res := httptest.NewRecorder()
	hUser.ListReports(res, httptest.NewRequest(http.MethodGet, "/api/v1/moderation/reports", nil))
	if res.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-moderator, got %d", res.Code)
	}

	store := &stubStore{
		items: []QueueItem{{
			ReportID:         "r1",
			EntityID:         "e1",
			EntityType:       "BANK_ACCOUNT",
			NormalizedValue:  "1234567890",
			ProviderCode:     "BCA",
			CurrentRiskLevel: "YELLOW",
			LossAmount:       750000,
			ScamCategory:     "Marketplace",
			Chronology:       "Barang tidak dikirim.",
			EvidenceCount:    1,
			ModerationStatus: "PENDING",
			CreatedAt:        time.Now().UTC(),
		}},
	}
	hMod := NewHandler(&stubAuth{user: auth.User{ID: "m1", Role: "MODERATOR"}}, store)
	res = httptest.NewRecorder()
	hMod.ListReports(res, httptest.NewRequest(http.MethodGet, "/api/v1/moderation/reports", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.Code)
	}
	if store.listStatus != "PENDING" {
		t.Fatalf("expected default status PENDING, got %s", store.listStatus)
	}
}

func TestDecideReportAtomicResultAndValidation(t *testing.T) {
	store := &stubStore{
		result: DecisionResult{
			ReportID:            "rep-1",
			EntityID:            "ent-1",
			ModerationStatus:    "APPROVED",
			EvidenceVerified:    true,
			EntityRiskLevel:     "RED",
			VerifiedReportCount: 1,
			TotalLossReported:   750000,
		},
	}
	h := NewHandler(&stubAuth{user: auth.User{ID: "mod-1", Role: "MODERATOR"}}, store)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/moderation/reports/{id}/decision", h.DecideReport)

	// Invalid: REJECTED with evidenceVerified=true
	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/moderation/reports/rep-1/decision", bytes.NewBufferString(`{"status":"REJECTED","evidenceVerified":true}`))
	badRes := httptest.NewRecorder()
	mux.ServeHTTP(badRes, badReq)
	if badRes.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", badRes.Code)
	}

	// Valid: APPROVED with evidenceVerified=true -> RED
	req := httptest.NewRequest(http.MethodPost, "/api/v1/moderation/reports/rep-1/decision", bytes.NewBufferString(`{"status":"APPROVED","evidenceVerified":true,"moderatorNote":"Bukti transfer valid"}`))
	res := httptest.NewRecorder()
	mux.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", res.Code, res.Body.String())
	}
	var out DecisionResult
	if err := json.Unmarshal(res.Body.Bytes(), &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if out.EntityRiskLevel != "RED" || !out.EvidenceVerified {
		t.Fatalf("unexpected decision output: %+v", out)
	}
	if store.lastDecision.ModeratorID != "mod-1" {
		t.Fatalf("expected moderator ID mod-1, got %s", store.lastDecision.ModeratorID)
	}
}
