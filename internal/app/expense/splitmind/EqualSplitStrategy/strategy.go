package EqualSplitStrategy

import (
	"fmt"

	"github.com/harshit.sidhwa/SettleX/internal/app/expense/dtos"
	"github.com/harshit.sidhwa/SettleX/internal/util"
	apperrors "github.com/harshit.sidhwa/SettleX/pkg/errors"
)

// Strategy implements equal split logic
type Strategy struct{}

// New creates a new equal split strategy
func New() *Strategy {
	return &Strategy{}
}

func (s *Strategy) Type() dtos.SplitType {
	return dtos.SplitTypeEqual
}

func (s *Strategy) Validate(req *dtos.CreateExpenseRequest) error {
	if len(req.Splits) == 0 {
		return apperrors.ErrEmptySplits
	}

	// For equal split, just need user IDs
	for i, split := range req.Splits {
		if split.UserID == "" {
			return fmt.Errorf("%w: split[%d] user_id is required", apperrors.ErrInvalidSplit, i)
		}
	}

	return nil
}

func (s *Strategy) Calculate(req *dtos.CreateExpenseRequest) ([]dtos.SplitInput, error) {
	numUsers := len(req.Splits)
	amountPerUser := util.RoundToTwoDecimals(req.Amount / float64(numUsers))

	splits := make([]dtos.SplitInput, 0, numUsers)
	for _, split := range req.Splits {
		splits = append(splits, dtos.SplitInput{
			UserID: split.UserID,
			Amount: &amountPerUser,
		})
	}

	return splits, nil
}
