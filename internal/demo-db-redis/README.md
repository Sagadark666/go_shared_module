# ⚡ Redis Demo — Shared Module

[Project](../../README.md) · [Redis reference](../../docs/guides/redis.md) · [Logging](../../docs/guides/logging.md) · [Circuit breaker](../../docs/guides/circuit-breaker.md)

## 📋 Navigation

- [Purpose and architecture](#purpose-and-architecture)
- [Execution](#execution)
- [Walkthrough](#walkthrough)
- [Output and troubleshooting](#output-and-troubleshooting)

<a id="purpose-and-architecture"></a>
## 🎯 Purpose and architecture

The [program](main.go) demonstrates migration from global Redis operations to an
independent cache service, with injected logging and validation-cache helpers.

```text
Redis demo
├── Global client and manager-created circuit breaker
├── Structured logging: console plus rotating file
├── Independent CacheService with dependency injection
├── Service/job validation-cache keys
└── Optional continuous monitoring
```

This is an operational walkthrough, not a benchmark or a durable work queue.
The library reference explains TTLs, JSON contracts, misses, ownership, and breaker scope.

<a id="execution"></a>
## 🚀 Execution

Use Go 1.26.0+, provisioned dependencies, and an accessible disposable Redis.
Start Redis separately (`redis-server`, or your existing container setup).
The demo changes Redis data; do not use a production database.

```bash
cd internal/demo-db-redis
REDIS_ADDRESS=localhost:6379 go run .
LOG_COMPACT=true go run .
ENV=production go run .
LOG_PRETTY=true go run .
NO_COLOR=1 go run .
DEMO_INTERACTIVE=true go run .
LOG_FORMAT=json-pretty go run .
```

This working directory matters: the program writes files under `../../logs`.
`REDIS_PASSWORD` and `REDIS_DB` configure authentication/database where used by
the demo. Check explicit configuration in `main.go`: a later step may supply
values rather than inherit every variable. `SERVICE_NAME`, operation/slow-log
flags, and duration thresholds are documented in the [Redis reference](../../docs/guides/redis.md).
For all formatter choices, use [logging](../../docs/guides/logging.md#formatter-selection).
The actual format comparison program is `../demo-logging`, not the obsolete
`demo-logging-formats` directory.

The existing Dockerfile is stale: it uses a Go 1.23 builder and refers to the
nonexistent `internal/demo-redis` directory. Do not use it as a current supported
build recipe. Dockerfile/script changes are outside this documentation task;
use the local Go invocation above. Redis itself may still run in a container.

<a id="walkthrough"></a>
## 📊 Nine walkthrough steps

1. **Logging:** console and rotating-file writers; structured output for inspection.
2. **Compatibility:** global `redis.Init()` reads its supported environment settings.
3. **Basic operations:** Set/Get and JSON serialization before custom detailed logging.
4. **Advanced initialization:** `InitWithConfig` injects a logger and slow threshold.
5. **Detailed operations:** observe operation names, keys, elapsed time, errors,
   and slow warnings. These are logs, not an automatically exported metrics service.
6. **Dependency injection:** independent `CacheService` configuration and logger;
   its client/breaker are distinct from the global connection.
7. **Validation cache:** store/read/delete results by service and job ID, using
   payloads with job ID, service, and result status. These helpers are not batch APIs.
8. **Failure behavior:** inspect Redis errors and breaker rejection/recovery.
9. **Interactive mode:** periodic monitoring/heartbeat examples until stopped.

Use explicit complete connection settings when adapting the examples; a sparse
`redis.Config{Logger: ...}` does not automatically retain the old address/DB.
For independent user-cache examples, `CacheConfig` uses `RedisAddr`/`RedisDB`, not
the global config's `Address`/`DB`. See the reference for working fragments.

<a id="output-and-troubleshooting"></a>
## 📝 Output and troubleshooting

Development output shows time, caller, level, operation, key, component, and service.
Compact mode groups fields on one line; production JSON retains machine-readable
fields. Missing keys may appear as `redis: nil`; distinguish misses from outages.
Warnings identify operations above the selected threshold, not canceled operations.

| Symptom | Check |
|---|---|
| Cannot connect | `redis-cli ping`, address, credentials, DB, and network |
| No detailed logs | Logger level plus `REDIS_ENABLE_OPERATION_LOGGING`; writable `../../logs` |
| Circuit open | Earlier failures and Redis connectivity; see breaker scope |
| Slow-operation warning | Server load/network and `SlowOperationThreshold` |
| Unexpected file location | Launch directory and the explicit relative writer path |

```bash
REDIS_ENABLE_OPERATION_LOGGING=true REDIS_SLOW_OPERATION_THRESHOLD=1ms go run .
ls -la ../../logs/
```

The program demonstrates timing and connectivity observations, not guaranteed
latency or automatic old-file retention. Close owned resources and inspect only
disposable demo keys when cleaning up after an interrupted run.

## 📚 References

- [Redis Go Client Documentation](https://redis.uptrace.dev/)
- [Redis/cache contracts](../../docs/guides/redis.md)
- [Logging formats and file ownership](../../docs/guides/logging.md)
- [Circuit-breaker configuration](../../docs/guides/circuit-breaker.md)

## 📄 Representative Historical Output

These retained examples illustrate message/field shapes, not exact current output.
Runtime messages remain in their original language; caller lines and times are historical.

```
18:51:35.244 🔍 [DEBUG] cache.go:18
  📝 Executing Redis operation
  🔍 Fields:
     ⚡ operation: SET_VALIDATION_CACHE
     🔑 key: user-service_cache_id_1001
     🧩 component: redis-cache
     🚀 service: redis-advanced-demo

18:51:35.245 ✅ [INFO] connection.go:65
  📝 Connected to Redis successfully
  🔍 Fields:
     🗄️ address: localhost:6379
     🗄️ database: 0
     ⏱️ connection_duration: 2.345ms

18:51:35.258 ❌ [ERROR] cache.go:33
  📝 Redis operation failed
  🔍 Fields:
     ⚡ operation: GET
     🔑 key: nonexistent:key
     ⏱️ duration: 670µs
     ❌ error: redis: nil
```

```
18:51:35.244 🔍 [DEBUG] cache.go:18
  📝 Executing Redis operation
  🔍 operation: SET_VALIDATION_CACHE • key: user-service_cache_id_1001 • component: redis-cache • service: redis-advanced-demo

18:51:35.245 ✅ [INFO] connection.go:65
  📝 Connected to Redis successfully
  🔍 address: localhost:6379 • database: 0 • connection_duration: 2.345ms
```

```json
{"timestamp":"2025-07-30T18:51:35.244848000Z","level":"debug","message":"Executing Redis operation","file":"cache.go:18","operation":"SET_VALIDATION_CACHE","key":"user-service_cache_id_1001","component":"redis-cache","service":"redis-advanced-demo"}
{"timestamp":"2025-07-30T18:51:35.245000000Z","level":"info","message":"Connected to Redis successfully","file":"connection.go:65","address":"localhost:6379","database":0,"connection_duration":"2.345ms"}
```

```json
{
  "timestamp": "2025-07-30T10:30:45.123Z",
  "level": "info",
  "message": "Redis operation completed successfully",
  "component": "redis-cache",
  "service": "redis-demo",
  "operation": "SET",
  "key": "demo:user:1",
  "duration": "2.345ms",
  "duration_ms": 2
}
```
