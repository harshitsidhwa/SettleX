#!/bin/bash

# Complete Docker setup script for SettleX

set -e

echo "Starting SettleX application setup..."

# Start MySQL container
echo "Step 1: Starting MySQL container..."
docker-compose up -d mysql

# Wait for database to be ready
echo "Step 2: Waiting for MySQL to be ready..."
sleep 10

# Run migrations
echo "Step 3: Running database migrations..."
./scripts/migrate.sh

# Seed database
echo "Step 4: Seeding database with sample data..."
./scripts/seed.sh

# Start application
echo "Step 5: Starting application container..."
docker-compose up -d app

echo ""
echo "Setup complete! Application is running on http://localhost:8080"
echo "Run 'docker-compose logs -f' to view logs"
echo "Run 'docker-compose down' to stop all services"

