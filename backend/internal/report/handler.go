package report

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/auth"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/evidence"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/normalizer"
)

const (
	MaxBodyBytes    = 25 << 20 // 25 MiB
	MaxEvidenceFile = 3
)

var ErrDuplicateActiveReport = errors.New("duplicate active report for this entity")

type Authenticator interface {
	CurrentUser(r *http.Request) (auth.User, error)
}

type Limiter interface {
	Allow(context.Context, string, int, time.Duration) (bool, error)
}

type CreateInput struct {
	ReporterUserID string
	Entity         normalizer.Entity
	IncidentDate   *time.Time
	LossAmount     int64
	ScamCategory   string
	Chronology     string
	EvidenceURLs   []string
}

type CreatedReport struct {
	ReportID         string                `json:"reportId"`
	EntityType       normalizer.EntityType `json:"entityType"`
	NormalizedValue  string                `json:"normalizedValue"`
	ProviderCode     string                `json:"providerCode,omitempty"`
	ModerationStatus string                `json:"moderationStatus"`
	CreatedAt        time.Time             `json:"createdAt"`
}

type Store interface {
	CreateReport(context.Context, CreateInput) (CreatedReport, error)
}

type Handler struct {
	auth     Authenticator
	store    Store
	evidence evidence.Store
	limiter  Limiter
	limit    int
	window   time.Duration
}

func NewHandler(authenticator Authenticator, store Store, evidenceStore evidence.Store, limiter Limiter, limit int, window time.Duration) *Handler {
	if limit <= 0 {
		limit = 10
	}
	if window <= 0 {
		window = time.Minute
	}
	return &Handler{
		auth:     authenticator,
		store:    store,
		evidence: evidenceStore,
		limiter:  limiter,
		limit:    limit,
		window:   window,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
		return
	}

	user, err := h.auth.CurrentUser(r)
	if err != nil {
		if errors.Is(err, auth.ErrNotAuthenticated) {
			writeError(w, http.StatusUnauthorized, "not_authenticated", "Sign in to submit a report")
		} else if errors.Is(err, auth.ErrAccountDisabled) {
			writeError(w, http.StatusForbidden, "account_disabled", "This account cannot submit reports")
		} else {
			writeError(w, http.StatusServiceUnavailable, "auth_unavailable", "Authentication is temporarily unavailable")
		}
		return
	}

	ctx := r.Context()
	if h.limiter != nil {
		allowed, err := h.limiter.Allow(ctx, "report:"+user.ID, h.limit, h.window)
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "rate_limit_unavailable", "Report submission is temporarily unavailable")
			return
		}
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(max(1, int(h.window.Seconds()))))
			writeError(w, http.StatusTooManyRequests, "rate_limited", "Too many report submissions. Please try again shortly")
			return
		}
	}

	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
	if err := r.ParseMultipartForm(12 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "Uploaded files exceed maximum size")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid_multipart", "Submit report as multipart/form-data")
		return
	}
	if r.MultipartForm != nil {
		defer func() { _ = r.MultipartForm.RemoveAll() }()
	}

	entity := normalizer.NormalizeEntity(r.FormValue("query"), r.FormValue("provider"))
	if entity == nil {
		writeError(w, http.StatusBadRequest, "invalid_query", "Enter a valid bank account, Indonesian phone number, e-wallet, or domain")
		return
	}

	scamCategory := strings.TrimSpace(r.FormValue("scamCategory"))
	chronology := strings.TrimSpace(r.FormValue("chronology"))
	if scamCategory == "" || len(scamCategory) > 80 || chronology == "" || len(chronology) > 5000 {
		writeError(w, http.StatusBadRequest, "invalid_input", "Scam category and chronology are required")
		return
	}

	var lossAmount int64
	if rawLoss := strings.TrimSpace(r.FormValue("lossAmount")); rawLoss != "" {
		parsedLoss, err := strconv.ParseInt(rawLoss, 10, 64)
		if err != nil || parsedLoss < 0 {
			writeError(w, http.StatusBadRequest, "invalid_loss_amount", "Loss amount must be a non-negative integer")
			return
		}
		lossAmount = parsedLoss
	}

	var incidentDate *time.Time
	if rawDate := strings.TrimSpace(r.FormValue("incidentDate")); rawDate != "" {
		parsedDate, err := time.Parse("2006-01-02", rawDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_incident_date", "Incident date must use YYYY-MM-DD format")
			return
		}
		incidentDate = &parsedDate
	}

	files := r.MultipartForm.File["evidence"]
	if len(files) == 0 || len(files) > MaxEvidenceFile {
		writeError(w, http.StatusBadRequest, "invalid_evidence", "Attach 1 to 3 JPEG or PNG evidence images")
		return
	}

	evidenceURLs := make([]string, 0, len(files))
	for _, header := range files {
		if header.Size > evidence.MaxFileBytes {
			writeError(w, http.StatusBadRequest, "evidence_too_large", "Each evidence image must be at most 10 MiB")
			return
		}
		f, err := header.Open()
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_evidence", "Unable to read uploaded evidence")
			return
		}
		raw, readErr := io.ReadAll(io.LimitReader(f, evidence.MaxFileBytes+1))
		_ = f.Close()
		if readErr != nil {
			writeError(w, http.StatusBadRequest, "invalid_evidence", "Unable to read uploaded evidence")
			return
		}
		sanitized, ext, err := evidence.StripMetadata(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_evidence_image", err.Error())
			return
		}
		storedKey, err := h.evidence.SavePrivate(sanitized, ext)
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "evidence_storage_unavailable", "Unable to store evidence right now")
			return
		}
		evidenceURLs = append(evidenceURLs, storedKey)
	}

	created, err := h.store.CreateReport(ctx, CreateInput{
		ReporterUserID: user.ID,
		Entity:         *entity,
		IncidentDate:   incidentDate,
		LossAmount:     lossAmount,
		ScamCategory:   scamCategory,
		Chronology:     chronology,
		EvidenceURLs:   evidenceURLs,
	})
	if err != nil {
		if errors.Is(err, ErrDuplicateActiveReport) {
			writeError(w, http.StatusConflict, "duplicate_active_report", "You already have an active report for this entity")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "report_unavailable", "Unable to save report right now")
		return
	}

	writeJSON(w, http.StatusCreated, created)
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
