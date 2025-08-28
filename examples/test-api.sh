#!/bin/bash
# test-api.sh - Test script for HTTP REST API

BASE_URL="http://localhost:8080"

echo "Testing PubSub HTTP API..."
echo "=========================="

# Test health endpoint
echo "1. Testing health endpoint..."
curl -s $BASE_URL/health | jq '.' || echo "Health check failed"
echo ""

# Create a topic
echo "2. Creating topic 'orders'..."
curl -s -X POST $BASE_URL/topics \
  -H "Content-Type: application/json" \
  -d '{"name": "orders"}' | jq '.' || echo "Create topic failed"
echo ""

# List topics
echo "3. Listing topics..."
curl -s $BASE_URL/topics | jq '.' || echo "List topics failed"
echo ""

# Create another topic
echo "4. Creating topic 'notifications'..."
curl -s -X POST $BASE_URL/topics \
  -H "Content-Type: application/json" \
  -d '{"name": "notifications"}' | jq '.' || echo "Create topic failed"
echo ""

# List topics again
echo "5. Listing topics after creation..."
curl -s $BASE_URL/topics | jq '.' || echo "List topics failed"
echo ""

# Get statistics
echo "6. Getting statistics..."
curl -s $BASE_URL/stats | jq '.' || echo "Get stats failed"
echo ""

# Try to create duplicate topic (should fail)
echo "7. Testing duplicate topic creation (should fail)..."
curl -s -X POST $BASE_URL/topics \
  -H "Content-Type: application/json" \
  -d '{"name": "orders"}' | jq '.' || echo "Expected failure"
echo ""

# Delete a topic
echo "8. Deleting topic 'notifications'..."
curl -s -X DELETE $BASE_URL/topics/notifications | jq '.' || echo "Delete topic failed"
echo ""

# List topics after deletion
echo "9. Listing topics after deletion..."
curl -s $BASE_URL/topics | jq '.' || echo "List topics failed"
echo ""

# Try to delete non-existent topic (should fail)
echo "10. Testing delete non-existent topic (should fail)..."
curl -s -X DELETE $BASE_URL/topics/nonexistent | jq '.' || echo "Expected failure"
echo ""

echo "API testing complete!"
