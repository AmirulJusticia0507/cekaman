package lookup

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/normalizer"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/threat"
)

type Record struct {
	RiskLevel           string    `json:"riskLevel"`
	VerifiedReportCount int       `json:"verifiedReportCount"`
	TotalLossReported   int64     `json:"totalLossReported"`
	ScamCategories      []string  `json:"scamCategories"`
	LastReportedAt      time.Time `json:"lastReportedAt"`
	HasLastReportedAt   bool      `json:"hasLastReportedAt"`
}

type Response struct {
	Found               bool                  `json:"found"`
	EntityType          normalizer.EntityType `json:"entityType"`
	NormalizedValue     string                `json:"normalizedValue"`
	ProviderCode        string                `json:"providerCode,omitempty"`
	RiskLevel           string                `json:"riskLevel"`
	VerifiedReportCount int                   `json:"verifiedReportCount"`
	TotalLossReported   int64                 `json:"totalLossReported"`
	ScamCategories      []string              `json:"scamCategories"`
	LastReportedAt      *time.Time            `json:"lastReportedAt"`
	ThreatCheck         *threat.Result        `json:"threatCheck,omitempty"`
}

type Store interface {
	Lookup(context.Context, normalizer.Entity) (Record, bool, error)
}

type Cache interface {
	Get(context.Context, string) ([]byte, error)
	Set(context.Context, string, []byte, time.Duration) error
}

type Limiter interface {
	Allow(context.Context, string, int, time.Duration) (bool, error)
}

type cacheEntry struct {
	Found       bool           `json:"found"`
	Record      Record         `json:"record"`
	ThreatCheck *threat.Result `json:"threatCheck,omitempty"`
}

type Handler struct {
	store          Store
	cache          Cache
	limiter        Limiter
	limit          int
	window         time.Duration
	cacheTTL       time.Duration
	unknownTTL     time.Duration
	keySecret      []byte
	trustedProxies []*net.IPNet
	threatChecker  threat.Checker
}

func (h *Handler) SetThreatChecker(checker threat.Checker) { h.threatChecker = checker }

func NewHandler(store Store, cache Cache, limiter Limiter, limit int, window time.Duration, configuredSecret ...[]byte) *Handler {
	if limit <= 0 {
		limit = 60
	}
	if window <= 0 {
		window = time.Minute
	}
	secret := []byte(nil)
	if len(configuredSecret) > 0 {
		secret = configuredSecret[0]
	}
	if len(secret) == 0 {
		secret = make([]byte, 32)
		if _, err := rand.Read(secret); err != nil {
			panic(fmt.Sprintf("generate cache key secret: %v", err))
		}
	}
	return &Handler{
		store: store, cache: cache, limiter: limiter, limit: limit, window: window,
		cacheTTL: 30 * time.Second, unknownTTL: 15 * time.Second, keySecret: secret,
		threatChecker: threat.NewWebRiskChecker(os.Getenv("WEB_RISK_API_KEY")),
	}
}

func (h *Handler) SetTrustedProxyCIDRs(value string) error {
	var networks []*net.IPNet
	for _, entry := range strings.Split(value, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if ip := net.ParseIP(entry); ip != nil {
			bits := 128
			if ip.To4() != nil {
				bits = 32
			}
			entry = fmt.Sprintf("%s/%d", ip.String(), bits)
		}
		_, network, err := net.ParseCIDR(entry)
		if err != nil {
			return fmt.Errorf("invalid trusted proxy CIDR %q: %w", entry, err)
		}
		networks = append(networks, network)
	}
	h.trustedProxies = networks
	return nil
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
		return
	}
	query := r.URL.Query().Get("q")
	if len(query) > 512 {
		writeError(w, http.StatusBadRequest, "query_too_long", "Search query is too long")
		return
	}
	entity := normalizer.NormalizeEntity(query, r.URL.Query().Get("provider"))
	if entity == nil {
		writeError(w, http.StatusBadRequest, "invalid_query", "Enter a valid bank account, Indonesian phone number, e-wallet, or domain")
		return
	}

	ctx := r.Context()
	clientKey := h.clientIdentity(r)
	if h.limiter != nil {
		allowed, err := h.limiter.Allow(ctx, clientKey, h.limit, h.window)
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "rate_limit_unavailable", "Search is temporarily unavailable")
			return
		}
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(max(1, int(h.window.Seconds()))))
			writeError(w, http.StatusTooManyRequests, "rate_limited", "Too many searches. Please try again shortly")
			return
		}
	}

	cacheKey := h.keyFor(*entity)
	if h.cache != nil {
		if payload, err := h.cache.Get(ctx, cacheKey); err == nil {
			var cached cacheEntry
			if json.Unmarshal(payload, &cached) == nil {
				response := makeResponse(*entity, cached.Record, cached.Found)
				response.ThreatCheck = cached.ThreatCheck
				writeJSON(w, http.StatusOK, response)
				return
			}
		}
	}

	record, found, err := h.store.Lookup(ctx, *entity)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "lookup_unavailable", "Search is temporarily unavailable")
		return
	}
	response := makeResponse(*entity, record, found)
	if entity.Type == normalizer.URLDomain {
		if h.threatChecker == nil {
			response.ThreatCheck = &threat.Result{Status: "NOT_CONFIGURED", ThreatTypes: []string{}}
		} else {
			checkCtx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
			checked := h.threatChecker.Check(checkCtx, entity.NormalizedValue)
			cancel()
			response.ThreatCheck = &checked
		}
	}
	if h.cache != nil {
		payload, marshalErr := json.Marshal(cacheEntry{Found: found, Record: record, ThreatCheck: response.ThreatCheck})
		if marshalErr == nil {
			ttl := h.cacheTTL
			if !found {
				ttl = h.unknownTTL
			}
			if response.ThreatCheck != nil && response.ThreatCheck.ExpiresAt != nil {
				remaining := time.Until(*response.ThreatCheck.ExpiresAt)
				if remaining <= 0 {
					ttl = 0
				} else if remaining < ttl {
					ttl = remaining
				}
			}
			if ttl > 0 {
				_ = h.cache.Set(ctx, cacheKey, payload, ttl)
			}
		}
	}
	writeJSON(w, http.StatusOK, response)
}

func makeResponse(entity normalizer.Entity, record Record, found bool) Response {
	response := Response{
		Found: found, EntityType: entity.Type, NormalizedValue: entity.NormalizedValue,
		ProviderCode: entity.ProviderCode, RiskLevel: "YELLOW", ScamCategories: []string{},
	}
	if found {
		response.RiskLevel = record.RiskLevel
		response.VerifiedReportCount = record.VerifiedReportCount
		response.TotalLossReported = record.TotalLossReported
		if record.ScamCategories != nil {
			response.ScamCategories = record.ScamCategories
		}
		if record.HasLastReportedAt {
			stamp := record.LastReportedAt.UTC()
			response.LastReportedAt = &stamp
		}
	}
	return response
}

func (h *Handler) keyFor(entity normalizer.Entity) string {
	material := string(entity.Type) + "\x00" + entity.ProviderCode + "\x00" + entity.NormalizedValue
	mac := hmac.New(sha256.New, h.keySecret)
	_, _ = mac.Write([]byte(material))
	return "lookup:v1:" + hex.EncodeToString(mac.Sum(nil))
}

func (h *Handler) clientIdentity(r *http.Request) string {
	address := r.RemoteAddr
	if host, _, err := net.SplitHostPort(address); err == nil {
		address = host
	}
	remoteIP := net.ParseIP(strings.Trim(address, "[]"))
	if remoteIP != nil && h.isTrustedProxy(remoteIP) {
		chain := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		for index := len(chain) - 1; index >= 0; index-- {
			forwardedIP := net.ParseIP(strings.TrimSpace(chain[index]))
			if forwardedIP == nil {
				break
			}
			address = forwardedIP.String()
			if !h.isTrustedProxy(forwardedIP) {
				break
			}
		}
	}
	mac := hmac.New(sha256.New, h.keySecret)
	_, _ = mac.Write([]byte(strings.TrimSpace(address)))
	return "lookup-rate:v1:" + hex.EncodeToString(mac.Sum(nil))
}

func (h *Handler) isTrustedProxy(ip net.IP) bool {
	for _, network := range h.trustedProxies {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
