package dispute

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/captcha"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/evidence"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/normalizer"
)

const (
	MaxDisputeBodyBytes = 25 << 20
	MaxDisputeFiles     = 3
)

type CreateInput struct {
	Entity             normalizer.Entity
	ClaimantName       string
	ClaimantContact    string
	RebuttalChronology string
	RebuttalProofURLs  []string
}

type CreatedTicket struct {
	TicketID        string                `json:"ticketId"`
	EntityType      normalizer.EntityType `json:"entityType"`
	NormalizedValue string                `json:"normalizedValue"`
	ProviderCode    string                `json:"providerCode,omitempty"`
	Status          string                `json:"status"`
	CreatedAt       time.Time             `json:"createdAt"`
}

type Store interface {
	CreateDispute(context.Context, CreateInput) (CreatedTicket, error)
}

type Limiter interface {
	Allow(context.Context, string, int, time.Duration) (bool, error)
}

type CaptchaVerifier interface {
	Verify(context.Context, string) error
}

type Handler struct {
	store         Store
	evidenceStore evidence.Store
	limiter       Limiter
	captcha       CaptchaVerifier
	limit         int
	window        time.Duration
}

type requestBody struct {
	Query              string   `json:"query"`
	Provider           string   `json:"provider"`
	Website            string   `json:"website"`
	ClaimantName       string   `json:"claimantName"`
	ClaimantContact    string   `json:"claimantContact"`
	RebuttalChronology string   `json:"rebuttalChronology"`
	RebuttalProofURLs  []string `json:"rebuttalProofUrls"`
	RecaptchaToken     string   `json:"recaptchaToken"`
}

func NewHandler(store Store, limiter Limiter, limit int, window time.Duration, captchaVerifier ...CaptchaVerifier) *Handler {
	if limit <= 0 {
		limit = 10
	}
	if window <= 0 {
		window = time.Minute
	}
	var verifier CaptchaVerifier
	if len(captchaVerifier) > 0 {
		verifier = captchaVerifier[0]
	}
	return &Handler{
		store: store, evidenceStore: evidence.NewLocalStore(os.Getenv("EVIDENCE_DIR")),
		limiter: limiter, captcha: verifier, limit: limit, window: window,
	}
}

func (h *Handler) SetEvidenceStore(store evidence.Store) { h.evidenceStore = store }

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, MaxDisputeBodyBytes)
	var body requestBody
	var files []*multipart.FileHeader
	contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if contentType == "" {
		contentType = "application/json"
	}
	switch contentType {
	case "application/json":
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "Request payload is too large")
				return
			}
			writeError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON request body")
			return
		}
	case "multipart/form-data":
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "Request payload is too large")
				return
			}
			writeError(w, http.StatusBadRequest, "invalid_form", "Invalid multipart form")
			return
		}
		defer func() {
			if r.MultipartForm != nil {
				_ = r.MultipartForm.RemoveAll()
			}
		}()
		body.Query = r.FormValue("query")
		body.Provider = r.FormValue("provider")
		body.Website = r.FormValue("website")
		body.ClaimantName = r.FormValue("claimantName")
		body.ClaimantContact = r.FormValue("claimantContact")
		body.RebuttalChronology = r.FormValue("rebuttalChronology")
		body.RebuttalProofURLs = splitProofURLs(r.FormValue("rebuttalProofUrls"))
		body.RecaptchaToken = r.FormValue("recaptchaToken")
		if r.MultipartForm != nil {
			files = r.MultipartForm.File["proofEvidence"]
		}
	default:
		writeError(w, http.StatusBadRequest, "unsupported_content_type", "Use application/json or multipart/form-data")
		return
	}
	if strings.TrimSpace(body.Website) != "" {
		writeError(w, http.StatusBadRequest, "invalid_input", "Request could not be processed")
		return
	}

	entity := normalizer.NormalizeEntity(body.Query, body.Provider)
	if entity == nil {
		writeError(w, http.StatusBadRequest, "invalid_query", "Enter a valid bank account, Indonesian phone number, e-wallet, or domain")
		return
	}

	name := strings.TrimSpace(body.ClaimantName)
	contact := strings.TrimSpace(body.ClaimantContact)
	chronology := strings.TrimSpace(body.RebuttalChronology)
	if name == "" || len(name) > 120 || contact == "" || len(contact) > 160 || chronology == "" || len(chronology) > 4000 {
		writeError(w, http.StatusBadRequest, "invalid_input", "Claimant name, contact, and rebuttal chronology are required")
		return
	}

	proofURLs, ok := validateProofURLs(body.RebuttalProofURLs)
	if !ok || len(files) > MaxDisputeFiles || len(proofURLs)+len(files) == 0 || len(proofURLs)+len(files) > 5 {
		writeError(w, http.StatusBadRequest, "invalid_proof", "Provide 1 to 5 proof links or upload up to 3 images")
		return
	}

	ctx := r.Context()
	if h.limiter != nil {
		allowed, err := h.limiter.Allow(ctx, clientIdentity(r), h.limit, h.window)
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "rate_limit_unavailable", "Dispute submission is temporarily unavailable")
			return
		}
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(max(1, int(h.window.Seconds()))))
			writeError(w, http.StatusTooManyRequests, "rate_limited", "Too many dispute submissions. Please try again shortly")
			return
		}
	}
	if h.captcha == nil {
		writeError(w, http.StatusServiceUnavailable, "captcha_not_configured", "Security verification is temporarily unavailable")
		return
	}
	if err := h.captcha.Verify(ctx, body.RecaptchaToken); err != nil {
		if errors.Is(err, captcha.ErrRejected) {
			writeError(w, http.StatusBadRequest, "captcha_invalid", "Complete the security verification and try again")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "captcha_unavailable", "Security verification is temporarily unavailable")
		return
	}
	for _, file := range files {
		proofURL, err := h.saveUploadedEvidence(file)
		if err != nil {
			h.deletePrivateProofs(proofURLs)
			writeError(w, http.StatusBadRequest, "invalid_evidence", err.Error())
			return
		}
		proofURLs = append(proofURLs, proofURL)
	}

	ticket, err := h.store.CreateDispute(ctx, CreateInput{
		Entity:             *entity,
		ClaimantName:       name,
		ClaimantContact:    contact,
		RebuttalChronology: chronology,
		RebuttalProofURLs:  proofURLs,
	})
	if err != nil {
		h.deletePrivateProofs(proofURLs)
		writeError(w, http.StatusServiceUnavailable, "dispute_unavailable", "Unable to record dispute right now")
		return
	}

	writeJSON(w, http.StatusCreated, ticket)
}

func (h *Handler) deletePrivateProofs(proofURLs []string) {
	deleter, ok := h.evidenceStore.(interface{ DeletePrivate(string) error })
	if !ok {
		return
	}
	for _, proofURL := range proofURLs {
		if strings.HasPrefix(proofURL, "private://evidence/") {
			_ = deleter.DeletePrivate(proofURL)
		}
	}
}

func validateProofURLs(raw []string) ([]string, bool) {
	if len(raw) > 5 {
		return nil, false
	}
	cleaned := make([]string, 0, len(raw))
	for _, entry := range raw {
		trimmed := strings.TrimSpace(entry)
		if trimmed == "" || len(trimmed) > 512 {
			return nil, false
		}
		parsed, err := url.Parse(trimmed)
		if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
			return nil, false
		}
		host := strings.ToLower(parsed.Hostname())
		if host == "" || host == "localhost" || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") || net.ParseIP(host) != nil {
			return nil, false
		}
		cleaned = append(cleaned, trimmed)
	}
	return cleaned, true
}

func splitProofURLs(raw string) []string {
	lines := strings.FieldsFunc(raw, func(r rune) bool { return r == '\n' || r == ',' })
	proofs := make([]string, 0, len(lines))
	for _, line := range lines {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			proofs = append(proofs, trimmed)
		}
	}
	return proofs
}

func (h *Handler) saveUploadedEvidence(fileHeader *multipart.FileHeader) (string, error) {
	if h.evidenceStore == nil {
		return "", errors.New("private evidence storage is unavailable")
	}
	if fileHeader.Size <= 0 || fileHeader.Size > evidence.MaxFileBytes {
		return "", evidence.ErrImageTooLarge
	}
	file, err := fileHeader.Open()
	if err != nil {
		return "", errors.New("could not read uploaded evidence")
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, evidence.MaxFileBytes+1))
	if err != nil {
		return "", errors.New("could not read uploaded evidence")
	}
	if len(raw) > evidence.MaxFileBytes {
		return "", evidence.ErrImageTooLarge
	}
	sanitized, ext, err := evidence.StripMetadata(bytes.Clone(raw))
	if err != nil {
		return "", err
	}
	privateURL, err := h.evidenceStore.SavePrivate(sanitized, ext)
	if err != nil {
		return "", errors.New("could not store private evidence")
	}
	return privateURL, nil
}

func clientIdentity(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil || host == "" {
		host = strings.TrimSpace(r.RemoteAddr)
	}
	if host == "" {
		return "dispute:unknown"
	}
	return "dispute:" + host
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"error": code, "message": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
