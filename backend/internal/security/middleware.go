package security

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

// Wrap applies security response headers and same-origin verification for
// state-changing HTTP methods (POST, PUT, PATCH, DELETE).
func Wrap(next http.Handler, frontendURL string) http.Handler {
	allowedOrigin := normalizeOrigin(frontendURL)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"error":   "internal_error",
					"message": "An unexpected error occurred",
				})
			}
		}()

		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")

		if isUnsafeMethod(r.Method) && allowedOrigin != "" {
			if !sameOriginRequest(r, allowedOrigin) {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"error":   "forbidden_origin",
					"message": "Cross-origin state-changing requests are not allowed",
				})
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

func isUnsafeMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func sameOriginRequest(r *http.Request, allowedOrigin string) bool {
	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
		return normalizeOrigin(origin) == allowedOrigin
	}
	if referer := strings.TrimSpace(r.Header.Get("Referer")); referer != "" {
		return normalizeOrigin(referer) == allowedOrigin
	}
	return true
}

func normalizeOrigin(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}
	return strings.ToLower(parsed.Scheme) + "://" + strings.ToLower(parsed.Host)
}
