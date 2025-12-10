package errors

import (
	"errors"
	"fmt"
)

// Domain errors
var (
	ErrInvalidSplit     = errors.New("invalid split configuration")
	ErrUserNotFound     = errors.New("user not found")
	ErrExpenseNotFound  = errors.New("expense not found")
	ErrDBFailure        = errors.New("database operation failed")
	ErrInvalidInput     = errors.New("invalid input")
	ErrUnauthorized     = errors.New("unauthorized")
	ErrPercentageSum    = errors.New("percentages must sum to 100")
	ErrManualAmountSum  = errors.New("manual amounts must sum to total")
	ErrInvalidSplitType = errors.New("invalid split type")
	ErrEmptySplits      = errors.New("splits cannot be empty")
	ErrInvalidAmount    = errors.New("invalid amount")
)

// AppError represents a structured application error
type AppError struct {
	Code    string
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// New creates a new AppError
func New(code, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

// Wrap wraps an error with context
func Wrap(err error, code, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// Is checks if the error matches the target
func Is(err, target error) bool {
	return errors.Is(err, target)
}

// As finds the first error in err's chain that matches target
func As(err error, target interface{}) bool {
	return errors.As(err, target)
}
