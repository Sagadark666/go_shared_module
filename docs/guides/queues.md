# 🚀 Redis Queues and Workers

> **Current implementation:** this guide covers the legacy list-based queue.
> The approved replacement is specified by the [portable contract](../architecture/portable_task_queue_contract.md)
> and [Redis Streams architecture](../architecture/redis_queue_architecture.md).
> Those target guarantees are not implemented here. Existing API compatibility
> does not imply indefinite retention: D05 permits retirement only after replacement
> qualification and internal-consumer verification. The worker-safety additions
> below describe this checkout; `StartWorkerWithDone` is absent from the local
> `v0.2.2` tag, so the generator's published pin does not include that addition.

[Project](../../README.md) · [Demo](../../internal/demo-db-queue/README.md) · [Source](../../pkg/db/queue/)

## Queue and client ownership

`New(name, *redis.Client)` supplies queue defaults; `NewQueue(name,
*QueueRedisConfig)` accepts an injected client/logger and explicit logging/breaker
settings. The Redis client is caller-owned. Nonempty names receive a `queue:` prefix
unless already prefixed; existing valid Redis keys retain their names. Short names
are safe. Constructors retain their pointer-only signatures; an empty name is
reported as an error by queue operations, before Redis access.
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

`StartWorker` keeps its existing signature. For observable completion, use the
additive `StartWorkerWithDone` method with the same arguments:

```go
done := q.StartWorkerWithDone(workerCtx, processor, &Job{}, options)
cancel() // stop admission and interrupt idle/error/retry waits
<-done   // processor and callbacks have returned; storage is still caller-owned
```

Workers use nonblocking `Dequeue(ctx, 0, ...)` (RPOP), with cancellation-aware
polling when empty or on error. Public `Dequeue` still supports BRPOP unchanged.
Nonpositive worker poll intervals use 1s to avoid a busy loop. Options are copied
at startup; do not mutate shared logger/client objects concurrently.

The supplied pointer is a **type prototype**, not a destination or default value.
Each job gets a fresh zero-valued destination of its pointed-to type, including
maps, slices, interfaces, custom JSON types and typed nil pointer prototypes.
Prototype contents are not copied. Invalid nonpointer prototypes terminate the
worker with a log diagnostic and close its completion signal before any dequeue.
Retries of one job retain that job's processor mutations, as before; distinct jobs
and workers do not share decoded state.

Cancellation is checked before dequeue and every processor attempt. It interrupts
idle, retry and breaker-error waits. In-flight Redis I/O remains subject to the
injected client's context/timeout configuration. A processor already admitted
cannot be forcibly interrupted: its legacy signature has no context parameter.
The completion signal stays open until that processor and callbacks return.
A successful in-flight attempt still invokes OnSuccess; cancellation during a
failed attempt or its backoff stops further attempts without invoking exhaustion
OnError. Normal retry exhaustion still invokes OnError once after RetryCount+1
attempts. Callbacks can also delay termination. No cancellation handshake makes
context cancellation atomic with a processor starting at the admission boundary.

This remains destructive dequeue: cancellation after a pop can discard an item
without processing it. No job is reserved or acknowledged durably, and there is
no automatic requeue on cancellation or processor panic. Callback requeue is explicit:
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
can open a local breaker. Workers keep submitting attempts through that breaker,
which admits a half-open probe after its configured recovery interval. Rejected
or failed attempts wait for the worker poll interval with cancellation support;
no health call, artificial reset, or bypass is needed. The breaker retains its
existing probe/success-count rules; the worker adds no new half-open concurrency
policy. This restores connectivity probing, not lost-job recovery or exactly-once
processing. Monitor the instance and retain application idempotency where retries
can repeat side effects.

For missing jobs, inspect decode failures, callback policy, and crash windows.
For unexpected retries, count initial execution separately from retries. For
missing logs, check both logger level and queue/worker/job flags. The demo shows
basic, injected-logger, worker, and environment-controlled usage without changing
the public processing API.
