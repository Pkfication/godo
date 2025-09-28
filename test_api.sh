#!/bin/bash

# Test script for Todo API
# Make sure the API is running before executing this script

API_URL="http://localhost:8080"
API_BASE="$API_URL/api/v1"

echo "Testing Todo API..."
echo "=================="

# Test health endpoint
echo "1. Testing health endpoint..."
curl -s "$API_URL/health" | jq .
echo ""

# Test creating a todo
echo "2. Creating a new todo..."
CREATE_RESPONSE=$(curl -s -X POST "$API_BASE/todos" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learn Go",
    "description": "Study Go programming language and build APIs"
  }')
echo "$CREATE_RESPONSE" | jq .

# Extract todo ID from response
TODO_ID=$(echo "$CREATE_RESPONSE" | jq -r '.id')
echo "Created todo with ID: $TODO_ID"
echo ""

# Test getting all todos
echo "3. Getting all todos..."
curl -s "$API_BASE/todos" | jq .
echo ""

# Test getting specific todo
echo "4. Getting specific todo..."
curl -s "$API_BASE/todos/$TODO_ID" | jq .
echo ""

# Test updating todo
echo "5. Updating todo..."
curl -s -X PUT "$API_BASE/todos/$TODO_ID" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learn Go - Advanced",
    "is_done": true
  }' | jq .
echo ""

# Test getting updated todo
echo "6. Getting updated todo..."
curl -s "$API_BASE/todos/$TODO_ID" | jq .
echo ""

# Test creating another todo
echo "7. Creating another todo..."
curl -s -X POST "$API_BASE/todos" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Build REST API",
    "description": "Create a production-grade REST API with Go"
  }' | jq .
echo ""

# Test getting all todos again
echo "8. Getting all todos (should have 2)..."
curl -s "$API_BASE/todos" | jq .
echo ""

# Test deleting todo
echo "9. Deleting first todo..."
curl -s -X DELETE "$API_BASE/todos/$TODO_ID"
echo "Todo deleted (status should be 204)"
echo ""

# Test getting all todos after deletion
echo "10. Getting all todos (should have 1)..."
curl -s "$API_BASE/todos" | jq .
echo ""

echo "API testing completed!"
