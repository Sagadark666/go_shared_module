package circuitbreaker

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Helper functions for common use cases

// ForHTTP creates a circuit breaker name for HTTP calls
func ForHTTP(method, urlStr string) string {
	// Parse URL to get hostname
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		// Fallback to simple name if URL parsing fails
		return fmt.Sprintf("http_%s", strings.ToLower(method))
	}

	// Create name like "http_get_api.example.com"
	hostname := parsedURL.Hostname()
	if hostname == "" {
		hostname = "unknown"
	}

	return fmt.Sprintf("http_%s_%s", strings.ToLower(method), hostname)
}

// ForDatabase creates a circuit breaker name for database operations
func ForDatabase(dbType, connectionName string) string {
	return fmt.Sprintf("db_%s_%s", strings.ToLower(dbType), connectionName)
}

// ForRedis creates a circuit breaker name for Redis operations
func ForRedis(operation string) string {
	return fmt.Sprintf("redis_%s", strings.ToLower(operation))
}

// ForQueue creates a circuit breaker name for queue operations
func ForQueue(queueName, operation string) string {
	return fmt.Sprintf("queue_%s_%s", queueName, strings.ToLower(operation))
}

// ForService creates a circuit breaker name for service calls
func ForService(serviceName, operation string) string {
	return fmt.Sprintf("service_%s_%s", serviceName, strings.ToLower(operation))
}

// ExecuteHTTP executes an HTTP call with circuit breaker protection
func ExecuteHTTP(ctx context.Context, method, url string, fn func(ctx context.Context) (interface{}, error)) (interface{}, error) {
	breaker := Get(ForHTTP(method, url))
	return breaker.ExecuteContext(ctx, fn)
}

// ExecuteDatabase executes a database operation with circuit breaker protection
func ExecuteDatabase(ctx context.Context, dbType, connectionName string, fn func(ctx context.Context) (interface{}, error)) (interface{}, error) {
	breaker := Get(ForDatabase(dbType, connectionName))
	return breaker.ExecuteContext(ctx, fn)
}

// ExecuteRedis executes a Redis operation with circuit breaker protection
func ExecuteRedis(ctx context.Context, operation string, fn func(ctx context.Context) (interface{}, error)) (interface{}, error) {
	breaker := Get(ForRedis(operation))
	return breaker.ExecuteContext(ctx, fn)
}

// ExecuteQueue executes a queue operation with circuit breaker protection
func ExecuteQueue(ctx context.Context, queueName, operation string, fn func(ctx context.Context) (interface{}, error)) (interface{}, error) {
	breaker := Get(ForQueue(queueName, operation))
	return breaker.ExecuteContext(ctx, fn)
}

// ExecuteService executes a service call with circuit breaker protection
func ExecuteService(ctx context.Context, serviceName, operation string, fn func(ctx context.Context) (interface{}, error)) (interface{}, error) {
	breaker := Get(ForService(serviceName, operation))
	return breaker.ExecuteContext(ctx, fn)
}

// Configuration helpers

// HTTPConfig creates a configuration suitable for HTTP clients
func HTTPConfig(name string) *Config {
	return &Config{
		Name:            name,
		MaxFailures:     5,
		Timeout:         10 * time.Second,
		ResetTimeout:    30 * time.Second,
		MaxTestRequests: 3,
	}
}

// DatabaseConfig creates a configuration suitable for database operations
func DatabaseConfig(name string) *Config {
	return &Config{
		Name:            name,
		MaxFailures:     3,
		Timeout:         15 * time.Second,
		ResetTimeout:    60 * time.Second,
		MaxTestRequests: 2,
	}
}

// RedisConfig creates a configuration suitable for Redis operations
func RedisConfig(name string) *Config {
	return &Config{
		Name:            name,
		MaxFailures:     3,
		Timeout:         5 * time.Second,
		ResetTimeout:    20 * time.Second,
		MaxTestRequests: 2,
	}
}

// QueueRedisConfig creates a configuration suitable for queue operations
func QueueRedisConfig(name string) *Config {
	return &Config{
		Name:            name,
		MaxFailures:     5,
		Timeout:         10 * time.Second,
		ResetTimeout:    30 * time.Second,
		MaxTestRequests: 3,
	}
}
