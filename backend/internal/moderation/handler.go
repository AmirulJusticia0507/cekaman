package moderation

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/auth"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/normalizer"
)

var ErrReportNotFound = errors.New("report not found")

type Authenticator interface {
	CurrentUser(r *http.Request) (auth.User, error)
}

type QueueItem struct {
	ReportID         string                `json:"reportId"`
	EntityID         string                `json:"entityId"`
	EntityType       normalizer.EntityType `json:"entityType"`
	NormalizedValue  string                `json:"normalizedValue"`
	ProviderCode     string                `json:"providerCode,omitempty"`
	CurrentRiskLevel string                `json:"currentRiskLevel"`
	IncidentDate     *string               `json:"incidentDate,omitempty"`
	LossAmount       int64                 `json:"lossAmount"`
	ScamCategory     string                `json:"scamCategory"`
	Chronology       string                `json:"chronology"`
	EvidenceCount    int                   `json:"evidenceCount"`
	ModerationStatus string                `json:"moderationStatus"`
	EvidenceVerified bool                  `json:"evidenceVerified"`
	ModeratorNote    string                `json:"moderatorNote,omitempty"`
	CreatedAt        time.Time             `json:"createdAt"`
}

type DecisionInput struct {
	ReportID         string
	ModeratorID      string
	Status           string
	EvidenceVerified bool
	ModeratorNote    string
}

type DecisionResult struct {
	ReportID            string `json:"reportId"`
	EntityID            string `json:"entityId"`
	ModerationStatus    string `json:"moderationStatus"`
	EvidenceVerified    bool   `json:"evidenceVerified"`
	EntityRiskLevel     string `json:"entityRiskLevel"`
	VerifiedReportCount int    `json:"verifiedReportCount"`
	TotalLossReported   int64  `json:"totalLossReported"`
}

type Store interface {
	ListReportsForModeration(ctx context.Context, status string) ([]QueueItem, error)
	ModerateReport(ctx context.Context, input DecisionInput) (DecisionResult, error)
}

type Handler struct {
	auth  Authenticator
	store Store
}

func NewHandler(authenticator Authenticator, store Store) *Handler {
	return &Handler{auth: authenticator, store: store}
}

func (h *Handler) ListReports(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
		return
	}
	if _, ok := h.requireModerator(w, r); !ok {
		return
	}

	status := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status")))
	if status == "" {
		status = "PENDING"
	}
	if status != "PENDING" && status != "APPROVED" && status != "REJECTED" {
		writeError(w, http.StatusBadRequest, "invalid_status", "Status must be PENDING, APPROVED, or REJECTED")
		return
	}

	items, err := h.store.ListReportsForModeration(r.Context(), status)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "moderation_unavailable", "Unable to load moderation queue")
		return
	}
	if items == nil {
		items = []QueueItem{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

type decisionRequest struct {
	Status           string `json:"status"`
	EvidenceVerified bool   `json:"evidenceVerified"`
	ModeratorNote    string `json:"moderatorNote"`
}

func (h *Handler) DecideReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
		return
	}
	user, ok := h.requireModerator(w, r)
	if !ok {
		return
	}

	reportID := strings.TrimSpace(r.PathValue("id"))
	if reportID == "" {
		writeError(w, http.StatusBadRequest, "invalid_report_id", "Report ID is required")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	var body decisionRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON request body")
		return
	}

	status := strings.ToUpper(strings.TrimSpace(body.Status))
	if status != "APPROVED" && status != "REJECTED" {
		writeError(w, http.StatusBadRequest, "invalid_status", "Decision status must be APPROVED or REJECTED")
		return
	}
	if status == "REJECTED" && body.EvidenceVerified {
		writeError(w, http.StatusBadRequest, "invalid_evidence_verified", "Rejected reports cannot be marked evidenceVerified")
		return
	}
	note := strings.TrimSpace(body.ModeratorNote)
	if len(note) > 1000 {
		writeError(w, http.StatusBadRequest, "note_too_long", "Moderator note must be at most 1000 characters")
		return
	}

	result, err := h.store.ModerateReport(r.Context(), DecisionInput{
		ReportID:         reportID,
		ModeratorID:      user.ID,
		Status:           status,
		EvidenceVerified: body.EvidenceVerified,
		ModeratorNote:    note,
	})
	if err != nil {
		if errors.Is(err, ErrReportNotFound) {
			writeError(w, http.StatusNotFound, "report_not_found", "Report not found")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "moderation_unavailable", "Unable to update report decision")
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) requireModerator(w http.ResponseWriter, r *http.Request) (auth.User, bool) {
	user, err := h.auth.CurrentUser(r)
	if err != nil {
		if errors.Is(err, auth.ErrNotAuthenticated) {
			writeError(w, http.StatusUnauthorized, "not_authenticated", "Sign in to continue")
		} else if errors.Is(err, auth.ErrAccountDisabled) {
			writeError(w, http.StatusForbidden, "account_disabled", "This account cannot access moderation")
		} else {
			writeError(w, http.StatusServiceUnavailable, "auth_unavailable", "Authentication is temporarily unavailable")
		}
		return auth.User{}, false
	}
	if user.Role != "MODERATOR" && user.Role != "ADMIN" {
		writeError(w, http.StatusForbidden, "forbidden", "Moderator role is required")
		return auth.User{}, false
	}
	return user, true
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"error": code, "message": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
