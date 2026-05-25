#!/bin/bash

API_URL="http://localhost:80"

echo "1. Registering User..."
curl -s -X POST $API_URL/auth/auth/register \
     -H "Content-Type: application/json" \
     -d '{"username": "GoDev2026", "password": "password123"}' | jq

echo -e "\n2. Logging in..."
TOKEN=$(curl -s -X POST $API_URL/auth/auth/login \
     -H "Content-Type: application/json" \
     -d '{"username": "GoDev2026", "password": "password123"}' | jq -r '.token')

echo "JWT Received: ${TOKEN:0:20}..."

echo -e "\n3. Accessing Protected Profile..."
curl -s -X GET $API_URL/api/v1/profile \
     -H "Authorization: Bearer $TOKEN" | jq

echo -e "\n4. Attempting access without token (Should fail)..."
curl -s -I -X GET $API_URL/api/v1/profile | grep "HTTP/"

echo "1. Creating Product..."
curl -X POST http://localhost:80/api/v1/products \
     -H "Authorization: Bearer $TOKEN" \
     -d '{"name": "Laptop", "price": 1200}'

echo -e "\n2. Fetching Product (Source should be database)..."
curl -H "Authorization: Bearer $TOKEN" http://localhost:80/api/v1/products/1

echo -e "\n3. Fetching Product Again (Source should be cache)..."
curl -H "Authorization: Bearer $TOKEN" http://localhost:80/api/v1/products/1