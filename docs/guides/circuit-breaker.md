# Circuit Breaker Implementation for Shared Module

## 🔧 Overview

This is the cross-component library reference for configuration, usage, monitoring,
and troubleshooting. Runnable examples are documented separately in the
[circuit breaker demo](../../internal/demo-circuitbreaker/README.md).

Circuit breaker integration is available in:

- **HTTP Client**: Protects external API calls
- **Database (MSSQL)**: Protects database operations
- **Redis**: Protects cache operations  
- **Queue**: Protects queue operations

## ✅ Zero Breaking Changes

**Developers continue using the same API as before. Circuit breaker protection is added transparently.**

This compatibility statement concerns the existing circuit-breaker integration,
not an indefinite ecosystem compatibility promise. D05 governance (repository
`microservice_template_generator`, `docs/architecture/versioned_ecosystem_governance.md`)
permits declared breaking v0 evolution and qualified staged legacy retirement.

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

**Configuration scope:** the environment variables above configure the global
manager on its first use, including `Get`, `GetWithConfig`, the `Execute*` helpers,
and package-level Redis. They are not reloaded dynamically and do not control
breakers created directly with `New`: HTTP clients, MSSQL, Redis `CacheService`,
and queue instances use their own configuration. `GetAllMetrics` and
`CIRCUIT_BREAKER_LOGGING` likewise cover manager-registered breakers only.

`httpclient.New(nil)` uses `DefaultConfig()` with protection enabled. An explicit
`Config` is used as supplied; omitting `CircuitBreakerEnabled` leaves it false.

```go
// Option 1: Use defaults (circuit breaker enabled with sensible defaults)
client := httpclient.New(nil)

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
client := httpclient.New(nil)

//  Automatically protected by circuit breaker
response, err := client.Get(ctx, "https://api.example.com/users", nil)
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
// Get metrics for breakers registered with the global manager
metrics := circuitbreaker.GetAllMetrics()

for name, metric := range metrics {
    fmt.Printf("Circuit: %s, State: %s, Failures: %d\\n", 
        name, metric.State, metric.FailureCount)
}
```

### Checking Circuit Breaker State

```go
// Check whether the global manager is enabled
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

response, err := client.Get(ctx, url, nil)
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

3. **Half-Open (Testing)**: Requests allowed to test recovery
   - If successful → Closed
   - If failed → Open

`MaxTestRequests` is used as a success-count threshold for closing, not a
concurrent-request limit. A successful closed-state call resets the failure
count. `Timeout` is the open-state wait, not an operation deadline;
`ExecuteContext` checks cancellation before entry and passes the context onward.

### Helper Configuration Presets

The table describes the helpers in `pkg/circuitbreaker/helpers.go`, not universal
component defaults. MSSQL uses `DatabaseConfig`. HTTP defaults to 5/10s/30s when
constructed with `nil`. Queue `New` defaults to 3/5s/15s. Package-level Redis uses
the global manager. Redis `CacheService` uses `CacheConfig`, with nonpositive
breaker values falling back to `circuitbreaker.New` defaults (5/10s/30s).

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
# Disable manager-created breakers; directly constructed breakers are unaffected
export CIRCUIT_BREAKER_ENABLED=false
```

```go
// HTTP and queue support CircuitBreakerEnabled: false.
// MSSQL and Redis CacheService do not expose this boolean.
client := httpclient.New(&httpclient.Config{
    Timeout: 30 * time.Second,
    CircuitBreakerEnabled: false,  // Disable just for this client
})
```

## 📊 Benefits

The comparison below is illustrative, not a latency or concurrency guarantee.
Opening a circuit does not cancel operations already in flight.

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
- ✅ **Backward Compatible**: HTTP and queue protection can be disabled per instance
- ✅ **Gradual Rollout**: Configure manager-created and component-local breakers separately
- ✅ **Safe Defaults**: Conservative settings to start with

## 🐛 Troubleshooting

### Circuit Breaker Not Working
- Check the component configuration; `CIRCUIT_BREAKER_ENABLED` only controls manager-created breakers
- Verify configuration values are valid
- Check logs for circuit breaker state changes

### Too Sensitive (Opens Too Often)
- Increase `MaxFailures` threshold
- Check `ResetTimeout` and successful calls that reset the failure count; `Timeout` controls the open-state wait
- Check if errors are actually recoverable

### Not Sensitive Enough (Doesn't Open)
- Decrease `MaxFailures` threshold
- Check failure-count resets; decreasing `Timeout` changes the open-state wait, not the opening threshold
- Verify error conditions are being detected

## 📚 References

- [Circuit Breaker Pattern](https://martinfowler.com/bliki/CircuitBreaker.html)
- [Microservices Patterns](https://microservices.io/patterns/reliability/circuit-breaker.html)
- [Go Circuit Breaker Libraries](https://awesome-go.com/#utilities)

## 🗺️ State Diagram and Observability Integrations

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│     CLOSED      │───▶│      OPEN       │───▶│   HALF-OPEN     │
│                 │    │                 │    │                 │
│ Normal operation│    │ Rejecting calls │    │ Testing recovery│
│ Counting fails  │    │ Fail fast       │    │ Recovery calls   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         ▲                                                 │
         │                                                 │
         └─────────────────────────────────────────────────┘
                           Success threshold met
```

The success threshold is not a concurrent-request cap. Applications may export
metrics such as the following; no Prometheus collector is implemented here:

```
circuit_breaker_state{name="my-service"} 0|1|2  # closed|open|half-open
circuit_breaker_requests_total{name="my-service",result="success|failure"}
circuit_breaker_duration_seconds{name="my-service"}
```

A custom state-change callback can emit structured data shaped like this example;
it is not the literal output of the manager's built-in printf callback:

```json
{
  "timestamp": "2025-07-30T10:30:00Z",
  "level": "info",
  "service": "my-service",
  "circuit_breaker": {
    "name": "payment-service",
    "state_from": "closed",
    "state_to": "open",
    "failure_count": 3,
    "success_count": 15
  }
}
```
