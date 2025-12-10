package user

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	apperrors "github.com/harshit.sidhwa/SettleX/pkg/errors"
	"github.com/harshit.sidhwa/SettleX/pkg/logger"
)

// Controller handles user HTTP requests
type Controller struct {
	service Service
	logger  logger.Logger
}

// NewController creates a new user controller
func NewController(service Service, logger logger.Logger) *Controller {
	return &Controller{
		service: service,
		logger:  logger,
	}
}

// ListUsers handles GET /users
func (c *Controller) ListUsers(w http.ResponseWriter, r *http.Request) {
	result, err := c.service.List(r.Context())
	if err != nil {
		c.handleServiceError(w, err)
		return
	}

	c.respondJSON(w, result, http.StatusOK)
}

// GetUser handles GET /users/{id}
func (c *Controller) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	result, err := c.service.GetByID(r.Context(), id)
	if err != nil {
		c.handleServiceError(w, err)
		return
	}

	c.respondJSON(w, result, http.StatusOK)
}

// Helper methods
func (c *Controller) respondJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		c.logger.Error("Failed to encode response", "error", err)
	}
}

func (c *Controller) respondError(w http.ResponseWriter, err error, statusCode int) {
	c.logger.Error("Request error", "error", err, "status", statusCode)

	response := map[string]interface{}{
		"error": err.Error(),
	}

	c.respondJSON(w, response, statusCode)
}

func (c *Controller) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case apperrors.Is(err, apperrors.ErrUserNotFound):
		c.respondError(w, err, http.StatusNotFound)
	case apperrors.Is(err, apperrors.ErrInvalidInput):
		c.respondError(w, err, http.StatusBadRequest)
	default:
		c.respondError(w, apperrors.ErrDBFailure, http.StatusInternalServerError)
	}
}
