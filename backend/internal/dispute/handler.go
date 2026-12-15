package dispute

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/normalizer"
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

type Handler struct {
	store   Store
	limiter Limiter
	limit   int
	window  time.Duration
}

type requestBody struct {
	Query              string   `json:"query"`
	Provider           string   `json:"provider"`
	ClaimantName       string   `json:"claimantName"`
	ClaimantContact    string   `json:"claimantContact"`
	RebuttalChronology string   `json:"rebuttalChronology"`
	RebuttalProofURLs  []string `json:"rebuttalProofUrls"`
}

func NewHandler(store Store, limiter Limiter, limit int, window time.Duration) *Handler {
	if limit <= 0 {
		limit = 10
	}
	if window <= 0 {
		window = time.Minute
	}
	return &Handler{
		store:   store,
		limiter: limiter,
		limit:   limit,
		window:  window,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
	var body requestBody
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
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_proof_urls", "Provide 1 to 5 valid http(s) proof URLs")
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

	ticket, err := h.store.CreateDispute(ctx, CreateInput{
		Entity:             *entity,
		ClaimantName:       name,
		ClaimantContact:    contact,
		RebuttalChronology: chronology,
		RebuttalProofURLs:  proofURLs,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "dispute_unavailable", "Unable to record dispute right now")
		return
	}

	writeJSON(w, http.StatusCreated, ticket)
}

func validateProofURLs(raw []string) ([]string, bool) {
	if len(raw) == 0 || len(raw) > 5 {
		return nil, false
	}
	cleaned := make([]string, 0, len(raw))
	for _, entry := range raw {
		trimmed := strings.TrimSpace(entry)
		if trimmed == "" || len(trimmed) > 512 {
			return nil, false
		}
		parsed, err := url.Parse(trimmed)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return nil, false
		}
		cleaned = append(cleaned, trimmed)
	}
	return cleaned, true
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
