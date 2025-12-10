# SettleX - Expense Splitting Application

## Features

- **Multi-User Expense Tracking**: Create and manage expenses with multiple participants
- **Flexible Split Types**:
  - **Equal Split**: Divide expenses equally among all participants
  - **Percentage Split**: Split based on custom percentages (must sum to 100%)
  - **Manual Split**: Specify exact amounts for each participant
- **Multi-Payer Support**: Multiple people can pay for a single expense
- **Group Management**: Organize expenses within groups
- **Balance Calculation**: 
  - View balances with individual users
  - Get overall balance across all expenses
- **Multi-Currency Support**: Track expenses in INR, USD, EUR, and more

## Architecture

### Tech Stack

- **Language**: Go 1.25
- **Database**: MySQL 8.0
- **Configuration**: TOML
- **Containerization**: Docker & Docker Compose

### Design Patterns

- **Strategy Pattern**: For split calculation strategies (Equal, Percentage, Manual)
- **Repository Pattern**: Clean data access abstraction
- **Dependency Injection**: Through container-based initialization
- **Clean Architecture**: Separation of concerns (Controller → Service → Repository)

## Directory Structure

```
SettleX/
├── cmd/
│   └── main.go                    # Application entry point
├── config/
│   ├── config.toml                # Production configuration
│   └── local.toml                 # Local development configuration
├── internal/
│   ├── app/
│   │   ├── common/                # Common/health controllers
│   │   ├── expense/               # Expense domain
│   │   │   ├── controller.go     # HTTP handlers
│   │   │   ├── core.go           # Business logic
│   │   │   ├── repo.go           # Database operations
│   │   │   ├── model.go          # Domain models
│   │   │   ├── dtos/             # Data transfer objects
│   │   │   └── splitmind/        # Split strategies (Strategy Pattern)
│   │   │       ├── EqualSplitStrategy/
│   │   │       ├── PercentageSplitStrategy/
│   │   │       ├── ManualSplitStrategy/
│   │   │       ├── interface.go
│   │   │       └── manager.go
│   │   ├── group/                 # Group domain
│   │   │   ├── controller.go
│   │   │   ├── core.go
│   │   │   ├── repo.go
│   │   │   └── model.go
│   │   └── user/                  # User domain
│   │       ├── controller.go
│   │       ├── core.go
│   │       ├── repo.go
│   │       └── model.go
│   ├── boot/
│   │   └── boot.go                # Dependency injection container
│   ├── config/
│   │   └── config.go              # Configuration management
│   ├── database/
│   │   ├── database.go            # Database connection
│   │   ├── migration/             # SQL migrations
│   │   │   ├── 001_create_users.up.sql
│   │   │   ├── 002_create_groups.up.sql
│   │   │   ├── 003_create_expenses.up.sql
│   │   │   ├── 004_create_expense_splits.up.sql
│   │   │   ├── 005_create_expense_payments.up.sql
│   │   │   └── *.down.sql         # Rollback migrations
│   │   └── seed/
│   │       └── seed.sql           # Sample data
│   ├── router/
│   │   ├── router.go              # Route definitions
│   │   └── middleware/            # HTTP middleware
│   │       ├── auth.go
│   │       ├── logging.go
│   │       └── response.go
│   └── util/
│       └── util.go                # Utility functions
├── pkg/
│   ├── errors/
│   │   └── errors.go              # Custom error types
│   └── logger/
│       └── logger.go              # Logger implementation
├── scripts/
│   ├── docker-setup.sh            # Complete Docker setup
│   ├── migrate.sh                 # Migration script
│   └── seed.sh                    # Seeding script
├── docker-compose.yml             # Docker services definition
├── Dockerfile                     # Application container
├── Makefile                       # Build and run commands
├── go.mod                         # Go dependencies
└── go.sum                         # Dependency checksums
```

## Quick Start

### Running with Docker (Recommended)

**Start everything with one command:**

```bash
make start
```

This will:
1. Start MySQL container
2. Wait for MySQL to be ready
3. Run all database migrations
4. Seed sample data
5. Start the application

**Access the application:**
- API: `http://localhost:8080`
- MySQL: `localhost:3306`

**Stop everything:**

```bash
make stop
```

**View logs:**

```bash
make docker-logs
```

### Running Locally

**Prerequisites:**
- Go 1.25+
- MySQL 8.0
- Make

**Step 1: Start MySQL**

```bash
make docker-up
```

This starts only the MySQL container.

**Step 2: Run Migrations**

```bash
make migration-up
```

**Step 3: Seed Data (Optional)**

```bash
make seed-dummy-data
```

**Step 4: Run Application**

```bash
make run
```

The application will start on `http://localhost:8080` using `config/local.toml`.

### Database Setup (Manual)

If you prefer to run MySQL locally without Docker:

**1. Install MySQL 8.0**

```bash
# macOS
brew install mysql@8.0

# Ubuntu
sudo apt-get install mysql-server
```

**2. Create Database and User**

```sql
CREATE DATABASE settlex;
CREATE USER 'settlex'@'localhost' IDENTIFIED BY 'settlex';
GRANT ALL PRIVILEGES ON settlex.* TO 'settlex'@'localhost';
FLUSH PRIVILEGES;
```

**3. Run Migrations**

```bash
make migration-up
```

**4. Seed Data**

```bash
make seed-dummy-data
```

## Makefile Commands

### Quick Start
```bash
make start              # Start everything (MySQL + migrations + seed + app)
make stop               # Stop all containers
make restart            # Restart everything
make run                # Run app locally (requires MySQL running)
```

### Database Commands
```bash
make migration-up       # Run database migrations
make migration-down     # Rollback database migrations
make seed-dummy-data    # Seed database with sample data
make docker-up          # Start MySQL container only
```

### Development
```bash
make build              # Build the application binary
make test               # Run tests with coverage
make test-coverage      # View coverage report in browser
make lint               # Run linter
make deps               # Download dependencies
```

### Docker
```bash
make docker-build       # Build Docker image
make docker-logs        # View Docker logs
make docker-down        # Stop Docker containers
```

### Cleanup
```bash
make clean              # Clean build artifacts
make clean-all          # Clean everything including Docker volumes
```

## Configuration

Configuration files are in TOML format:

**Local Development** (`config/local.toml`):
```toml
[server]
    port = 8080
    host = "0.0.0.0"

[database]
    host = "localhost"
    port = 3306
    user = "settlex_rw"
    password = "settlexpswd"
    dbname = "settlex"
    sslmode = "disable"

[logging]
    level = "debug"
```

**Production** (`config/config.toml`):
```toml
[server]
    port = 8080
    host = "0.0.0.0"

[database]
    host = "mysql"
    port = 3306
    user = "settlex"
    password = "settlexpswd"
    dbname = "settlex"
    sslmode = "disable"

[logging]
    level = "info"
```

## Non-Functional Requirements (NFRs)

### Concurrency Handling

**Mutex Locks for Expense Creation:**
```go
// Ensures atomic expense creation with payments and splits
s.mu.Lock()
defer s.mu.Unlock()
```

**Database Transactions:**
```go
// All expense operations are wrapped in transactions
tx, err := r.db.BeginTx(ctx, nil)
defer tx.Rollback()
// ... operations ...
tx.Commit()
```

**Benefits:**
- Prevents race conditions during concurrent expense creation
- Ensures data consistency across multiple tables
- Atomic operations for payments + splits + expense

### Logging

**Structured Logging:**
```go
logger.Info("Server starting", "address", serverAddr)
logger.Error("Failed to connect", "error", err)
```

**Log Levels:**
- `DEBUG`: Detailed information for debugging
- `INFO`: General informational messages
- `WARN`: Warning messages
- `ERROR`: Error conditions

## Testing

```bash
# Run all tests
make test

# View coverage report
make test-coverage

# Run specific package tests
go test -v ./internal/app/expense/...
```

## API Documentation

See [API.md](./API.md) for comprehensive API documentation with examples.

## Database Schema

See [DATABASE.md](./DATABASE.md) for detailed database schema and design decisions.


