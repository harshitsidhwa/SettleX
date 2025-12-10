package dtos

// CreateExpenseRequest represents the request to create an expense
type CreateExpenseRequest struct {
	GroupID     string         `json:"group_id"`
	Payments    []PaymentInput `json:"payments"`
	Amount      float64        `json:"amount"`
	Currency    string         `json:"currency,omitempty"`
	SplitType   SplitType      `json:"split_type"`
	Splits      []SplitInput   `json:"splits"`
	Description string         `json:"description"`
}

// SplitInput represents individual split information in the request
type SplitInput struct {
	UserID     string   `json:"user_id"`
	Amount     *float64 `json:"amount,omitempty"`
	Percentage *float64 `json:"percentage,omitempty"`
}

// PaymentInput represents individual payment information
type PaymentInput struct {
	UserID string  `json:"user_id"`
	Amount float64 `json:"amount"`
}

// SplitType represents the type of expense split
type SplitType string

const (
	SplitTypeEqual      SplitType = "EQUAL"
	SplitTypePercentage SplitType = "PERCENTAGE"
	SplitTypeManual     SplitType = "MANUAL"
)
