#!/bin/bash

# Migration script for SettleX database

set -e

DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-3306}
DB_USER=${DB_USER:-settlex}
DB_PASSWORD=${DB_PASSWORD:-settlex}
DB_NAME=${DB_NAME:-settlex}

echo "Running database migrations..."

# Run migrations in order
mysql -h$DB_HOST -P$DB_PORT -u$DB_USER -p$DB_PASSWORD $DB_NAME < internal/database/migration/001_create_users.up.sql
mysql -h$DB_HOST -P$DB_PORT -u$DB_USER -p$DB_PASSWORD $DB_NAME < internal/database/migration/002_create_groups.up.sql
mysql -h$DB_HOST -P$DB_PORT -u$DB_USER -p$DB_PASSWORD $DB_NAME < internal/database/migration/003_create_expenses.up.sql
mysql -h$DB_HOST -P$DB_PORT -u$DB_USER -p$DB_PASSWORD $DB_NAME < internal/database/migration/004_create_expense_splits.up.sql
mysql -h$DB_HOST -P$DB_PORT -u$DB_USER -p$DB_PASSWORD $DB_NAME < internal/database/migration/005_create_expense_payments.up.sql

echo "Migrations completed successfully!"

