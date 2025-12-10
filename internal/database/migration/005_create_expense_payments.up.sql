CREATE TABLE IF NOT EXISTS expense_payments (
    id VARCHAR(255) PRIMARY KEY,
    expense_id VARCHAR(255) NOT NULL,
    user_id VARCHAR(255) NOT NULL,
    amount DECIMAL(12, 2) NOT NULL,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    INDEX idx_expense_payments_expense_id (expense_id),
    INDEX idx_expense_payments_user_id (user_id),
    INDEX idx_expense_payments_combined (expense_id, user_id),
    CHECK (amount > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

