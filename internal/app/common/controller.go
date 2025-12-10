package common

import (
	"encoding/json"
	"net/http"

	"github.com/harshit.sidhwa/SettleX/pkg/logger"
)

// Controller handles common HTTP requests
type Controller struct {
	logger logger.Logger
}

// NewController creates a new common controller
func NewController(logger logger.Logger) *Controller {
	return &Controller{
		logger: logger,
	}
}

// HealthCheck handles GET /health
func (c *Controller) HealthCheck(w http.ResponseWriter, r *http.Request) {
	c.respondJSON(w, map[string]string{"status": "healthy"}, http.StatusOK)
}

// Helper methods
func (c *Controller) respondJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		c.logger.Error("Failed to encode response", "error", err)
	}
}
