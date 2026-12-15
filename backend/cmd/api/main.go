package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

func main() {
	addr := env("API_ADDR", ":8080")
	databaseURL := env("DATABASE_URL", "")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required; set it in backend/.env or the process environment")
	}
	redisURL := env("REDIS_URL", "redis://localhost:6379/0")

	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		log.Fatalf("configure PostgreSQL: %v", err)
	}
	defer pool.Close()

	options, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatalf("parse Redis URL: %v", err)
	}
	redisClient := redis.NewClient(options)
	defer func() { _ = redisClient.Close() }()

	pgStore := store.NewPostgres(pool)
	limiter := ratelimit.NewRedis(redisClient)
	redisCache := lookup.NewRedisCache(redisClient)
	lookupHandler := lookup.NewHandler(pgStore, redisCache, limiter, 60, time.Minute, []byte(os.Getenv("CACHE_KEY_SECRET")))
	if err := lookupHandler.SetTrustedProxyCIDRs(os.Getenv("TRUSTED_PROXY_CIDRS")); err != nil {
		log.Fatalf("configure trusted proxy CIDRs: %v", err)
	}
	syncHandler := syncapi.NewHandler(pgStore, limiter, 30, time.Minute, redisCache)
	recaptchaVerifier := captcha.NewGoogleVerifier(os.Getenv("RECAPTCHA_SECRET_KEY"), env("FRONTEND_URL", "http://localhost:3000"))
	disputeHandler := dispute.NewHandler(pgStore, limiter, 10, time.Minute, recaptchaVerifier)
	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/lookup", lookupHandler)
	mux.Handle("GET /api/v1/sync/high-risk", syncHandler)
	mux.Handle("POST /api/v1/disputes", disputeHandler)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		if err := redisClient.Ping(ctx).Err(); err != nil {
			http.Error(w, "cache unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})
	authHandler := registerAuthRoutes(mux, pool, redisClient, cookieSecure())
	evidenceStore := evidence.NewLocalStore(os.Getenv("EVIDENCE_DIR"))
	reportHandler := report.NewHandler(authHandler, pgStore, evidenceStore, limiter, 10, time.Minute)
	moderationHandler := moderation.NewHandler(authHandler, pgStore)
	mux.Handle("POST /api/v1/reports", reportHandler)
	mux.HandleFunc("GET /api/v1/moderation/reports", moderationHandler.ListReports)
	mux.HandleFunc("POST /api/v1/moderation/reports/{id}/decision", moderationHandler.DecideReport)

	securedHandler := security.Wrap(mux, env("FRONTEND_URL", "http://localhost:3000"))
	server := &http.Server{Addr: addr, Handler: securedHandler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		log.Printf("CekAman API listening on %s", addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("serve API: %v", err)
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown API: %v", err)
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
