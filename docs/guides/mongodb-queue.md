# 🍃 MongoDB Persistent Queue

> **Current implementation:** this is the legacy MongoDB queue, not a qualified
> adapter for the [portable task-queue contract](../architecture/portable_task_queue_contract.md).
> Its current retry/claim behavior does not establish fenced ownership, abandoned
> job recovery or Q-series conformance; native reliable-adapter mechanics remain
> engineering work.

[Project](../../README.md) · [Source](../../pkg/db/mongoqueue/mongoqueue.go) · [Redis queue comparison](queues.md)

This package is a MongoDB-backed job queue, not a general-purpose MongoDB connector.
It requires an already connected `*mongo.Database`, a processor, and application-owned
MongoDB connection lifecycle. There is no existing dedicated demo. Do not reuse
Redis queue lifecycle or acknowledgment assumptions for this implementation.

## Construction and deployment

```go
q, err := mongoqueue.New(mongoqueue.Config{
    DB: database, CollectionName: "jobs", DLQCollectionName: "jobs_dlq",
    WorkerCount: 2, LockDuration: 5*time.Minute,
    MaxRetries: 3, BackoffUnit: time.Minute, PollInterval: 2*time.Second,
    Logger: appLogger,
}, func(ctx context.Context, job *mongoqueue.Job) error {
    return process(ctx, job.Type, job.Payload)
})
if err != nil { return err }
if err := q.EnsureIndexes(ctx); err != nil { return err }
q.Start()
defer q.Stop()
err = q.Enqueue(ctx, "example", bson.M{"record_id": recordID})
```

Import `github.com/Sagadark666/go_shared_module/pkg/db/mongoqueue` and driver BSON
types. These are function fragments; `database`, `process`, and `appLogger` are
application-provided. `New` rejects a nil database. Nonpositive worker count,
lock duration, max retries, backoff unit, and poll interval become 1, 5m, 3, 1m,
and 2s respectively. Thus zero retries cannot be requested with `MaxRetries: 0`.
The default main collection is `solicitudes`. A blank DLQ collection disables
physical copying; the exported `DefaultDLQ` name is not automatically selected.
A nil logger falls back to a context/default logger.

`EnsureIndexes(ctx)` is an explicit deployment operation. It creates
`idx_fifo_status_created_lock` on `(status, created_at, lock_until)` and `idx_type`
on `type`. `New`/`Start` do not call it automatically. The application needs
collection/index permissions; propagate setup errors before starting workers.

## State, claims, and retries

`Job` stores ObjectID, type, BSON payload, status, creation/start/finish times,
lock deadline, retry count, and error message. Enqueue inserts `pending` work
with an immediately eligible lock deadline. `PendingCount` counts all pending
records, including delayed retries; it is not an immediately actionable count.

Workers atomically claim an eligible `pending` record with `FindOneAndUpdate`,
sorted by creation time, changing status to `processing` and advancing the lock.
This orders claims; parallel execution does not guarantee completion order.
The processor receives a context with timeout `LockDuration - 2s`, with a one-second
minimum. It must observe cancellation; the library does not terminate arbitrary
user code or recover a processor panic.

Success updates the record to `completed`. Failure increments retries and either
returns it to `pending` with backoff or marks it `dead_letter` when the count
reaches `MaxRetries`. Delay is `min(2^retries, 60) * BackoffUnit`; the first retry
waits two units. The cap is a multiplier, not always sixty minutes. The exported
`failed` constant is not a separate transition used by this loop.

With a dedicated DLQ collection, final failure updates the main record, inserts
a job snapshot into the DLQ, then deletes the original. These operations are not
transactional. Insert/delete failure can leave a dead-letter record in the main
collection or copies in both. The copied in-memory snapshot need not reflect
every timestamp written by the prior database update. Reconciliation is an
application responsibility; this is not an exactly-once queue.

## Lifecycle and operational limits

`Start` launches workers and returns; call it once per instance. `Stop` cancels
the queue context and waits up to 30s. Its timeout warning does not forcibly
terminate processors. Cancellation can interrupt final database writes, so shut
down with application processing requirements in mind. `Stop` does not disconnect
the caller-owned MongoDB client; do that after workers stop.

The claim filter only selects `pending` jobs. **An expired lock on a `processing`
job is not automatically reclaimed.** There is no heartbeat renewal or supplied
stale-processing reconciler. Design idempotent processing and a separately owned
recovery policy before relying on crash recovery. `WorkerCallbacks` is declared
but is not wired into `Config` or the worker loop; do not promise callbacks.

## Troubleshooting

- No jobs claimed: inspect status, lock deadline, collection name, and permissions.
- Pending count but idle workers: delayed retries may not be eligible yet.
- Jobs stuck processing: inspect crashes/cancellation; lease expiry alone does
  not requeue them in the current implementation.
- DLQ duplicates/missing moves: inspect insert/delete error logs and reconcile
  by job ID; do not assume an atomic move.
- Slow claims: verify the deployed indexes and workload rather than claiming
  strict FIFO completion or automatic retention.

The library does not purge completed history, provision MongoDB, or provide
integration-test orchestration for this component. Those are explicit application
and test-environment responsibilities.
