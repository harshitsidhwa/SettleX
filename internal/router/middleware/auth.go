package middleware

import (
	"net/http"
	"strings"

	apperrors "github.com/harshit.sidhwa/SettleX/pkg/errors"
	"github.com/harshit.sidhwa/SettleX/pkg/logger"
)

// Auth middleware handles authentication
func Auth(log logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip auth for health check
			if r.URL.Path == "/health" {
				next.ServeHTTP(w, r)
				return
			}

			// Simple token-based auth (stub implementation)
			token := r.Header.Get("Authorization")
			if token == "" {
				respondError(w, log, apperrors.ErrUnauthorized, http.StatusUnauthorized)
				return
			}

			// In production, validate token and extract user context
			// For now, accept any token starting with "Bearer "
			if !strings.HasPrefix(token, "Bearer ") {
				respondError(w, log, apperrors.ErrUnauthorized, http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
