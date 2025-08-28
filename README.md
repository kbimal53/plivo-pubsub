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

### Prerequisites

- **Go 1.21+** (for native development)
- **Docker** (for containerized deployment)
- **curl** and **jq** (for testing HTTP API)

### Option 1: Docker (Recommended)

```bash
# Clone the repository
git clone https://github.com/kbimal53/plivo-pubsub.git
cd plivo-pubsub

# Build and run with Docker
docker build -t plivo-pubsub .
docker run -p 8080:8080 plivo-pubsub
```

**Or using docker-compose:**
```bash
docker-compose up --build
```

### Option 2: Native Go

```bash
# Clone the repository
git clone https://github.com/kbimal53/plivo-pubsub.git
cd plivo-pubsub

# Install dependencies
go mod tidy

# Build the server
go build -o build/pubsub-server cmd/server/main.go

# Run without authentication
./build/pubsub-server

# Run with authentication enabled
./build/pubsub-server -api-key "your-secret-key"

# Run with custom configuration
./build/pubsub-server -addr :9000 -ws-path /websocket -api-key "secret"
```

**Or run directly without building:**
```bash
# Without authentication
go run cmd/server/main.go

# With authentication
go run cmd/server/main.go -api-key "your-secret-key"
```

### Running the Server

**Using Makefile (Recommended):**
```bash
# Default: Run with authentication using default API key
make run

# Run without authentication
make run-no-auth

# Run with authentication using default key (same as 'make run')
make run-auth

# Run with custom API key
make run-custom API_KEY=your-secret-key

# Development mode (port 9000, with auth)
make run-dev

# Background execution with authentication
make run-background-auth

# Check server status
make status

# Stop background server
make stop
```

The server will start on `http://localhost:8080` with WebSocket endpoint at `ws://localhost:8080/ws`.

## Testing the Implementation

### Quick Test

Once the server is running, test it quickly:

```bash
# Test health endpoint (without authentication)
curl http://localhost:8080/health

# Test health endpoint (with authentication)
curl -H "X-API-Key: your-secret-key" http://localhost:8080/health
```

### Comprehensive Testing

**1. Using Makefile (Recommended):**
```bash
# Quick test - automatically starts server, tests, and stops
make test-quick

# Complete demo with output
make demo

# Manual testing
make run-background-auth  # Start server in background
make test-api-auth        # Test API
make status              # Check server status
make stop                # Stop server
```

**2. Test HTTP API:**
```bash
# Without authentication (run server without -api-key flag)
./examples/test-api.sh

# With authentication (run server with -api-key flag)
./examples/test-api-auth.sh
```

**3. Test WebSocket:**
- Open `examples/websocket-test.html` in your browser
- Connect to `ws://localhost:8080/ws`
- Add `X-API-Key` header if authentication is enabled

**3. Manual API Testing:**
```bash
# Create a topic (adjust header for authentication)
curl -X POST http://localhost:8080/topics \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-secret-key" \
  -d '{"name": "test-topic"}'

# List topics
curl -H "X-API-Key: your-secret-key" http://localhost:8080/topics

# Get statistics
curl -H "X-API-Key: your-secret-key" http://localhost:8080/stats

# Delete topic
curl -H "X-API-Key: your-secret-key" -X DELETE http://localhost:8080/topics/test-topic
```

### Running Unit Tests

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run tests with coverage
go test -cover ./...
```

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

## Configuration

The server accepts the following command-line flags:

| Flag | Default | Description |
|------|---------|-------------|
| `-addr` | `:8080` | Server address (host:port) |
| `-ws-path` | `/ws` | WebSocket endpoint path |
| `-api-key` | `""` | API key for authentication (optional) |

### Configuration Examples:

```bash
# Default configuration
./build/pubsub-server

# Custom port
./build/pubsub-server -addr :9000

# Custom WebSocket path
./build/pubsub-server -ws-path /websocket

# Enable authentication
./build/pubsub-server -api-key "super-secret-key"

# Full custom configuration
./build/pubsub-server -addr :9000 -ws-path /websocket -api-key "secret-123"
```

### Environment Variables (Docker)

When using Docker, you can set configuration via environment variables:

```bash
# Using docker run
docker run -p 9000:9000 -e ADDR=":9000" -e API_KEY="secret" plivo-pubsub

# Using docker-compose (modify docker-compose.yml)
environment:
  - ADDR=:9000
  - API_KEY=secret-key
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

## Troubleshooting

### Common Issues

**1. Server won't start:**
```bash
# Check if port is already in use
lsof -i :8080

# Kill existing process
pkill -f pubsub-server

# Try different port
./build/pubsub-server -addr :9000
```

**2. Authentication errors:**
```bash
# Make sure you're using the correct API key
curl -H "X-API-Key: your-exact-key" http://localhost:8080/health

# Check server logs for authentication settings
./build/pubsub-server -api-key "test-key"
# Should show: "Authentication enabled with API key"
```

**3. WebSocket connection issues:**
- Ensure server is running: `curl http://localhost:8080/health`
- Check WebSocket URL: `ws://localhost:8080/ws`
- Verify API key in headers if authentication is enabled
- Open browser dev tools to see WebSocket errors

**4. Build issues:**
```bash
# Ensure Go is installed
go version

# Clean and rebuild
rm -rf build/
go clean -cache
go mod tidy
go build -o build/pubsub-server cmd/server/main.go
```

**5. Docker issues:**
```bash
# Check Docker is running
docker --version

# Rebuild image
docker build --no-cache -t plivo-pubsub .

# Check container logs
docker logs <container-id>
```

### Logs and Debugging

The server provides detailed logging:
```bash
# Start server and watch logs
./build/pubsub-server -api-key "debug-key"

# Logs include:
# - Server startup information
# - Client connections/disconnections
# - Authentication attempts
# - Graceful shutdown process
```

## Production Considerations

1. **Message Persistence**: Currently in-memory only, messages are lost on restart
2. **Rate Limiting**: No rate limiting (can be added via middleware)
3. **Monitoring**: Basic health/stats endpoints (can be extended with metrics)
4. **Clustering**: Single instance only (no distributed setup)
5. **Authentication**: Basic API key authentication (consider JWT for production)

## Deployment

### Deploy to Render

This application is ready for deployment on [Render](https://render.com) with zero configuration.

**Method 1: Using render.yaml (Recommended)**

1. Fork this repository to your GitHub account
2. Connect your GitHub account to Render
3. Create a new Web Service on Render and connect it to your forked repository
4. Render will automatically detect the `render.yaml` file and deploy the service
5. Set your production API key in the environment variables (optional)

**Method 2: Manual Setup**

1. Create a new Web Service on Render
2. Connect your GitHub repository
3. Use these settings:
   - **Environment**: Go
   - **Build Command**: `go build -o build/pubsub-server cmd/server/main.go`
   - **Start Command**: `./build/pubsub-server`
   - **Health Check Path**: `/health`
4. Add environment variables:
   - `API_KEY`: Your production API key (optional, for authentication)

**Environment Variables**

- `PORT`: Automatically set by Render (the application will use this)
- `API_KEY`: Optional API key for authentication (set via `-api-key` flag)

The application automatically detects the `PORT` environment variable provided by Render and will bind to that port.

### Deploy with Docker

You can also deploy using Docker:

```bash
# Build the Docker image
make docker-build

# Run the container (locally)
make docker-run

# Or use docker-compose
make docker-compose-up
```

For production Docker deployment, set the `PORT` environment variable or use the `-addr` flag.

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
# Clone the repository
git clone https://github.com/kbimal53/plivo-pubsub.git
cd plivo-pubsub

# Download dependencies
go mod tidy

# Run tests
go test ./...

# Build for current platform
go build -o build/pubsub-server cmd/server/main.go

# Build for Linux (Docker)
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o build/pubsub-server cmd/server/main.go

# Using Makefile
make build          # Build binary
make test           # Run tests
make docker-build   # Build Docker image
make clean          # Clean artifacts
```

### Development Workflow

```bash
# 1. Clone and setup
git clone https://github.com/kbimal53/plivo-pubsub.git
cd plivo-pubsub
go mod tidy

# 2. Run tests
go test ./...

# 3. Start development server
go run cmd/server/main.go -api-key "dev-key"

# 4. Test in another terminal
curl -H "X-API-Key: dev-key" http://localhost:8080/health

# 5. Build for production
go build -o build/pubsub-server cmd/server/main.go
```

## License

MIT License - see LICENSE file for details.
