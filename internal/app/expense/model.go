package expense

// Expense represents an expense in the system
type Expense struct {
	ID          string  `json:"id" db:"id"`
	GroupID     *string `json:"group_id,omitempty" db:"group_id"`
	Amount      float64 `json:"amount" db:"amount"`
	Currency    string  `json:"currency" db:"currency"`
	SplitType   string  `json:"split_type" db:"split_type"`
	Description string  `json:"description" db:"description"`
	CreatedAt   int64   `json:"created_at" db:"created_at"`
	UpdatedAt   int64   `json:"updated_at" db:"updated_at"`
}

// ExpenseSplit represents how an expense is split among users
type ExpenseSplit struct {
	ID         string   `json:"id" db:"id"`
	ExpenseID  string   `json:"expense_id" db:"expense_id"`
	UserID     string   `json:"user_id" db:"user_id"`
	Amount     float64  `json:"amount" db:"amount"`
	Percentage *float64 `json:"percentage,omitempty" db:"percentage"`
	CreatedAt  int64    `json:"created_at" db:"created_at"` // Unix timestamp in milliseconds
	UpdatedAt  int64    `json:"updated_at" db:"updated_at"` // Unix timestamp in milliseconds
}

// ExpensePayment represents a payment made towards an expense
type ExpensePayment struct {
	ID        string  `json:"id" db:"id"`
	ExpenseID string  `json:"expense_id" db:"expense_id"`
	UserID    string  `json:"user_id" db:"user_id"`
	Amount    float64 `json:"amount" db:"amount"`
	CreatedAt int64   `json:"created_at" db:"created_at"` // Unix timestamp in milliseconds
	UpdatedAt int64   `json:"updated_at" db:"updated_at"` // Unix timestamp in milliseconds
}

// ExpenseWithSplits represents an expense with its splits
type ExpenseWithSplits struct {
	Expense  *Expense          `json:"expense"`
	Payments []*ExpensePayment `json:"payments"`
	Splits   []*ExpenseSplit   `json:"splits"`
}

// UserExpenseBalance represents a user's balance for a specific expense
type UserExpenseBalance struct {
	ExpenseID  string  `json:"expense_id"`
	UserID     string  `json:"user_id"`
	TotalPaid  float64 `json:"total_paid"`  // How much this user paid
	TotalOwed  float64 `json:"total_owed"`  // How much this user owes
	NetBalance float64 `json:"net_balance"` // Positive = gets back, Negative = owes
	Currency   string  `json:"currency"`
}

// Balance represents outstanding balance between two users
type Balance struct {
	UserID   string  `json:"user_id"`
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"` // Currency of the balance
	OwesMe   bool    `json:"owes_me"`
}

// OverallBalance represents the net balance for a user
type OverallBalance struct {
	UserID     string             `json:"user_id"`
	NetBalance float64            `json:"net_balance"`
	Currency   string             `json:"currency"`                       // Primary currency (INR by default)
	Balances   map[string]float64 `json:"balances_by_currency,omitempty"` // Breakdown by currency
}
