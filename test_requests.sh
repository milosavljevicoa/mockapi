#!/usr/bin/env bash

BASE_URL="http://localhost:9000"

echo "=== GET /users ==="
curl -s -X GET "$BASE_URL/users" | jq . 2>/dev/null || true

echo ""
echo "=== GET /users/1 ==="
curl -s -X GET "$BASE_URL/users/1" | jq . 2>/dev/null || true

echo ""
echo "=== POST /users ==="
curl -s -X POST "$BASE_URL/users" \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice", "email": "alice@example.com"}' | jq . 2>/dev/null || true

echo ""
echo "=== POST /orders ==="
curl -s -X POST "$BASE_URL/orders" \
  -H "Content-Type: application/json" \
  -d '{"product": "Widget", "quantity": 3, "price": 9.99}' | jq . 2>/dev/null || true

echo ""
echo "=== GET /health ==="
curl -s -X GET "$BASE_URL/health" | jq . 2>/dev/null || true
