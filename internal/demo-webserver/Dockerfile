# syntax=docker/dockerfile:1
# Build stage
FROM golang:1.22-alpine AS builder
WORKDIR /app

# Copy go.mod and go.sum for dependency caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire codebase
COPY . .

# Build the demo-webserver binary
WORKDIR /app/internal/demo-webserver
RUN go build -o /app/demo-webserver main.go

# Runtime stage
FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/demo-webserver ./demo-webserver
COPY --from=builder /app/internal/demo-webserver/README.md ./README.md

EXPOSE 8080
ENTRYPOINT ["/app/demo-webserver"]
