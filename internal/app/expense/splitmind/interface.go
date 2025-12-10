package splitmind

import "github.com/harshit.sidhwa/SettleX/internal/app/expense/dtos"

// Strategy defines the interface for split calculation strategies
type Strategy interface {
	Validate(req *dtos.CreateExpenseRequest) error
	Calculate(req *dtos.CreateExpenseRequest) ([]dtos.SplitInput, error)
	Type() dtos.SplitType
}
