# 🚀 Redis Queues and Workers

[Project](../README.md) · [Demo](../internal/demo-db-queue/README.md) · [Source](../pkg/db/queue/)

## Queue and client ownership

`New(name, *redis.Client)` supplies queue defaults; `NewQueue(name,
*QueueRedisConfig)` accepts an injected client/logger and explicit logging/breaker
settings. The Redis client is caller-owned. Names receive a `queue:` prefix.
`LPUSH` plus `BRPOP` provides FIFO removal. Items are JSON-encoded; use a compatible
destination pointer for decoding. There is no Redis Streams implementation here.

```go
client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
defer client.Close()
q := queue.New("notifications", client)
if err := q.Enqueue(ctx, notification); err != nil { return err }
var item Notification
hasItem, err := q.Dequeue(ctx, time.Second, &item)
if err != nil { return err }
if !hasItem { /* blocking pop timed out without an item */ }
```

Here `redis` is the upstream `github.com/redis/go-redis/v9` client; `queue` is
`github.com/Sagadark666/go_shared_module/pkg/db/queue`.

`Dequeue` removes before processing. There is no durable acknowledgment, lease,
pending-entry list, or automatic crash recovery. A worker crash can lose a popped
job; choose this implementation only when that delivery model is acceptable.
JSON decode failures occur after removal. Redis persistence/durability is an
external deployment concern.

## Configuration and logging

`QueueRedisConfig` includes `RedisClient`, `Logger`, `ServiceName`, `ComponentName`,
`EnableDetailedLogging`, `EnableErrorLogging`, and `EnableCircuitBreakerLogging`.
`New` enables a local breaker with 3 failures, 5s open wait, 15s reset interval;
explicit `NewQueue` configuration is not a complete automatic defaults merge.
`CircuitBreakerEnabled`, `CircuitBreakerMaxFailures`, `CircuitBreakerTimeout`,
and `CircuitBreakerResetTimeout` control that local breaker.

| Environment key used by defaults | Default |
|---|---|
| `SERVICE_NAME` | `unknown` |
| `QUEUE_ENABLE_DETAILED_LOGGING` | `false` |
| `QUEUE_ENABLE_ERROR_LOGGING` | `true` |
| `QUEUE_ENABLE_CB_LOGGING` | `true` |
| `QUEUE_ENABLE_WORKER_LOGGING` | `true` |
| `QUEUE_ENABLE_JOB_LOGGING` | `false` |

Queue constructors do not establish Redis connections from `REDIS_ADDRESS`.
The demo creates its client from environment values; applications own that step.
Structured logs identify queue name, item type, worker ID, attempt count, duration,
and failure. See [logging](logging.md) and [breaker scope](circuit-breaker.md).

## Worker lifecycle and retry contract

```go
options := queue.DefaultWorkerOptions()
options.EnableJobLogging = true
options.Callbacks = queue.WorkerCallbacks{
    OnSuccess: func(item interface{}) { /* inspect processed item */ },
    OnError: func(item interface{}, err error) { /* exhausted retries */ },
}
workerCtx, cancel := context.WithCancel(ctx)
defer cancel()
q.StartWorker(workerCtx, processor, &Job{}, options)
```

`Processor` is `func(item interface{}) error`, without a context parameter.
`StartWorker` starts a goroutine and returns. Defaults are 1s polling, 3 retries,
500ms retry delay, a panic handler, and optional callbacks. The retry loop is
inclusive: up to `RetryCount + 1` processor calls. Callbacks receive the decoded
pointer, including processor mutations. `WorkerOptionsWithCallbacks` retains
defaults while installing callbacks; starting with `&WorkerOptions{}` does not.

Cancel the supplied context to stop polling; cancellation cannot forcibly stop
an arbitrary processor or interrupt every `time.Sleep`. There is no public join
or worker-close method. The implementation reuses the supplied `itemType` pointer;
do not share it across concurrent workers. Callback requeue is explicit:
`Requeue(ctx)` or `RequeueWithLimit(ctx, maxAttempts)` can be installed as an error
callback. The bounded variant requires `Retryable` (`GetAttempts() int`,
`SetAttempts(int)`), increments its stored attempt count, and discards when a
positive limit is exceeded. Nonpositive limits do not cap requeue;
nonimplementing payloads are rejected. Requeue is not an atomic
acknowledgment or a durable dead-letter service.

## Inspection, maintenance, and failure behavior

`Length`, `IsEmpty`, `Peek`, and `Health` support inspection; `Purge` deletes the
queue and `Remove` removes matching serialized items. Use destructive helpers
only on application-owned queues. `GetCircuitBreakerState` and
`IsCircuitBreakerEnabled` describe this instance, not the global breaker manager.

Errors include JSON encoding/decoding, upstream Redis failure, and open circuits.
An empty blocking pop is distinct from a transport failure. Repeated Redis errors
can open a local breaker. The worker checks open state and backs off; its current
pre-check can keep avoiding dequeue/recovery probes after open, so automatic
worker recovery must not be treated as guaranteed. Monitor and diagnose the
instance rather than promising exactly-once processing or guaranteed recovery.

For missing jobs, inspect decode failures, callback policy, and crash windows.
For unexpected retries, count initial execution separately from retries. For
missing logs, check both logger level and queue/worker/job flags. The demo shows
basic, injected-logger, worker, and environment-controlled usage without changing
the public processing API.
