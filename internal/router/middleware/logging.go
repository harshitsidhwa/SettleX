package middleware

import (
	"net/http"

	"github.com/harshit.sidhwa/SettleX/pkg/logger"
)

// Logging middleware logs all HTTP requests
func Logging(log logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log.Info("Request", "method", r.Method, "path", r.URL.Path)
			next.ServeHTTP(w, r)
		})
	}
}
