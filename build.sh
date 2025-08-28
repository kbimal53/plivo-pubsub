#!/bin/bash
# build.sh - Build script for the PubSub server

echo "Building PubSub server..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Go is not installed. Please install Go 1.21 or later."
    echo "Visit: https://golang.org/dl/"
    exit 1
fi

# Create build directory
mkdir -p build

# Build the server
echo "Building server binary..."
go build -o build/pubsub-server cmd/server/main.go

if [ $? -eq 0 ]; then
    echo "Build successful! Binary created at: build/pubsub-server"
    echo ""
    echo "To run the server:"
    echo "  ./build/pubsub-server"
    echo ""
    echo "Or with custom settings:"
    echo "  ./build/pubsub-server -addr :9000 -ws-path /websocket"
else
    echo "Build failed!"
    exit 1
fi
