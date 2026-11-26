# Queue delivery, failure, and recovery assessment (A6.1)

> **Historical scope — 2026-11-21 (A6.1):** findings, revisions and evidence below
> are preserved as originally assessed. Later worker-safety corrections are described
> in the [current queue guide](../guides/queues.md). Proposed contracts and slices
> in sections 6–11 are superseded where inconsistent with the
> [portable contract](../architecture/portable_task_queue_contract.md),
> [Redis architecture](../architecture/redis_queue_architecture.md) and D05 governance
> (repository `microservice_template_generator`, `docs/architecture/versioned_ecosystem_governance.md`).
> In particular, worker-only reclamation, adapter-owned logical IDs, earlier retry
> accounting and indefinite legacy compatibility are not the approved target.
> CONS-04 in that repository, `docs/validation/go_microservice_generator_validation_matrix.md`,
> defines qualification requirements; this assessment supplies no new execution evidence.

## 1. Executive conclusion

**Assessment date:** 2026-11-21. **Mode:** source investigation and contract modeling; no queue execution, fault injection, or integration tests were performed.

**Verified** means established by inspected source or local file comparison. **Inferred** means a consequence of that implementation under the stated failure. **Unverified** means runtime/deployment evidence is missing. A proposed guarantee is explicitly a target, never evidence of current behavior.

| Backend | Current source-supported contract | Principal failure | Recommended direction |
|---|---|---|---|
| Redis | FIFO destructive removal, followed by best-effort in-process execution/retries. No durable acknowledgement or processing record. This is at-most-once removal of each list entry, **not** at-most-once handler execution. | Crash, decode failure, or connection ambiguity after a pop can irretrievably lose work. An open breaker can leave the worker idle indefinitely. | Retain legacy destructive APIs; add an explicitly selected reliable claim/acknowledgement path with durable IDs, ownership, deadlines, retry state and terminal failures. |
| MongoDB | Atomic eligible-pending claims, persistent retry state and terminal status, but no abandoned-processing recovery. | Expired `processing` records are never claimed; final-write failure/cancellation strands work. | Add owned, fenced claims and bounded expired-claim reclamation; make terminal state in the main collection authoritative. |

Neither backend currently establishes at-least-once processing across worker failures. Neither provides exactly-once side effects. **Inferred:** retries and producer ambiguity can duplicate business effects even without a crash-recovery implementation. Both require application idempotency before adding automatic recovery.

The smallest useful A6.2 program has independent Redis and MongoDB storage corrections, tests, and narrow generator integration. Fixing retry sleeps alone cannot establish delivery correctness. Global HTTP draining, signal handling, resource shutdown order and join guarantees remain A7 responsibilities.

### Provenance and limits

- Shared repository HEAD and local tag `v0.2.2`: `3222282cd1be96fce9441ba3ce888f60edce9d5b`. Its working tree was clean before this document.
- Cached published module `github.com/Sagadark666/go_shared_module@v0.2.2` records the same commit in its cached `.info` origin. `diff -qr` found no differences between checkout and cached published `pkg/db/queue/` or `pkg/db/mongoqueue/`. This establishes inspected queue parity; no fresh network download was attempted.
- Generator HEAD: `42fdef9b693dba285f27dd739b6bc9a0e3bccaa4`. The effective working-tree default in `internal/sharedmodule/defaults.go:8` is `v0.2.2`; its pre-existing uncommitted change is from HEAD's `v0.2.1`. This assessment preserves that change and does not claim HEAD alone pins `v0.2.2`.
- Canonical matrix read in full: `/home/sdk6/Downloads/go_microservice_generator_validation_matrix.md`. C07/C08 require L1–L5, including non-destructive initialization, recovery, cancellation and real isolated integration. No gate was executed or newly qualified here.
- Redis persistence, replication, eviction policy, client retry behavior under actual failures, MongoDB write concern/topology, clock skew, and deployment supervision remain **unverified**. Storage acknowledgement does not itself prove survival of a storage-node failure.

Assessment validation: both `diff -qr` comparisons above returned exit 0; `git diff --check` returned exit 0. A local Markdown link check found all 25 relative link targets present, balanced code fences, and no trailing whitespace. No external hyperlinks, behavioral tests, container startup, or queue operations were executed. Final status was only this new document in the shared repository and the unchanged pre-existing generator default-pin edit. No source, tests, dependencies, Git configuration, or history changed.

## 2. Current architecture

Source references below use repository-relative paths and line numbers at the revisions above. `S` means shared module; `G` means generator. Cross-repository generator references identify the repository and source path; interpret them at the recorded generator revision above.

| Ref | Source and function | Verified mechanism |
|---|---|---|
| R1 | S [queue.go](../../pkg/db/queue/queue.go), `NewQueue` lines 62–120; `Enqueue` 140–199 | Injected caller-owned Redis client, JSON serialization, `LPUSH` to `Queue.Name`, optional per-queue breaker. Prefix check at 78 slices `name[0:6]`: nonempty names shorter than six bytes panic. |
| R2 | S [queue.go](../../pkg/db/queue/queue.go), `Dequeue` 204–332 | `BRPOP` or `RPOP` removes a list entry before JSON decoding. No receipt/ack API; malformed data is already gone. Empty pop is distinguished from error. |
| R3 | S [queue.go](../../pkg/db/queue/queue.go), `Requeue` 336–359; `RequeueWithLimit` 363–420; `Retryable` 567–570 | Callback-driven new enqueue; errors only logged. Bounded helper increments payload-provided attempt count, discards above a positive limit; nonpositive limit is unlimited. No DLQ write. |
| R4 | S [worker.go](../../pkg/db/queue/worker.go), `StartWorker` 81–131; `processNextItem` 133–278 | One goroutine per call; no join handle. Reuses supplied `itemType` pointer (177). Inclusive retry loop means `RetryCount + 1` executions (218–260), sleeps are not cancelable. Processor has no context parameter (16). |
| R5 | S [breaker.go](../../pkg/circuitbreaker/breaker.go), `ExecuteContext` 119–138; `beforeRequest` 142–170; `GetState` 239–243 | Breaker changes open to half-open only inside a new execution attempt. `GetState` does not advance it. Worker open-state pre-check skips that attempt (R4:159–173). Breaker timeout is an open interval, not a per-operation deadline. |
| M1 | S [mongoqueue.go](../../pkg/db/mongoqueue/mongoqueue.go), `Job` 41–52; `New` 91–135; `Enqueue` 180–199 | BSON document with ObjectID, status, retry count and timestamps. Enqueue creates a fresh ID internally; inserts `pending`, immediately eligible. Queue owns a background-derived cancellation context, not the constructor caller context. |
| M2 | S [mongoqueue.go](../../pkg/db/mongoqueue/mongoqueue.go), `EnsureIndexes` 140–166; `claimJob` 272–297 | Atomic `FindOneAndUpdate` on `status=pending AND lock_until<=now`, sorted by `created_at`; sets processing/deadline/start time. No owner/token/renewal or expired-processing branch. |
| M3 | S [mongoqueue.go](../../pkg/db/mongoqueue/mongoqueue.go), `processJob` 301–323; `handleSuccess` 325–345 | Synchronous processor gets `max(LockDuration-2s,1s)` timeout. Completion is an update by `_id` only using queue context; errors logged, matched count ignored. |
| M4 | S [mongoqueue.go](../../pkg/db/mongoqueue/mongoqueue.go), `handleFailure` 347–416 | Increment in memory then persist failure count/error/status/delay. Delay `min(2^retries,60)*BackoffUnit`. Terminal at `Retries>=MaxRetries`. Optional insert into DLQ followed by main delete, not atomic. |
| M5 | S [mongoqueue.go](../../pkg/db/mongoqueue/mongoqueue.go), `Start` 203–212; `Stop` 216–232; `workerLoop` 238–267 | Configurable goroutine pool, polling sleeps on empty/error; no breaker. Stop cancels and waits up to 30s without forcibly stopping handlers. No processor panic recovery. |
| G1 | G queue.go.tmpl (repository `microservice_template_generator`, `internal/templates/internal/db/queue.go.tmpl`), `InitializeQueue` 21–38 | Startup only calls `Health` (Redis `PING`, R1 file:553–563); no enqueue/dequeue. F02 remains corrected. |
| G2 | G worker.go.tmpl (repository `microservice_template_generator`, `internal/templates/internal/services/worker.go.tmpl`), 14–41; services.go.tmpl (repository `microservice_template_generator`, `internal/templates/internal/services/services.go.tmpl`), 119–142 | Generated `Job` lacks `Retryable`; exhaustion callback invokes `RequeueWithLimit(...,4)` anyway and therefore rejects the payload. Processor is an intentional application stub returning nil; no cancellation parameter. Callback effects are separate from job success. |
| G3 | G mongoworker.go.tmpl (repository `microservice_template_generator`, `internal/templates/internal/services/mongoworker/mongoworker.go.tmpl`), 29–91 | Three workers, 5m lease, max failure count 3, 2s polling. Application callbacks wrap the processor and run **before** shared persistence. Unknown job comment says immediate DLQ (119), but returns ordinary error and receives normal retries. |
| G4 | G main.go.tmpl (repository `microservice_template_generator`, `internal/templates/cmd/main.go.tmpl`), 87–99, 205–220, 260–302; readiness.go.tmpl (repository `microservice_template_generator`, `internal/templates/internal/services/readiness.go.tmpl`), 11–35 | Readiness uses separate Redis `PING`/Mongo ping, not worker progress, expired claims or queue permissions. Starts workers before serving. Mongo client-close hook precedes worker-stop hook. Shared [server.go](../../pkg/webserver/server.go):74–83 executes hooks in registration order before HTTP draining (A7). |
| G5 | G config.go.tmpl (repository `microservice_template_generator`, `internal/templates/internal/config/config.go.tmpl`), 53–59, 97–102; G2 | Advertised generated worker concurrency/task timeout fields are loaded but not used by `WorkerService.Start`; one goroutine is started. Mongo parameters are separately hardcoded in G3. |

Existing references [Redis queues](../guides/queues.md) and [MongoDB queue](../guides/mongodb-queue.md) already disclose many limits. This document models failure windows and a proposed recovery contract; it does not replace those API references. Redis is lists, not Streams. MongoDB `WorkerCallbacks` is declared but not configured/invoked by the shared loop; generated wrappers provide separate, pre-persistence callbacks.

## 3. State transitions

### Redis — current, verified from R1–R4

```text
caller payload --JSON/LPUSH--> pending list entry
pending --RPOP/BRPOP--> removed bytes --decode--> in-memory item
                                    \--decode error--> removed/lost
in-memory item --processor success--> OnSuccess callback --> forgotten
in-memory item --failure--> in-memory delay/retry (up to RetryCount+1 calls)
exhausted --OnError callback, if configured--> optional new LPUSH or discard
panic anywhere in processNextItem --> recover/log/PanicHandler --> next iteration
```

No intermediate durable processing state exists. Handler success is not an acknowledgement operation; removal already occurred. Pending list order is FIFO for LPUSH/RPOP, but retries, parallel workers and producer ambiguity destroy completion-order guarantees. Worker retries pass the same mutable item, so later attempts can see prior processor mutations. Reusing `itemType` across jobs can retain omitted JSON fields; sharing it across worker calls can race or mix jobs (R4:177–220). These are inferred consequences of pointer reuse, not runtime results from this assessment.

`RequeueWithLimit` persists only what the payload serializes; local retry counters do not survive process death. Its requeue cycle limit is distinct from `RetryCount`. The generated Job does not satisfy that interface (G2), so default generated failure handling currently discards after local exhaustion. A recovered panic does not invoke ordinary exhaustion handling. A panic in the custom panic handler itself is not caught by a second recovery boundary (R4:141–157).

### MongoDB — current, verified from M1–M5

```text
insert pending(retries=0, lock_until=now)
pending and deadline elapsed --atomic claim--> processing(deadline=now+lease)
processing --handler nil, UpdateOne succeeds--> completed
processing --handler error, failures<MaxRetries, update succeeds-->
    pending(retries++, lock_until=now+backoff)
processing --handler error, failures>=MaxRetries, update succeeds-->
    dead_letter in main --> optional DLQ insert --> optional main delete
processing --crash/ack-write failure/canceled final update--> processing forever
```

**Verified:** expiration does not create an eligible claim because `status=pending` remains mandatory. No supplied sweeper repairs this. Completion/failure writes match `_id`, not claim ownership. Current atomic claims prevent two concurrent pending claims on the same document; this does not fence an old processor after manual repair or future recovery. `failed` is exported but not used by the worker state machine. Pending counts include delayed jobs, not just eligible jobs (M1 file:171–173).

Failure count increments only on a returned handler error followed by successful persistence. `MaxRetries=3` therefore terminates after three reported failures, unlike Redis's three *additional* local retries. Constructor nonpositive values become defaults, so zero cannot disable retries (M1:95–109). Delayed pending jobs and retry counts survive worker restarts if storage retains them. Processing jobs do not recover after restart.

## 4. Failure-window matrix

Entries marked **I** are failure consequences inferred from the verified operations cited. They are not executed fault tests. The proposed column is the recommended target, conditional on the storage durability assumptions in section 7.

| Failure window | Redis current result / recovery | MongoDB current result / recovery | Proposed contract |
|---|---|---|---|
| Before enqueue completes | Serialization failure writes nothing; a transport error may be ambiguous (R1, I). No producer deduplication. | Insert error may be ambiguous; caller cannot reuse internal ID on next Enqueue (M1, I). | Distinguish definite rejection from uncertain acceptance; optional caller job ID supports idempotent producer retry. Never promise no duplicates after an uncertain write. |
| Storage accepts enqueue; caller loses confirmation | Retried enqueue may duplicate list entry (R1, I). | Retried API call creates a fresh ID/document (M1, I). | Stable enqueue identity and documented deduplication scope, or explicitly retain ambiguity and require business deduplication. |
| Before claim | Pending entry remains subject to storage retention; no handler effect (R2). | Pending document remains, including persisted delay (M2). | Pending work remains durable within configured storage guarantees. |
| Immediately after claim / claim reply lost | Pop has removed item; no recovery; possible silent loss (R2, I). | Document becomes processing even if client receives an error; stranded forever (M2, I). | Atomic durable reservation, token and deadline; eventual reclamation when worker services resume. |
| During handler / process crash | Item only in memory: lost; returned errors retry locally (R4, I). | Processing document retained but stranded; panic has no recovery and an unhandled goroutine panic can terminate process (M3/M5, I). | Recover panic at job boundary, preserve claim; failure/reclaim retry within persistent budget. |
| Side effect succeeded, ack not persisted | No ack exists. Crash before success callback loses that callback; error return can repeat prior effects (R4, I). | Completion failure only logged; document stays processing. Generated success callback has already run (M3/G3, I). | Ack after handler success; uncertain ack allows later duplicate execution. Applications must make business effects idempotent. |
| Retry scheduling fails | Enqueue failure callback logs and returns; item lost. Local sleep/counters disappear on restart (R3/R4, I). | Update failure leaves processing; no recovery. Persisted pending retry does survive restart (M4, I). | One conditional atomic retry transition; keep claim recoverable on failure, never release first then enqueue. |
| Dead-letter transition interrupted | No built-in DLQ; bounded helper discards (R3). | Main terminal update, DLQ insert, delete are separate; terminal main record may remain, or both copies exist. Snapshot can carry stale timestamps (M4, I). | Canonical terminal record remains inspectable; optional archive is idempotent/reconcilable, never sole evidence before confirmed write. |
| Shutdown during processing | Context checked only at outer loop; no join, handler context, or cancelable retry waits. Retry may continue after cancel; requeue can fail on canceled context (R4, I). | Cancellation reaches processor and also final writes; canceled persistence strands processing; Stop timeout does not kill handler (M3/M5, I). | Stop claiming on cancel; bounded finalization or lease recovery; A7 joins workers before closing storage. |
| Temporary storage outage | Worker logs/sleeps; open-state pre-check can block half-open recovery forever unless another operation on same queue breaker executes (R5). Pop outcome can be ambiguous. | Polling resumes after errors, but prior claimed jobs remain processing. Final-write errors are logged only (M2–M5). | Bounded retries for storage operations; resume probes; retain/reclaim reservations. Outage duration bounds availability, not data loss. |
| Concurrent claims | Redis pop assigns each stored entry to one consumer, but separate duplicate entries can execute. Shared destination pointers can interfere (R2/R4, I). | Atomic pending claim excludes another claimant; no owner check on later writes (M2–M4). | Fresh decoded item per delivery, conditional token-based transitions, stale acknowledgements rejected. |
| Lease expires while handler is still running | No lease exists. | No automatic second claim currently; manually requeued item may execute concurrently and old worker can overwrite state (M2/M3, I). | At-least-once permits overlap after expiry; token fences queue writes, not external effects. Require idempotency and cooperative bounded handlers. |
| Malformed/poison message | Removed before decode; error logged, raw payload included (R2:312–320); permanently discarded. | Returned processor errors exhaust to terminal; decode error after server-side claim may strand malformed processing document (M2, I). | Preserve/quarantine invalid payload with safe error metadata; no silent discard or unlimited retry. |

## 5. Delivery guarantee analysis

### Redis

**Verified:** atomic list removal prevents another pop of that same entry, but there is no recoverable claim. **Inferred:** this is a best-effort processing queue with at-most-once removal and possible repeated handler calls; neither at-most-once business execution nor at-least-once processing holds. Optional requeue can produce unlimited cycles, and enqueue outcome ambiguity can duplicate entries. Cancellation is not a retry stop boundary inside the current handler loop. No storage-loss tolerance follows from using Redis; persistence/replication and no-eviction policy must be deployment prerequisites.

### MongoDB

**Verified:** one document is atomically claimed from eligible pending work, and explicit handler failures persist a delay/count. **Inferred:** this supplies recoverable *data*, but not automatic abandoned-work recovery. Current behavior does not qualify as at-least-once processing. Completion errors, decode-after-claim errors, shutdown and worker crashes can strand a document indefinitely. Retry counters are durable only after the update succeeds. There is no heartbeat, ownership token or conditional acknowledgement.

Neither backend can atomically commit arbitrary handler side effects and queue acknowledgement. A future retry after uncertain completion may repeat effects. SQL/outbound HTTP transactions and idempotency remain application responsibilities; no distributed transaction or exactly-once claim is proposed.

## 6. Recovery design alternatives

| Backend / alternative | Benefit | Cost and limits | Recommendation |
|---|---|---|---|
| Redis: only document loss and fix breaker/cancellation | Small diff, unchanged bytes/keys | Still loses popped work; cannot claim at-least-once | Useful prerequisite, insufficient as F14 closure. |
| Redis: reliable reservations alongside existing list API | Keeps established payloads and pending ordering; localized package change | Requires stable per-job identity, atomic multi-key transitions, processing/deadline metadata, migration boundary | Preferred bounded direction. Keep legacy Dequeue explicitly destructive. |
| Redis: Streams consumer groups | Existing pending-entry and consumer-group mechanisms | New key type/data format/API/admin model; still needs retry/DLQ/idempotency policy and migration | Valid broader option; not the minimum default proposal. |
| Mongo: add expired status to claim filter only | Makes abandoned documents eligible | Stale processors can ack/retry another owner's job; crash loops evade failure count; unsafe alone | Reject as complete correction. |
| Mongo: fenced claims and bounded reclamation within claim loop | Reuses collection/status API; no separate recovery service | Add token/delivery metadata, conditional writes/indexes, explicit lease policy | Preferred. |
| Mongo: separate sweeper and heartbeat system | Centralized recovery/long-handler support | More background lifecycle and shutdown dependencies | Defer unless fixed bounded leases cannot serve intended workloads. |

For Redis, a bare `RPOPLPUSH` followed by separate lease registration leaves a new crash gap. The reliable path must atomically create the reservation and its recoverable metadata. One candidate is bounded Lua transitions over an ID-ready list, payload/state hash and deadline/delayed sets; blocking convenience must not compromise that atomic boundary. Polling with bounded delay is acceptable initially. Do not remove by serialized payload: identical jobs need distinct IDs. Multi-key Redis Cluster support requires colocated keys/hash tags or an explicit unsupported-topology declaration. This is a new internal reliable protocol, not a silent reinterpretation of the public destructive pop.

MongoDB can reclaim directly in atomic claims using eligible pending or expired processing predicates, replacing claim tokens and incrementing persistent delivery counters. A matching ownership token must be required for success, retry, terminal transitions and renewal if introduced. Matched-count zero is stale ownership, not success. Clock/deadline policy must be documented; short leases cannot enforce handler termination. Processor timeout minimum currently can exceed a tiny lease; validate lease policy rather than assuming its safety margin always holds.

## 7. Recommended A6.2 contract

These are **proposed decisions**, not implemented guarantees. Approval is required before selecting the reliable Redis migration and retry policies.

1. **Target:** at-least-once delivery attempts until confirmed completion or an inspectable terminal disposition, provided accepted work survives the configured storage policy, storage becomes available, workers resume, and the persistent retry budget is not exhausted. This is not a promise that every job eventually succeeds.
2. **Identity:** immutable job ID and payload per enqueue. A retry must not serialize handler-mutated data as the original job unless an explicit application API requests replacement. Fresh decoded instances per delivery. Producer deduplication is separate; unknown enqueue outcome remains explicit unless a caller ID is supplied.
3. **Reservation:** atomic claim records owner token, deadline and delivery count before handler invocation. No network success acknowledgement may imply claim durability beyond storage configuration. Multiple consumers must not concurrently own an unexpired token.
4. **Acknowledgement:** handler success triggers conditional durable completion; only confirmed completion is acknowledged. Ack failures stay recoverable. A duplicate ack with the same completed token may be idempotent; stale token cannot affect a new delivery. Observability callbacks must be labeled handler outcome versus persisted completion, never treated as a durable ack themselves.
5. **Retry:** persist bounded attempts and next eligible time atomically with release; no gap between removal and retry scheduling. Separate processing failures from claim deliveries/reclamations so repeated crashes cannot evade the budget. Preserve legacy Redis local `RetryCount` semantics in legacy mode; choose one explicit persisted budget for reliable mode rather than multiplying local and callback retries. Preserve Mongo's existing failure-count meaning and add a separately named bounded delivery/reclamation policy if required.
6. **Recovery:** worker claim path performs bounded reclamation; deadlines are data, not timers that silently expire storage records. No workers means no reclamation progress until restart. Storage failure preserves the last durable state. Retry/ack handling uses bounded operation contexts; cancellation cannot imply successful persistence. A7 owns when callers stop/join and close resources.
7. **Terminal failures:** malformed payload, exhausted budget and explicitly permanent errors become inspectable terminal records. No silent discard. Mongo main collection terminal status is canonical; optional dedicated DLQ is an idempotent archive keyed by job ID, with no requirement for a replica-set transaction. If the existing physical move is retained instead, it requires its own reconciled two-phase contract and additional evidence.
8. **Ordering:** FIFO among immediately eligible pending entries is best effort; delayed retries, reclaims and concurrency do not guarantee completion order or global strict FIFO. No priority guarantee follows from payload fields.
9. **Safety:** lease expiry can cause overlapping business execution; no token can undo an old handler's external effects. Application idempotency is mandatory for repeatable side effects. Initial bounded contract can omit heartbeat renewal if handlers must honor a configured deadline; ignored cancellation remains a documented risk.
10. **Breaker:** allow eligible half-open execution through the breaker, including workers operating alone. An independent readiness client cannot unstick a different queue instance's breaker. Do not add a retry around an ambiguous destructive operation and call it recovery.

### Recovery ownership

| Responsibility | Owner | Boundary |
|---|---|---|
| Durable transitions, IDs, tokens, counters, retry deadlines, terminal state | Shared queue backend | Atomic storage operations; explicit result/error. |
| Lease expiration eligibility and bounded reclamation | Shared queue claim/recovery path | Runs with workers, restart-safe; no independently unmanaged daemon required. |
| Handler execution, panic boundary, cancelable retry waits | Shared worker | Receives cancellation; no forced goroutine termination. Redis legacy context-less Processor must remain compatible; reliable/context-aware entry point may be additive. |
| Business idempotency, handler correctness, permanent-error classification | Application | Queue cannot guarantee side-effect atomicity. |
| Start/stop requests, join order, HTTP drain, connection cleanup | Application composition/A7 | Stop admission, cancel/join workers, then close caller-owned clients. A6 provides hooks/status necessary to support it. |
| Non-destructive connectivity readiness | Generated HTTP composition | Ping only; not proof of queue processing/recovery health. |
| Archive reconciliation/retention | Explicit queue maintenance policy | Needed only if physical DLQ copying remains; do not imply an existing sweeper. |

## 8. Compatibility and migration impact

### Redis — significant storage/semantic compatibility risk

Keep `Enqueue`, `Dequeue`, `Processor` and callback signatures source-compatible; do not silently turn legacy Dequeue into a lease without a receipt the caller can acknowledge. Reliable operation needs additive receipts/claim-ack operations or a separate opt-in queue/worker constructor. Legacy consumers retain documented loss-prone behavior; generated reliable workers must use the new path explicitly after a shared release.

Current list values are raw JSON and can be identical; new reliable IDs/metadata cannot be inferred from serialized content. Use a versioned namespace or a defined offline conversion with unique IDs for each occurrence. Never run old destructive consumers and reliable consumers on the same ready queue. Migration: stop producers/consumers, inspect existing entries, import each pending occurrence without dropping duplicates, verify counts/payloads, switch producers/consumers together, retain an audited rollback boundary. Blindly copying then restarting both queues duplicates work; draining with old workers retains their loss windows. Already popped lost jobs cannot be recovered retrospectively. Queue prefix normalization must preserve established valid names; fix the short-name panic without an unannounced key rename.

Automatic Redis command replay on uncertain writes must be examined against the exact client version/configuration before enabling reliable claims. Do not promise producer exactly-once or durable delivery through failover without separate storage evidence. Existing `Purge`, `Remove`, `Length`, `Peek` need explicit scope for new ready/processing/delayed/terminal keys; an old DEL-only purge is not a reliable-queue reset.

### MongoDB — additive schema, coordinated worker rollout

Keep Job's existing BSON fields/status labels and public processor signature. Add claim token/owner-generation and delivery metadata as needed. Old pending documents lack them and should be claimable through explicit missing-field defaults; do not reset persisted retries. Existing processing records without ownership require a controlled legacy-reclaim rule. Verify malformed/missing deadlines instead of guessing they are safe to execute.

Stop old workers before enabling reclamation: old `_id`-only completion can overwrite new owners. Add/verify indexes for the expired-processing predicate separately from existing pending index, with deployment permissions/cost documented. Preserve normal MaxRetries meaning; do not reinterpret previously failed jobs by resetting counters. Existing main terminal and physical DLQ duplicates require inventory by ID before changing archival behavior. Retaining canonical main dead letters changes storage retention/inspection expectations and must be documented; no schema migration is implemented here.

### Generator

G2's non-Retryable Job/callback mismatch needs a local correction consistent with the selected shared retry contract. G3 success callbacks should not claim persisted completion before ack. Existing public generated service methods can remain while routing through additive shared APIs. Do not claim per-job `delay_ms`, `priority`, or payload `retry_count` enforcement: worker handler (repository `microservice_template_generator`, `internal/templates/internal/api/handlers/worker.go.tmpl`):257–269 merely embeds these fields; R4 does not schedule from them. Activating new scheduling capabilities is outside the minimum recovery fix.

A6.2 shared changes require a separate shared-module release, then an explicit generator pin upgrade and generated compatibility qualification. Local replacement tests validate unreleased code only. Current published `v0.2.2` remains the baseline during assessment.

## 9. Validation plan

### Existing evidence capabilities (inspected, not executed)

- **C07:** maintained `S1-WORKER`, `S3-DB-WORKER`, `S3-CACHE-WORKER`, `S3-RICH`, `S3-MAX` map Redis generation and L2 checks. Queue startup regression (repository `microservice_template_generator`, `internal/generator/queue_startup_test.go`):8–33 inspects generated AST for Health-only initialization. It is a useful non-destructive contract, not an enqueue/delivery test.
- **C08:** `S1-MONGO-WORKER`, `S3-MAX`, `S6-LOCAL-MONGO` cover Mongo worker combinations/import modes. `S1-MONGO` tests the connector, not queue behavior.
- The generated integration template (repository `microservice_template_generator`, `internal/templates/internal/services/mongoworker/mongoworker_test.go.tmpl`):1–136 uses explicit `integration` tag, pinned `mongo:7.0.16`, Testcontainers dynamic port, container readiness plus Mongo ping, unique database/collections, cleanup registration, and stop-before-disconnect. It verifies three executions (two failures then success), persisted completion/retries, claimed status/payload, no DLQ, and worker stop in that cooperative case. It directly constructs the shared queue, so does **not** exercise generated MongoWorkerService callback/composition behavior.
- `make validate-generated-integration-mongo` reuses the maintained runner; mongo.go (repository `microservice_template_generator`, `internal/validation/mongo.go`):11–42 selects tagged retry test with race, preserves L2, reports L4 separately and records infrastructure/dependency blockers. Existing runtime/image/readiness failure marker is `MONGO_INFRA_BLOCKED`; genuine behavior failures must remain FAIL.
- Mongo contract tests (repository `microservice_template_generator`, `internal/generator/mongo_contract_test.go`) check tags, no external endpoint fallback, dependency/import consistency and ordinary test isolation. No shared queue/mongoqueue package test files or Redis Testcontainers suite were found. MSSQL Testcontainers exists but provides no queue evidence.
- No crash-after-claim, stale-ack, lost-ack, DLQ-failure, concurrent-reclaim, restart or storage-outage suite currently qualifies C07/C08 L5. No campaign was executed here; historical passing L2 or Mongo retry runs do not establish those contracts.

### Required executable contracts

| Assertion | L3 deterministic tests | L4 isolated infrastructure | L5 operational evidence |
|---|---|---|---|
| Enqueue/claim/success ack | Serialization, transition decisions, receipt identity, fresh instances, context and error propagation | Real atomic Redis/Mongo claims and persisted completion, final payload/count checks | Restart worker after accepted enqueue; retained work remains eligible. |
| Failure/delay/exhaustion/DLQ | Inject failures, fake clock for eligibility/backoff bounds; distinguish crash and processing counters | Persist retry delay and counts across queue reconstruction; canonical DLQ state and archive failure | Poison jobs terminate without blocking others; repeated crashes exhaust bounded delivery budget. |
| Crash after claim | Simulate claimed receipt with no ack; stale receipt update rejected | Abandon claim in worker/process A; worker B reclaims after controlled expiration | Kill an isolated worker subprocess after claim barrier, restart and observe recovery; no external queue. |
| Side effects before lost ack | Inject ack error and prove claim retained; idempotent completion/stale-token results | Write an idempotency marker, lose/delay ack, reclaim and prove duplicate delivery is possible but marker remains unique | Controlled process interruption at side-effect/ack boundary; no exactly-once assertion. |
| Concurrent workers / lease expiry | Token comparison, per-delivery item isolation; race tests | Barrier-controlled competing claims, only one current token; old holder cannot complete or reschedule new claim | Slow/ignoring-cancel processor exceeds lease; document overlap and idempotency responsibility. |
| Storage unavailable | Inject operation errors without false success; cancelable waits, breaker probe recovery | Temporarily disconnect/pause disposable service with bounded restore/cleanup; assess uncertain claim/ack writes | Worker-only recovery after outage; inspect all pending/processing/terminal IDs for loss. |
| Cancellation / shutdown | No new claim after cancel, no retry sleep after cancel; handler error and panic cleanup | Cancel in-flight handler, final persistence or eventual reclaim; rows/documents/clients remain inspectable | Stop/join before client close under A7; timeout must report incomplete join, not success. |
| Backward compatibility | Decode old JSON/BSON, preserve names/counts, invalid identifiers rejected/no panic | Import old pending entries/documents, including identical Redis payloads and legacy Mongo claims | Coordinated stopped-worker migration/restart drill; old/new consumers must not mix. |
| Generated composition | Startup remains read-only; callbacks distinguish handler outcome from ack | Exercise actual generated wrapper against isolated backend, not only shared queue | Readiness/connectivity does not claim worker progress; worker stop path and app shutdown remain separately qualified. |

Pure tests can cover clocks, policies, validation and injected errors; they cannot prove Redis Lua atomicity, Mongo update predicates, driver behavior during interruption or persistence. Use real pinned disposable Redis and existing Mongo Testcontainers patterns, random resource names and mapped ports, bounded contexts, cleanup registered before assertions, and explicit integration tags. Never use developer localhost services or accept an arbitrary endpoint fallback. Recovery tests should use barriers and controlled stored deadlines rather than long arbitrary sleeps.

Reuse the authoritative registry/scenario IDs and reports; extend narrowly with separately selectable Redis integration and richer Mongo assertions. Preserve core L0–L2 checks. Record source revision, local-versus-published dependency, commands, exit codes, generated config, logs, container creation/termination and remaining evidence gaps. Missing runtime is BLOCKED, absent behavior tests are NOT RUN/NOT VERIFIED, and a reproducible contract violation is FAIL. L2 success never supplies L4/L5 evidence.

## 10. Implementation slicing proposal

These are bounded proposals for A6.2 review, not authorized implementation work or a rewrite of A7.

| Unit | Layer / scope | Prerequisites | Independent acceptance evidence |
|---|---|---|---|
| Redis execution prerequisites | Shared queue: safe name prefix, fresh item allocation, cancelable waits and breaker recovery probe; preserve legacy API | Existing legacy behavior documented | Deterministic/race tests; isolated worker recovers from open breaker without an external Health call. Does not claim reliable delivery yet. |
| Redis durable reservation protocol | Shared queue: explicit reliable opt-in, versioned data, ID/token/deadline, atomic claim/ack/retry/terminal operations | Approve key/migration and retry semantics | Real Redis atomicity, stale ack, identical-payload isolation, crash/lease recovery; old Dequeue remains documented destructive. |
| Redis generated integration | Generator: reliable worker selection, removal of incompatible payload callback retry, callback meaning and local compatibility tests | Corrected shared API and release/pin decision | Existing C07 scenarios L1–L2 plus generated isolated L3/L4 behavior; retain F02 startup check. |
| Mongo ownership and reclamation | Shared mongoqueue: tokens, eligible expired processing, conditional terminal/retry writes, delivery budget, indexes | Approve legacy-processing handling and fixed-lease limits | Atomic concurrent claims, expired lease reclaimed, stale completion rejected, crash budget persists. |
| Mongo finalization and terminal integrity | Shared mongoqueue: report failed persistence, bounded finalization, panic policy and authoritative terminal record; idempotent archive if retained | Ownership contract | Injected persistence errors plus isolated ack failure, cancellation and DLQ interruption tests. |
| Mongo generated integration | Generator: truthful callback outcome, documented lease/retry configuration and integration assertions | Shared contract/release decision | Existing C08 scenarios and actual wrapper tests; no change to business processors. |
| Qualification and A7 handoff | Existing validation system and documentation | Backend units above | C07/C08 L3/L4 report; explicit L5 crash/restart evidence and remaining app stop/join dependency. No lifecycle redesign in A6.2. |

Backend units can progress separately. A reliable Redis path is a focused component extension, not a two-line bug fix; approve its compatibility boundary before implementation. Mongo filter-only reclamation is smaller but unsafe without fencing, and must not be shipped as full F14 closure.

## 11. Open questions requiring decisions

1. Approve additive reliable Redis mode with legacy destructive Dequeue retained, or authorize a breaking major-version queue API/storage migration? Is Redis Cluster a supported topology requiring same-slot key design now?
2. What persisted delivery/crash budget and lease bounds are required? Keep existing processing-failure counts separate; choose explicit defaults before changing retry behavior. Are handlers bounded enough to defer heartbeat renewal?
3. For MongoDB, approve canonical in-main dead letters with optional idempotent archival, or require physical removal with a reconciled move contract? What handling is acceptable for existing dead-letter duplicates and ownerless processing records?
4. Is caller-supplied enqueue identity/deduplication required now, or is producer outcome ambiguity explicitly acceptable with application business keys? Existing APIs do not eliminate that ambiguity.
5. What storage durability, write concern, eviction and clock assumptions will the supported deployment contract require? Without these decisions, qualify worker-recovery behavior separately from node-failure durability.

All other boundaries are clear: no exactly-once effects, no real-queue startup probes, no silent adoption of new shared versions, and no global lifecycle redesign in this assessment.
