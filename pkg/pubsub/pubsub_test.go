package pubsub

import (
	"plivo-pubsub/internal/domain"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPubSubCreateTopic(t *testing.T) {
	ps := NewPubSub()

	// Test creating a new topic
	err := ps.CreateTopic("test-topic")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Test creating duplicate topic
	err = ps.CreateTopic("test-topic")
	if err == nil {
		t.Fatalf("Expected error for duplicate topic")
	}
}

func TestPubSubSubscribeAndPublish(t *testing.T) {
	ps := NewPubSub()

	// Create topic
	err := ps.CreateTopic("test-topic")
	if err != nil {
		t.Fatalf("Failed to create topic: %v", err)
	}

	// Subscribe to topic
	subscriber, history, err := ps.Subscribe("client1", "test-topic", 0)
	if err != nil {
		t.Fatalf("Failed to subscribe: %v", err)
	}

	if len(history) != 0 {
		t.Fatalf("Expected no history, got %d messages", len(history))
	}

	// Publish a message
	msg := &domain.Message{
		ID:      uuid.New().String(),
		Payload: map[string]interface{}{"test": "data"},
	}

	err = ps.Publish("test-topic", msg)
	if err != nil {
		t.Fatalf("Failed to publish: %v", err)
	}

	// Check if message is received
	select {
	case receivedMsg := <-subscriber.Queue:
		if receivedMsg.ID != msg.ID {
			t.Fatalf("Expected message ID %s, got %s", msg.ID, receivedMsg.ID)
		}
	case <-time.After(1 * time.Second):
		t.Fatalf("Message not received within timeout")
	}
}

func TestPubSubUnsubscribe(t *testing.T) {
	ps := NewPubSub()

	// Create topic and subscribe
	err := ps.CreateTopic("test-topic")
	if err != nil {
		t.Fatalf("Failed to create topic: %v", err)
	}

	subscriber, _, err := ps.Subscribe("client1", "test-topic", 0)
	if err != nil {
		t.Fatalf("Failed to subscribe: %v", err)
	}

	// Unsubscribe
	err = ps.Unsubscribe("test-topic", subscriber.ID)
	if err != nil {
		t.Fatalf("Failed to unsubscribe: %v", err)
	}

	// Publish a message - should not be received
	msg := &domain.Message{
		ID:      uuid.New().String(),
		Payload: map[string]interface{}{"test": "data"},
	}

	err = ps.Publish("test-topic", msg)
	if err != nil {
		t.Fatalf("Failed to publish: %v", err)
	}

	// Check that message is not received (with timeout)
	select {
	case <-subscriber.Queue:
		// Channel might be closed, check if subscriber is still active
		subscriber.mu.RLock()
		active := subscriber.Active
		subscriber.mu.RUnlock()
		if active {
			t.Fatalf("Message received after unsubscribe")
		}
		// If not active, this is expected behavior (channel closed)
	case <-time.After(100 * time.Millisecond):
		// Expected - no message should be received
	}
}

func TestPubSubDeleteTopic(t *testing.T) {
	ps := NewPubSub()

	// Create topic
	err := ps.CreateTopic("test-topic")
	if err != nil {
		t.Fatalf("Failed to create topic: %v", err)
	}

	// Delete topic
	err = ps.DeleteTopic("test-topic")
	if err != nil {
		t.Fatalf("Failed to delete topic: %v", err)
	}

	// Try to subscribe to deleted topic
	_, _, err = ps.Subscribe("client1", "test-topic", 0)
	if err == nil {
		t.Fatalf("Expected error subscribing to deleted topic")
	}
}

func TestPubSubMessageHistory(t *testing.T) {
	ps := NewPubSub()

	// Create topic
	err := ps.CreateTopic("test-topic")
	if err != nil {
		t.Fatalf("Failed to create topic: %v", err)
	}

	// Publish some messages
	for i := 0; i < 5; i++ {
		msg := &domain.Message{
			ID:      uuid.New().String(),
			Payload: map[string]interface{}{"index": i},
		}
		err = ps.Publish("test-topic", msg)
		if err != nil {
			t.Fatalf("Failed to publish message %d: %v", i, err)
		}
	}

	// Subscribe with history
	_, history, err := ps.Subscribe("client1", "test-topic", 3)
	if err != nil {
		t.Fatalf("Failed to subscribe: %v", err)
	}

	if len(history) != 3 {
		t.Fatalf("Expected 3 historical messages, got %d", len(history))
	}

	// Check the messages are the last 3
	for i, msg := range history {
		payload, ok := msg.Payload.(map[string]interface{})
		if !ok {
			t.Fatalf("Invalid payload type")
		}
		expectedIndex := i + 2 // Should be messages 2, 3, 4
		
		var actualIndex int
		switch v := payload["index"].(type) {
		case int:
			actualIndex = v
		case float64:
			actualIndex = int(v)
		default:
			t.Fatalf("Unexpected index type: %T", v)
		}
		
		if actualIndex != expectedIndex {
			t.Fatalf("Expected index %d, got %d", expectedIndex, actualIndex)
		}
	}
}

func TestTopicStats(t *testing.T) {
	ps := NewPubSub()

	// Create topic
	err := ps.CreateTopic("test-topic")
	if err != nil {
		t.Fatalf("Failed to create topic: %v", err)
	}

	// Subscribe
	_, _, err = ps.Subscribe("client1", "test-topic", 0)
	if err != nil {
		t.Fatalf("Failed to subscribe: %v", err)
	}

	// Publish messages
	for i := 0; i < 3; i++ {
		msg := &domain.Message{
			ID:      uuid.New().String(),
			Payload: map[string]interface{}{"index": i},
		}
		err = ps.Publish("test-topic", msg)
		if err != nil {
			t.Fatalf("Failed to publish message %d: %v", i, err)
		}
	}

	// Check stats
	stats := ps.GetStats()
	topicStats, exists := stats.Topics["test-topic"]
	if !exists {
		t.Fatalf("Topic stats not found")
	}

	if topicStats.Messages != 3 {
		t.Fatalf("Expected 3 messages, got %d", topicStats.Messages)
	}

	if topicStats.Subscribers != 1 {
		t.Fatalf("Expected 1 subscriber, got %d", topicStats.Subscribers)
	}
}
