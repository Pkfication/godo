#!/bin/bash

echo "Resetting database state..."

# Stop any running containers
docker-compose down

# Remove the database volume to start fresh
docker volume rm todo_postgres_data 2>/dev/null || true

# Start the database
docker-compose up -d postgres

# Wait for database to be ready
echo "Waiting for database to be ready..."
sleep 10

# Check if database is ready
until docker exec todo-postgres pg_isready -U postgres -d todo_db; do
  echo "Waiting for database..."
  sleep 2
done

echo "Database is ready!"
echo "You can now run: make run"
