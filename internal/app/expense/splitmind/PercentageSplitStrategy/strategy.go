package PercentageSplitStrategy

import (
	"fmt"

	"github.com/harshit.sidhwa/SettleX/internal/app/expense/dtos"
	"github.com/harshit.sidhwa/SettleX/internal/util"
	apperrors "github.com/harshit.sidhwa/SettleX/pkg/errors"
)

// Strategy implements percentage split logic
type Strategy struct{}

// New creates a new percentage split strategy
func New() *Strategy {
	return &Strategy{}
}

func (s *Strategy) Type() dtos.SplitType {
	return dtos.SplitTypePercentage
}

func (s *Strategy) Validate(req *dtos.CreateExpenseRequest) error {
	if len(req.Splits) == 0 {
		return apperrors.ErrEmptySplits
	}

	totalPercentage := 0.0
	for i, split := range req.Splits {
		if split.UserID == "" {
			return fmt.Errorf("%w: split[%d] user_id is required", apperrors.ErrInvalidSplit, i)
		}

		if split.Percentage == nil {
			return fmt.Errorf("%w: split[%d] percentage is required for percentage split", apperrors.ErrInvalidSplit, i)
		}

		if *split.Percentage < 0 || *split.Percentage > 100 {
			return fmt.Errorf("%w: split[%d] percentage must be between 0 and 100", apperrors.ErrInvalidSplit, i)
		}

		totalPercentage += *split.Percentage
	}

	// Validate that percentages sum to 100
	if !util.FloatEquals(totalPercentage, 100.0, 0.01) {
		return apperrors.ErrPercentageSum
	}

	return nil
}

func (s *Strategy) Calculate(req *dtos.CreateExpenseRequest) ([]dtos.SplitInput, error) {
	splits := make([]dtos.SplitInput, 0, len(req.Splits))

	for _, split := range req.Splits {
		amount := util.RoundToTwoDecimals((req.Amount * (*split.Percentage)) / 100.0)
		splits = append(splits, dtos.SplitInput{
			UserID:     split.UserID,
			Amount:     &amount,
			Percentage: split.Percentage,
		})
	}

	return splits, nil
}
