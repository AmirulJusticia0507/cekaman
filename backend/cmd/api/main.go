package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/apiapp"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	handler, cleanup, err := apiapp.NewHandler(ctx, os.Getenv("DATABASE_URL"), os.Getenv("REDIS_URL"))
	cancel()
	if err != nil {
		log.Printf("API dependencies unavailable: %v", err)
		handler = unavailableHandler(err)
	} else {
		defer cleanup()
	}

	addr := env("API_ADDR", ":"+env("PORT", "8080"))
	server := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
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

func unavailableHandler(cause error) http.Handler {
	missingConfig := strings.Contains(cause.Error(), "is required")
	message := "API dependencies are temporarily unavailable"
	if missingConfig {
		message = cause.Error()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if r.URL.Path == "/healthz" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{
			"code": "api_unavailable", "message": message,
		}})
	})
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
