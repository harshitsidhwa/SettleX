package ManualSplitStrategy

import (
	"fmt"

	"github.com/harshit.sidhwa/SettleX/internal/app/expense/dtos"
	"github.com/harshit.sidhwa/SettleX/internal/util"
	apperrors "github.com/harshit.sidhwa/SettleX/pkg/errors"
)

// Strategy implements manual split logic
type Strategy struct{}

// New creates a new manual split strategy
func New() *Strategy {
	return &Strategy{}
}

func (s *Strategy) Type() dtos.SplitType {
	return dtos.SplitTypeManual
}

func (s *Strategy) Validate(req *dtos.CreateExpenseRequest) error {
	if len(req.Splits) == 0 {
		return apperrors.ErrEmptySplits
	}

	totalAmount := 0.0
	for i, split := range req.Splits {
		if split.UserID == "" {
			return fmt.Errorf("%w: split[%d] user_id is required", apperrors.ErrInvalidSplit, i)
		}

		if split.Amount == nil {
			return fmt.Errorf("%w: split[%d] amount is required for manual split", apperrors.ErrInvalidSplit, i)
		}

		if *split.Amount < 0 {
			return fmt.Errorf("%w: split[%d] amount must be non-negative", apperrors.ErrInvalidSplit, i)
		}

		totalAmount += *split.Amount
	}

	// Validate that manual amounts sum to total
	if !util.FloatEquals(totalAmount, req.Amount, 0.01) {
		return apperrors.ErrManualAmountSum
	}

	return nil
}

func (s *Strategy) Calculate(req *dtos.CreateExpenseRequest) ([]dtos.SplitInput, error) {
	// For manual split, amounts are already provided
	return req.Splits, nil
}
