#!/bin/bash

# Seed script for SettleX database

set -e

DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-3306}
DB_USER=${DB_USER:-settlex}
DB_PASSWORD=${DB_PASSWORD:-settlex}
DB_NAME=${DB_NAME:-settlex}

echo "Seeding database with sample data..."

mysql -h$DB_HOST -P$DB_PORT -u$DB_USER -p$DB_PASSWORD $DB_NAME < internal/database/seed/seed.sql

echo "Database seeded successfully!"

