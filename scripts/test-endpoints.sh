#!/bin/bash
# Test script for local endpoints

BASE_URL=${BASE_URL:-"http://localhost:8080"}

echo "Testing mock server endpoints at $BASE_URL"
echo ""

test_endpoint() {
    local method=$1
    local path=$2
    local description=$3
    
    echo "Testing: $method $path - $description"
    
    if [ "$method" = "GET" ]; then
        response=$(curl -s -w "\nHTTP_CODE:%{http_code}" "$BASE_URL$path")
    elif [ "$method" = "POST" ]; then
        response=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X POST "$BASE_URL$path" \
            -H "Content-Type: application/json")
    elif [ "$method" = "PUT" ]; then
        response=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X PUT "$BASE_URL$path" \
            -H "Content-Type: application/json")
    elif [ "$method" = "DELETE" ]; then
        response=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X DELETE "$BASE_URL$path")
    fi
    
    http_code=$(echo "$response" | grep "HTTP_CODE" | cut -d: -f2)
    body=$(echo "$response" | sed '/HTTP_CODE/d')
    
    if [ "$http_code" -ge 200 ] && [ "$http_code" -lt 300 ]; then
        echo "  ✓ Success ($http_code)"
        echo "$body" | jq . 2>/dev/null || echo "$body"
    else
        echo "  ✗ Failed ($http_code)"
        echo "$body"
    fi
    echo ""
}

# Test endpoints
test_endpoint "GET" "/api/health" "Health check"
test_endpoint "GET" "/api/users" "Get users"
test_endpoint "POST" "/api/users" "Create user"
test_endpoint "PUT" "/api/users/123" "Update user"
test_endpoint "DELETE" "/api/users/123" "Delete user"
test_endpoint "GET" "/api/error" "Error endpoint"

echo "Testing complete!"
