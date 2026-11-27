# Portable Task-Queue Contract

**Node:** CONS-01 — System Node | **Layer:** Architecture  
**Revision:** 1.0 consolidation baseline | **Status:** Locked architectural decisions; engineering qualification pending  
**Scope:** `go_shared_module` and conforming adapters; ANT explicitly excluded.

This node exists to specify backend-independent task-queue behavior. It is distinct from [Redis adapter architecture](redis_queue_architecture.md), which specifies native storage mechanics, and ecosystem governance (repository `microservice_template_generator`, `docs/architecture/versioned_ecosystem_governance.md`), which governs release and consumer adoption. The three documents together are CONS-A. Decision IDs refer to the locked conversation baseline; invariant and qualification IDs remain stable for CONS-B.

## 1. Contract and boundaries

A task queue assigns one logical unit of work to competing consumers. It is not a broadcast, event-history or independent subscriber-group abstraction. Accepted jobs receive at-least-once delivery attempts, conditional on accepted storage surviving, infrastructure recovering, maintenance progressing and workers resuming. Bounded budgets may terminally dispose a job without a handler invocation. No exactly-once execution or external side-effect guarantee is provided. Applications must design their own idempotency for external effects. Native durability differs by backend.

The portable queue layer owns identity and effective policy resolution; the common worker owns local admission, classification, execution, cancellation and lifecycle; the maintenance engine owns scheduling of bounded maintenance work; the adapter owns durable guarded state changes, storage, fencing and outcome reconciliation. An application submits jobs, registers handlers, configures policies and receives results; it does not manipulate native storage identifiers. Adapters must explicitly declare capabilities and reject unsupported required configuration, never silently downgrade guarantees.

Core: submit, reserve, authorize execution, acknowledge, retry, terminal failure, voluntary release, controlled interruption, recovery, promotion, health and bounded retention/capacity. Recovery and promotion may be internal adapter operations. Optional and not initially required: scheduled submission, priorities, batches, automatic renewal, producer deduplication, cancellation of queued jobs, replay, strict ordering, partitioning, transactional submission, ordered downstream fencing and subprocess isolation. Eligible FIFO is best effort, not strict ordering. The exact Go interface and capability identifiers remain engineering design.

## 2. Identity and envelope (D02.2; PBC-EXT01)

| Identity | Authority | Lifetime |
|---|---|---|
| Logical Job ID | Portable layer generates UUID by default; caller override only where explicitly supported | Logical job lifecycle |
| Business reference | Application, optional | Domain-defined |
| Delivery token | Adapter, unique opaque value per valid reservation | One reservation |
| Physical identifier | Adapter | Storage representation |

Required envelope: stable logical ID, job type, opaque immutable payload, creation timestamp; effective validated policy snapshot is persisted with the job. Envelope version is recommended; correlation and bounded metadata are optional. Decode fresh payload state per delivery; no mutation of the authoritative payload by handlers. Redis supports both identity modes. Caller IDs require validation and collision protection; a conflicting retained identity cannot overwrite or create a second active job. A conflict alone proves neither identical payload nor successful original acceptance. Once retained evidence expires, historical reuse cannot necessarily be detected. This is not producer deduplication. Return the logical ID even when submission outcome is indeterminate. UUID variant, ID bounds and metadata encoding remain engineering details.

## 3. Lifecycle and outcome contract

Stable states: Ready, Reserved (unauthorized or authorized), Delayed, Completed (logical, bounded receipt), Dead letter. Exactly one authoritative recoverable active payload exists at stable boundaries. A delivery is a valid reservation; an execution authorization is durable permission for one local invocation, not proof that invocation actually occurred.

| Operation | Guard and durable result |
|---|---|
| Submit | Validate envelope, effective policy, capability and capacity; accept Ready or explicitly reject. |
| Reserve | Eligible job, valid protocol and available applicable budgets; establish fresh ownership; D + 1. |
| Authorize | Valid current ownership, sufficient remaining execution window and budgets; E + 1 once per token; confirm before invocation. |
| Ack | Authorized successful execution and valid ownership; complete, release active capacity, retain bounded receipt. |
| Retry | Valid authorized failure disposition; F + 1 once; persist eligibility and delayed state, or terminalize on exhaustion. |
| Fail | Valid terminal authority; record F only for an authorized execution failure; preserve bounded terminal evidence. |
| Voluntary release | Valid reservation before authorization; V + 1 once; restore eligibility unless allowance exceeded. |
| Controlled interruption | Valid ownership; authorized handler stopped or demonstrably never started; retain E, do not automatically increment F or R; restore eligibility only if budgets permit. |
| Recover | Authoritatively abandoned reservation; invalidate old authority; R + 1 once; restore ready/delayed eligibility or terminalize. |
| Promote | Persisted eligibility reached; move to Ready without consuming active capacity or counters again. |
| Cleanup | Apply bounded terminal retention; never expire active jobs. |

Outcome categories: confirmed success; confirmed rejection (including capacity or unsupported capability); ownership lost; temporary unavailable only where no commit is known; indeterminate where a mutation may have committed. Never blindly retry a potentially committed submission; reconcile from authoritative evidence. Repeated dispositions cannot duplicate transitions or counters. A matching completion receipt can confirm a repeated acknowledgement of the same finalized delivery. Missing/expired evidence is not proof of rejection or success. No handler invocation after ambiguous authorization until confirmed and ownership remains valid; local engine prevents duplicate invocation for the same authorization. Fencing protects queue transitions, not external side effects.

Transport outcome, authoritative backend mutation and a valid portable transition
are distinct. A transport error does not prove non-execution; successful decoding
does not establish protocol validity. Confirmed rejection requires evidence that
the applicable mutation did not commit; temporary unavailability is appropriate
only when non-commit is established. A potentially committed mutation remains
indeterminate pending applicable authoritative reconciliation. Protocol/integrity
failures are distinct from handler execution failures. Unknown or incomplete
outcomes do not justify F or any other portable counter increment without
authoritative evidence. The outcome categories above are unchanged; exact result
interfaces and timing/classification rules remain W1-E01/W1-E02 engineering.

## 4. Persistent accounting (D03; D04.12; PBC-EXT02/03)

| Counter | Increment boundary | Default |
|---|---|---|
| D | Valid reservation established | Diagnostic only |
| E | Confirmed execution authorization before invocation | 5 |
| F | Authorized failed execution durably recorded with disposition | 3 |
| R | Abandoned reservation authoritatively resolved | 3 |
| V | Orderly pre-authorization release resolved | 2 releases restore eligibility; third terminal |

All counters start at zero, are monotonic, and survive physical storage changes. 0 <= F <= E <= D; 0 <= R + V <= D. E may overlap R for a delivery; V is exclusive of E and R for that delivery. Observed handler errors are reported immediately as telemetry, not separately committed to persistent F. Inspection, retries of committed operations, promotion and uncommitted infrastructure errors do not increment counters. Unknown job type or malformed payload may terminalize before authorization without F. Each delivery allows at most one authorization and one resolution. The fifth authorized execution may succeed; exhaustion of E prevents further authorization, not successful completion. Third F or R terminalizes. V=2 does not block reservation or authorization; the third pre-authorization release terminalizes with V=3. No refund of E on interruption.

Every resolved nonterminal reservation consumes E, R or V; no unbounded reservation churn. The previous D04 derived bound of ten valid reservations is retained as a conservative bound under default policy and conforming transitions, not an independent admission limit. For example, at most four nonterminal E-bearing reservations, two R-only and two V-only can precede a final reservation under the stated terminal rules; ten is a conservative bound, not a tight one. Avoid using the bound as a policy gate. Structural corruption and outages can stall progress; no wall-clock completion guarantee.

## 5. Policy and classification (D03.6–14; D04.2/8/14)

Precedence: application defaults → queue overrides → job-type overrides. Snapshot effective portable parameters before acceptance; no per-submission overrides in core. Validate limits and timing, reject invalid combinations. A snapshot does not freeze executable custom Go classifier code; compatibility of classifier changes is an application responsibility. Custom classification cannot override ownership, structural integrity or budget enforcement.

| Outcome | Default |
|---|---|
| Ordinary handler error | Retryable |
| Explicit permanent error | Terminal |
| Recoverable handler panic | Permanent; configurable separately |
| Confirmed execution timeout | Retryable; configurable separately |
| Invalid payload / unknown type | Terminal job-local defect |
| Queue infrastructure unavailable / ambiguous disposition | Separate infrastructure outcome; reconcile |
| Shutdown-induced cancellation | Controlled interruption if handler stopped and ownership valid |
| Ownership lost | Cancel; recovery resolves abandoned ownership |

Business dependency failures observed within a handler may be classified as execution failures. Timeout signals cancellation, not physical termination. Classifier precedence and simultaneous cancellation/error races need explicit engineering rules and tests; no silent classification change is authorized.

Retry: fixed or exponential, exponential default; base 5s, cap 120s. Recovery: separate exponential, base 2s, cap 30s. For recorded failure or recovery number n, upper bound B=min(cap,base*2^(n-1)); equal jitter range [max(base,B/2), B]. Default F and R limits mean only first two delays are applicable. Persist confirmed eligibility once with the guarded transition, using backend-authoritative time or equivalent. Reconciliation must not redraw delay or extend eligibility. Fixed-delay semantics, random source and numeric validation are engineering details.

Terminal reason taxonomy: EXECUTION_BUDGET_EXHAUSTED, FAILURE_BUDGET_EXHAUSTED, RECOVERY_BUDGET_EXHAUSTED, VOLUNTARY_RELEASE_BUDGET_EXHAUSTED, PERMANENT_FAILURE, HANDLER_PANIC, EXECUTION_TIMEOUT, INVALID_PAYLOAD, UNKNOWN_JOB_TYPE. Preserve final counters, contributing conditions and bounded sanitized diagnostic context. Primary reason precedence remains to be specified. Structural corruption is an integrity error, not an invented job failure. DELIVERY_BUDGET_EXHAUSTED is removed from mandatory core.

## 6. Ownership and timing (D04)

Ownership validity is backend-native but must fence stale or expired reservations. Redis and MongoDB use lease profiles; brokers may use qualified session ownership. Fixed leases initially; automatic bounded renewal optional and deferred. For leases, backend time must be strictly before expiration and token must match for any authorized mutation. Expiration alone invalidates ownership even before recovery. Local monotonic time conservatively bounds execution; do not assume synchronized worker/backend wall clocks. Backend clock discontinuity and failover are qualification concerns.

Require explicit execution timeout and applicable ownership duration; resolve finalization margin from documented validated rules or overrides. Job-level timing and recovery policy are snapshotted. At authorization, remaining ownership must cover execution timeout plus finalization margin. If insufficient, controlled release or recovery; no authorization. Worker must account for elapsed request/response time and not invoke on a locally expired window. There is no atomic boundary between remote authorization and local invocation; arbitrary pauses can still create stale physical execution. Exact timing formulas and observation strategy remain engineering requirements.

Deployment settings (not per-job): concurrency, maintenance cadence/batch/assignments, shutdown mode/grace, health thresholds and infrastructure operation timeouts. Bounded maintenance cycles must provide fair coverage, progress, errors and lag. Recovery is independent of business-worker availability; recover to eligible storage, not a maintenance-owned execution reservation. Recovery latency depends on expiry, maintenance lag, delay and dispatch; no hard SLA.

## 7. Worker lifecycle

Acquire local execution capacity before admitting work where possible. Stop admission before shutdown drain/cancel; reconcile in-flight reservations and authorizations. Immediate mode cancels active handlers; graceful mode drains within bounded grace then cancels. Separate handler and finalization contexts; finalization is still bounded by ownership and shutdown. A cooperative handler may return success while ownership valid; record success or an independent failure normally. A handler stopped by shutdown may be rescheduled via controlled interruption, retaining E. Unauthorized reservations use voluntary release. Nonterminating handlers retain their occupied local slots until actual return; do not detach and replace them. On detected ownership loss cancel context and prohibit further worker disposition. Local cancellation cannot prevent all concurrent external side effects. Report deadline-exceeded/incomplete shutdown honestly; only report fully stopped when local executions have returned. Client closure ordering belongs to A7. Optional subprocess isolation deferred.

A confirmed reservation received after admission cancellation must not automatically
start a new handler invocation. Retain and reconcile its authoritative outcome
under the applicable reservation/release/interruption rules; cancellation is not
proof that the reservation did not commit. This clarification introduces no new
counter, result type or temporal formula.

## 8. Invariant reference index

Normative portable invariants (cross-reference Redis document for physical implementation):

| IDs | Binding requirement |
|---|---|
| I01–I02 | Stable logical identity; one authoritative recoverable payload at stable boundaries. |
| I04–I09 | Capacity follows active job; no silent active eviction; bounded completion/dead-letter retention; explicit saturation rejection; bounded concurrent-safe maintenance. |
| I12–I19 | Conditional infrastructure guarantees; valid ownership; no partially registered delivery exposure; recoverability; no double accounting or transitions; evidence-backed outcomes; fail closed on structural corruption. |
| I21–I27 | Maintenance preserves invariants; distinct monotonic counters; one authorization per delivery; confirmed authorization before invocation; durable F; once-only R. |
| I28–I33 | Infrastructure errors distinct; exhaustion does not invalidate valid completion; stable policy and eligibility; mandatory guarantees override classifier; bounded portable terminal reasons. |
| I34–I39 | Valid ownership and token; expiration fences; authoritative time; adequate authorization window; once-only recovery; stable recovery eligibility. |
| I40–I49 | Cancellation not termination; retained slots; stop admission first; distinct finalization context; no E refund; persistent V; bounded cycles; stable timing; observable maintenance; honest shutdown. |

## 9. Conformance index (requirements, not evidence)

| IDs | Required behavior |
|---|---|
| Q01–Q07 | Submission, distinct logical identity, concurrent ownership, ack prevents redelivery, stale fencing, recovery, persistent retry count and delay. |
| Q08–Q14 | Terminal disposition, retention cleanup, capacity, cancellation, ambiguous outcomes, payload isolation, worker restart. |
| Q15–Q20 | Counter isolation, authorization, independent budgets, policy persistence, stable scheduling, portable classification. |
| Q21–Q26 | Expiry fencing, timing validation, once-only recovery, V accounting, accounting closure, controlled interruption. |
| Q27–Q30 | Cooperative cancellation, local concurrency containment, shutdown integrity, maintenance progress. |

L3 deterministic behavioral tests; L4 isolated real backend; L5 crash/restart and lifecycle evidence. Generated composition separately qualifies L1–L2 and applicable L3–L5. Qualification mappings are defined by CONS-04 in repository `microservice_template_generator`, `docs/validation/go_microservice_generator_validation_matrix.md`; RQ-* aliases are planning identifiers, not implemented runner scenarios. No claims of executed qualification.

## 10. Supersession and open items

PBC-EXT01 supersedes adapter-owned logical ID generation; EXT02 supersedes reservation-budget and three-counter proposals; EXT03 adds V to the four-counter model and closes nonproductive reservation paths. D05 supersedes indefinite legacy compatibility assumptions. Open engineering items: exact interfaces, classifier precedence, terminal primary reason order, timing derivation and loss detection, controlled interruption/release eligibility delay, bounded metadata/envelope limits and conformance fixtures. These are not authorization to change locked semantics. No code or deployment changes authorized by this document.

## Appendix A — Locked D03 and D04 decision register

| ID | Selection | Binding decision |
|---|---|---|
| D03.1 | Model B, extended by D04 | Distinct persistent counters; final model D/E/F/R/V. |
| D03.2 | Model B | Explicit execution authorization; delivery diagnostic. |
| D03.3 | A+ | Immediate observation, atomic persistent failure accounting. |
| D03.4 | A, reconciled | Independent budget enforcement. |
| D03.5 | B | Independent recovery limit of three by default. |
| D03.6 | C | Application-configurable classification. |
| D03.7 | D | Separate panic and timeout policies. |
| D03.8 | A | Separate queue infrastructure failures. |
| D03.9 | C | Fixed or exponential retry. |
| D03.10 | C | Bounded equal jitter with minimum delay. |
| D03.11 | C | Application, queue and job-type policy hierarchy. |
| D03.12 | A | Snapshot effective policy at submission. |
| D03.13 | A | Standardized terminal reasons and bounded context. |
| D03.14 | Revised B | Five E, three F; D diagnostic. |
| D04.1 | C | Portable ownership with backend-specific profiles. |
| D04.2 | C | Application, queue and job-type lease policies. |
| D04.3 | B | Backend-authoritative persisted time. |
| D04.4 | D | Fixed initial leases; optional renewal. |
| D04.5 | B | Sufficient remaining ownership plus finalization margin. |
| D04.6 | B | Explicit authoritative deadline for lease-based adapters. |
| D04.7 | B | Independent recovery into eligible storage. |
| D04.8 | C | Separate exponential recovery backoff, 2s base/30s cap/equal jitter. |
| D04.9 | B | Cancel handler context upon detected ownership loss. |
| D04.10 | D | Cooperative execution; optional subprocess isolation. |
| D04.11 | D | Configurable immediate or bounded draining shutdown. |
| D04.12 | C2 | Independent V; two successful releases, third terminal. |
| D04.13 | B | Bounded observable maintenance cycles. |
| D04.14 | D2 | Explicit workload timing; validated resolved operational timing. |

Accepted shutdown refinement: controlled interruption retains E, does not automatically increment F or R, and reschedules only after handler termination (or confirmed non-invocation) and while ownership remains valid. All D01/D02 decisions appear in CONS-02; all D05 decisions appear in CONS-03. The complete CONS-A set contains 68 decision IDs.
