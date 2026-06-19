# syntax=docker/dockerfile:1
FROM golang:1.22-alpine AS builder
WORKDIR /app

# Copy go.mod and go.sum for dependency caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire codebase
COPY . .

# Build the demo-circuitbreaker binary
WORKDIR /app/internal/demo-circuitbreaker
RUN go build -o /app/demo-circuitbreaker main.go

# Runtime stage
FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/demo-circuitbreaker ./demo-circuitbreaker
COPY --from=builder /app/internal/demo-circuitbreaker/README.md ./README.md

# Install curl for testing
RUN apk --no-cache add curl

# Environment variables for demo
ENV CIRCUIT_BREAKER_ENABLED=true
ENV CIRCUIT_BREAKER_MAX_FAILURES=3
ENV CIRCUIT_BREAKER_TIMEOUT=5s
ENV CIRCUIT_BREAKER_RESET_TIMEOUT=10s
ENV CIRCUIT_BREAKER_LOGGING=true

ENTRYPOINT ["/app/demo-circuitbreaker"]
