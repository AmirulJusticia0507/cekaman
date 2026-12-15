package main

import (
	"net/http"
	"os"
	"strings"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/auth"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func registerAuthRoutes(mux *http.ServeMux, pool *pgxpool.Pool, redisClient *redis.Client, secureCookie bool) *auth.GoogleHandler {
	handler := auth.NewGoogleHandler(
		os.Getenv("GOOGLE_CLIENT_ID"),
		os.Getenv("GOOGLE_CLIENT_SECRET"),
		os.Getenv("GOOGLE_REDIRECT_URL"),
		env("FRONTEND_URL", "http://localhost:3000"),
		secureCookie,
		store.NewGoogleUsers(pool),
		auth.NewRedisSessions(redisClient),
	)
	handler.Register(mux)
	return handler
}

func cookieSecure() bool {
	return !strings.EqualFold(strings.TrimSpace(os.Getenv("COOKIE_SECURE")), "false")
}
