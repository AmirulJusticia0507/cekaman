package lookup

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/normalizer"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/threat"
)

type fakeStore struct {
	record Record
	found  bool
	err    error
	calls  int
}

func (s *fakeStore) Lookup(_ context.Context, _ normalizer.Entity) (Record, bool, error) {
	s.calls++
	return s.record, s.found, s.err
}

type fakeCache struct {
	payload []byte
	getErr  error
	setErr  error
	setKey  string
	setBody []byte
}

func (c *fakeCache) Get(_ context.Context, _ string) ([]byte, error) { return c.payload, c.getErr }
func (c *fakeCache) Set(_ context.Context, key string, body []byte, _ time.Duration) error {
	c.setKey, c.setBody = key, append([]byte(nil), body...)
	return c.setErr
}

type fakeLimiter struct {
	allowed bool
	err     error
	calls   int
	key     string
}

type fakeThreatChecker struct {
	result   threat.Result
	hostname string
	calls    int
}

func (c *fakeThreatChecker) Check(_ context.Context, hostname string) threat.Result {
	c.calls++
	c.hostname = hostname
	return c.result
}

func TestDomainLookupIncludesThreatIntelWithoutChangingCommunityRisk(t *testing.T) {
	store := &fakeStore{found: false}
	checker := &fakeThreatChecker{result: threat.Result{Status: "KNOWN_THREAT", Provider: "Test", ThreatTypes: []string{"SOCIAL_ENGINEERING"}}}
	handler := NewHandler(store, nil, nil, 60, time.Minute, []byte("test-secret"))
	handler.SetThreatChecker(checker)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest("GET", "/api/v1/lookup?q=https%3A%2F%2Flogin-example.test%2Freset", nil))
	var body Response
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if response.Code != 200 || body.ThreatCheck == nil || body.ThreatCheck.Status != "KNOWN_THREAT" {
		t.Fatalf("unexpected response: status=%d body=%+v", response.Code, body)
	}
	if body.RiskLevel != "YELLOW" {
		t.Fatalf("external threat result changed community risk level to %q", body.RiskLevel)
	}
	if checker.calls != 1 || checker.hostname != "login-example.test" {
		t.Fatalf("checker calls=%d hostname=%q", checker.calls, checker.hostname)
	}
}

func (l *fakeLimiter) Allow(_ context.Context, key string, _ int, _ time.Duration) (bool, error) {
	l.calls++
	l.key = key
	return l.allowed, l.err
}

func TestLookupUnknownDefaultsToYellowAndCachesNoIdentifier(t *testing.T) {
	store := &fakeStore{found: false}
	cache := &fakeCache{getErr: errors.New("miss")}
	limiter := &fakeLimiter{allowed: true}
	handler := NewHandler(store, cache, limiter, 60, time.Minute, []byte("test-secret"))
	request := httptest.NewRequest("GET", "/api/v1/lookup?q=0812-3456-7890", nil)
	request.RemoteAddr = "192.0.2.1:9000"
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != 200 {
		t.Fatalf("status = %d; want 200: %s", response.Code, response.Body.String())
	}
	var body Response
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Found || body.RiskLevel != "YELLOW" || body.NormalizedValue != "6281234567890" {
		t.Fatalf("unexpected response: %+v", body)
	}
	if store.calls != 1 || limiter.calls != 1 {
		t.Fatalf("store calls=%d limiter calls=%d", store.calls, limiter.calls)
	}
	if strings.Contains(cache.setKey, "6281234567890") || strings.Contains(string(cache.setBody), "6281234567890") {
		t.Fatal("cache key or value exposed normalized account/phone")
	}
	if strings.Contains(response.Body.String(), "reporter") || strings.Contains(response.Body.String(), "evidence") {
		t.Fatal("public response leaked private fields")
	}
}

func TestLookupCacheHitBuildsResponseForCurrentQuery(t *testing.T) {
	entry, err := json.Marshal(cacheEntry{Found: true, Record: Record{RiskLevel: "RED", VerifiedReportCount: 2, TotalLossReported: 9000, ScamCategories: []string{"PHISHING"}}})
	if err != nil {
		t.Fatal(err)
	}
	store := &fakeStore{}
	cache := &fakeCache{payload: entry}
	limiter := &fakeLimiter{allowed: true}
	handler := NewHandler(store, cache, limiter, 60, time.Minute, []byte("test-secret"))
	request := httptest.NewRequest("GET", "/api/v1/lookup?q=1234567890", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	var body Response
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if response.Code != 200 || !body.Found || body.RiskLevel != "RED" || body.NormalizedValue != "1234567890" {
		t.Fatalf("unexpected cache response: %+v", body)
	}
	if store.calls != 0 {
		t.Fatalf("cache hit queried store %d times", store.calls)
	}
}

func TestLookupRejectsInvalidAndRateLimitedRequests(t *testing.T) {
	store := &fakeStore{}
	limiter := &fakeLimiter{allowed: false}
	handler := NewHandler(store, nil, limiter, 1, time.Minute, []byte("test-secret"))
	invalid := httptest.NewRecorder()
	handler.ServeHTTP(invalid, httptest.NewRequest("GET", "/api/v1/lookup?q=hello", nil))
	if invalid.Code != 400 {
		t.Fatalf("invalid query status = %d; want 400", invalid.Code)
	}

	limited := httptest.NewRecorder()
	handler.ServeHTTP(limited, httptest.NewRequest("GET", "/api/v1/lookup?q=1234567890", nil))
	if limited.Code != 429 || limited.Header().Get("Retry-After") == "" {
		t.Fatalf("rate limit status/header = %d/%q", limited.Code, limited.Header().Get("Retry-After"))
	}
	if store.calls != 0 {
		t.Fatalf("store called %d times", store.calls)
	}
}

func TestLookupReturnsYellowOnlyForMissingEntityAnd503OnStoreFailure(t *testing.T) {
	store := &fakeStore{err: errors.New("database down")}
	limiter := &fakeLimiter{allowed: true}
	handler := NewHandler(store, nil, limiter, 60, time.Minute, []byte("test-secret"))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest("GET", "/api/v1/lookup?q=1234567890", nil))
	if response.Code != 503 {
		t.Fatalf("database failure status = %d; want 503", response.Code)
	}
}

func TestCacheKeyAndRateKeyAreKeyedAndIgnoreForwardedHeaders(t *testing.T) {
	handler := NewHandler(&fakeStore{}, nil, nil, 60, time.Minute, []byte("stable-secret"))
	entity := normalizer.Entity{Type: normalizer.PhoneWA, NormalizedValue: "6281234567890"}
	key := handler.keyFor(entity)
	if strings.Contains(key, entity.NormalizedValue) {
		t.Fatal("cache key contains normalized value")
	}
	request := httptest.NewRequest("GET", "/", nil)
	request.RemoteAddr = "192.0.2.8:1000"
	request.Header.Set("X-Forwarded-For", "203.0.113.9")
	first := handler.clientIdentity(request)
	request.Header.Set("X-Forwarded-For", "198.51.100.7")
	if first != handler.clientIdentity(request) {
		t.Fatal("forwarded header changed rate-limit identity")
	}
}

func TestTrustedProxyUsesRightmostUntrustedForwardedAddress(t *testing.T) {
	handler := NewHandler(&fakeStore{}, nil, nil, 60, time.Minute, []byte("stable-secret"))
	if err := handler.SetTrustedProxyCIDRs("127.0.0.1/32"); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest("GET", "/", nil)
	request.RemoteAddr = "127.0.0.1:3000"
	request.Header.Set("X-Forwarded-For", "203.0.113.99, 198.51.100.8")
	first := handler.clientIdentity(request)
	request.Header.Set("X-Forwarded-For", "192.0.2.99, 198.51.100.8")
	if first != handler.clientIdentity(request) {
		t.Fatal("untrusted left-side forwarded value changed the derived client identity")
	}
	request.Header.Set("X-Forwarded-For", "203.0.113.99, 198.51.100.9")
	if first == handler.clientIdentity(request) {
		t.Fatal("rightmost untrusted client address did not affect rate-limit identity")
	}
}

func TestSetTrustedProxyCIDRsRejectsInvalidInput(t *testing.T) {
	handler := NewHandler(&fakeStore{}, nil, nil, 60, time.Minute)
	if err := handler.SetTrustedProxyCIDRs("not-a-network"); err == nil {
		t.Fatal("expected invalid proxy CIDR error")
	}
}
