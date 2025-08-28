# Plivo PubSub System

A simplified in-memory Pub/Sub system built in Go with WebSocket and HTTP REST API support.

## Features

- **WebSocket Endpoint** (`/ws`): Real-time publish/subscribe operations
- **HTTP REST API**: Topic management and system observability
- **In-Memory Storage**: No external dependencies (Redis, Kafka, etc.)
- **Concurrency Safe**: Thread-safe operations for multiple publishers/subscribers
- **Message History**: Replay last N messages for new subscribers
- **Backpressure Handling**: Bounded queues with configurable overflow policies
- **Health Monitoring**: Health checks and statistics endpoints
- **Graceful Shutdown**: Clean resource cleanup
- **Authentication**: Optional X-API-Key authentication for REST/WebSocket endpoints

## Architecture

### Core Components

1. **PubSub Engine** (`pkg/pubsub`): Core pub/sub functionality with topics and subscribers
2. **WebSocket Handler** (`internal/websocket`): Real-time client communication
3. **HTTP Handler** (`internal/http`): REST API for management operations
4. **Domain Types** (`internal/domain`): Message structures and constants

### Design Decisions

- **Backpressure Policy**: Drop oldest messages when subscriber queues overflow (with SLOW_CONSUMER error tracking)
- **Message History**: Ring buffer of last 100 messages per topic (configurable)
- **Queue Size**: 100 message buffer per subscriber (configurable)
- **Concurrency**: Read-write mutexes for safe concurrent access
- **Error Handling**: Comprehensive error codes and graceful degradation
- **Authentication**: Optional X-API-Key authentication (disabled by default)

## Quick Start

### Option 1: Docker (Recommended)

```bash
# Build and run with Docker
docker build -t plivo-pubsub .
docker run -p 8080:8080 plivo-pubsub
```

### Option 2: Native Go

```bash
# Install dependencies
go mod tidy

# Run the server (no authentication)
go run cmd/server/main.go

# Run with authentication enabled
go run cmd/server/main.go -api-key "your-secret-key"

# Or build and run
go build -o pubsub-server cmd/server/main.go
./pubsub-server
./pubsub-server -api-key "your-secret-key"
```

The server will start on `http://localhost:8080` with WebSocket endpoint at `ws://localhost:8080/ws`.

## API Reference

### WebSocket Protocol (`/ws`)

#### Client → Server Messages

**Subscribe to Topic:**
```json
{
  "type": "subscribe",
  "topic": "orders",
  "client_id": "client1",
  "last_n": 5,
  "request_id": "req-123"
}
```

**Publish Message:**
```json
{
  "type": "publish",
  "topic": "orders",
  "message": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "payload": {
      "order_id": "ORD-123",
      "amount": "99.5",
      "currency": "USD"
    }
  },
  "request_id": "req-124"
}
```

**Unsubscribe:**
```json
{
  "type": "unsubscribe",
  "topic": "orders",
  "client_id": "client1",
  "request_id": "req-125"
}
```

**Ping:**
```json
{
  "type": "ping",
  "request_id": "req-126"
}
```

#### Server → Client Messages

**Event (Published Message):**
```json
{
  "type": "event",
  "topic": "orders",
  "message": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "payload": {
      "order_id": "ORD-123",
      "amount": 99.5,
      "currency": "USD"
    }
  },
  "ts": "2025-08-28T10:01:00Z"
}
```

**Acknowledgment:**
```json
{
  "type": "ack",
  "request_id": "req-123",
  "topic": "orders",
  "status": "ok",
  "ts": "2025-08-28T10:00:00Z"
}
```

**Error:**
```json
{
  "type": "error",
  "request_id": "req-123",
  "error": {
    "code": "TOPIC_NOT_FOUND",
    "message": "topic orders not found"
  },
  "ts": "2025-08-28T10:02:00Z"
}
```

### HTTP REST API

#### Topic Management

**Create Topic:**
```bash
POST /topics
Content-Type: application/json
X-API-Key: your-secret-key  # if authentication enabled

{
  "name": "orders"
}

# Response: 201 Created
{
  "status": "created",
  "topic": "orders"
}
```

**Delete Topic:**
```bash
DELETE /topics/orders

# Response: 200 OK
{
  "status": "deleted",
  "topic": "orders"
}
```

**List Topics:**
```bash
GET /topics

# Response: 200 OK
{
  "topics": [
    {
      "name": "orders",
      "subscribers": 3
    }
  ]
}
```

#### Monitoring

**Health Check:**
```bash
GET /health

# Response: 200 OK
{
  "uptime_sec": 123,
  "topics": 2,
  "subscribers": 4
}
```

**Statistics:**
```bash
GET /stats

# Response: 200 OK
{
  "topics": {
    "orders": {
      "messages": 42,
      "subscribers": 3
    }
  }
}
```

## Error Codes

- `BAD_REQUEST`: Invalid message format or missing required fields
- `TOPIC_NOT_FOUND`: Publish/subscribe to non-existent topic
- `SLOW_CONSUMER`: Subscriber queue overflow (backpressure)
- `UNAUTHORIZED`: Invalid/missing authentication (if implemented)
- `INTERNAL`: Unexpected server error

## Testing

### Manual Testing with WebSocket

You can use any WebSocket client (e.g., `wscat`, browser dev tools, or Postman) to test:

```bash
# Install wscat if needed
npm install -g wscat

# Connect to WebSocket
wscat -c ws://localhost:8080/ws

# Send messages (copy-paste JSON examples above)
```

### HTTP API Testing

```bash
# Create a topic (with authentication)
curl -H "X-API-Key: your-secret-key" -X POST http://localhost:8080/topics \
  -H "Content-Type: application/json" \
  -d '{"name": "test-topic"}'

# Create a topic (without authentication - only if auth disabled)
curl -X POST http://localhost:8080/topics \
  -H "Content-Type: application/json" \
  -d '{"name": "test-topic"}'

# List topics
curl -H "X-API-Key: your-secret-key" http://localhost:8080/topics

# Check health
curl -H "X-API-Key: your-secret-key" http://localhost:8080/health

# Get statistics
curl -H "X-API-Key: your-secret-key" http://localhost:8080/stats

# Delete topic
curl -H "X-API-Key: your-secret-key" -X DELETE http://localhost:8080/topics/test-topic
```

## Configuration

The server accepts the following command-line flags:

- `-addr`: Server address (default: `:8080`)
- `-ws-path`: WebSocket endpoint path (default: `/ws`)
- `-api-key`: API key for authentication (optional, disables auth if empty)

Example:
```bash
# Without authentication
./pubsub-server -addr :9000 -ws-path /websocket

# With authentication
./pubsub-server -addr :9000 -api-key "super-secret-key"
```

## Stretch Goals Implementation

All optional stretch goals from the assignment have been implemented:

### ✅ **Backpressure Handling**
- **Bounded queues**: 100 messages per subscriber (configurable)
- **Overflow policy**: Drop oldest messages to make room for new ones
- **SLOW_CONSUMER tracking**: Errors are tracked when subscribers can't keep up
- **Documentation**: Policy clearly documented in code and README

### ✅ **Graceful Shutdown**
- **Signal handling**: Responds to SIGINT/SIGTERM
- **Stop new operations**: HTTP server stops accepting new connections
- **Best-effort flush**: 30-second timeout for cleanup
- **Clean socket closure**: All WebSocket connections closed properly

### ✅ **Message Replay (Ring Buffer)**
- **Ring buffer**: Last 100 messages stored per topic (configurable)
- **last_n support**: Subscribers can request historical messages
- **Efficient storage**: Circular buffer implementation

### ✅ **Basic Authentication**
- **X-API-Key**: Support for both REST and WebSocket endpoints
- **Optional**: Can be enabled/disabled via command line flag
- **Secure**: Proper error responses for unauthorized access
- **CORS ready**: Headers configured for browser compatibility

## Production Considerations

1. **Message Persistence**: Currently in-memory only, messages are lost on restart
2. **Rate Limiting**: No rate limiting (can be added via middleware)
3. **Monitoring**: Basic health/stats endpoints (can be extended with metrics)
4. **Clustering**: Single instance only (no distributed setup)
5. **Authentication**: Basic API key authentication (consider JWT for production)

## Development

### Project Structure

```
├── cmd/server/          # Main application entry point
├── internal/
│   ├── domain/         # Domain types and constants
│   ├── websocket/      # WebSocket handling
│   └── http/           # HTTP REST API handlers
├── pkg/pubsub/         # Core pub/sub logic
├── Dockerfile          # Container build instructions
├── go.mod              # Go module definition
└── README.md           # This file
```

### Building

```bash
# Download dependencies
go mod tidy

# Run tests
go test ./...

# Build for current platform
go build -o pubsub-server cmd/server/main.go

# Build for Linux (Docker)
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o pubsub-server cmd/server/main.go
```

## License

MIT License - see LICENSE file for details.
