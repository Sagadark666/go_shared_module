# ⚡ Redis and Caching

[Project](../../README.md) · [Demo](../../internal/demo-db-redis/README.md) · [Source](../../pkg/db/redis/)

## Two ownership models

The package retains a global API for existing applications and an independent
`CacheService` for dependency injection. They are not interchangeable initialization
paths. The service owns a separate Redis client, configuration, logger, and breaker.

```text
Application
├── Global API: Init / InitWithConfig → redis.Client + manager breaker
└── CacheService: NewCacheService → independent client + local breaker
    ├── String and JSON operations
    └── Structured operation/error/slow-operation logging
```

### Global connection

```go
if err := redis.Init(); err != nil { return err }
defer redis.Close()
if err := redis.Set(ctx, "example:key", "value", time.Minute); err != nil {
    return err
}
value, err := redis.Get(ctx, "example:key")
```

Import `github.com/Sagadark666/go_shared_module/pkg/db/redis`; alias the upstream
`github.com/redis/go-redis/v9` package when both are needed. `InitWithConfig(*Config)`
accepts explicit values; it does not merge an incomplete struct with `Init` defaults.
Supply a real address, DB, and logging thresholds. Initialization pings the server
with a five-second timeout and returns a connection error. Global configuration
replacement is intended for setup, not concurrent hot reconfiguration.

| `Init()` environment setting | Default | Purpose |
|---|---|---|
| `REDIS_ADDRESS` | `localhost:6379` | Server address |
| `REDIS_PASSWORD` | empty | Authentication |
| `REDIS_DB` | `0` | Logical database |
| `SERVICE_NAME` | `unknown` | Log identity |
| `REDIS_ENABLE_OPERATION_LOGGING` | `false` | Detailed operations |
| `REDIS_ENABLE_SLOW_OPERATION_LOGGING` | `true` | Slow-operation warnings |
| `REDIS_SLOW_OPERATION_THRESHOLD` | `100ms` | Duration string |

These are the Redis package's keys, not the differently named fields/keys in
`pkg/config`. `GetConfig` and `GetLogger` expose the global configuration/logger.

### Independent cache service

```go
cache := redis.NewCacheService(&redis.CacheConfig{
    RedisAddr: "localhost:6379", RedisDB: 0, PoolSize: 10,
    Logger: appLogger, ServiceName: "user-service", ComponentName: "user-cache",
    CircuitBreakerMaxFailures: 5,
    CircuitBreakerTimeout: 30*time.Second,
    CircuitBreakerResetTimeout: time.Minute,
    EnableOperationLogging: true,
    EnableSlowOperationLogging: true, SlowOperationThreshold: 100*time.Millisecond,
})
defer cache.Client.Close()
if err := cache.SetJSON(ctx, "user:123", user, time.Hour); err != nil { return err }
var retrieved User
err := cache.GetJSON(ctx, "user:123", &retrieved)
```

`NewCacheService` returns a service, not `(service, error)`. It does not ping Redis;
check `cache.Client.Ping(ctx).Err()` or handle the first operation error. There is
no `redis.New(&redis.Config{})` constructor. `CacheConfig` uses `RedisAddr`,
`RedisPassword`, and `RedisDB`, whereas global `Config` uses `Address`, `Password`,
and `DB`. `NewCacheService(nil)` fills its explicit constructor defaults, but does
not apply struct tags. Nonpositive breaker values fall back to breaker defaults.
Do not assume every field advertised by tags is wired into Redis client options;
the current constructor sets address, password, DB, and pool size; the additional
`MaxRequests`, `Interval`, and `Timeout` fields are not wired into those options.

## Data contracts and errors

`Set`/`Get` operate on Redis values. `SetJSON` marshals before writing, and `GetJSON`
reads and unmarshals into a pointer. Global and service APIs also provide `Delete`.
Pass expiration deliberately: Redis duration behavior applies; this library does
not impose a universal cache TTL. Serialization failures are returned, not hidden.
Missing keys return upstream `redis.Nil`; distinguish a cache miss from network
failure. Operation errors can contribute to breaker failures, including misses.

Global `SetValidationCache`, `GetValidationCache`, and `DeleteValidationCache`
use the `<service>_cache_id_<jobID>` key convention. They are convenience wrappers, not batch
operations or an authoritative processing store. The demo shows a validation
result containing job ID, service, and status; keep that business payload in the
application rather than in the cache library.

## Observability, integration, and troubleshooting

Inject `Logger`, `ServiceName`, and `ComponentName` to attach service context.
Detailed operations, errors, and slow-operation warnings include keys, elapsed
time, and operation names. Avoid secret values in keys or fields. Formatter
selection and rotating file ownership belong to [logging](logging.md), not Redis.

Global Redis uses the manager's `redis_general` breaker. `CacheService` constructs
its own breaker and does not inherit global enablement or manager metrics. See
the [circuit-breaker reference](circuit-breaker.md).

- Connection failure: verify address/authentication/DB with `redis-cli ping`.
- Missing logs: check logger level as well as operation flags; ensure file output
  directories are writable.
- Open circuit: diagnose Redis connectivity and contributing errors, then allow
  the recovery probe. Changing slow-log thresholds does not repair connectivity.
- Slow-operation warning: inspect server load/network latency and select an
  appropriate `SlowOperationThreshold`; a warning threshold is not a timeout.
- Cleanup: close the global connection or the independently owned `cache.Client`.

The [demo](../../internal/demo-db-redis/README.md) covers migration from global calls,
dedicated service logging, validation-cache operations, failure observations, and
optional interactive monitoring.
