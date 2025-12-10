package expense

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/harshit.sidhwa/SettleX/internal/app/expense/dtos"
	apperrors "github.com/harshit.sidhwa/SettleX/pkg/errors"
	"github.com/harshit.sidhwa/SettleX/pkg/logger"
)

// Controller handles expense HTTP requests
type Controller struct {
	service Service
	logger  logger.Logger
}

// NewController creates a new expense controller
func NewController(service Service, logger logger.Logger) *Controller {
	return &Controller{
		service: service,
		logger:  logger,
	}
}

// CreateExpense handles POST /expenses
func (c *Controller) CreateExpense(w http.ResponseWriter, r *http.Request) {
	var req dtos.CreateExpenseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.respondError(w, apperrors.Wrap(err, "INVALID_JSON", "failed to decode request"), http.StatusBadRequest)
		return
	}

	result, err := c.service.CreateExpense(r.Context(), &req)
	if err != nil {
		c.handleServiceError(w, err)
		return
	}

	c.respondJSON(w, result, http.StatusCreated)
}

// GetExpense handles GET /expenses/{id}
func (c *Controller) GetExpense(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	result, err := c.service.GetExpense(r.Context(), id)
	if err != nil {
		c.handleServiceError(w, err)
		return
	}

	c.respondJSON(w, result, http.StatusOK)
}

// ListExpenses handles GET /expenses
func (c *Controller) ListExpenses(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		c.respondError(w, apperrors.Wrap(apperrors.ErrInvalidInput, "MISSING_PARAM", "user_id is required"), http.StatusBadRequest)
		return
	}

	result, err := c.service.ListExpenses(r.Context(), userID)
	if err != nil {
		c.handleServiceError(w, err)
		return
	}

	c.respondJSON(w, result, http.StatusOK)
}

// GetBalances handles GET /balances
func (c *Controller) GetBalances(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		c.respondError(w, apperrors.Wrap(apperrors.ErrInvalidInput, "MISSING_PARAM", "user_id is required"), http.StatusBadRequest)
		return
	}

	result, err := c.service.GetBalances(r.Context(), userID)
	if err != nil {
		c.handleServiceError(w, err)
		return
	}

	c.respondJSON(w, result, http.StatusOK)
}

// GetOverallBalance handles GET /balances/overall
func (c *Controller) GetOverallBalance(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		c.respondError(w, apperrors.Wrap(apperrors.ErrInvalidInput, "MISSING_PARAM", "user_id is required"), http.StatusBadRequest)
		return
	}

	result, err := c.service.GetOverallBalance(r.Context(), userID)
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
	case apperrors.Is(err, apperrors.ErrExpenseNotFound):
		c.respondError(w, err, http.StatusNotFound)
	case apperrors.Is(err, apperrors.ErrInvalidInput):
		c.respondError(w, err, http.StatusBadRequest)
	case apperrors.Is(err, apperrors.ErrInvalidSplit):
		c.respondError(w, err, http.StatusBadRequest)
	case apperrors.Is(err, apperrors.ErrPercentageSum):
		c.respondError(w, err, http.StatusBadRequest)
	case apperrors.Is(err, apperrors.ErrManualAmountSum):
		c.respondError(w, err, http.StatusBadRequest)
	case apperrors.Is(err, apperrors.ErrInvalidSplitType):
		c.respondError(w, err, http.StatusBadRequest)
	case apperrors.Is(err, apperrors.ErrEmptySplits):
		c.respondError(w, err, http.StatusBadRequest)
	case apperrors.Is(err, apperrors.ErrInvalidAmount):
		c.respondError(w, err, http.StatusBadRequest)
	default:
		c.respondError(w, apperrors.ErrDBFailure, http.StatusInternalServerError)
	}
}
