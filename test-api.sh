#!/bin/bash

# Test script for Go Microservices API

BASE_URL="http://localhost:8000/api"

echo "=== Testing Go Microservices API ==="
echo ""

# Test Health Check
echo "1. Testing Gateway Health Check..."
curl -s http://localhost:8000/health | jq .
echo ""

# Test User Service (HTTP)
echo "2. Creating a user via HTTP..."
USER_RESPONSE=$(curl -s -X POST $BASE_URL/users \
  -H "Content-Type: application/json" \
  -d '{"name": "John Doe", "email": "john@example.com"}')
echo $USER_RESPONSE | jq .
USER_ID=$(echo $USER_RESPONSE | jq -r '.id')
echo ""

echo "3. Getting all users..."
curl -s $BASE_URL/users | jq .
echo ""

echo "4. Getting user by ID ($USER_ID)..."
curl -s $BASE_URL/users/$USER_ID | jq .
echo ""

# Test Product Service (HTTP)
echo "5. Creating a product via HTTP..."
PRODUCT_RESPONSE=$(curl -s -X POST $BASE_URL/products \
  -H "Content-Type: application/json" \
  -d '{"name": "Laptop", "price": 999.99, "description": "High-performance laptop"}')
echo $PRODUCT_RESPONSE | jq .
PRODUCT_ID=$(echo $PRODUCT_RESPONSE | jq -r '.id')
echo ""

echo "6. Getting all products..."
curl -s $BASE_URL/products | jq .
echo ""

# Test gRPC endpoints via Gateway
echo "7. Getting all users via gRPC..."
curl -s $BASE_URL/grpc/users | jq .
echo ""

echo "8. Creating a user via gRPC..."
GRPC_USER_RESPONSE=$(curl -s -X POST $BASE_URL/grpc/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Jane Doe", "email": "jane@example.com"}')
echo $GRPC_USER_RESPONSE | jq .
echo ""

echo "9. Getting all products via gRPC..."
curl -s $BASE_URL/grpc/products | jq .
echo ""

# Test Order Service
echo "10. Creating an order..."
ORDER_RESPONSE=$(curl -s -X POST $BASE_URL/orders \
  -H "Content-Type: application/json" \
  -d "{\"user_id\": $USER_ID, \"product_id\": $PRODUCT_ID, \"quantity\": 2}")
echo $ORDER_RESPONSE | jq .
echo ""

echo "11. Getting all orders..."
curl -s $BASE_URL/orders | jq .
echo ""

echo "=== Tests Complete ==="

