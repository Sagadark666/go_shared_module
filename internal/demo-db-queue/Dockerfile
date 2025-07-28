# syntax=docker/dockerfile:1
FROM golang:1.23-alpine as builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
COPY . .

WORKDIR /app/internal/demo-db-queue
RUN go build -o /app/demo-db-queue main.go

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/demo-db-queue ./demo-db-queue

ENTRYPOINT ["/app/demo-db-queue"]
