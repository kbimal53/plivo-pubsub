package domain

import (
	"time"
)

// Message represents a published message
type Message struct {
	ID      string      `json:"id"`
	Payload interface{} `json:"payload"`
}

// ClientMessage represents incoming WebSocket messages from client
type ClientMessage struct {
	Type      string  `json:"type"`
	Topic     string  `json:"topic,omitempty"`
	Message   Message `json:"message,omitempty"`
	ClientID  string  `json:"client_id,omitempty"`
	LastN     int     `json:"last_n,omitempty"`
	RequestID string  `json:"request_id,omitempty"`
}

// ServerMessage represents outgoing WebSocket messages to client
type ServerMessage struct {
	Type      string    `json:"type"`
	RequestID string    `json:"request_id,omitempty"`
	Topic     string    `json:"topic,omitempty"`
	Message   *Message  `json:"message,omitempty"`
	Error     *Error    `json:"error,omitempty"`
	Status    string    `json:"status,omitempty"`
	Msg       string    `json:"msg,omitempty"`
	Timestamp time.Time `json:"ts,omitempty"`
}

// Error represents error information
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error implements the error interface
func (e *Error) Error() string {
	return e.Message
}

// TopicInfo represents topic information for REST API
type TopicInfo struct {
	Name        string `json:"name"`
	Subscribers int    `json:"subscribers"`
}

// HealthResponse represents health check response
type HealthResponse struct {
	UptimeSeconds int `json:"uptime_sec"`
	Topics        int `json:"topics"`
	Subscribers   int `json:"subscribers"`
}

// StatsResponse represents statistics response
type StatsResponse struct {
	Topics map[string]TopicStats `json:"topics"`
}

// TopicStats represents statistics for a topic
type TopicStats struct {
	Messages    int `json:"messages"`
	Subscribers int `json:"subscribers"`
}

// CreateTopicRequest represents topic creation request
type CreateTopicRequest struct {
	Name string `json:"name"`
}

// CreateTopicResponse represents topic creation response
type CreateTopicResponse struct {
	Status string `json:"status"`
	Topic  string `json:"topic"`
}

// DeleteTopicResponse represents topic deletion response
type DeleteTopicResponse struct {
	Status string `json:"status"`
	Topic  string `json:"topic"`
}

// TopicsResponse represents list topics response
type TopicsResponse struct {
	Topics []TopicInfo `json:"topics"`
}

// MessageType constants
const (
	MessageTypeSubscribe   = "subscribe"
	MessageTypeUnsubscribe = "unsubscribe"
	MessageTypePublish     = "publish"
	MessageTypePing        = "ping"
	MessageTypeAck         = "ack"
	MessageTypeEvent       = "event"
	MessageTypeError       = "error"
	MessageTypePong        = "pong"
	MessageTypeInfo        = "info"
)

// Error codes
const (
	ErrorCodeBadRequest     = "BAD_REQUEST"
	ErrorCodeTopicNotFound  = "TOPIC_NOT_FOUND"
	ErrorCodeSlowConsumer   = "SLOW_CONSUMER"
	ErrorCodeUnauthorized   = "UNAUTHORIZED"
	ErrorCodeInternal       = "INTERNAL"
)

// Info message types
const (
	InfoTypePing         = "ping"
	InfoTypeTopicDeleted = "topic_deleted"
)
