package sync

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/normalizer"
)

type Record struct {
	EntityType          normalizer.EntityType `json:"entityType"`
	NormalizedValue     string                `json:"normalizedValue"`
	ProviderCode        string                `json:"providerCode,omitempty"`
	RiskLevel           string                `json:"riskLevel"`
	VerifiedReportCount int                   `json:"verifiedReportCount"`
	TotalLossReported   int64                 `json:"totalLossReported"`
	ScamCategories      []string              `json:"scamCategories"`
	LastReportedAt      *time.Time            `json:"lastReportedAt"`
	UpdatedAt           time.Time             `json:"updatedAt"`
}

type Response struct {
	SyncedAt time.Time `json:"syncedAt"`
	FullSync bool      `json:"fullSync"`
	Items    []Record  `json:"items"`
}

type Store interface {
	ListHighRisk(ctx context.Context, since *time.Time) ([]Record, error)
}

type Limiter interface {
	Allow(context.Context, string, int, time.Duration) (bool, error)
}

type Cache interface {
	Get(context.Context, string) ([]byte, error)
	Set(context.Context, string, []byte, time.Duration) error
}

const fullSnapshotCacheKey = "sync:high-risk:full:v1"

type Handler struct {
	store    Store
	cache    Cache
	limiter  Limiter
	limit    int
	window   time.Duration
	cacheTTL time.Duration
	now      func() time.Time
}

func NewHandler(store Store, limiter Limiter, limit int, window time.Duration, cache ...Cache) *Handler {
	if limit <= 0 {
		limit = 30
	}
	if window <= 0 {
		window = time.Minute
	}
	var c Cache
	if len(cache) > 0 {
		c = cache[0]
	}
	return &Handler{
		store:    store,
		cache:    c,
		limiter:  limiter,
		limit:    limit,
		window:   window,
		cacheTTL: 30 * time.Second,
		now:      func() time.Time { return time.Now().UTC() },
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
		return
	}

	var since *time.Time
	if rawSince := strings.TrimSpace(r.URL.Query().Get("since")); rawSince != "" {
		parsed, err := time.Parse(time.RFC3339Nano, rawSince)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_since", "Invalid since timestamp; expected RFC3339")
			return
		}
		utc := parsed.UTC()
		since = &utc
	}

	ctx := r.Context()
	if h.limiter != nil {
		allowed, err := h.limiter.Allow(ctx, clientIdentity(r), h.limit, h.window)
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "rate_limit_unavailable", "Sync is temporarily unavailable")
			return
		}
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(max(1, int(h.window.Seconds()))))
			writeError(w, http.StatusTooManyRequests, "rate_limited", "Too many sync requests. Please try again shortly")
			return
		}
	}

	if since == nil && h.cache != nil {
		if cached, err := h.cache.Get(ctx, fullSnapshotCacheKey); err == nil && len(cached) > 0 {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(cached)
			return
		}
	}

	items, err := h.store.ListHighRisk(ctx, since)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "sync_unavailable", "Sync is temporarily unavailable")
		return
	}
	if items == nil {
		items = []Record{}
	}
	for i := range items {
		if items[i].ScamCategories == nil {
			items[i].ScamCategories = []string{}
		}
	}

	payload, err := json.Marshal(Response{
		SyncedAt: h.now(),
		FullSync: since == nil,
		Items:    items,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "sync_unavailable", "Sync is temporarily unavailable")
		return
	}
	if since == nil && h.cache != nil {
		_ = h.cache.Set(ctx, fullSnapshotCacheKey, payload, h.cacheTTL)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}

func clientIdentity(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil || host == "" {
		host = strings.TrimSpace(r.RemoteAddr)
	}
	if host == "" {
		return "sync:unknown"
	}
	return "sync:" + host
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"error": code, "message": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
