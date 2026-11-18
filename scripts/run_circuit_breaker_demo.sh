#!/bin/bash

# Circuit Breaker Test Script
echo "🔧 Building Circuit Breaker Demo..."

# Go to go_shared_module directory
cd "$(dirname "$0")"

# Build the demo
echo "📦 Building demo..."
go mod tidy
go build -o circuit_breaker_demo ./examples/circuit_breaker_demo.go

if [ $? -eq 0 ]; then
    echo "✅ Build successful!"
    echo ""
    echo "🚀 Running demo..."
    echo "📝 Note: Demo will simulate service failures to show circuit breaker behavior"
    echo ""
    
    # Set environment variables for demo
    export CIRCUIT_BREAKER_ENABLED=true
    export CIRCUIT_BREAKER_MAX_FAILURES=3
    export CIRCUIT_BREAKER_TIMEOUT=5s
    export CIRCUIT_BREAKER_LOGGING=true
    
    # Run the demo
    ./circuit_breaker_demo
    
    echo ""
    echo "🧹 Cleaning up..."
    rm -f circuit_breaker_demo
else
    echo "❌ Build failed!"
    exit 1
fi
