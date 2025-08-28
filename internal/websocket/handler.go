package websocket

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"plivo-pubsub/internal/domain"
	"plivo-pubsub/internal/middleware"
	"plivo-pubsub/pkg/pubsub"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow connections from any origin
	},
}

// Client represents a WebSocket client
type Client struct {
	ID         string
	Conn       *websocket.Conn
	Send       chan *domain.ServerMessage
	PubSub     *pubsub.PubSub
	Subscribers map[string]*pubsub.Subscriber // subscriberID -> Subscriber
	mu         sync.RWMutex
	ctx        context.Context
	cancel     context.CancelFunc
}

// NewClient creates a new WebSocket client
func NewClient(conn *websocket.Conn, ps *pubsub.PubSub) *Client {
	ctx, cancel := context.WithCancel(context.Background())
	return &Client{
		ID:          uuid.New().String(),
		Conn:        conn,
		Send:        make(chan *domain.ServerMessage, 256),
		PubSub:      ps,
		Subscribers: make(map[string]*pubsub.Subscriber),
		ctx:         ctx,
		cancel:      cancel,
	}
}

// Start starts the client goroutines
func (c *Client) Start() {
	go c.writePump()
	go c.readPump()
	go c.handleSubscriptions()
}

// Close closes the client connection and cleans up
func (c *Client) Close() {
	c.cancel()
	
	c.mu.Lock()
	defer c.mu.Unlock()
	
	// Unsubscribe from all topics
	for _, subscriber := range c.Subscribers {
		c.PubSub.Unsubscribe(subscriber.Topic, subscriber.ID)
	}
	
	// Close send channel only if it's not already closed
	select {
	case <-c.Send:
		// Channel is already closed
	default:
		close(c.Send)
	}
	
	c.Conn.Close()
}

// readPump handles incoming messages from the client
func (c *Client) readPump() {
	defer c.Close()
	
	c.Conn.SetReadLimit(512)
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})
	
	for {
		select {
		case <-c.ctx.Done():
			return
		default:
			_, message, err := c.Conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					log.Printf("WebSocket error: %v", err)
				}
				return
			}
			
			c.handleMessage(message)
		}
	}
}

// writePump handles outgoing messages to the client
func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-c.ctx.Done():
			return
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			
			if err := c.Conn.WriteJSON(message); err != nil {
				log.Printf("WriteJSON error: %v", err)
				return
			}
			
		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleSubscriptions handles messages from subscribed topics
func (c *Client) handleSubscriptions() {
	for {
		select {
		case <-c.ctx.Done():
			return
		default:
			c.mu.RLock()
			for _, subscriber := range c.Subscribers {
				select {
				case msg, ok := <-subscriber.Queue:
					if !ok {
						continue
					}
					
					serverMsg := &domain.ServerMessage{
						Type:      domain.MessageTypeEvent,
						Topic:     subscriber.Topic,
						Message:   msg,
						Timestamp: time.Now(),
					}
					
					select {
					case c.Send <- serverMsg:
					default:
						// Client send buffer is full, skip this message
						log.Printf("Client %s send buffer full, dropping message", c.ID)
					}
				default:
					// No messages available
				}
			}
			c.mu.RUnlock()
			
			// Small delay to prevent busy waiting
			time.Sleep(10 * time.Millisecond)
		}
	}
}

// handleMessage processes incoming client messages
func (c *Client) handleMessage(data []byte) {
	var clientMsg domain.ClientMessage
	if err := json.Unmarshal(data, &clientMsg); err != nil {
		c.sendError(clientMsg.RequestID, domain.ErrorCodeBadRequest, "Invalid JSON")
		return
	}
	
	switch clientMsg.Type {
	case domain.MessageTypeSubscribe:
		c.handleSubscribe(clientMsg)
	case domain.MessageTypeUnsubscribe:
		c.handleUnsubscribe(clientMsg)
	case domain.MessageTypePublish:
		c.handlePublish(clientMsg)
	case domain.MessageTypePing:
		c.handlePing(clientMsg)
	default:
		c.sendError(clientMsg.RequestID, domain.ErrorCodeBadRequest, "Unknown message type")
	}
}

// handleSubscribe handles subscription requests
func (c *Client) handleSubscribe(msg domain.ClientMessage) {
	if msg.Topic == "" || msg.ClientID == "" {
		c.sendError(msg.RequestID, domain.ErrorCodeBadRequest, "topic and client_id are required")
		return
	}
	
	subscriber, history, err := c.PubSub.Subscribe(msg.ClientID, msg.Topic, msg.LastN)
	if err != nil {
		c.sendError(msg.RequestID, domain.ErrorCodeTopicNotFound, err.Error())
		return
	}
	
	c.mu.Lock()
	c.Subscribers[subscriber.ID] = subscriber
	c.mu.Unlock()
	
	// Send acknowledgment
	c.sendAck(msg.RequestID, msg.Topic, "ok")
	
	// Send historical messages if any
	for _, histMsg := range history {
		serverMsg := &domain.ServerMessage{
			Type:      domain.MessageTypeEvent,
			Topic:     msg.Topic,
			Message:   histMsg,
			Timestamp: time.Now(),
		}
		select {
		case c.Send <- serverMsg:
		default:
			log.Printf("Client %s send buffer full, dropping historical message", c.ID)
		}
	}
}

// handleUnsubscribe handles unsubscription requests
func (c *Client) handleUnsubscribe(msg domain.ClientMessage) {
	if msg.Topic == "" || msg.ClientID == "" {
		c.sendError(msg.RequestID, domain.ErrorCodeBadRequest, "topic and client_id are required")
		return
	}
	
	c.mu.Lock()
	var subscriberID string
	for id, subscriber := range c.Subscribers {
		if subscriber.Topic == msg.Topic && subscriber.ClientID == msg.ClientID {
			subscriberID = id
			break
		}
	}
	
	if subscriberID != "" {
		delete(c.Subscribers, subscriberID)
	}
	c.mu.Unlock()
	
	if subscriberID == "" {
		c.sendError(msg.RequestID, domain.ErrorCodeBadRequest, "subscription not found")
		return
	}
	
	if err := c.PubSub.Unsubscribe(msg.Topic, subscriberID); err != nil {
		c.sendError(msg.RequestID, domain.ErrorCodeInternal, err.Error())
		return
	}
	
	c.sendAck(msg.RequestID, msg.Topic, "ok")
}

// handlePublish handles publish requests
func (c *Client) handlePublish(msg domain.ClientMessage) {
	if msg.Topic == "" {
		c.sendError(msg.RequestID, domain.ErrorCodeBadRequest, "topic is required")
		return
	}
	
	if msg.Message.ID == "" {
		c.sendError(msg.RequestID, domain.ErrorCodeBadRequest, "message.id is required")
		return
	}
	
	// Validate UUID format
	if _, err := uuid.Parse(msg.Message.ID); err != nil {
		c.sendError(msg.RequestID, domain.ErrorCodeBadRequest, "message.id must be a valid UUID")
		return
	}
	
	if err := c.PubSub.Publish(msg.Topic, &msg.Message); err != nil {
		c.sendError(msg.RequestID, domain.ErrorCodeTopicNotFound, err.Error())
		return
	}
	
	c.sendAck(msg.RequestID, msg.Topic, "ok")
}

// handlePing handles ping requests
func (c *Client) handlePing(msg domain.ClientMessage) {
	serverMsg := &domain.ServerMessage{
		Type:      domain.MessageTypePong,
		RequestID: msg.RequestID,
		Timestamp: time.Now(),
	}
	
	select {
	case c.Send <- serverMsg:
	default:
		log.Printf("Client %s send buffer full, dropping pong", c.ID)
	}
}

// sendAck sends an acknowledgment message
func (c *Client) sendAck(requestID, topic, status string) {
	serverMsg := &domain.ServerMessage{
		Type:      domain.MessageTypeAck,
		RequestID: requestID,
		Topic:     topic,
		Status:    status,
		Timestamp: time.Now(),
	}
	
	select {
	case c.Send <- serverMsg:
	default:
		log.Printf("Client %s send buffer full, dropping ack", c.ID)
	}
}

// sendError sends an error message
func (c *Client) sendError(requestID, code, message string) {
	serverMsg := &domain.ServerMessage{
		Type:      domain.MessageTypeError,
		RequestID: requestID,
		Error: &domain.Error{
			Code:    code,
			Message: message,
		},
		Timestamp: time.Now(),
	}
	
	select {
	case c.Send <- serverMsg:
	default:
		log.Printf("Client %s send buffer full, dropping error", c.ID)
	}
}

// Hub manages WebSocket connections
type Hub struct {
	clients    map[*Client]bool
	pubsub     *pubsub.PubSub
	authConfig *middleware.AuthConfig
	register   chan *Client
	unregister chan *Client
	mu         sync.RWMutex
}

// NewHub creates a new WebSocket hub
func NewHub(ps *pubsub.PubSub, authConfig *middleware.AuthConfig) *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		pubsub:     ps,
		authConfig: authConfig,
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// Run starts the hub
func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Printf("Client %s connected", client.ID)
			
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				client.Close()
			}
			h.mu.Unlock()
			log.Printf("Client %s disconnected", client.ID)
		}
	}
}

// HandleWebSocket handles WebSocket upgrade and client management
func (h *Hub) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	// Validate authentication if enabled
	if err := h.authConfig.ValidateWebSocketAuth(r); err != nil {
		http.Error(w, err.(*domain.Error).Message, http.StatusUnauthorized)
		return
	}
	
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	
	client := NewClient(conn, h.pubsub)
	h.register <- client
	
	client.Start()
	
	// Wait for client to close
	<-client.ctx.Done()
	h.unregister <- client
}
