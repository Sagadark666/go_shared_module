# 🚀 Queue Demo with Integrated Logging

[Project](../../README.md) · [Queue/worker reference](../../docs/guides/queues.md) · [Logging](../../docs/guides/logging.md)

## 🎯 Purpose and prerequisites

The [program](main.go) demonstrates the existing queue API with increasingly
detailed observability: basic enqueue/dequeue, injected service logging, worker/job
events, retries/callbacks, and environment controls. It requires Go 1.26.0+,
available dependencies, and a disposable Redis instance. Redis lists are changed
by this demo; do not point it at production queues.

## 🚀 Run

From the repository root, with Redis already running:

```bash
export REDIS_ADDRESS=localhost:6379
export REDIS_DB=0
# Supply REDIS_PASSWORD securely when required.
go run ./internal/demo-db-queue
```

An optional local Redis container can be started separately with the existing
developer-managed runtime. The demo does not provision or dispose of Redis.

## 📋 Four demonstrations

1. **Basic API:** `queue.New` and `Enqueue`/`Dequeue` keep processing separate
   from logging setup. Default success logs are limited; errors/breaker events
   remain observable.
2. **Injected logger:** service/version fields and explicit `QueueRedisConfig`
   enable detailed operations with queue-specific component identity.
3. **Workers:** options select worker lifecycle and individual job logging;
   success/error callbacks inspect the decoded/mutated job. The program includes
   intentional processing failures to show retry and exhausted-attempt output.
4. **Environment:** flags demonstrate detailed development output versus fewer
   production events; programmatic configuration can override defaults within a step.

```bash
SERVICE_NAME=test-service QUEUE_ENABLE_DETAILED_LOGGING=true \
  QUEUE_ENABLE_WORKER_LOGGING=true QUEUE_ENABLE_JOB_LOGGING=true \
  go run ./internal/demo-db-queue

ENV=production QUEUE_ENABLE_ERROR_LOGGING=true QUEUE_ENABLE_CB_LOGGING=true \
  go run ./internal/demo-db-queue
```

See the [reference defaults](../../docs/guides/queues.md#configuration-and-logging)
for the full settings contract. The demo constructs the Redis client; queue
configuration alone does not open a connection from environment values.

## 📊 Expected output

Look for queue initialization, worker start/stop, item types, durations, retry
counts, and final errors. SmartFormatter supplies readable development fields;
production selection emits JSON. Representative historical output is retained
below; elapsed times and caller lines are not assertions.

## 🎓 Applying the examples

Existing services can begin with `New`, then add service identity and category
flags, then inject a logger through `NewQueue`. For workers, begin with
`DefaultWorkerOptions` before changing individual options. This preserves polling,
retry delays, and panic handling that a sparse options struct would omit.
Structured fields support operational debugging without changing the processor API.

Read the reference before adopting this for important jobs: removal precedes
processing, there is no durable acknowledgment, callbacks control requeue, and the
worker has a known open-circuit pre-check limitation. JSON output does not imply
exactly-once delivery or an external metrics exporter.

## 🛠️ Troubleshooting and cleanup

Verify `redis-cli ping`, address/authentication, and selected DB for connection
errors. Inspect flags and logger level for missing events. Intentional job errors
are expected; distinguish them from dequeue transport failures. Allow the demo to
finish or stop it deliberately; it creates no permanent worker service. Inspect
and remove only its disposable queue data after experiments, never shared queues.

## 📄 Representative Historical Output

These retained examples illustrate message/field shapes, not exact current output.
Runtime messages remain in their original language; caller lines and times are historical.

```
18:51:35.244 ℹ️ [INFO] queue.go:67
  📝 Queue initialized
  🔍 Fields:
     • queue_name: queue:demo-basic
     🧩 component: queue
     🚀 service: unknown
     • circuit_breaker: true
     • detailed_logging: false

18:51:35.245 ℹ️ [INFO] worker.go:75
  📝 Worker started
  🔍 Fields:
     • queue_name: queue:demo-worker
     • worker_id: worker_1722361895245000
     ⏱️ poll_interval: 500ms
     🔢 retry_count: 2
```

```json
{"timestamp":"2025-07-30T18:51:35.244Z","level":"info","message":"Queue initialized","file":"queue.go:67","queue_name":"queue:demo-basic","component":"queue","service":"payment-service","circuit_breaker":true}
{"timestamp":"2025-07-30T18:51:35.245Z","level":"info","message":"Worker started","file":"worker.go:75","queue_name":"queue:demo-worker","worker_id":"worker_1722361895245000","poll_interval":"500ms","retry_count":2}
```

```
18:51:35.250 ⚠️ [WARN] queue.go:145
  📝 Enqueue blocked by circuit breaker
  🔍 Fields:
     • queue_name: queue:demo-basic
     🔧 cb_state: OPEN
     🏷️ item_type: *main.DemoJob

18:51:35.251 ❌ [ERROR] worker.go:220
  📝 Job processing failed after all retries
  🔍 Fields:
     • queue_name: queue:demo-worker
     • worker_id: worker_1722361895245000
     🏷️ job_type: *main.DemoJob
     🔢 total_attempts: 3
     ❌ final_error: simulated failure for job 999
```
