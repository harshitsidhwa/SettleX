# Database Schema & Design

## Database Choice: MySQL 8.0

### Why MySQL?

**1. ACID Compliance**
- **Atomicity**: Expense creation involves multiple tables (expenses, payments, splits) - requires transactions
- **Consistency**: Financial data must maintain referential integrity
- **Isolation**: Concurrent expense creation needs proper isolation levels
- **Durability**: Once committed, expense data must persist

**2. Relational Nature of Data**
- Clear relationships between users, groups, expenses, payments, and splits
- Foreign key constraints ensure data integrity
- JOIN operations are efficient for balance calculations

**3. Complex Queries**
- Balance calculation requires aggregations across multiple tables
- GROUP BY and HAVING clauses for per-user balances
- Efficient indexing for query optimization

**4. Data Integrity**
- Strong typing with constraints (DECIMAL for amounts, ENUM for roles)
- NOT NULL constraints where appropriate
- Unique constraints (email, group membership)

**5. Performance**
- Efficient indexing on frequently queried columns
- Query optimization for complex aggregations
- Connection pooling support

### Alternative Considerations

**NoSQL (MongoDB)**: 
- Pros: Flexible schema, horizontal scaling
- Why not chosen: Financial data needs ACID guarantees, complex aggregations easier in SQL

## Schema Design


## Tables

### 1. users

Stores user information.

```sql
CREATE TABLE users (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    INDEX idx_users_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

**Fields:**
- `id`: UUID, primary key
- `name`: User's display name
- `email`: Unique email address for user
- `created_at`: Unix timestamp in milliseconds
- `updated_at`: Unix timestamp in milliseconds

**Indexes:**
- `PRIMARY KEY (id)`: Fast lookup by user ID
- `UNIQUE (email)`: Ensures email uniqueness
- `idx_users_email`: Fast email-based queries

---

### 2. groups

Stores group information for organizing expenses.

```sql
CREATE TABLE groups (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    created_by VARCHAR(255) NOT NULL,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    INDEX idx_groups_created_by (created_by)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

**Fields:**
- `id`: UUID, primary key
- `name`: Group name (e.g., "Office Team", "Roommates")
- `description`: Optional group description
- `created_by`: User ID who created the group
- `created_at/updated_at`: Timestamps

**Indexes:**
- `PRIMARY KEY (id)`: Fast group lookup
- `idx_groups_created_by`: Query groups created by specific user

---

### 3. group_members

Many-to-many relationship between users and groups.

```sql
CREATE TABLE group_members (
    id VARCHAR(255) PRIMARY KEY,
    group_id VARCHAR(255) NOT NULL,
    user_id VARCHAR(255) NOT NULL,
    role ENUM('admin', 'member') NOT NULL DEFAULT 'member',
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    UNIQUE KEY unique_group_user (group_id, user_id),
    INDEX idx_group_members_group_id (group_id),
    INDEX idx_group_members_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

**Fields:**
- `id`: UUID, primary key
- `group_id`: Foreign key to groups
- `user_id`: Foreign key to users
- `role`: Admin or member (for future authorization)
- `created_at/updated_at`: Timestamps

**Indexes:**
- `UNIQUE (group_id, user_id)`: User can't be added to same group twice
- `idx_group_members_group_id`: Find all members of a group
- `idx_group_members_user_id`: Find all groups for a user

---

### 4. expenses

Core expense records.

```sql
CREATE TABLE expenses (
    id VARCHAR(255) PRIMARY KEY,
    group_id VARCHAR(255) DEFAULT NULL,
    amount DECIMAL(12, 2) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'INR',
    split_type VARCHAR(255) NOT NULL,
    description TEXT,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    INDEX idx_expenses_group_id (group_id),
    INDEX idx_expenses_created_at (created_at DESC),
    INDEX idx_expenses_currency (currency)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

**Fields:**
- `id`: UUID, primary key
- `group_id`: Optional foreign key to groups (NULL for non-group expenses)
- `amount`: Total expense amount (DECIMAL for precision)
- `currency`: ISO currency code (INR, USD, EUR, etc.)
- `split_type`: How expense is split (EQUAL, PERCENTAGE, MANUAL)
- `description`: Expense description
- `created_at/updated_at`: Timestamps

**Indexes:**
- `PRIMARY KEY (id)`: Fast expense lookup
- `idx_expenses_group_id`: Query all expenses in a group
- `idx_expenses_created_at`: Chronological ordering (DESC for recent first)
- `idx_expenses_currency`: Currency-based filtering

---

### 5. expense_payments

Tracks who paid for each expense (supports multi-payer).

```sql
CREATE TABLE expense_payments (
    id VARCHAR(255) PRIMARY KEY,
    expense_id VARCHAR(255) NOT NULL,
    user_id VARCHAR(255) NOT NULL,
    amount DECIMAL(12, 2) NOT NULL,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    INDEX idx_expense_payments_expense_id (expense_id),
    INDEX idx_expense_payments_user_id (user_id),
    INDEX idx_expense_payments_combined (expense_id, user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

**Fields:**
- `id`: UUID, primary key
- `expense_id`: Foreign key to expenses
- `user_id`: Who made the payment
- `amount`: Amount paid by this user
- `created_at/updated_at`: Timestamps

**Indexes:**
- `PRIMARY KEY (id)`: Fast payment lookup
- `idx_expense_payments_expense_id`: Get all payments for an expense
- `idx_expense_payments_user_id`: Get all payments by a user
- `idx_expense_payments_combined`: Composite index for queries filtering by both

---

### 6. expense_splits

Tracks how an expense is divided among participants.

```sql
CREATE TABLE expense_splits (
    id VARCHAR(255) PRIMARY KEY,
    expense_id VARCHAR(255) NOT NULL,
    user_id VARCHAR(255) NOT NULL,
    amount DECIMAL(12, 2) NOT NULL,
    percentage DECIMAL(5, 2) DEFAULT NULL,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    INDEX idx_expense_splits_expense_id (expense_id),
    INDEX idx_expense_splits_user_id (user_id),
    INDEX idx_expense_splits_composite (expense_id, user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

**Fields:**
- `id`: UUID, primary key
- `expense_id`: Foreign key to expenses
- `user_id`: Who owes this split
- `amount`: Amount owed by this user
- `percentage`: Optional percentage (for PERCENTAGE split type)
- `created_at/updated_at`: Timestamps

**Indexes:**
- `PRIMARY KEY (id)`: Fast split lookup
- `idx_expense_splits_expense_id`: Get all splits for an expense
- `idx_expense_splits_user_id`: Get all splits for a user
- `idx_expense_splits_composite`: Composite index for balance queries

## Migration Strategy

Migrations are sequential and reversible:

```
001_create_users.up.sql          → 001_create_users.down.sql
002_create_groups.up.sql         → 002_create_groups.down.sql
003_create_expenses.up.sql       → 003_create_expenses.down.sql
004_create_expense_splits.up.sql → 004_create_expense_splits.down.sql
005_create_expense_payments.up.sql → 005_create_expense_payments.down.sql
```

