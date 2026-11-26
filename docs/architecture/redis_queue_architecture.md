# Reliable Redis Task-Queue Adapter Architecture

**Node:** CONS-02 — System Node | **Layer:** Architecture  
**Revision:** 1.0 consolidation baseline | **Status:** Locked design; feasibility and qualification pending  
**Scope:** A6.2.2b, `go_shared_module`; Redis 7.2 minimum protocol baseline.

This node exists to realize the [Portable Task-Queue Contract](portable_task_queue_contract.md) using Redis-native storage and guarded transitions. It is distinct from the portable behavioral contract (what must happen) and versioned ecosystem governance (repository `microservice_template_generator`, `docs/architecture/versioned_ecosystem_governance.md`) (how changes are released and adopted). The portable contract owns policy semantics; this document owns Redis mechanics. ANT is excluded. This is not an implementation contract or a claim of a functioning reliable adapter.

## 1. Locked Redis decisions

| ID | Selection | Binding design |
|---|---|---|
| D01.1 | A | One stream and consumer group per logical queue. |
| D01.2 | A | Application-scoped, versioned, cluster-aware keys. |
| D01.3 | A | One authoritative payload at stable lifecycle boundaries. |
| D01.4 | A | Supplement only state not adequately supplied by Streams. |
| D01.5 | A | Separate delayed storage and guarded reinsertion. |
| D01.6 | B | Immediate completed payload cleanup; bounded completion receipts. |
| D01.7 | A | Dead-letter age, count and byte limits. |
| D01.8 | A | Active count and payload-byte limits. |
| D01.9 | A | Explicit saturation rejection. |
| D01.10 | D | Independent maintenance engine; embedded initially, dedicated deployable boundary. |
| D01.11 | 7.2 | Redis 7.2 protocol baseline; no Redis 8-specific path. |
| D01.12 | C | Qualified shared and dedicated infrastructure profiles. |
| D02.1 | A | Lua EVALSHA with EVAL fallback. |
| D02.2 | D | Portable hybrid identity; Redis supports validated caller ID. |
| D02.3 | A | Single guarded admission transition. |
| D02.4 | A | Nonblocking XREADGROUP in guarded reservation, subject to feasibility gate. |
| D02.5 | A | Unique opaque fencing token per delivery. |
| D02.6 | A | Fenced completion with receipt. |
| D02.7 | A | Guarded delayed transfer. |
| D02.8 | A | Single-job guarded promotion. |
| D02.9 | A | Guarded bounded dead-letter transition. |
| D02.10 | A | State-based reconciliation. |
| D02.11 | A+ | Prevalidate, safe mutation ordering, targeted repair and intent records where required. |
| D02.12 | D | Concurrent-safe, statically partitionable maintenance. |
| D02.13 | A | Idempotent initialization; immutable protocol manifest. |
| D02.14 | A | Quarantine job-local defects; fail closed on structural corruption. |

D03 and D04 extend D02 with execution authorization, release and controlled interruption. D05 supersedes earlier assumptions of indefinite compatibility; isolated legacy storage and immutable historical releases remain required.

## 2. Logical storage model

| Logical structure | Responsibility |
|---|---|
| Protocol manifest | Immutable protocol identity, namespace and structural compatibility; distinguish empty initialization from missing structures in populated namespace. |
| Stream | Ready and reserved authoritative payloads; physical stream entry ID distinct from Job ID. |
| Consumer group / PEL | Native delivery and pending tracking, not portable budget authority. |
| Supplementary metadata | Logical identity/location, current token, explicit expiration, authorization state, D/E/F/R/V, effective policy, transition evidence and accounting as needed. |
| Delayed payload storage | Authoritative payload during delayed state. |
| Eligibility index | Bounded candidate selection for promotion; backend-time eligibility. |
| Dead letters | Terminal payload, final counters, reason and bounded diagnostic metadata. |
| Completion receipts | Job ID, finalized delivery identity, completion timestamp and expiration; no payload or handler output. |
| Capacity metadata | Active count/payload bytes; independent terminal retention accounting. |
| Targeted intent state | Only where required to establish recoverable partial transitions. |

Exact key names, hash tags, structures, encodings, indices and script interfaces are engineering work. All keys needed for one queue transition must share a cluster slot by design. Namespace includes application/environment/protocol/queue identity. Do not claim Redis Cluster qualification from naming alone. Distinct queues may be independently assigned to maintenance instances; no intra-queue partitioning or cross-queue atomicity is required.

## 3. Transition protocol

The following is a binding logical transition specification, not executable command ordering. Every mutation must validate protocol identity, applicable state, token and time, relevant counters and capacity before destructive operations. Authoritative payload preservation and recoverability take precedence over reducing metadata.

| Transition | Required Redis-specific effect |
|---|---|
| Initialize | Idempotently provision empty namespace/group; reject incompatible or unexplained partially initialized/populated state; no dequeue health probe. |
| Submit | Guard identity conflict and capacity admission; create stream entry and supplementary state; increment active count and payload bytes once. |
| Reserve | Nonblocking native group delivery plus fenced registration, explicit backend-time deadline and D increment without concurrent interleaving; do not expose partially registered delivery. |
| Authorize | Check token, unexpired lease, adequate remaining window, E/F/R budgets and authorization state; record E once; confirm before handler invocation. |
| Ack | Verify authorized live token; retain bounded receipt tied to finalized delivery; acknowledge/delete stream entry, remove obsolete state and release active capacity once. |
| Retry | Verify authorized failure; record F once; either terminalize or persist delayed payload, metadata and eligibility before removing old entry and pending reference; preserve active accounting. |
| Promote | Verify single eligible delayed candidate; insert new stream entry with same Job ID, counters and policy; remove delayed representation; unchanged active accounting. |
| Release | Pre-authorization valid token only; increment V; return eligible or terminalize at third default release; invalidate old ownership; unchanged active accounting unless terminal. |
| Interrupt | Authorized stopped/unstarted handler and live token; preserve E; return eligible only if budgets permit, otherwise terminalize. |
| Recover | Verify explicit lease deadline and expected reservation identity; resolve abandoned ownership exactly once; increment R; terminalize or persist recovery delay and restore eligibility independently of workers. |
| Fail | Guard authorized failure or permitted job-local/maintenance terminal path; preserve terminal disposition and bounded payload/context; remove active representation and release capacity once. |
| Retention | Bounded age cleanup and count/byte policy enforcement; never remove active payloads. |

The native PEL is useful for pending tracking, but its idle time and delivery count are not authoritative lease or portable accounting semantics. Reclamation must verify explicit persisted deadline and ownership under the guarded transition. Native claim or pending cleanup alone is not portable recovery. Missing payload or unexplained dangling PEL reference is an integrity error, not successful recovery. Recovery may use native commands where appropriate, but exact selection and acknowledgement sequence are not yet established.

Use backend-authoritative time for persisted deadlines and eligibility. For fixed leases, matching token AND backend time strictly before expiry are necessary for authorization and disposition. Local conservative monotonic deadlines, cancellation and timing requirements are defined in CONS-01. Redis failover/time discontinuity qualification remains open.

## 4. Mutation safety and reconciliation

Lua execution isolates commands from other clients but does not generally roll back writes following a runtime error. EVALSHA fallback must distinguish confirmed script-cache misses from uncertain mutations; automatic client retries of potentially committed operations require explicit analysis. Scripts must be bounded; no unbounded scans or repair loops.

| Failure boundary | Required behavior |
|---|---|
| Invalid preconditions or key types | Reject before mutation where detectable. |
| Native reservation succeeds, registration fails | Preserve pending payload; detect and resolve unregistered reservation; never expose it as authorized. |
| Destination payload write succeeds, source cleanup fails | Identify authoritative representation and incomplete transition; no double execution or accounting. |
| Terminal write succeeds, accounting/cleanup fails | Reconcile once-only disposition and capacity; prevent obsolete active entry from executing. |
| Response lost after mutation | Inspect authoritative state or receipt; confirm only supported outcome; otherwise indeterminate. |
| Storage memory exhaustion | Preserve recoverable data; reject unsafe work; explicit integrity/availability outcome, not silent loss. |
| Structural mismatch or missing payload | Fail closed on affected scope, emit diagnostic; no speculative reconstruction or destructive repair. |

A+ requires prevalidation, safe ordering, state-based reconciliation and targeted intent records where otherwise insufficient. No universal journal mandated. For each transition, enumerate write boundaries, authoritative-state selection, repair guards, repeated-operation behavior and accounting evidence; prove or test each relevant interrupted boundary. Temporary physical duplication is permissible during recoverable transitions, but not multiple authoritative active representations at stable boundaries. A partially applied script may violate stable-state invariants until reconciliation; block unsafe affected transitions rather than exposing inconsistent state.

Outstanding engineering issue: define whether a particular partially registered native pending entry counts as a valid reservation or a pre-reservation repair event. D increments only on valid fenced reservation; recovery accounting must not invent a prior valid delivery. Prevent repeated partial registration from causing uncontrolled churn or silent loss; qualification must exercise this case. This is an explicit gap, not a new locked policy.

## 5. Capacity and retention

| State change | Active count | Active payload bytes |
|---|---:|---:|
| Accepted submit | +1 | + payload size |
| Reserve / authorize | 0 | 0 |
| Retry / release / interruption / recover / promote (nonterminal) | 0 | 0 |
| Complete / terminal failure | -1 | - payload size |
| Terminal retention cleanup | 0 | 0 |

Enforce configured positive active job-count and payload-byte budgets and maximum individual payload. Logical byte accounting is not actual Redis resident memory. Include supplementary metadata, stream/index overhead, allocator fragmentation, temporary transition allocations and persistence overhead in benchmarks and infrastructure sizing. Leave sufficient headroom; noeviction does not prevent write rejection at memory limits. No silent active trimming, expiry or eviction, including blind MAXLEN trimming.

Receipts: bounded age, count, record size; oldest-first capacity cleanup; no credentials, payload or handler output. Capacity may shorten the reconciliation window; after expiration outcome can remain indeterminate. Dead letters: bounded age, count and retained bytes; oldest-first policy, enforce count/byte limits at terminal transition, not merely maintenance. Age cleanup may lag when maintenance unavailable. Exact numerical limits, record sizing and bounded cleanup algorithms remain open. In particular, terminal record larger than available DLQ capacity must have explicit validated disposition behavior; avoid silently dropping the newly terminal record. Resolve by validating limits against maximum record size or defining bounded inspectable terminal evidence, subject to review. No invented retention guarantee.

## 6. Maintenance, infrastructure and security boundary

Independent maintenance engine, embedded initially, independently executable interface. Static queue sets; overlapping assignments safe; fair bounded work per queue, no required leader election, dynamic discovery or coordinator. Recover expired reservations, promote eligible jobs, expire terminal records, clean safe inactive native metadata and inspect integrity. Candidate inspection may overlap; guarded transitions revalidate. Do not remove consumer metadata if it would discard pending work. Count/byte caps enforced synchronously where relevant, age cleanup periodic. Health uses nondestructive checks; expose last success, oldest expired/eligible age, errors and progress. No guaranteed recovery SLA.

Shared and dedicated Redis deployment profiles require qualified non-evicting storage, compatible Redis 7.2 command support, capacity headroom, appropriate persistence/replication and operational access. Shared cache workloads must not undermine queue durability or capacity; logical database separation is not resource isolation. Durability claims conditional on acknowledged storage surviving; failover, persistence and replication behavior must be measured/qualified rather than assumed. Exact ACL/permissions, persistence configuration and network failure model are engineering and deployment profile requirements. Redis 8 features not required, newer versions require their own qualification evidence. No additional mandatory broker/service.

## 7. Invariants and evidence links

| IDs | Redis realization |
|---|---|
| I01–I03 | Stable logical ID, one authoritative payload, native Streams metadata where sufficient. |
| I04–I08 | Active accounting invariant, no silent eviction, immediate completion cleanup, independent terminal limits, explicit rejection. |
| I09–I12 | Concurrent bounded maintenance, key co-location, 7.2 baseline, conditional infrastructure guarantee. |
| I13–I21 | Guarded live ownership, no partial delivery exposure, recoverability, once-only accounting and transitions, evidence-backed outcomes, fail closed, bounded scripts, maintenance parity. |
| I22–I33 | Implement portable counters, authorization, failure and recovery accounting, policy snapshot, delay and terminal reasons from CONS-01. |
| I34–I49 | Implement explicit leases, expiration, authoritative time, recovery and release/interruption; cooperate with worker timing/lifecycle requirements. |
| I53–I55 | Isolated versioned protocol and explicit capability checks (CONS-03). |

Q01–Q30 apply to Redis; do not redefine them from native counts. L3 deterministic behavioral contracts, L4 isolated real Redis 7.2, L5 process interruption/restart, stale ownership and lifecycle tests. C07 in CONS-04 (repository `microservice_template_generator`, `docs/validation/go_microservice_generator_validation_matrix.md`) covers Redis queue/worker; C06 cache remains distinct. Generated composition is separately qualified. No destructive initialization or testing against user localhost data. Use isolated containers, unique namespaces, bounded waits and cleanup. Retain source revision, Redis/client versions, configuration, test outcomes and evidence paths. No claims of passed gates here.

## 8. Engineering prerequisites and scope exclusions

| ID | Outstanding requirement | Required resolution |
|---|---|---|
| RED-F01 | Nonblocking XREADGROUP within Lua | Isolated Redis 7.2 feasibility test before full adapter; targeted decision refinement if unsupported. |
| RED-F02 | Existing Go Redis client behavior | Inspect actual dependency; test script invocation/decoding, context cancellation, retry policy and ambiguous replies. |
| RED-F03 | Complete mutation model | Exact keys, state encoding, commands, failure boundaries, intent records and repair; failure injection. |
| RED-F04 | Capacity/retention edge cases | Explicit size bounds, terminal oversize policy, bounded cap enforcement and memory headroom measurement. |
| RED-F05 | Timing/recovery | Time source behavior, conservative deadlines, candidate indexing, recovery and cancellation tests. |
| RED-F06 | Operational profiles | Validate shared/dedicated requirements, persistence/replication failure model, ACL, maintenance lag and throughput. |
| RED-F07 | Legacy retirement | Coordinate actual internal imports and generator replacement; no migration tooling or ANT changes. |

RED-F identifiers are consolidation-local references, not previous findings IDs. Detailed engineering design, code, benchmarks and qualification are not yet performed. Deferred: automatic renewal, producer deduplication, ordered downstream fencing, full operation journal unless required, Redis Cluster qualification, dynamic maintenance coordination/failover, intra-queue partitioning, subprocess isolation, formal recovery SLA. No legacy-data mutation authorized.
