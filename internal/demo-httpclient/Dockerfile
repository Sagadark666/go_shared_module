# syntax=docker/dockerfile:1
FROM golang:1.22-alpine AS builder
WORKDIR /app

# Copiar go.mod y go.sum para cache de dependencias
COPY go.mod go.sum ./
RUN go mod download

# Copiar el código fuente
COPY . .

# Compilar el binario demo-httpclient
WORKDIR /app/internal/demo-httpclient
RUN go build -o /app/demo-httpclient main.go

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/demo-httpclient ./demo-httpclient
COPY --from=builder /app/internal/demo-httpclient/README.md ./README.md

EXPOSE 8080
ENTRYPOINT ["/app/demo-httpclient"]
