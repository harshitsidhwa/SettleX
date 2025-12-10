package router

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/harshit.sidhwa/SettleX/internal/app/common"
	"github.com/harshit.sidhwa/SettleX/internal/app/expense"
	"github.com/harshit.sidhwa/SettleX/internal/app/group"
	"github.com/harshit.sidhwa/SettleX/internal/app/user"
	"github.com/harshit.sidhwa/SettleX/internal/router/middleware"
	"github.com/harshit.sidhwa/SettleX/pkg/logger"
)

// Handler manages HTTP routing
type Handler struct {
	expenseController *expense.Controller
	userController    *user.Controller
	groupController   *group.Controller
	healthController  *common.Controller
	logger            logger.Logger
}

// NewHandler creates a new HTTP handler
func NewHandler(
	expenseController *expense.Controller,
	userController *user.Controller,
	groupController *group.Controller,
	healthController *common.Controller,
	logger logger.Logger,
) *Handler {
	return &Handler{
		expenseController: expenseController,
		userController:    userController,
		groupController:   groupController,
		healthController:  healthController,
		logger:            logger,
	}
}

// SetupRoutes configures all HTTP routes
func (h *Handler) SetupRoutes() *mux.Router {
	r := mux.NewRouter()

	// Middleware
	r.Use(middleware.Logging(h.logger))
	r.Use(middleware.Auth(h.logger))

	// Health check
	r.HandleFunc("/health", h.healthController.HealthCheck).Methods(http.MethodGet)

	// Expense routes
	r.HandleFunc("/expenses", h.expenseController.CreateExpense).Methods(http.MethodPost)
	r.HandleFunc("/expenses", h.expenseController.ListExpenses).Methods(http.MethodGet)
	r.HandleFunc("/expenses/{id}", h.expenseController.GetExpense).Methods(http.MethodGet)

	// Balance routes
	r.HandleFunc("/balances", h.expenseController.GetBalances).Methods(http.MethodGet)
	r.HandleFunc("/balances/overall", h.expenseController.GetOverallBalance).Methods(http.MethodGet)

	// User routes
	r.HandleFunc("/users", h.userController.ListUsers).Methods(http.MethodGet)
	r.HandleFunc("/users/{id}", h.userController.GetUser).Methods(http.MethodGet)

	// Group routes
	r.HandleFunc("/groups", h.groupController.CreateGroup).Methods(http.MethodPost)
	r.HandleFunc("/groups", h.groupController.ListGroups).Methods(http.MethodGet)
	r.HandleFunc("/groups/{id}", h.groupController.GetGroup).Methods(http.MethodGet)
	r.HandleFunc("/groups/{id}/members", h.groupController.AddGroupMember).Methods(http.MethodPost)

	return r
}
