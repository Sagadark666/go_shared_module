# Circuit Breaker Implementation for Shared Module

## 🔧 Overview

This implementation adds transparent circuit breaker protection to all shared module components:

- **HTTP Client**: Protects external API calls
- **Database (MSSQL)**: Protects database operations
- **Redis**: Protects cache operations  
- **Queue**: Protects queue operations

## ✅ Zero Breaking Changes

**Developers continue using the same API as before. Circuit breaker protection is added transparently.**

## 🎯 Configuration

### Environment Variables

```bash
# Global circuit breaker settings
CIRCUIT_BREAKER_ENABLED=true                    # Default: true
CIRCUIT_BREAKER_MAX_FAILURES=5                  # Default: 5
CIRCUIT_BREAKER_TIMEOUT=10s                     # Default: 10s
CIRCUIT_BREAKER_RESET_TIMEOUT=30s               # Default: 30s
CIRCUIT_BREAKER_LOGGING=true                    # Default: true
```

### HTTP Client Configuration

```go
// Option 1: Use defaults (circuit breaker enabled with sensible defaults)
client := httpclient.New(&httpclient.Config{
    Timeout: 30 * time.Second,
})

// Option 2: Custom circuit breaker settings
client := httpclient.New(&httpclient.Config{
    Timeout: 30 * time.Second,
    CircuitBreakerEnabled:     true,
    CircuitBreakerMaxFailures: 3,
    CircuitBreakerTimeout:     5 * time.Second,
})

// Option 3: Disable circuit breaker for specific client
client := httpclient.New(&httpclient.Config{
    Timeout: 30 * time.Second,
    CircuitBreakerEnabled: false,
})
```

## 📖 Usage Examples

### HTTP Client - No Changes Required

```go
// Code works exactly the same as before
client := httpclient.New(&httpclient.Config{
    Timeout: 30 * time.Second,
})

//  Automatically protected by circuit breaker
response, err := client.Get(ctx, "https://api.example.com/users")
if err != nil {
    // Could be:
    // - Normal HTTP error
    // - Timeout
    // - Circuit breaker open (fail fast)
    log.Printf("Request failed: %v", err)
}
```

### Database - No Changes Required

```go
// Code works exactly the same as before
manager := mssql.NewDBManager()
manager.AddConfig("primary", config)

//  Automatically protected by circuit breaker
err := manager.Connect(ctx, "primary")
if err != nil {
    log.Printf("Database connection failed: %v", err)
}

//  Query operations also protected
rows, err := manager.QueryContext(ctx, "primary", "SELECT * FROM users")
if err != nil {
    log.Printf("Query failed: %v", err)
}
```

### Redis - No Changes Required

```go
// Code works exactly the same as before
err := redis.Init()

//  Automatically protected by circuit breaker
err = redis.Set(ctx, "key", "value", 5*time.Minute)
if err != nil {
    log.Printf("Redis set failed: %v", err)
}

value, err := redis.Get(ctx, "key")
if err != nil {
    log.Printf("Redis get failed: %v", err)
}
```

### Queue - No Changes Required

```go
// Code works exactly the same as before
queue := queue.New("tasks", redisClient)

//  Automatically protected by circuit breaker
err := queue.Enqueue(ctx, task)
if err != nil {
    log.Printf("Enqueue failed: %v", err)
}

hasItem, err := queue.Dequeue(ctx, 5*time.Second, &task)
if err != nil {
    log.Printf("Dequeue failed: %v", err)
}
```

## 🔍 Monitoring and Observability

### Getting Circuit Breaker Metrics

```go
// Get metrics for all circuit breakers
metrics := circuitbreaker.GetAllMetrics()

for name, metric := range metrics {
    fmt.Printf("Circuit: %s, State: %s, Failures: %d\\n", 
        name, metric.State, metric.FailureCount)
}
```

### Checking Circuit Breaker State

```go
// Check if circuit breakers are enabled globally
if circuitbreaker.IsEnabled() {
    fmt.Println("Circuit breakers are enabled")
}

// Get specific circuit breaker
cb := circuitbreaker.Get("http_get_api.example.com")
state := cb.GetState()

switch state {
case circuitbreaker.StateClosed:
    fmt.Println("Circuit is closed (normal operation)")
case circuitbreaker.StateOpen:
    fmt.Println("Circuit is open (failing fast)")
case circuitbreaker.StateHalfOpen:
    fmt.Println("Circuit is half-open (testing recovery)")
}
```

### Error Handling

```go
import "github.com/Sagadark666/go_shared_module/pkg/circuitbreaker"

response, err := client.Get(ctx, url)
if err != nil {
    if circuitbreaker.IsCircuitOpenError(err) {
        // Circuit breaker is open - service is down
        log.Printf("Service temporarily unavailable: %v", err)
        // Maybe use cached data or fallback service
    } else {
        // Other error (network, timeout, etc.)
        log.Printf("Request error: %v", err)
    }
}
```

## 🎯 Circuit Breaker Behavior

### State Transitions

1. **Closed (Normal)**: All requests pass through
   - If failures reach threshold → Open

2. **Open (Failing Fast)**: All requests fail immediately
   - After timeout period → Half-Open

3. **Half-Open (Testing)**: Limited requests allowed
   - If successful → Closed
   - If failed → Open

### Default Configurations

| Component | Max Failures | Timeout | Reset Timeout |
|-----------|-------------|---------|---------------|
| HTTP Client | 5 | 10s | 30s |
| Database | 3 | 15s | 60s |
| Redis | 3 | 5s | 20s |
| Queue | 5 | 10s | 30s |

## 🔧 Advanced Usage

### Custom Circuit Breaker Configuration

```go
// Create circuit breaker with custom configuration
config := &circuitbreaker.Config{
    Name:            "my-service",
    MaxFailures:     3,
    Timeout:         5 * time.Second,
    ResetTimeout:    30 * time.Second,
    MaxTestRequests: 2,
    OnStateChange: func(name string, from, to circuitbreaker.State) {
        log.Printf("Circuit %s changed: %s → %s", name, from, to)
    },
}

cb := circuitbreaker.New(config)

// Use custom circuit breaker
result, err := cb.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
    return myService.Call(ctx)
})
```

### Disabling Circuit Breakers

```bash
# Disable globally via environment
export CIRCUIT_BREAKER_ENABLED=false
```

```go
// Or disable for specific components by setting CircuitBreakerEnabled: false
client := httpclient.New(&httpclient.Config{
    Timeout: 30 * time.Second,
    CircuitBreakerEnabled: false,  // Disable just for this client
})
```

## 📊 Benefits

### Before Circuit Breaker
- Service outage → All requests wait for timeout (30s each)
- 1000 concurrent requests = 1000 × 30s = Resource exhaustion
- Cascading failures across services

### After Circuit Breaker  
- Service outage → First few requests detect failure
- Circuit opens → All subsequent requests fail fast (1ms)
- 1000 concurrent requests = 5 × 30s + 995 × 1ms = Resource protection
- Prevents cascading failures

## 🛡️ Best Practices

1. **Monitor Circuit Breaker States**: Set up alerts when circuits open
2. **Configure Timeouts Appropriately**: Balance between responsiveness and tolerance
3. **Implement Fallbacks**: Handle circuit open errors gracefully
4. **Test Circuit Behavior**: Verify circuit breaker works under load
5. **Use Structured Logging**: Include circuit breaker state in logs

## 🔧 Migration Notes

- ✅ **Zero Code Changes Required**: Existing code continues to work
- ✅ **Backward Compatible**: Can be disabled if needed
- ✅ **Gradual Rollout**: Enable/disable per environment
- ✅ **Safe Defaults**: Conservative settings to start with

## 🐛 Troubleshooting

### Circuit Breaker Not Working
- Check `CIRCUIT_BREAKER_ENABLED=true`
- Verify configuration values are valid
- Check logs for circuit breaker state changes

### Too Sensitive (Opens Too Often)
- Increase `MaxFailures` threshold
- Increase `Timeout` duration
- Check if errors are actually recoverable

### Not Sensitive Enough (Doesn't Open)
- Decrease `MaxFailures` threshold
- Decrease `Timeout` duration
- Verify error conditions are being detected

## 📚 References

- [Circuit Breaker Pattern](https://martinfowler.com/bliki/CircuitBreaker.html)
- [Microservices Patterns](https://microservices.io/patterns/reliability/circuit-breaker.html)
- [Go Circuit Breaker Libraries](https://awesome-go.com/#utilities)
