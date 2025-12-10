package expense

import (
	"context"
	"testing"

	"github.com/harshit.sidhwa/splitwise/internal/app/expense/dtos"
	"github.com/harshit.sidhwa/splitwise/internal/app/expense/splitmind"
	apperrors "github.com/harshit.sidhwa/splitwise/pkg/errors"
)

// Mock repository for testing
type mockRepository struct {
	createFunc                func(ctx context.Context, expense *Expense, payments []*ExpensePayment, splits []*ExpenseSplit) error
	getByIDFunc               func(ctx context.Context, id string) (*ExpenseWithSplits, error)
	listByUserIDFunc          func(ctx context.Context, userID string) ([]*ExpenseWithSplits, error)
	getBalancesFunc           func(ctx context.Context, userID string) ([]*Balance, error)
	getOverallBalanceFunc     func(ctx context.Context, userID string) (*OverallBalance, error)
	getUserExpenseBalanceFunc func(ctx context.Context, expenseID string, userID string) (*UserExpenseBalance, error)
	validateUsersFunc         func(ctx context.Context, userIDs []string) error
}

func (m *mockRepository) Create(ctx context.Context, expense *Expense, payments []*ExpensePayment, splits []*ExpenseSplit) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, expense, payments, splits)
	}
	return nil
}

func (m *mockRepository) GetByID(ctx context.Context, id string) (*ExpenseWithSplits, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockRepository) ListByUserID(ctx context.Context, userID string) ([]*ExpenseWithSplits, error) {
	if m.listByUserIDFunc != nil {
		return m.listByUserIDFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockRepository) GetBalances(ctx context.Context, userID string) ([]*Balance, error) {
	if m.getBalancesFunc != nil {
		return m.getBalancesFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockRepository) GetOverallBalance(ctx context.Context, userID string) (*OverallBalance, error) {
	if m.getOverallBalanceFunc != nil {
		return m.getOverallBalanceFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockRepository) GetUserExpenseBalance(ctx context.Context, expenseID string, userID string) (*UserExpenseBalance, error) {
	if m.getUserExpenseBalanceFunc != nil {
		return m.getUserExpenseBalanceFunc(ctx, expenseID, userID)
	}
	return nil, nil
}

func (m *mockRepository) ValidateUsers(ctx context.Context, userIDs []string) error {
	if m.validateUsersFunc != nil {
		return m.validateUsersFunc(ctx, userIDs)
	}
	return nil
}

func TestCalculateSplits_Equal(t *testing.T) {
	factory := splitmind.NewManager()

	req := &dtos.CreateExpenseRequest{
		PaidBy:    "user-1",
		Amount:    1000.0,
		SplitType: dtos.SplitTypeEqual,
		Splits: []dtos.SplitInput{
			{UserID: "user-1"},
			{UserID: "user-2"},
			{UserID: "user-3"},
			{UserID: "user-4"},
		},
	}

	splits, err := factory.CalculateSplit(req)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(splits) != 4 {
		t.Fatalf("Expected 4 splits, got %d", len(splits))
	}

	expectedAmount := 250.0
	for i, split := range splits {
		if split.Amount == nil {
			t.Errorf("Split %d: amount is nil", i)
			continue
		}
		if *split.Amount != expectedAmount {
			t.Errorf("Split %d: expected amount %f, got %f", i, expectedAmount, *split.Amount)
		}
	}
}

func TestCalculateSplits_Percentage(t *testing.T) {
	factory := splitmind.NewManager()

	pct50 := 50.0
	pct30 := 30.0
	pct20 := 20.0

	req := &dtos.CreateExpenseRequest{
		PaidBy:    "user-1",
		Amount:    1000.0,
		SplitType: dtos.SplitTypePercentage,
		Splits: []dtos.SplitInput{
			{UserID: "user-1", Percentage: &pct50},
			{UserID: "user-2", Percentage: &pct30},
			{UserID: "user-3", Percentage: &pct20},
		},
	}

	splits, err := factory.CalculateSplit(req)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(splits) != 3 {
		t.Fatalf("Expected 3 splits, got %d", len(splits))
	}

	expectedAmounts := []float64{500.0, 300.0, 200.0}
	for i, split := range splits {
		if split.Amount == nil {
			t.Errorf("Split %d: amount is nil", i)
			continue
		}
		if *split.Amount != expectedAmounts[i] {
			t.Errorf("Split %d: expected amount %f, got %f", i, expectedAmounts[i], *split.Amount)
		}
	}
}

func TestCalculateSplits_Manual(t *testing.T) {
	factory := splitmind.NewManager()

	amt600 := 600.0
	amt250 := 250.0
	amt150 := 150.0

	req := &dtos.CreateExpenseRequest{
		PaidBy:    "user-1",
		Amount:    1000.0,
		SplitType: dtos.SplitTypeManual,
		Splits: []dtos.SplitInput{
			{UserID: "user-1", Amount: &amt600},
			{UserID: "user-2", Amount: &amt250},
			{UserID: "user-3", Amount: &amt150},
		},
	}

	splits, err := factory.CalculateSplit(req)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(splits) != 3 {
		t.Fatalf("Expected 3 splits, got %d", len(splits))
	}

	expectedAmounts := []float64{600.0, 250.0, 150.0}
	for i, split := range splits {
		if split.Amount == nil {
			t.Errorf("Split %d: amount is nil", i)
			continue
		}
		if *split.Amount != expectedAmounts[i] {
			t.Errorf("Split %d: expected amount %f, got %f", i, expectedAmounts[i], *split.Amount)
		}
	}
}

func TestValidateCreateExpenseRequest_InvalidSplitType(t *testing.T) {
	factory := splitmind.NewManager()

	req := &dtos.CreateExpenseRequest{
		PaidBy:    "user-1",
		Amount:    1000.0,
		SplitType: "invalid",
		Splits: []dtos.SplitInput{
			{UserID: "user-1"},
		},
	}

	err := factory.ValidateSplit(req)
	if err == nil {
		t.Fatal("Expected error for invalid split type, got nil")
	}

	if !apperrors.Is(err, apperrors.ErrInvalidSplitType) {
		t.Errorf("Expected ErrInvalidSplitType, got %v", err)
	}
}

func TestValidateCreateExpenseRequest_PercentageNotSumTo100(t *testing.T) {
	factory := splitmind.NewManager()

	pct50 := 50.0
	pct30 := 30.0

	req := &dtos.CreateExpenseRequest{
		PaidBy:    "user-1",
		Amount:    1000.0,
		SplitType: dtos.SplitTypePercentage,
		Splits: []dtos.SplitInput{
			{UserID: "user-1", Percentage: &pct50},
			{UserID: "user-2", Percentage: &pct30},
		},
	}

	err := factory.ValidateSplit(req)
	if err == nil {
		t.Fatal("Expected error for percentages not summing to 100, got nil")
	}

	if !apperrors.Is(err, apperrors.ErrPercentageSum) {
		t.Errorf("Expected ErrPercentageSum, got %v", err)
	}
}

func TestValidateCreateExpenseRequest_ManualAmountNotMatchTotal(t *testing.T) {
	factory := splitmind.NewManager()

	amt500 := 500.0
	amt300 := 300.0

	req := &dtos.CreateExpenseRequest{
		PaidBy:    "user-1",
		Amount:    1000.0,
		SplitType: dtos.SplitTypeManual,
		Splits: []dtos.SplitInput{
			{UserID: "user-1", Amount: &amt500},
			{UserID: "user-2", Amount: &amt300},
		},
	}

	err := factory.ValidateSplit(req)
	if err == nil {
		t.Fatal("Expected error for manual amounts not matching total, got nil")
	}

	if !apperrors.Is(err, apperrors.ErrManualAmountSum) {
		t.Errorf("Expected ErrManualAmountSum, got %v", err)
	}
}

func TestValidateCreateExpenseRequest_EmptySplits(t *testing.T) {
	factory := splitmind.NewManager()

	req := &dtos.CreateExpenseRequest{
		PaidBy:    "user-1",
		Amount:    1000.0,
		SplitType: dtos.SplitTypeEqual,
		Splits:    []dtos.SplitInput{},
	}

	err := factory.ValidateSplit(req)
	if err == nil {
		t.Fatal("Expected error for empty splits, got nil")
	}

	if !apperrors.Is(err, apperrors.ErrEmptySplits) {
		t.Errorf("Expected ErrEmptySplits, got %v", err)
	}
}

func TestValidateBasicRequest_InvalidAmount(t *testing.T) {
	mockRepo := &mockRepository{}
	svc := &service{
		repo:            mockRepo,
		strategyManager: splitmind.NewManager(),
	}

	req := &dtos.CreateExpenseRequest{
		PaidBy:    "user-1",
		Amount:    -100.0,
		SplitType: dtos.SplitTypeEqual,
		Splits: []dtos.SplitInput{
			{UserID: "user-1"},
		},
	}

	err := svc.validateBasicRequest(req)
	if err == nil {
		t.Fatal("Expected error for invalid amount, got nil")
	}

	if !apperrors.Is(err, apperrors.ErrInvalidAmount) {
		t.Errorf("Expected ErrInvalidAmount, got %v", err)
	}
}

func TestExtractUserIDs(t *testing.T) {
	mockRepo := &mockRepository{}
	svc := &service{repo: mockRepo}

	req := &dtos.CreateExpenseRequest{
		PaidBy: "user-1",
		Splits: []dtos.SplitInput{
			{UserID: "user-2"},
			{UserID: "user-3"},
			{UserID: "user-1"}, // duplicate
		},
	}

	userIDs := svc.extractUserIDs(req)

	// Should have unique user IDs
	uniqueMap := make(map[string]bool)
	for _, id := range userIDs {
		if uniqueMap[id] {
			t.Errorf("Duplicate user ID found: %s", id)
		}
		uniqueMap[id] = true
	}

	// Should contain all unique users
	if len(uniqueMap) != 3 {
		t.Errorf("Expected 3 unique users, got %d", len(uniqueMap))
	}
}
