# syntax=docker/dockerfile:1
# Build stage
FROM golang:1.23-alpine AS builder
WORKDIR /app

# Copy go.mod and go.sum for dependency caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire codebase
COPY . .

# Build the demo-redis binary
WORKDIR /app/internal/demo-redis
RUN go build -o /app/demo-redis main.go

# Runtime stage
FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/demo-redis ./demo-redis

ENTRYPOINT ["/app/demo-redis"]
