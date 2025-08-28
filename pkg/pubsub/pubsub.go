package pubsub

import (
	"context"
	"fmt"
	"plivo-pubsub/internal/domain"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	// DefaultQueueSize is the default size for subscriber queues
	DefaultQueueSize = 100
	// DefaultHistorySize is the default size for message history
	DefaultHistorySize = 100
)

// Subscriber represents a client subscription
type Subscriber struct {
	ID       string
	Topic    string
	Queue    chan *domain.Message
	ClientID string
	Active   bool
	mu       sync.RWMutex
}

// NewSubscriber creates a new subscriber
func NewSubscriber(clientID, topic string, queueSize int) *Subscriber {
	return &Subscriber{
		ID:       uuid.New().String(),
		Topic:    topic,
		Queue:    make(chan *domain.Message, queueSize),
		ClientID: clientID,
		Active:   true,
	}
}

// Send sends a message to the subscriber with backpressure handling
func (s *Subscriber) Send(msg *domain.Message) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	if !s.Active {
		return false, nil
	}
	
	select {
	case s.Queue <- msg:
		return true, nil
	default:
		// Queue is full, handle backpressure
		// Policy: Drop oldest message to make room
		select {
		case <-s.Queue: // Remove oldest
		default:
		}
		select {
		case s.Queue <- msg:
			return true, nil
		default:
			// Still couldn't send - subscriber is slow
			return false, fmt.Errorf("SLOW_CONSUMER")
		}
	}
}

// Close marks the subscriber as inactive and closes the queue
func (s *Subscriber) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.Active {
		s.Active = false
		close(s.Queue)
	}
}

// Topic represents a pub/sub topic
type Topic struct {
	Name        string
	Subscribers map[string]*Subscriber
	History     []*domain.Message
	MessageCount int
	mu          sync.RWMutex
	historySize int
}

// NewTopic creates a new topic
func NewTopic(name string, historySize int) *Topic {
	return &Topic{
		Name:        name,
		Subscribers: make(map[string]*Subscriber),
		History:     make([]*domain.Message, 0, historySize),
		historySize: historySize,
	}
}

// Subscribe adds a subscriber to the topic
func (t *Topic) Subscribe(subscriber *Subscriber, lastN int) []*domain.Message {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	t.Subscribers[subscriber.ID] = subscriber
	
	// Return historical messages if requested
	if lastN > 0 && len(t.History) > 0 {
		start := len(t.History) - lastN
		if start < 0 {
			start = 0
		}
		return t.History[start:]
	}
	
	return nil
}

// Unsubscribe removes a subscriber from the topic
func (t *Topic) Unsubscribe(subscriberID string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	if subscriber, exists := t.Subscribers[subscriberID]; exists {
		subscriber.Close()
		delete(t.Subscribers, subscriberID)
		return true
	}
	return false
}

// Publish publishes a message to all subscribers
func (t *Topic) Publish(msg *domain.Message) {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	// Add to history
	t.History = append(t.History, msg)
	if len(t.History) > t.historySize {
		t.History = t.History[1:]
	}
	
	t.MessageCount++
	
	// Send to all active subscribers
	for _, subscriber := range t.Subscribers {
		go func(sub *Subscriber) {
			if sent, err := sub.Send(msg); !sent && err != nil {
				// Handle slow consumer - could log or disconnect
				// For now, we just log the error
				// In a real implementation, you might want to disconnect the slow subscriber
				_ = err // Could be used to track slow consumers
			}
		}(subscriber)
	}
}

// GetSubscriberCount returns the number of active subscribers
func (t *Topic) GetSubscriberCount() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.Subscribers)
}

// RemoveInactiveSubscribers removes inactive subscribers
func (t *Topic) RemoveInactiveSubscribers() {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	for id, subscriber := range t.Subscribers {
		subscriber.mu.RLock()
		if !subscriber.Active {
			delete(t.Subscribers, id)
		}
		subscriber.mu.RUnlock()
	}
}

// PubSub represents the main pub/sub system
type PubSub struct {
	topics      map[string]*Topic
	mu          sync.RWMutex
	startTime   time.Time
	queueSize   int
	historySize int
}

// NewPubSub creates a new pub/sub system
func NewPubSub() *PubSub {
	return &PubSub{
		topics:      make(map[string]*Topic),
		startTime:   time.Now(),
		queueSize:   DefaultQueueSize,
		historySize: DefaultHistorySize,
	}
}

// CreateTopic creates a new topic
func (ps *PubSub) CreateTopic(name string) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	
	if _, exists := ps.topics[name]; exists {
		return fmt.Errorf("topic %s already exists", name)
	}
	
	ps.topics[name] = NewTopic(name, ps.historySize)
	return nil
}

// DeleteTopic deletes a topic and disconnects all subscribers
func (ps *PubSub) DeleteTopic(name string) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	
	topic, exists := ps.topics[name]
	if !exists {
		return fmt.Errorf("topic %s not found", name)
	}
	
	// Close all subscribers
	for _, subscriber := range topic.Subscribers {
		subscriber.Close()
	}
	
	delete(ps.topics, name)
	return nil
}

// Subscribe subscribes a client to a topic
func (ps *PubSub) Subscribe(clientID, topicName string, lastN int) (*Subscriber, []*domain.Message, error) {
	ps.mu.RLock()
	topic, exists := ps.topics[topicName]
	
	// Debug logging to understand the issue
	fmt.Printf("DEBUG: Subscribe request - clientID: %s, topicName: '%s', exists: %v\n", clientID, topicName, exists)
	fmt.Printf("DEBUG: Available topics: %v\n", func() []string {
		var names []string
		for name := range ps.topics {
			names = append(names, fmt.Sprintf("'%s'", name))
		}
		return names
	}())
	
	ps.mu.RUnlock()
	
	if !exists {
		return nil, nil, fmt.Errorf("topic %s not found", topicName)
	}
	
	subscriber := NewSubscriber(clientID, topicName, ps.queueSize)
	history := topic.Subscribe(subscriber, lastN)
	
	return subscriber, history, nil
}

// Unsubscribe unsubscribes a client from a topic
func (ps *PubSub) Unsubscribe(topicName, subscriberID string) error {
	ps.mu.RLock()
	topic, exists := ps.topics[topicName]
	ps.mu.RUnlock()
	
	if !exists {
		return fmt.Errorf("topic %s not found", topicName)
	}
	
	if !topic.Unsubscribe(subscriberID) {
		return fmt.Errorf("subscriber not found")
	}
	
	return nil
}

// Publish publishes a message to a topic
func (ps *PubSub) Publish(topicName string, msg *domain.Message) error {
	ps.mu.RLock()
	topic, exists := ps.topics[topicName]
	ps.mu.RUnlock()
	
	if !exists {
		return fmt.Errorf("topic %s not found", topicName)
	}
	
	topic.Publish(msg)
	return nil
}

// GetTopics returns all topics with their subscriber counts
func (ps *PubSub) GetTopics() []domain.TopicInfo {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	
	topics := make([]domain.TopicInfo, 0, len(ps.topics))
	for name, topic := range ps.topics {
		topics = append(topics, domain.TopicInfo{
			Name:        name,
			Subscribers: topic.GetSubscriberCount(),
		})
	}
	
	return topics
}

// GetHealth returns health information
func (ps *PubSub) GetHealth() domain.HealthResponse {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	
	totalSubscribers := 0
	for _, topic := range ps.topics {
		totalSubscribers += topic.GetSubscriberCount()
	}
	
	return domain.HealthResponse{
		UptimeSeconds: int(time.Since(ps.startTime).Seconds()),
		Topics:        len(ps.topics),
		Subscribers:   totalSubscribers,
	}
}

// GetStats returns statistics for all topics
func (ps *PubSub) GetStats() domain.StatsResponse {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	
	stats := make(map[string]domain.TopicStats)
	for name, topic := range ps.topics {
		stats[name] = domain.TopicStats{
			Messages:    topic.MessageCount,
			Subscribers: topic.GetSubscriberCount(),
		}
	}
	
	return domain.StatsResponse{
		Topics: stats,
	}
}

// Cleanup removes inactive subscribers from all topics
func (ps *PubSub) Cleanup(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ps.mu.RLock()
			for _, topic := range ps.topics {
				topic.RemoveInactiveSubscribers()
			}
			ps.mu.RUnlock()
		}
	}
}

// Shutdown gracefully shuts down the pub/sub system
func (ps *PubSub) Shutdown() {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	
	for _, topic := range ps.topics {
		for _, subscriber := range topic.Subscribers {
			subscriber.Close()
		}
	}
}
