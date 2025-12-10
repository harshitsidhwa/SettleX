package middleware

import (
	"encoding/json"
	"net/http"

	"github.com/harshit.sidhwa/SettleX/pkg/logger"
)

// respondError is a helper function to send error responses
func respondError(w http.ResponseWriter, log logger.Logger, err error, statusCode int) {
	log.Error("Request error", "error", err, "status", statusCode)

	response := map[string]interface{}{
		"error": err.Error(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Error("Failed to encode error response", "error", err)
	}
}
