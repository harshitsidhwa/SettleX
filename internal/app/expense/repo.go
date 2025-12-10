package expense

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	apperrors "github.com/harshit.sidhwa/SettleX/pkg/errors"
)

// Repository defines the interface for expense data operations
type Repository interface {
	Create(ctx context.Context, expense *Expense, payments []*ExpensePayment, splits []*ExpenseSplit) error
	GetByID(ctx context.Context, id string) (*ExpenseWithSplits, error)
	ListByUserID(ctx context.Context, userID string) ([]*ExpenseWithSplits, error)
	GetBalances(ctx context.Context, userID string) ([]*Balance, error)
	GetOverallBalance(ctx context.Context, userID string) (*OverallBalance, error)
}

type repository struct {
	db *sql.DB
}

// NewRepository creates a new expense repository
func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, expense *Expense, payments []*ExpensePayment, splits []*ExpenseSplit) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to begin transaction")
	}
	defer tx.Rollback()

	// Insert expense
	expenseQuery := `
		INSERT INTO expenses (id, group_id, amount, currency, split_type, description, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err = tx.ExecContext(ctx, expenseQuery,
		expense.ID,
		expense.GroupID,
		expense.Amount,
		expense.Currency,
		expense.SplitType,
		expense.Description,
		expense.CreatedAt,
		expense.UpdatedAt,
	)

	if err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to create expense")
	}

	// Insert payments
	paymentQuery := `
		INSERT INTO expense_payments (id, expense_id, user_id, amount, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	for _, payment := range payments {
		_, err = tx.ExecContext(ctx, paymentQuery,
			payment.ID,
			payment.ExpenseID,
			payment.UserID,
			payment.Amount,
			payment.CreatedAt,
			payment.UpdatedAt,
		)

		if err != nil {
			return apperrors.Wrap(err, "DB_ERROR", "failed to create expense payment")
		}
	}

	// Insert splits
	splitQuery := `
		INSERT INTO expense_splits (id, expense_id, user_id, amount, percentage, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	for _, split := range splits {
		_, err = tx.ExecContext(ctx, splitQuery,
			split.ID,
			split.ExpenseID,
			split.UserID,
			split.Amount,
			split.Percentage,
			split.CreatedAt,
			split.UpdatedAt,
		)

		if err != nil {
			return apperrors.Wrap(err, "DB_ERROR", "failed to create expense split")
		}
	}

	if err := tx.Commit(); err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to commit transaction")
	}

	return nil
}

func (r *repository) GetByID(ctx context.Context, id string) (*ExpenseWithSplits, error) {
	expenseQuery := `
		SELECT id, group_id, amount, currency, split_type, description, created_at, updated_at
		FROM expenses
		WHERE id = ?
	`

	var expense Expense
	err := r.db.QueryRowContext(ctx, expenseQuery, id).Scan(
		&expense.ID,
		&expense.GroupID,
		&expense.Amount,
		&expense.Currency,
		&expense.SplitType,
		&expense.Description,
		&expense.CreatedAt,
		&expense.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, apperrors.ErrExpenseNotFound
	}

	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get expense")
	}

	payments, err := r.getPaymentsByExpenseID(ctx, id)
	if err != nil {
		return nil, err
	}

	splits, err := r.getSplitsByExpenseID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &ExpenseWithSplits{
		Expense:  &expense,
		Payments: payments,
		Splits:   splits,
	}, nil
}

func (r *repository) getPaymentsByExpenseID(ctx context.Context, expenseID string) ([]*ExpensePayment, error) {
	query := `
		SELECT id, expense_id, user_id, amount, created_at, updated_at
		FROM expense_payments
		WHERE expense_id = ?
		ORDER BY created_at
	`

	rows, err := r.db.QueryContext(ctx, query, expenseID)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get expense payments")
	}
	defer rows.Close()

	payments := make([]*ExpensePayment, 0)
	for rows.Next() {
		var payment ExpensePayment
		if err := rows.Scan(
			&payment.ID,
			&payment.ExpenseID,
			&payment.UserID,
			&payment.Amount,
			&payment.CreatedAt,
			&payment.UpdatedAt,
		); err != nil {
			return nil, apperrors.Wrap(err, "DB_ERROR", "failed to scan expense payment")
		}
		payments = append(payments, &payment)
	}

	return payments, nil
}

func (r *repository) getSplitsByExpenseID(ctx context.Context, expenseID string) ([]*ExpenseSplit, error) {
	query := `
		SELECT id, expense_id, user_id, amount, percentage, created_at, updated_at
		FROM expense_splits
		WHERE expense_id = ?
		ORDER BY created_at
	`

	rows, err := r.db.QueryContext(ctx, query, expenseID)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get expense splits")
	}
	defer rows.Close()

	splits := make([]*ExpenseSplit, 0)
	for rows.Next() {
		var split ExpenseSplit
		if err := rows.Scan(
			&split.ID,
			&split.ExpenseID,
			&split.UserID,
			&split.Amount,
			&split.Percentage,
			&split.CreatedAt,
			&split.UpdatedAt,
		); err != nil {
			return nil, apperrors.Wrap(err, "DB_ERROR", "failed to scan expense split")
		}
		splits = append(splits, &split)
	}

	return splits, nil
}

func (r *repository) ListByUserID(ctx context.Context, userID string) ([]*ExpenseWithSplits, error) {
	query := `
		SELECT DISTINCT e.id, e.group_id, e.amount, e.currency, e.split_type, e.description, e.created_at, e.updated_at
		FROM expenses e
		LEFT JOIN expense_payments ep ON e.id = ep.expense_id
		LEFT JOIN expense_splits es ON e.id = es.expense_id
		WHERE ep.user_id = ? OR es.user_id = ?
		ORDER BY e.created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID, userID)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to list expenses")
	}
	defer rows.Close()

	result := make([]*ExpenseWithSplits, 0)
	for rows.Next() {
		var expense Expense
		if err := rows.Scan(
			&expense.ID,
			&expense.GroupID,
			&expense.Amount,
			&expense.Currency,
			&expense.SplitType,
			&expense.Description,
			&expense.CreatedAt,
			&expense.UpdatedAt,
		); err != nil {
			return nil, apperrors.Wrap(err, "DB_ERROR", "failed to scan expense")
		}

		payments, err := r.getPaymentsByExpenseID(ctx, expense.ID)
		if err != nil {
			return nil, err
		}

		splits, err := r.getSplitsByExpenseID(ctx, expense.ID)
		if err != nil {
			return nil, err
		}

		result = append(result, &ExpenseWithSplits{
			Expense:  &expense,
			Payments: payments,
			Splits:   splits,
		})
	}

	return result, nil
}

func (r *repository) GetBalances(ctx context.Context, userID string) ([]*Balance, error) {
	// get all expenses involving this user
	expenseQuery := `
		SELECT DISTINCT e.id, e.currency
		FROM expenses e
		LEFT JOIN expense_payments ep ON e.id = ep.expense_id
		LEFT JOIN expense_splits es ON e.id = es.expense_id
		WHERE ep.user_id = ? OR es.user_id = ?
	`

	expenseRows, err := r.db.QueryContext(ctx, expenseQuery, userID, userID)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get expenses")
	}
	defer expenseRows.Close()

	expenseIDs := make([]string, 0)
	expenseCurrency := make(map[string]string)

	for expenseRows.Next() {
		var expenseID, currency string
		if err := expenseRows.Scan(&expenseID, &currency); err != nil {
			return nil, apperrors.Wrap(err, "DB_ERROR", "failed to scan expense")
		}
		expenseIDs = append(expenseIDs, expenseID)
		expenseCurrency[expenseID] = currency
	}

	if len(expenseIDs) == 0 {
		return []*Balance{}, nil
	}

	// step 2: Get all payments for these expenses
	placeholders := make([]string, len(expenseIDs))
	args := make([]interface{}, len(expenseIDs))
	for i, id := range expenseIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	paymentQuery := fmt.Sprintf(`
		SELECT expense_id, user_id, amount
		FROM expense_payments
		WHERE expense_id IN (%s)
	`, strings.Join(placeholders, ","))

	paymentRows, err := r.db.QueryContext(ctx, paymentQuery, args...)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get payments")
	}
	defer paymentRows.Close()

	// expenseID + userID -> amount paid
	payments := make(map[string]map[string]float64)
	for paymentRows.Next() {
		var expenseID, userIDVal string
		var amount float64
		if err := paymentRows.Scan(&expenseID, &userIDVal, &amount); err != nil {
			return nil, apperrors.Wrap(err, "DB_ERROR", "failed to scan payment")
		}
		if payments[expenseID] == nil {
			payments[expenseID] = make(map[string]float64)
		}
		payments[expenseID][userIDVal] = amount
	}

	// get all splits for these expenses
	splitQuery := fmt.Sprintf(`
		SELECT expense_id, user_id, amount
		FROM expense_splits
		WHERE expense_id IN (%s)
	`, strings.Join(placeholders, ","))

	splitRows, err := r.db.QueryContext(ctx, splitQuery, args...)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get splits")
	}
	defer splitRows.Close()

	// Map: expenseID + userID -> amount owed
	splits := make(map[string]map[string]float64)
	for splitRows.Next() {
		var expenseID, userIDVal string
		var amount float64
		if err := splitRows.Scan(&expenseID, &userIDVal, &amount); err != nil {
			return nil, apperrors.Wrap(err, "DB_ERROR", "failed to scan split")
		}
		if splits[expenseID] == nil {
			splits[expenseID] = make(map[string]float64)
		}
		splits[expenseID][userIDVal] = amount
	}

	// calculate balances (who owes whom)
	// "otherUserID:currency" -> net balance (+ve = owe me, -ve = i owe them)
	balanceMap := make(map[string]float64)
	balanceCurrency := make(map[string]string)

	for _, expenseID := range expenseIDs {
		currency := expenseCurrency[expenseID]
		myPaid := payments[expenseID][userID]
		myOwed := splits[expenseID][userID]
		myNet := myPaid - myOwed

		// for each other user in this expense
		allUsers := make(map[string]bool)
		for uid := range payments[expenseID] {
			if uid != userID {
				allUsers[uid] = true
			}
		}
		for uid := range splits[expenseID] {
			if uid != userID {
				allUsers[uid] = true
			}
		}

		for otherUserID := range allUsers {
			theirPaid := payments[expenseID][otherUserID]
			theirOwed := splits[expenseID][otherUserID]
			theirNet := theirPaid - theirOwed

			// net balance between me and them
			// If myNet > theirNet, they owe me
			balanceDelta := myNet - theirNet

			key := fmt.Sprintf("%s:%s", otherUserID, currency)
			balanceMap[key] += balanceDelta
			balanceCurrency[key] = currency
		}
	}

	// convert to Balance objects
	balances := make([]*Balance, 0)
	for key, netBalance := range balanceMap {
		// Skip zero balances
		if netBalance > -0.01 && netBalance < 0.01 {
			continue
		}

		parts := strings.Split(key, ":")
		otherUserID := parts[0]
		currency := parts[1]

		owesMe := netBalance > 0
		amount := netBalance
		if amount < 0 {
			amount = -amount
		}

		balances = append(balances, &Balance{
			UserID:   otherUserID,
			Amount:   amount,
			Currency: currency,
			OwesMe:   owesMe,
		})
	}

	return balances, nil
}

func (r *repository) GetOverallBalance(ctx context.Context, userID string) (*OverallBalance, error) {
	// sum what I paid vs what I owe, grouped by currency
	query := `
		SELECT 
			e.currency,
			COALESCE(SUM(ep.amount), 0) as total_paid,
			COALESCE(SUM(es.amount), 0) as total_owed
		FROM expenses e
		LEFT JOIN expense_payments ep ON e.id = ep.expense_id AND ep.user_id = ?
		LEFT JOIN expense_splits es ON e.id = es.expense_id AND es.user_id = ?
		WHERE e.id IN (
			SELECT DISTINCT expense_id FROM expense_payments WHERE user_id = ?
			UNION
			SELECT DISTINCT expense_id FROM expense_splits WHERE user_id = ?
		)
		GROUP BY e.currency
	`

	rows, err := r.db.QueryContext(ctx, query, userID, userID, userID, userID)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get overall balance")
	}
	defer rows.Close()

	balancesByCurrency := make(map[string]float64)
	var totalNetBalance float64

	for rows.Next() {
		var currency string
		var totalPaid, totalOwed float64

		if err := rows.Scan(&currency, &totalPaid, &totalOwed); err != nil {
			return nil, apperrors.Wrap(err, "DB_ERROR", "failed to scan overall balance")
		}

		netBalance := totalPaid - totalOwed
		balancesByCurrency[currency] = netBalance
		totalNetBalance += netBalance
	}

	return &OverallBalance{
		UserID:     userID,
		NetBalance: totalNetBalance,
		Currency:   "INR",
		Balances:   balancesByCurrency,
	}, nil
}

// ValidateUsers checks if all users exist
func (r *repository) ValidateUsers(ctx context.Context, userIDs []string) error {
	if len(userIDs) == 0 {
		return nil
	}

	placeholders := make([]string, len(userIDs))
	args := make([]interface{}, len(userIDs))
	for i, id := range userIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	query := `SELECT id FROM users WHERE id IN (` + strings.Join(placeholders, ",") + `)`
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to validate users")
	}
	defer rows.Close()

	foundUsers := make(map[string]bool)
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			return apperrors.Wrap(err, "DB_ERROR", "failed to scan user")
		}
		foundUsers[userID] = true
	}

	for _, userID := range userIDs {
		if !foundUsers[userID] {
			return fmt.Errorf("%w: %s", apperrors.ErrUserNotFound, userID)
		}
	}

	return nil
}
