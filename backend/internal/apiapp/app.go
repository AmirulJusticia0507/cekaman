package apiapp

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/auth"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/captcha"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/dispute"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/evidence"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/lookup"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/moderation"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/ratelimit"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/report"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/security"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/store"
	syncapi "github.com/AmirulJusticia0507/cekaman/backend/internal/sync"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// NewHandler creates the API handler backed by PostgreSQL and Redis.
func NewHandler(ctx context.Context, databaseURL, redisURL string) (http.Handler, func(), error) {
	if strings.TrimSpace(databaseURL) == "" {
		return nil, nil, errMissing("DATABASE_URL")
	}
	if strings.TrimSpace(redisURL) == "" {
		return nil, nil, errMissing("REDIS_URL")
	}

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, nil, err
	}
	redisOptions, err := redis.ParseURL(redisURL)
	if err != nil {
		pool.Close()
		return nil, nil, err
	}
	redisClient := redis.NewClient(redisOptions)
	cleanup := func() {
		_ = redisClient.Close()
		pool.Close()
	}

	pgStore := store.NewPostgres(pool)
	limiter := ratelimit.NewRedis(redisClient)
	redisCache := lookup.NewRedisCache(redisClient)
	frontendURL := env("FRONTEND_URL", "http://localhost:3000")
	lookupHandler := lookup.NewHandler(pgStore, redisCache, limiter, 60, time.Minute, []byte(os.Getenv("CACHE_KEY_SECRET")))
	if err := lookupHandler.SetTrustedProxyCIDRs(os.Getenv("TRUSTED_PROXY_CIDRS")); err != nil {
		cleanup()
		return nil, nil, err
	}
	syncHandler := syncapi.NewHandler(pgStore, limiter, 30, time.Minute, redisCache)
	disputeHandler := dispute.NewHandler(pgStore, limiter, 10, time.Minute,
		captcha.NewGoogleVerifier(os.Getenv("RECAPTCHA_SECRET_KEY"), frontendURL))
	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/lookup", lookupHandler)
	mux.Handle("GET /api/v1/sync/high-risk", syncHandler)
	mux.Handle("POST /api/v1/disputes", disputeHandler)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		checkCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(checkCtx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		if err := redisClient.Ping(checkCtx).Err(); err != nil {
			http.Error(w, "cache unavailable", http.StatusServiceUnavailable)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	authHandler := auth.NewGoogleHandler(
		os.Getenv("GOOGLE_CLIENT_ID"), os.Getenv("GOOGLE_CLIENT_SECRET"), os.Getenv("GOOGLE_REDIRECT_URL"),
		frontendURL, cookieSecure(), store.NewGoogleUsers(pool), auth.NewRedisSessions(redisClient),
	)
	authHandler.Register(mux)
	evidenceStore := evidence.NewLocalStore(os.Getenv("EVIDENCE_DIR"))
	reportHandler := report.NewHandler(authHandler, pgStore, evidenceStore, limiter, 10, time.Minute)
	moderationHandler := moderation.NewHandler(authHandler, pgStore)
	mux.Handle("POST /api/v1/reports", reportHandler)
	mux.HandleFunc("GET /api/v1/moderation/reports", moderationHandler.ListReports)
	mux.HandleFunc("POST /api/v1/moderation/reports/{id}/decision", moderationHandler.DecideReport)
	return security.Wrap(mux, frontendURL), cleanup, nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func cookieSecure() bool {
	return !strings.EqualFold(strings.TrimSpace(os.Getenv("COOKIE_SECURE")), "false")
}

type missingVariableError string

func (e missingVariableError) Error() string { return string(e) + " is required" }

func errMissing(name string) error { return missingVariableError(name) }
