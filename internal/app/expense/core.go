package expense

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/harshit.sidhwa/SettleX/internal/app/expense/dtos"
	"github.com/harshit.sidhwa/SettleX/internal/app/expense/splitmind"
	apperrors "github.com/harshit.sidhwa/SettleX/pkg/errors"
)

// Service defines the expense business logic interface
type Service interface {
	CreateExpense(ctx context.Context, req *dtos.CreateExpenseRequest) (*ExpenseWithSplits, error)
	GetExpense(ctx context.Context, id string) (*ExpenseWithSplits, error)
	ListExpenses(ctx context.Context, userID string) ([]*ExpenseWithSplits, error)
	GetBalances(ctx context.Context, userID string) ([]*Balance, error)
	GetOverallBalance(ctx context.Context, userID string) (*OverallBalance, error)
}

type service struct {
	repo            Repository
	strategyManager *splitmind.Manager
	mu              sync.Mutex
}

// NewService creates a new expense service
func NewService(repo Repository) Service {
	return &service{
		repo:            repo,
		strategyManager: splitmind.NewManager(),
	}
}

func (s *service) CreateExpense(ctx context.Context, req *dtos.CreateExpenseRequest) (*ExpenseWithSplits, error) {
	// Validate basic request
	if err := s.validateBasicRequest(req); err != nil {
		return nil, err
	}

	// Validate payments
	if err := s.validatePayments(req); err != nil {
		return nil, err
	}

	// Validate split using strategy pattern
	if err := s.strategyManager.ValidateSplit(req); err != nil {
		return nil, err
	}

	// Lock to ensure atomic expense creation
	s.mu.Lock()
	defer s.mu.Unlock()

	// Validate users exist
	userIDs := s.extractUserIDs(req)
	if err := s.repo.(*repository).ValidateUsers(ctx, userIDs); err != nil {
		return nil, err
	}

	// Calculate splits using strategy pattern
	splits, err := s.strategyManager.CalculateSplit(req)
	if err != nil {
		return nil, err
	}

	// Default currency to INR if not provided
	currency := req.Currency
	if currency == "" {
		currency = "INR"
	}

	// Convert GroupID from string to *string
	var groupID *string
	if req.GroupID != "" {
		groupID = &req.GroupID
	}

	// Create expense entity
	now := time.Now().UnixMilli()
	expense := &Expense{
		ID:          uuid.New().String(),
		GroupID:     groupID,
		Amount:      req.Amount,
		Currency:    currency,
		SplitType:   string(req.SplitType),
		Description: req.Description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// Create payment entities
	expensePayments := make([]*ExpensePayment, 0, len(req.Payments))
	for _, payment := range req.Payments {
		expensePayment := &ExpensePayment{
			ID:        uuid.New().String(),
			ExpenseID: expense.ID,
			UserID:    payment.UserID,
			Amount:    payment.Amount,
			CreatedAt: now,
			UpdatedAt: now,
		}
		expensePayments = append(expensePayments, expensePayment)
	}

	// Create split entities
	expenseSplits := make([]*ExpenseSplit, 0, len(splits))
	for _, split := range splits {
		amount := 0.0
		if split.Amount != nil {
			amount = *split.Amount
		}
		expenseSplit := &ExpenseSplit{
			ID:         uuid.New().String(),
			ExpenseID:  expense.ID,
			UserID:     split.UserID,
			Amount:     amount,
			Percentage: split.Percentage,
			CreatedAt:  now,
			UpdatedAt:  now,
		}
		expenseSplits = append(expenseSplits, expenseSplit)
	}

	// Persist to database
	if err := s.repo.Create(ctx, expense, expensePayments, expenseSplits); err != nil {
		return nil, err
	}

	return &ExpenseWithSplits{
		Expense:  expense,
		Payments: expensePayments,
		Splits:   expenseSplits,
	}, nil
}

func (s *service) GetExpense(ctx context.Context, id string) (*ExpenseWithSplits, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *service) ListExpenses(ctx context.Context, userID string) ([]*ExpenseWithSplits, error) {
	return s.repo.ListByUserID(ctx, userID)
}

func (s *service) GetBalances(ctx context.Context, userID string) ([]*Balance, error) {
	return s.repo.GetBalances(ctx, userID)
}

func (s *service) GetOverallBalance(ctx context.Context, userID string) (*OverallBalance, error) {
	return s.repo.GetOverallBalance(ctx, userID)
}

// validatePayments validates payment fields
func (s *service) validatePayments(req *dtos.CreateExpenseRequest) error {
	if len(req.Payments) == 0 {
		return fmt.Errorf("%w: at least one payment is required", apperrors.ErrInvalidInput)
	}

	// Calculate total paid
	totalPaid := 0.0
	payers := make(map[string]bool)

	for _, payment := range req.Payments {
		if payment.UserID == "" {
			return fmt.Errorf("%w: payment user_id cannot be empty", apperrors.ErrInvalidInput)
		}

		if payment.Amount <= 0 {
			return fmt.Errorf("%w: payment amount must be positive", apperrors.ErrInvalidAmount)
		}

		// Check for duplicate payers
		if payers[payment.UserID] {
			return fmt.Errorf("%w: user %s cannot pay multiple times in the same expense", apperrors.ErrInvalidInput, payment.UserID)
		}
		payers[payment.UserID] = true

		totalPaid += payment.Amount
	}

	// Validate total payments equal expense amount (with tolerance for floating point)
	tolerance := 0.01
	if totalPaid < req.Amount-tolerance || totalPaid > req.Amount+tolerance {
		return fmt.Errorf("%w: total payments (%.2f) must equal expense amount (%.2f)", apperrors.ErrInvalidAmount, totalPaid, req.Amount)
	}

	return nil
}

// validateBasicRequest validates basic request fields (not split-specific)
func (s *service) validateBasicRequest(req *dtos.CreateExpenseRequest) error {
	if req.Amount <= 0 {
		return fmt.Errorf("%w: amount must be positive", apperrors.ErrInvalidAmount)
	}

	if len(req.Splits) == 0 {
		return apperrors.ErrEmptySplits
	}

	return nil
}

// extractUserIDs extracts all unique user IDs from the request
func (s *service) extractUserIDs(req *dtos.CreateExpenseRequest) []string {
	userIDMap := make(map[string]bool)

	// Add all payers
	for _, payment := range req.Payments {
		userIDMap[payment.UserID] = true
	}

	// Add all split participants
	for _, split := range req.Splits {
		userIDMap[split.UserID] = true
	}

	userIDs := make([]string, 0, len(userIDMap))
	for userID := range userIDMap {
		userIDs = append(userIDs, userID)
	}

	return userIDs
}
