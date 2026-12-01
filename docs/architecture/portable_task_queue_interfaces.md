# Portable Task-Queue Interfaces and Identity

**Node:** PBC-ENG01 — engineering extension of CONS-01 | **Layer:** Architecture  
**Revision:** 1.0 | **Status:** Locked design; implementation and qualification pending  
**Accepted:** 2026-11-26 | **Work package:** W1-E01 | **Prerequisite:** P-ENG01 (design closed)  
**Owner:** `go_shared_module/docs/architecture/portable_task_queue_interfaces.md`

This extension exists to translate the portable behavioral contract into Go-facing boundaries that independent adapters, common engines and conformance fixtures can implement. It is distinct from [CONS-01](portable_task_queue_contract.md), which owns behavioral guarantees, and [CONS-02](redis_queue_architecture.md), which owns Redis-native mechanisms. It resolves the interface and identity items of CONS-01, not its remaining policy or temporal engineering items. D01–D05, PBC-EXT01–03 and RED-EXT01 remain binding. No production implementation or qualification is claimed here.

## 1. Authority and ownership

The shared module provides library implementation semantics; the consuming application owns runtime instances and operational lifecycle; the configured backend owns durable state. A generated application is an independent deployment, not a remotely managed instance of the shared-module repository or generator. There is no central queue registry, control plane, runtime GitHub dependency or automatic module upgrade. Embedded or independently deployed maintenance is application-owned. LOCAL and REMOTE are development/dependency resolution modes, not runtime ownership modes.

The PBC defines mandatory guarantees. Optional capabilities are implemented and qualified features of a supporting provider, not work delegated to application developers. Providers may be adapters, execution engines or composition. Portable optional features have common semantics; adapter-specific extensions may have separate APIs and configuration. Generation exposes only implemented, qualified, composable combinations for the selected dependency/profile. A developer selects/configures supported features, supplies infrastructure and business handlers, and manages business-side idempotency; they do not implement missing reliability mechanisms. Unsupported required capabilities fail generation/startup, without fallback or downgrade. Availability today must not be inferred from a capability identifier or a target architecture.

Core remains a competing-consumer task queue, conditional at-least-once delivery attempts; bounded budgets can terminalize before invocation. No exactly-once external effects, strict FIFO or centralized operational ownership. All references below are implicitly scoped to a bound queue namespace.

## 2. Package and dependency boundaries (P01–P04, P31)

```text
pkg/queue/                 # thin application-facing producer façade
  contract/                # portable types, validation, adapter interfaces
  policy/                  # effective policy resolution, classification/timing
  worker/                  # common execution engine
  maintenance/             # common maintenance engine
  redis/                   # reliable Redis adapter
  mongo/                   # reliable MongoDB adapter
```

One existing Go module. Allowed dependencies: contract → standard library and justified foundational dependencies; policy → contract; façade → contract, policy; worker → contract, policy; maintenance → contract; adapters → contract and native clients/utilities (reuse common policy validators/calculations where required, never import worker or maintenance). Application composition injects concrete adapters into façade and engines. No concrete adapter import in portable code; no circular imports. Exact internal filenames are not prescribed.

| Responsibility | Owner |
|---|---|
| Identity preparation, defensive snapshot, common validation, policy resolution | Façade using shared contract/policy rules |
| Authoritative admission, capacity, collisions, persistence, protocol guards | Adapter |
| Local slots, fresh decode, execution, classification, cancellation | Worker |
| Static queue assignment, configuration, resource construction | Application |
| Fair scheduling across assigned queues, maintenance lifecycle and observability | Maintenance engine |
| Bounded native maintenance, guarded transitions, reconciliation and repair | Adapter |

Adapter validates portable input even if caller bypasses façade. Queue handles bind a logical name and application/environment/protocol namespace at initialization; operations do not accept an arbitrary queue name. Handles may share an application-owned runtime and connection profile. Closing a handle cannot close shared resources. Redis uses the dedicated client required by RED-EXT01; no client per job/worker/queue requirement. Numeric pool sizes remain open.

## 3. Identity, envelope and validation (P05–P08, P19–P22, P33–P34)

| Identity | Authority and scope |
|---|---|
| JobID | Stable logical ID within bound queue; default portable UUID v4 before submission; caller override only if supported and enabled |
| SubmissionAttemptID | Independently generated during preparation; retained across reconciliation of original admission |
| ReservationAttemptID | Independently generated before each new logical reserve invocation; retained during reconciliation |
| OwnershipToken | Unique opaque adapter-generated fencing value per valid delivery, not a job or attempt ID |
| Consumer identity | Portable attribution of worker/consumer instance; not fencing authority |
| Physical identifier | Native adapter detail; never required by business handler |

Attempt identities correlate operations, not ownership or durable success. They are not universal journals, permanent producer deduplication or delivery counters. New prepared admissions and genuinely new reservation attempts receive new attempt IDs. Use canonical lowercase hyphenated UUID v4 for generated job/attempt IDs; caller IDs retain exact case and spelling. Identity collisions never overwrite or silently become successful upserts. Evidence of original admission must match the submission attempt, not just job ID or equal payload. Retained evidence is bounded and may expire. No automatic replacement job ID on collision or ambiguous outcome.

### 3.1 Bounds

All lengths are bytes, not rune counts. Required identifiers match `[A-Za-z0-9][A-Za-z0-9_.-]*`; reject invalid UTF-8 where text is required, invalid syntax, lengths and empty required values. No trimming, case folding or silent normalization. Native encoding must safely preserve identity and namespace; raw interpolation is not authorized.

| Field | Portable bound |
|---|---|
| Job ID / job type | 1–128 ASCII bytes each |
| Queue name | 1–64 ASCII bytes |
| Correlation ID | optional, ≤128 UTF-8 bytes |
| Business reference | optional, ≤256 UTF-8 bytes |
| Payload format | 1–64 ASCII bytes |
| Payload schema version | optional, ≤64 ASCII bytes |
| Metadata | ≤16 entries, ≤4,096 bytes aggregate (sum of key/value bytes) |
| Metadata key | 1–64 ASCII bytes |
| Metadata value | ≤512 UTF-8 bytes |
| Ownership token | nonempty, ≤256 opaque bytes |
| Submission / reservation attempt ID | canonical UUID v4 |
| Diagnostic message | ≤512 UTF-8 bytes, sanitized |

Payload size is subject to explicitly configured admission limits, not an additional universal constant. Payload format/schema and metadata keys are ASCII; their exact vocabulary is not an additional business schema registry. Consumer identity uses the same bounded identifier representation as JobID (engineering representation choice, not a new policy budget). Diagnostic codes/reasons are defined portable identifiers; diagnostic references use the correlation bound. Do not include secrets, credentials, raw payloads or unbounded native errors in diagnostics.

### 3.2 Envelope

The following Go declarations specify public shapes, not executable source files. Types named as deferred below are semantic dependencies whose concrete fields are completed by their designated package. Named string types distinguish identities; opaque token storage may use a string as a binary-safe value, never assume UTF-8. Time values use UTC `time.Time` for durable timestamps. All map/slice fields crossing boundaries must be independently copied. Restricted values use private fields and copy-returning accessors; field tables describe logical content, not necessarily exported writable fields.

```go
type QueueName string
type JobID string
type JobType string
type SubmissionAttemptID string
type ReservationAttemptID string
type OwnershipToken string
type ConsumerID string

type Envelope struct {
    ID JobID
    Type JobType
    CreatedAt time.Time
    EnvelopeVersion uint32
    PayloadFormat string
    PayloadSchemaVersion string
    Payload []byte
    CorrelationID string
    BusinessReference string
    Metadata map[string]string
}

type Job struct {
    Envelope Envelope
    EffectivePolicy PolicySnapshot
}

type SubmissionRequest struct {
    ID JobID // empty requests generated identity
    Type JobType
    PayloadFormat string
    PayloadSchemaVersion string
    Payload []byte
    CorrelationID string
    BusinessReference string
    Metadata map[string]string
}
```

EnvelopeVersion starts at 1; zero/unsupported versions rejected. This concretizes the parent contract's recommended envelope version. CreatedAt is assigned before initial admission, preserved through reconciliation; not admission order or authoritative ownership time. Backend admission time may be recorded independently. Payload format required, application schema version optional; JSON is an optional convenience codec, not the core representation. Empty payload bytes are permitted if valid for the registered type. PolicySnapshot is immutable effective app → queue → job-type policy, stored with the admitted job; no per-submission overrides in core. Exact fields and timing/classification definitions are W1-E02, not native storage fields. Payload/schema version, envelope version, persisted adapter protocol and module version are separate dimensions.

`PreparedSubmission` is a restricted value containing Job and SubmissionReference, with copy-returning `Job()` and `Reference()` accessors. `Prepare` snapshots mutable data, assigns IDs and timestamp and resolves/validates policy without contacting backend. Its output is bound to the intended queue; cross-binding use is rejected. Adapter admission validates the prepared representation again. An adapter implementing the contract must be able to inspect validated prepared values. Fresh decode for each delivery/execution; handler mutations cannot modify durable payload, metadata, prepared input or other deliveries.

## 4. Go-facing interfaces

All types in the following signatures belong to `contract`, except the application Producer façade may be exposed from `queue`. `context.Context` is required on operations that contact a backend; `Prepare` and `Capabilities` are local operations. Constructors/configuration may return ordinary Go errors; mutations return exactly one authoritative typed result. The engine does not accept an arbitrary native client as the behavioral interface.

```go
type Producer interface {
    Prepare(SubmissionRequest) (PreparedSubmission, error)
    Submit(context.Context, PreparedSubmission) SubmitResult
    ReconcileSubmission(context.Context, SubmissionReference) SubmitResult
}
type Admission interface {
    Submit(context.Context, PreparedSubmission) SubmitResult
    ReconcileSubmission(context.Context, SubmissionReference) SubmitResult
}
type Reservation interface {
    Reserve(context.Context, ReserveRequest) ReserveResult
    ReconcileReservation(context.Context, ReservationAttemptID) ReserveResult
}
type Authorization interface {
    Authorize(context.Context, DeliveryRef) AuthorizationResult
    ReconcileAuthorization(context.Context, DeliveryRef) AuthorizationResult
    InspectOwnership(context.Context, DeliveryRef) OwnershipResult
}
type Disposition interface {
    Ack(context.Context, AckRequest) DispositionResult
    Retry(context.Context, RetryRequest) DispositionResult
    Fail(context.Context, FailRequest) DispositionResult
    RejectDelivery(context.Context, RejectDeliveryRequest) DispositionResult
    Release(context.Context, ReleaseRequest) DispositionResult
    Interrupt(context.Context, InterruptRequest) DispositionResult
    ReconcileDisposition(context.Context, DispositionReference) DispositionResult
}
type WorkerAdapter interface {
    Reservation
    Authorization
    Disposition
}
type Maintenance interface {
    Maintain(context.Context, MaintenanceRequest) MaintenanceResult
}
type CapabilityProvider interface {
    Capabilities() CapabilityProfile
}
type HealthProvider interface {
    Health(context.Context) HealthReport
}
type QueueAdapter interface {
    Admission
    WorkerAdapter
    Maintenance
    CapabilityProvider
    HealthProvider
}
type AdapterRuntime interface {
    Bind(context.Context, QueueBindingConfig) (QueueAdapter, error)
    Close(context.Context) error
}
```

`QueueBindingConfig` logically contains the queue name, namespace binding (application/environment/protocol identity), required/enabled capability selections and effective queue configuration. Adapter-specific connection and native configuration are supplied to the runtime constructor, not passed through portable mutation requests. Exact configuration schema and construction/closure integration W4; Bind validates initialized protocol/capability compatibility, does not silently repair incompatible or missing populated state. No independent handle transport-close method. `Close` is owned by composition; a close error or timeout is not proof of termination.

### 4.1 Reference and request shapes

```go
type SubmissionReference struct {
    JobID JobID
    AttemptID SubmissionAttemptID
}
type ReserveRequest struct {
    AttemptID ReservationAttemptID
    ConsumerID ConsumerID
}
type DeliveryRef struct {
    JobID JobID
    Token OwnershipToken
}
type DispositionReference struct {
    Delivery DeliveryRef
    Kind DispositionKind
}
```

References are scoped to the original bound queue; a reference is not proof of current ownership. Scope is retained internally in restricted values; bare references are interpreted only against the original binding. Backend must reject cross-queue misuse and enforce namespace/token uniqueness as applicable. `DispositionKind` has invalid zero and Ack, Retry, Fail, RejectDelivery, Release, Interrupt variants. It identifies original requested action, not necessarily resulting state. A delivery admits only one resolution; conflicting dispositions do not become identical merely because they terminalize the job. Reconciliation must establish matching original action where claimed, or remain indeterminate.

| Request type | Required logical fields |
|---|---|
| AckRequest | AuthorizedDelivery |
| RetryRequest | AuthorizedDelivery, classified failure, proposed delay (duration) |
| FailRequest | AuthorizedDelivery, classified terminal execution failure |
| RejectDeliveryRequest | Delivery (unauthorized), permitted job-local rejection reason and bounded diagnostic |
| ReleaseRequest | Delivery (unauthorized) |
| InterruptRequest | AuthorizedDelivery, stopped/never-invoked lifecycle evidence and interruption classification |

Failure classification and interruption evidence are typed policy-dependent records completed in W1-E02. They describe trusted worker observations, not cryptographic proof that a goroutine stopped. Retry delay proposal is validated against snapshot; backend commits eligibility using authoritative time once. Recovery backoff is adapter-owned under common policy. Reconciliation does not redraw delay. Request constructors validate shapes; adapters independently enforce guards. Worker retains original reference/action while uncertain; no conflicting or new disposition until justified by evidence. Exact native correlation persistence remains W2-E02/E03.

### 4.2 Delivery and authorization shapes

```go
type Counters struct { D, E, F, R, V uint64 }
type OwnershipProfileID string

type LeaseObservation struct {
    BackendObservedAt time.Time
    ExpiresAt time.Time
}
```

`OwnershipObservation` logically contains DeliveryRef, ownership profile, current validity/evidence status and fixed-lease observation when applicable. `Delivery` logically contains Job, DeliveryRef, OwnershipObservation, Counters and ReservationAttemptID. `AuthorizedDelivery` contains a Delivery snapshot plus confirmed authorization evidence and refreshed ownership observation. Both are restricted values with read-only/copy-returning accessors for those fields. Zero/invalid values cannot authorize execution or disposition. Exported validated construction/factory functions in `contract` must permit sibling adapter packages and conformance fixtures to construct these values after authoritative confirmation; private fields alone cannot establish provenance. The implementation may choose constructor names and internal representation, but cannot allow ordinary business handler inputs to masquerade as authorization. Backend guards remain mandatory; Go types are not a security boundary.

Initial profile `ownership.lease.fixed.v1` requires BackendObservedAt and ExpiresAt. A future session or renewable profile needs explicit qualified semantics, not fabricated timestamps. Worker records local monotonic request start and response receipt separately; never persist them as authoritative backend time. W1-E02 supplies conservative window calculations. Current validity is an observation, not an irrevocable guarantee; expiration fences even before maintenance. No handler may start after observable cancellation/stop or without confirmed authorization and sufficient conservative remaining window. No promise of atomic remote authorization-to-local invocation.

## 5. Results and evidence (P10, P13–P15, P23, P27, P35)

One authoritative mutation result; transport outcome, backend mutation and portable transition validity are separate facts. Redis W2-E01 demonstrated hidden replay, lost-response ambiguity and partial mutation; RED-EXT01 is binding for Redis. Do not expose native errors as portable decision categories.

```go
type OutcomeKind uint8
const (
    OutcomeInvalid OutcomeKind = iota
    ConfirmedSuccess
    ConfirmedRejection
    OwnershipLost
    TemporarilyUnavailable
    Indeterminate
)
type IntegrityStatus uint8
const (
    IntegrityUnknown IntegrityStatus = iota
    IntegrityNoKnownViolation
    IntegrityViolated
)
type Diagnostic struct {
    Code string
    Message string
    Reason string
    Reference string
}
type OutcomeInfo struct {
    Outcome OutcomeKind
    Diagnostic Diagnostic
    Integrity IntegrityStatus
}
```

Integrity is orthogonal, not a sixth outcome. No-known-violation is scoped to the observation, not a global proof of consistency. Unknown/invalid result fails closed. Diagnostic reason uses standardized terminal/rejection vocabulary, with W1-E02 defining precedence/contributing conditions. Native detail is available in controlled logs/evidence, sanitized. No ordinary error return on mutation methods; context cancellation, local validation and infrastructure failures are represented in the result with appropriate evidence. An invalid result received after possible mutation is indeterminate plus protocol diagnostic, not confirmed rejection.

| Outcome | Required evidence |
|---|---|
| ConfirmedSuccess | Matching authoritative transition established (or confirmed empty reserve) |
| ConfirmedRejection | Explicit guard/validation rejection and non-commit established |
| OwnershipLost | Current ownership authoritatively invalid; does not prove earlier mutation did not commit |
| TemporarilyUnavailable | Infrastructure failure with non-commit established |
| Indeterminate | Possible commit, partial mutation or insufficient evidence |

A runtime script/driver error, timeout, EOF, canceled context, malformed response or missing receipt is not independently proof of non-commit. No blind replay. Confirmed NOSCRIPT fallback is Redis-specific and separate from transport retry. Integrity failure can accompany uncertainty and must fail closed for affected operations.

### 5.1 Operation-specific results

The following is the normative logical field schema (optionals must encode presence explicitly, e.g. pointer or tagged value; zero values never imply evidence). A closed implementation can use structs with validated constructors rather than exposing invalid combinations freely.

| Result | Required logical fields |
|---|---|
| SubmitResult | OutcomeInfo, original SubmissionReference (thus JobID even on uncertainty), optional admission/state evidence |
| ReserveResult | OutcomeInfo, ReservationAttemptID, ReserveStatus, optional Delivery, optional historical transition evidence, recovery-transfer evidence if applicable |
| AuthorizationResult | OutcomeInfo, DeliveryRef, optional AuthorizedDelivery, optional historical authorization evidence, recovery-transfer evidence if applicable |
| DispositionResult | OutcomeInfo, DispositionReference, optional confirmed disposition/state/counters/eligibility evidence |
| OwnershipResult | OutcomeInfo, DeliveryRef, explicit ownership validity, optional OwnershipObservation |
| MaintenanceResult | Per-activity progress/evidence, integrity, continuation, observed lag and diagnostics (section 10) |

`ReserveStatus` has invalid/not-applicable zero, Reserved and Empty. Only ConfirmedSuccess + Reserved with valid current observation permits a Delivery; ConfirmedSuccess + Empty has none and proves only no immediately eligible work returned. Other outcomes have no executable delivery. A successful authorization must carry a validated AuthorizedDelivery with confirmed current observation before invocation; no authorized value on indeterminate or lost ownership. A successful disposition establishes the original action and actual resulting state, not a predicted state (e.g. Retry may terminalize). Submit success establishes original admission, not necessarily that the job remains Ready at reconciliation time. References survive cancellation and uncertainty. Diagnostic fields never override outcome.

Historical transition evidence explicitly distinguishes confirmed committed, confirmed not committed and unknown (zero); it must be scoped to the original reference/action. Current state/ownership observations are separately optional and evidence-qualified. This prevents reconciliation of an old authorization from granting a fresh execution window or misrepresenting OwnershipLost as historical non-commit. An adapter may return OwnershipLost with historical committed evidence; it must not provide an executable delivery. Evidence of past success without current authority is never sufficient for execution. These presence/tag choices clarify the already accepted result semantics, not an added outcome category.

## 6. Stable states and transitions (P11–P12, P25, P32)

Logical states: Ready, Reserved (authorized or unauthorized), Delayed, Completed, DeadLettered. State enum zero means unknown/invalid, not Ready. A state observation carries explicit validity/presence and optional counters, authorization flag and eligibility time as applicable. Native partial registrations, repair markers and inconsistent observations are not valid portable deliveries. Exactly one authoritative recoverable active payload at stable boundaries. Terminal evidence is bounded; absence after expiry is not proof of non-commit. No mandatory generic job-history API.

| Operation | Preconditions | Confirmed durable result | Counter delta |
|---|---|---|---|
| Submit | Envelope/policy/capability valid; no retained collision; capacity | Ready accepted | All zero |
| Reserve | Eligible job, valid protocol, applicable budgets; V=2 alone does not bar reservation | Valid Reserved, new token | D+1 |
| Authorize | Current unauthorized delivery, E available, adequate ownership window; repeat same confirmed auth idempotent | Authorization established once | E+1 once |
| Ack | Current authorized delivery; successful execution | Completed, release active capacity, bounded receipt | None |
| Retry | Current authorized delivery; classified execution failure | Delayed or terminal on exhaustion | F+1 once |
| Fail | Current authorized delivery; permitted permanent failure | DeadLettered | F+1 once |
| RejectDelivery | Current unauthorized delivery; invalid payload/unknown type | DeadLettered | None |
| Release | Current unauthorized delivery; orderly voluntary release | Ready/Delayed or terminal on exhaustion | V+1 once |
| Interrupt | Current authorized delivery; handler actually stopped or demonstrably never started; controlled interruption | Ready/Delayed if budgets allow, else terminal | E retained; no automatic F/R |
| Recover | Authoritatively abandoned valid reservation | Ready/Delayed or terminal; old token invalidated | R+1 once |
| Promote | Persisted eligibility reached | Ready | None |
| Retention | Applicable terminal evidence limits | Bounded terminal cleanup only | None |
| Reconcile | Original reference and applicable evidence | Resolution or continued uncertainty | No duplicate transition or increment |
| InspectOwnership | Known delivery reference | Evidence-qualified ownership observation | None |

Default limits E5/F3/R3; V allows two releases restoring eligibility, third increments V to 3 and terminalizes. D diagnostic, not an independent admission limit. 0 ≤ F ≤ E ≤ D; 0 ≤ R+V ≤ D. V exclusive of E/R per delivery; E and R may overlap. Last authorized execution can succeed. No E refund. Uncommitted infrastructure errors, speculative observations and incomplete native registrations do not create portable counters. Third F/R terminal; execution budget exhaustion prevents next authorization, not valid completion. Reason precedence, exact timing and interruption/release eligibility deferred to W1-E02. Terminal classifications preserve parent taxonomy and contributing conditions. No silent payload loss or active eviction.

## 7. Reconciliation and containment (P14, P22, P26–P28, P34–P36)

| Original invocation | Reference |
|---|---|
| Submit | JobID + SubmissionAttemptID |
| Reserve | ReservationAttemptID |
| Authorize | DeliveryRef |
| Disposition | DeliveryRef + DispositionKind |

Reconciliation observes or resolves original operation using authoritative evidence. It does not silently invoke a new business transition. Matching evidence can confirm commit, non-commit, loss of current authority or conflict; missing/expired evidence remains indeterminate. Explicit bounded repair may change backend state under its own protocol guards; never pretend repair was the original operation. Adapter must retain sufficient bounded correlation evidence for its qualified scope, without requiring a universal journal. Native mechanisms, retention horizons and proof of safe non-commit after delayed requests are open W2-E02/E03. An attempt ID alone does not make a repeated Reserve or Submit safe.

Worker acquires a responsibility slot before reserve. Pending calls, valid deliveries, unresolved reservations/authorizations and active handlers occupy the existing configured worker concurrency capacity; no separate unbounded ambiguity pool. An uncertain slot is released only after authoritative resolution that permits release, explicit qualified recovery transfer or actual worker termination. A recovery transfer is not simply logging/forgetting; result must carry an explicit evidence-qualified indication that adapter recovery owns the unresolved responsibility and no local handler may start. If no such evidence exists, retain slot. Transfer does not assert that original mutation committed or failed; it cannot release a live handler slot. Exact transfer proof, cadence and escalation are downstream engineering. No handler invocation on uncertainty. A live/noncooperative handler retains its slot until actual return, regardless of cancellation, loss of ownership or timeout. Incomplete stop must be reported honestly.

## 8. Business handler

```go
type Handler func(context.Context, HandlerJob) error
```

HandlerJob contains logical JobID, JobType, fresh payload bytes or independently decoded application object through typed wrappers, format/schema metadata, correlation/business reference and independently copied applicable execution metadata. Core raw handler receives bytes; typed codecs wrap it. No native client, physical identifier or fencing token. Registry belongs to application/worker; one handler invocation per confirmed authorization locally. Handler returns business outcome; worker classifies according to snapshot and approved classifier. Unknown job type and invalid payload handled pre-authorization. Panic/timeout/shutdown/error precedence W1-E02. No external side-effect exactly-once guarantee. Business handler error is not itself a durable F increment.

## 9. Capability contract (P16, P29, P37)

`CapabilityProfile` is a stable effective declaration for initialized handle; immutable/copy-returning. Logical fields: provider identity, adapter identity where relevant, PBC revision, qualified ownership profile, supported/enabled portable optional IDs, adapter-specific IDs, applicable configuration and infrastructure requirements. Application composition aggregates provider-specific capabilities and rejects missing required features. Mandatory guarantees are not flags; health degradation does not dynamically remove them. Capability declarations do not replace compatibility evidence or consumer approval under CONS-03 (generator repository `docs/architecture/versioned_ecosystem_governance.md`).

| Capability ID | Provider / architectural status |
|---|---|
| identity.caller-supplied.v1 | Adapter; Redis selected, Mongo qualification pending |
| submission.scheduled.v1 | Adapter; deferred |
| submission.batch.v1 | Adapter; deferred |
| submission.transactional.v1 | Adapter; deferred |
| submission.deduplication.v1 | Adapter; deferred |
| scheduling.priority.v1 | Adapter; deferred |
| ownership.renewal.v1 | Adapter/engine composition; deferred |
| job.cancellation.v1 | Adapter; deferred |
| job.replay.v1 | Adapter; deferred |
| ordering.strict.v1 | Adapter; deferred |
| queue.partitioning.v1 | Adapter/composition; deferred |
| fencing.downstream.v1 | Adapter/application integration; deferred |
| execution.subprocess.v1 | Execution engine; deferred |

IDs are typed stable identifiers, not implementation claims. Adapter-specific naming `adapter.<backend>.<feature>.v<version>`. Provider-aware composition distinguishes supported, enabled and qualified; a capability can be implemented without being qualified for a selected infrastructure/profile. Unknown or unsupported required IDs fail closed. Future optional APIs must be specified/implemented by their provider before exposure; no empty stub generated for developer completion. W4 queue-selection guide describes qualified choices, prerequisites, resource tradeoffs and unsupported combinations. W3 evidence governs qualification and version changes, including RED-EXT01 transport requalification. No mandatory remote capability lookup at runtime.

## 10. Maintenance, health and lifecycle (P17–P18, P30–P31)

`MaintenanceRequest` logically contains positive bounded work allowance and optional opaque continuation scoped to the bound handle. Context supplies bounded execution time. `MaintenanceResult` contains independent progress for recovery, promotion, retention and integrity, explicit completeness/uncertainty, continuation and observations of eligible/expired lag. Per-activity progress includes examined count, confirmed changed count, failed count, uncertain count; recovery additionally distinguishes restored versus terminalized, retention counts removed terminal records only. Counts describe this cycle, not lifetime totals; no speculative committed counts. An item examined may not transition. Failure and uncertainty are distinct. Continuation indicates more work known, none known at observation, or unknown; native cursor remains opaque. Adapter bounds actual scans, mutations and continuation storage, not just returned counts. Adapter owns fairness across maintenance responsibilities, common scheduler owns fairness across static assigned queues. Exact work-unit accounting, cursor limits and quotas W1-I04/backend design. A cycle does not require a business worker; concurrent overlapping assignments must remain safe without leader election or dynamic reassignment. No recovery SLA.

`HealthReport` provides separate evidence-qualified connectivity, readiness, integrity, maintenance progress/lag and observation completeness, with bounded diagnostics. Unknown is not healthy. Readiness concerns safe required operations, not just PING. Health is nondestructive: no job consumption, destructive test mutation or incompatible initialization. Exact health thresholds are deployment policy.

Stop admission first; reconcile outstanding reservation/authorization, drain or cancel according to configured mode; keep backend available for permitted finalization; use independent bounded finalization context constrained by current ownership and shutdown. Stop/join worker and maintenance before ordinary runtime closure; incomplete termination explicitly reported. Exact composition ordering including HTTP drain belongs to W4. No forced goroutine termination or detached replacement. Local monotonic clock, random/identity generators and synchronization seams may be injected for deterministic tests; backend authoritative time cannot be overridden by production callers. Native inspection and fault injection stay in qualification infrastructure, not business APIs.

## 11. Decision register (all accepted)

| ID | Choice | Binding selection |
|---|---|---|
| P01 | B | Shallow modular organization |
| P02 | B | Responsibility-based interfaces |
| P03 | B | Thin portable façade |
| P04 | B | Bound logical queue handles |
| P05 | A | UUID v4 |
| P06 | B | Bounded portable strings |
| P07 | B | Opaque bytes with explicit format/schema metadata |
| P08 | B | Defensive snapshot and fresh decode |
| P09 | B | Opaque token with explicit ownership profile |
| P10 | B | Explicit typed reservation outcome |
| P11 | B | Distinct authorized-delivery value |
| P12 | B | Explicit guarded disposition methods |
| P13 | B | Typed authoritative outcome results |
| P14 | B | Operation-specific reconciliation |
| P15 | B | Portable diagnostics with infrastructure visibility |
| P16 | B | Structured profiles and typed optional capabilities |
| P17 | B | Bounded maintenance-cycle interface |
| P18 | B | Controlled local seams and authoritative backend time |
| P19 | B | Common bounded formats |
| P20 | B | Portable creation time, separate backend time |
| P21 | B | Separate envelope and payload metadata |
| P22 | B | Distinct caller-known reservation-attempt reference |
| P23 | B | One authoritative typed mutation result |
| P24 | B | Restricted construction with mandatory backend guards |
| P25 | B | Separate guarded request shapes |
| P26 | B | Strict collision with separate reconciliation |
| P27 | B | Evidence-based outcome resolution |
| P28 | B | Bounded unresolved-operation slots |
| P29 | B | Stable effective capability profile |
| P30 | B | Structured per-responsibility progress |
| P31 | B | Separate handle, execution and runtime lifecycles |
| P32 | B | Stable logical states with explicit evidence validity |
| P33 | B | Supplemental portable limits |
| P34 | B | Distinct SubmissionAttemptID |
| P35 | B | Separate integrity condition |
| P36 | B | Use existing worker responsibility slots |
| P37 | B | Provider-aware qualified capabilities |

## 12. Traceability and closure

| Area | Existing invariants | Qualification requirements |
|---|---|---|
| Identity, payload, admission | I01–I02, I04–I08, I30 | Q01, Q02, Q10, Q13, Q18 |
| Reservation/ownership | I13–I19, I34–I39 | Q03, Q05, Q06, Q12, Q16, Q21–Q23 |
| Authorization/disposition/accounting | I22–I33, I44–I46 | Q04, Q08, Q15–Q17, Q19–Q20, Q24–Q26 |
| Evidence and reconciliation | I16–I19, I25, I28 | Q12, Q15, Q16 |
| Maintenance | I09, I21, I38–I39, I48 | Q06, Q07, Q09, Q23, Q30 |
| Lifecycle/containment | I40–I43, I49 | Q11, Q14, Q27–Q29 |
| Capabilities and composition | I55, I56–I58 | G01–G04 and applicable negative generation checks |

Cross-repository authority: generator `docs/validation/go_microservice_generator_validation_matrix.md` (CONS-04), `docs/architecture/architecture_decision_register.md` (CONS-05), `docs/architecture/implementation_roadmap.md` (CONS-06). Existing IDs and evidence levels unchanged; no new executed scenario. L3 deterministic assertions; L4 actual isolated backend; L5 lifecycle/crash evidence. W2-E01 26 experimental PASS assertions establish limited Redis feasibility and transport hazards, not Q conformance. RED-EXT01 accepted; production transport qualification still NOT RUN.

**W1-E01 / P-ENG01: closed at reviewed interface-design level.** P01–P37 accepted. No direct architectural contradiction requires reopening D01–D05. Interface shapes, result validity and responsibility boundaries are binding; implementation-level accessor/constructor spellings and deferred dependent record definitions are not a claim of compilable standalone Go code. The following residual engineering remains explicitly open:

| Item | Owner |
|---|---|
| Concrete PolicySnapshot, classification/interruption evidence, terminal precedence, timing and reconciliation cadence | W1-E02 / P-ENG02–04 |
| Reservation/submission correlation, bounded recovery transfer evidence, partial mutation repair, native protocol feasibility | W2-E02/E03, RED-F03–05 / X-ENG01 |
| Concrete portable types, validation, restricted construction/accessors and deterministic fixtures | W1-I01/I02, P-ENG05 |
| Maintenance work-unit accounting and continuation bounds | W1-I04 and adapter engineering |
| Application binding configuration, runtime lifecycle, feature selection documentation | W4-E01/I01–04 |
| Real backend and generated qualification, release governance | W2-Q*, W4-Q*, W3, REL |

Representation clarifications introduced in this revision: envelope version 1, UUID v4 submission attempt, invalid-zero tags, consumer identity bound, bounded diagnostic reference, separately represented historical commit/current authority, per-activity uncertain progress, and reuse of common validators by adapters. These concretize accepted selections rather than change policy; no additional numeric timing or capacity defaults are introduced. If implementation reveals an incompatible requirement, return for narrow review instead of silently changing the locked contract. Source implementation, repository edits, releases and ANT changes are not authorized here. Companion CONS-01/05/06 status references should be aligned separately without duplicating this specification.
