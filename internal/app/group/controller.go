package group

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	apperrors "github.com/harshit.sidhwa/SettleX/pkg/errors"
	"github.com/harshit.sidhwa/SettleX/pkg/logger"
)

// Controller handles group HTTP requests
type Controller struct {
	service Service
	logger  logger.Logger
}

// NewController creates a new group controller
func NewController(service Service, logger logger.Logger) *Controller {
	return &Controller{
		service: service,
		logger:  logger,
	}
}

// CreateGroup handles POST /groups
func (c *Controller) CreateGroup(w http.ResponseWriter, r *http.Request) {
	var req CreateGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.respondError(w, apperrors.Wrap(err, "INVALID_JSON", "failed to decode request"), http.StatusBadRequest)
		return
	}

	result, err := c.service.CreateGroup(r.Context(), &req)
	if err != nil {
		c.handleServiceError(w, err)
		return
	}

	c.respondJSON(w, result, http.StatusCreated)
}

// GetGroup handles GET /groups/{id}
func (c *Controller) GetGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	result, err := c.service.GetGroup(r.Context(), id)
	if err != nil {
		c.handleServiceError(w, err)
		return
	}

	c.respondJSON(w, result, http.StatusOK)
}

// ListGroups handles GET /groups
func (c *Controller) ListGroups(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		c.respondError(w, apperrors.Wrap(apperrors.ErrInvalidInput, "MISSING_PARAM", "user_id is required"), http.StatusBadRequest)
		return
	}

	result, err := c.service.ListUserGroups(r.Context(), userID)
	if err != nil {
		c.handleServiceError(w, err)
		return
	}

	c.respondJSON(w, result, http.StatusOK)
}

// AddGroupMember handles POST /groups/{id}/members
func (c *Controller) AddGroupMember(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID := vars["id"]

	var req AddMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.respondError(w, apperrors.Wrap(err, "INVALID_JSON", "failed to decode request"), http.StatusBadRequest)
		return
	}

	req.GroupID = groupID

	if err := c.service.AddMember(r.Context(), &req); err != nil {
		c.handleServiceError(w, err)
		return
	}

	c.respondJSON(w, map[string]string{"message": "member added successfully"}, http.StatusOK)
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
	c.logger.Error("Service error details", "error", err)
	switch {
	case apperrors.Is(err, apperrors.ErrInvalidInput):
		c.respondError(w, err, http.StatusBadRequest)
	default:
		c.respondError(w, err, http.StatusInternalServerError)
	}
}
