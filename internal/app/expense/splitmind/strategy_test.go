package splitmind_test

import (
	"testing"

	"github.com/harshit.sidhwa/splitwise/internal/app/expense/dtos"
	"github.com/harshit.sidhwa/splitwise/internal/app/expense/splitmind"
	"github.com/harshit.sidhwa/splitwise/internal/app/expense/splitmind/EqualSplitStrategy"
	"github.com/harshit.sidhwa/splitwise/internal/app/expense/splitmind/ManualSplitStrategy"
	"github.com/harshit.sidhwa/splitwise/internal/app/expense/splitmind/PercentageSplitStrategy"
	apperrors "github.com/harshit.sidhwa/splitwise/pkg/errors"
)

func TestEqualSplitStrategy_Validate(t *testing.T) {
	strategy := EqualSplitStrategy.New()

	tests := []struct {
		name    string
		req     *dtos.CreateExpenseRequest
		wantErr bool
	}{
		{
			name: "valid equal split",
			req: &dtos.CreateExpenseRequest{
				Amount:    1000,
				SplitType: dtos.SplitTypeEqual,
				Splits: []dtos.SplitInput{
					{UserID: "user-1"},
					{UserID: "user-2"},
					{UserID: "user-3"},
				},
			},
			wantErr: false,
		},
		{
			name: "empty splits",
			req: &dtos.CreateExpenseRequest{
				Amount:    1000,
				SplitType: dtos.SplitTypeEqual,
				Splits:    []dtos.SplitInput{},
			},
			wantErr: true,
		},
		{
			name: "missing user_id",
			req: &dtos.CreateExpenseRequest{
				Amount:    1000,
				SplitType: dtos.SplitTypeEqual,
				Splits: []dtos.SplitInput{
					{UserID: "user-1"},
					{UserID: ""}, // missing
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := strategy.Validate(tt.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestEqualSplitStrategy_Calculate(t *testing.T) {
	strategy := EqualSplitStrategy.New()

	req := &dtos.CreateExpenseRequest{
		Amount:    1000,
		SplitType: dtos.SplitTypeEqual,
		Splits: []dtos.SplitInput{
			{UserID: "user-1"},
			{UserID: "user-2"},
			{UserID: "user-3"},
			{UserID: "user-4"},
		},
	}

	splits, err := strategy.Calculate(req)
	if err != nil {
		t.Fatalf("Calculate() error = %v", err)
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

func TestPercentageSplitStrategy_Validate(t *testing.T) {
	strategy := PercentageSplitStrategy.New()

	pct50 := 50.0
	pct30 := 30.0
	pct20 := 20.0
	pct101 := 101.0

	tests := []struct {
		name    string
		req     *dtos.CreateExpenseRequest
		wantErr bool
		errType error
	}{
		{
			name: "valid percentage split",
			req: &dtos.CreateExpenseRequest{
				Amount:    1000,
				SplitType: dtos.SplitTypePercentage,
				Splits: []dtos.SplitInput{
					{UserID: "user-1", Percentage: &pct50},
					{UserID: "user-2", Percentage: &pct30},
					{UserID: "user-3", Percentage: &pct20},
				},
			},
			wantErr: false,
		},
		{
			name: "percentages not summing to 100",
			req: &dtos.CreateExpenseRequest{
				Amount:    1000,
				SplitType: dtos.SplitTypePercentage,
				Splits: []dtos.SplitInput{
					{UserID: "user-1", Percentage: &pct50},
					{UserID: "user-2", Percentage: &pct30},
				},
			},
			wantErr: true,
			errType: apperrors.ErrPercentageSum,
		},
		{
			name: "missing percentage",
			req: &dtos.CreateExpenseRequest{
				Amount:    1000,
				SplitType: dtos.SplitTypePercentage,
				Splits: []dtos.SplitInput{
					{UserID: "user-1", Percentage: &pct50},
					{UserID: "user-2"}, // missing percentage
				},
			},
			wantErr: true,
		},
		{
			name: "percentage over 100",
			req: &dtos.CreateExpenseRequest{
				Amount:    1000,
				SplitType: dtos.SplitTypePercentage,
				Splits: []dtos.SplitInput{
					{UserID: "user-1", Percentage: &pct101},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := strategy.Validate(tt.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.errType != nil && !apperrors.Is(err, tt.errType) {
				t.Errorf("Expected error type %v, got %v", tt.errType, err)
			}
		})
	}
}

func TestPercentageSplitStrategy_Calculate(t *testing.T) {
	strategy := PercentageSplitStrategy.New()

	pct50 := 50.0
	pct30 := 30.0
	pct20 := 20.0

	req := &dtos.CreateExpenseRequest{
		Amount:    1000,
		SplitType: dtos.SplitTypePercentage,
		Splits: []dtos.SplitInput{
			{UserID: "user-1", Percentage: &pct50},
			{UserID: "user-2", Percentage: &pct30},
			{UserID: "user-3", Percentage: &pct20},
		},
	}

	splits, err := strategy.Calculate(req)
	if err != nil {
		t.Fatalf("Calculate() error = %v", err)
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

func TestManualSplitStrategy_Validate(t *testing.T) {
	strategy := ManualSplitStrategy.New()

	amt600 := 600.0
	amt250 := 250.0
	amt150 := 150.0
	amt500 := 500.0
	amtNeg := -10.0

	tests := []struct {
		name    string
		req     *dtos.CreateExpenseRequest
		wantErr bool
		errType error
	}{
		{
			name: "valid manual split",
			req: &dtos.CreateExpenseRequest{
				Amount:    1000,
				SplitType: dtos.SplitTypeManual,
				Splits: []dtos.SplitInput{
					{UserID: "user-1", Amount: &amt600},
					{UserID: "user-2", Amount: &amt250},
					{UserID: "user-3", Amount: &amt150},
				},
			},
			wantErr: false,
		},
		{
			name: "amounts not summing to total",
			req: &dtos.CreateExpenseRequest{
				Amount:    1000,
				SplitType: dtos.SplitTypeManual,
				Splits: []dtos.SplitInput{
					{UserID: "user-1", Amount: &amt500},
					{UserID: "user-2", Amount: &amt250},
				},
			},
			wantErr: true,
			errType: apperrors.ErrManualAmountSum,
		},
		{
			name: "missing amount",
			req: &dtos.CreateExpenseRequest{
				Amount:    1000,
				SplitType: dtos.SplitTypeManual,
				Splits: []dtos.SplitInput{
					{UserID: "user-1", Amount: &amt600},
					{UserID: "user-2"}, // missing amount
				},
			},
			wantErr: true,
		},
		{
			name: "negative amount",
			req: &dtos.CreateExpenseRequest{
				Amount:    1000,
				SplitType: dtos.SplitTypeManual,
				Splits: []dtos.SplitInput{
					{UserID: "user-1", Amount: &amtNeg},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := strategy.Validate(tt.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.errType != nil && !apperrors.Is(err, tt.errType) {
				t.Errorf("Expected error type %v, got %v", tt.errType, err)
			}
		})
	}
}

func TestManualSplitStrategy_Calculate(t *testing.T) {
	strategy := ManualSplitStrategy.New()

	amt600 := 600.0
	amt250 := 250.0
	amt150 := 150.0

	req := &dtos.CreateExpenseRequest{
		Amount:    1000,
		SplitType: dtos.SplitTypeManual,
		Splits: []dtos.SplitInput{
			{UserID: "user-1", Amount: &amt600},
			{UserID: "user-2", Amount: &amt250},
			{UserID: "user-3", Amount: &amt150},
		},
	}

	splits, err := strategy.Calculate(req)
	if err != nil {
		t.Fatalf("Calculate() error = %v", err)
	}

	// Manual split should return the splits as-is
	if len(splits) != len(req.Splits) {
		t.Fatalf("Expected %d splits, got %d", len(req.Splits), len(splits))
	}
}

func TestManager(t *testing.T) {
	manager := splitmind.NewManager()

	t.Run("get equal strategy", func(t *testing.T) {
		strategy, err := manager.GetStrategy(dtos.SplitTypeEqual)
		if err != nil {
			t.Fatalf("GetStrategy() error = %v", err)
		}
		if strategy.Type() != dtos.SplitTypeEqual {
			t.Errorf("Expected type %v, got %v", dtos.SplitTypeEqual, strategy.Type())
		}
	})

	t.Run("get percentage strategy", func(t *testing.T) {
		strategy, err := manager.GetStrategy(dtos.SplitTypePercentage)
		if err != nil {
			t.Fatalf("GetStrategy() error = %v", err)
		}
		if strategy.Type() != dtos.SplitTypePercentage {
			t.Errorf("Expected type %v, got %v", dtos.SplitTypePercentage, strategy.Type())
		}
	})

	t.Run("get manual strategy", func(t *testing.T) {
		strategy, err := manager.GetStrategy(dtos.SplitTypeManual)
		if err != nil {
			t.Fatalf("GetStrategy() error = %v", err)
		}
		if strategy.Type() != dtos.SplitTypeManual {
			t.Errorf("Expected type %v, got %v", dtos.SplitTypeManual, strategy.Type())
		}
	})

	t.Run("get invalid strategy", func(t *testing.T) {
		_, err := manager.GetStrategy("invalid")
		if err == nil {
			t.Error("Expected error for invalid strategy type")
		}
		if !apperrors.Is(err, apperrors.ErrInvalidSplitType) {
			t.Errorf("Expected ErrInvalidSplitType, got %v", err)
		}
	})
}

func TestManager_ValidateAndCalculate(t *testing.T) {
	manager := splitmind.NewManager()

	pct50 := 50.0
	pct50_2 := 50.0

	req := &dtos.CreateExpenseRequest{
		Amount:    1000,
		SplitType: dtos.SplitTypePercentage,
		Splits: []dtos.SplitInput{
			{UserID: "user-1", Percentage: &pct50},
			{UserID: "user-2", Percentage: &pct50_2},
		},
	}

	// Test ValidateSplit
	if err := manager.ValidateSplit(req); err != nil {
		t.Errorf("ValidateSplit() error = %v", err)
	}

	// Test CalculateSplit
	splits, err := manager.CalculateSplit(req)
	if err != nil {
		t.Errorf("CalculateSplit() error = %v", err)
	}

	if len(splits) != 2 {
		t.Errorf("Expected 2 splits, got %d", len(splits))
	}
}
