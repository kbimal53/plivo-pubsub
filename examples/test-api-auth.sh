#!/bin/bash
# test-api-auth.sh - Test script for HTTP REST API with authentication

BASE_URL="http://localhost:8080"
API_KEY="${API_KEY:-development-secret-key}"  # Use environment variable or default

echo "Testing PubSub HTTP API with Authentication..."
echo "================================================"

# Test without API key (should fail)
echo "1. Testing health endpoint without API key (should fail)..."
curl -s $BASE_URL/health | jq '.' || echo "Expected failure - no API key"
echo ""

# Test with wrong API key (should fail)
echo "2. Testing health endpoint with wrong API key (should fail)..."
curl -s -H "X-API-Key: wrong-key" $BASE_URL/health | jq '.' || echo "Expected failure - wrong API key"
echo ""

# Test with correct API key
echo "3. Testing health endpoint with correct API key..."
curl -s -H "X-API-Key: $API_KEY" $BASE_URL/health | jq '.' || echo "Health check failed"
echo ""

# Create a topic
echo "4. Creating topic 'secure-orders' with authentication..."
curl -s -H "X-API-Key: $API_KEY" -X POST $BASE_URL/topics \
  -H "Content-Type: application/json" \
  -d '{"name": "secure-orders"}' | jq '.' || echo "Create topic failed"
echo ""

# List topics
echo "5. Listing topics with authentication..."
curl -s -H "X-API-Key: $API_KEY" $BASE_URL/topics | jq '.' || echo "List topics failed"
echo ""

# Try to create topic without authentication (should fail)
echo "6. Trying to create topic without authentication (should fail)..."
curl -s -X POST $BASE_URL/topics \
  -H "Content-Type: application/json" \
  -d '{"name": "unauthorized-topic"}' | jq '.' || echo "Expected failure"
echo ""

# Get statistics
echo "7. Getting statistics with authentication..."
curl -s -H "X-API-Key: $API_KEY" $BASE_URL/stats | jq '.' || echo "Get stats failed"
echo ""

# Delete the topic
echo "8. Deleting topic 'secure-orders' with authentication..."
curl -s -H "X-API-Key: $API_KEY" -X DELETE $BASE_URL/topics/secure-orders | jq '.' || echo "Delete topic failed"
echo ""

# List topics after deletion
echo "9. Listing topics after deletion..."
curl -s -H "X-API-Key: $API_KEY" $BASE_URL/topics | jq '.' || echo "List topics failed"
echo ""

echo "Authentication testing complete!"
