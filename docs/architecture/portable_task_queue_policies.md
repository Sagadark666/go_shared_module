# Portable Task-Queue Policies and Temporal Semantics

**Node:** PBC-ENG02 — engineering extension of CONS-01 | **Layer:** Architecture  
**Revision:** 1.0 | **Status:** Locked portable design; implementation and qualification pending  
**Work package:** W1-E02 | **Prerequisites:** P-ENG02–04 (portable design closed)  
**Owner:** `go_shared_module/docs/architecture/portable_task_queue_policies.md`

This extension exists to specify policy resolution, classification, timing, disposition eligibility and accounting for conforming task queues. It is distinct from [CONS-01](portable_task_queue_contract.md), which owns behavioral guarantees, and [PBC-ENG01](portable_task_queue_interfaces.md), which owns interfaces and identity. [CONS-02](redis_queue_architecture.md) owns Redis-native mechanisms. D01–D05, RED-EXT01 and P01–P37 remain binding. No central runtime, new broker, universal operation journal, renewal or downstream fencing is introduced. Applications own business idempotency and deployed resources.

## 1. Policy representation and authority

Resolve field by field: built-in defaults → application → queue → job type. Each override has explicit presence; zero is not omission. Validate the complete effective policy before preparing/admitting a job. No per-submission overrides in core. The adapter revalidates common rules and its qualified constraints at admission. Persist the resolved versioned immutable snapshot, not inheritance instructions. A prepared submission retains its snapshot across reconciliation. Updates affect new preparations only; never silently reinterpret persisted jobs. Unknown versions fail closed.

Logical Go-facing record, completing the PolicySnapshot dependency in PBC-ENG01 (normative shapes, not compiled implementation):

```go
type PolicySnapshot struct {
    Version uint16
    Budgets BudgetPolicy
    Execution ExecutionPolicy
    Ownership LeasePolicy
    FailureBackoff BackoffPolicy
    RecoveryBackoff BackoffPolicy
    ReleaseDelay time.Duration
    InterruptionDelay time.Duration
}
type BudgetPolicy struct {
    MaxExecutions, MaxFailures, MaxRecoveries uint64
    PermittedReleases uint64
}
type ExecutionPolicy struct {
    Timeout time.Duration
    LateSuccess LateSuccessPolicy
    Panic FailureClass
    TimeoutFailure FailureClass
    ClassifierID string
}
type LeasePolicy struct {
    Profile OwnershipProfileID
    Duration, FinalizationMargin time.Duration
}
type BackoffPolicy struct {
    Strategy BackoffStrategy
    Base, Cap time.Duration
}
```

Schema version 1; invalid zero enum values. LateSuccessPolicy: TIMEOUT_WINS, SUCCESS_WINS_IF_OWNED. FailureClass: Retryable, Permanent. BackoffStrategy: Fixed, ExponentialEqualJitter. Fixed uses Base; Cap must equal Base in canonical fixed snapshots (representation choice; reject contradictory explicitly supplied fixed cap). Recovery initially requires ExponentialEqualJitter as locked in D04.8. Ownership initially `ownership.lease.fixed.v1`. Durations above are logical Go values; persisted encoding is integral milliseconds. Snapshot value has no mutable references. Override records have corresponding optional fields, including nested leaves, not replacement sections. Empty classifier ID selects built-in ordinary-error classification. Custom IDs use PBC-ENG01 bounded identifier syntax (1–128 ASCII bytes); material semantic changes require distinct versioned identity or explicitly established compatible semantics. Do not serialize executable code.

## 2. Numerical validation

| Field | Minimum | Maximum | Default |
|---|---:|---:|---:|
| MaxExecutions (E) | 1 | 100 | 5 |
| MaxFailures (F) | 1 | 100 | 3 |
| MaxRecoveries (R) | 1 | 100 | 3 |
| PermittedReleases (V allowance) | 0 | 100 | 2 |
| Execution timeout T | 1s | 24h | Explicit |
| Lease duration L | 1s | 48h | Explicit |
| Finalization margin M | 100ms | 5min | Derived |
| Failure base | 100ms | 24h | 5s |
| Failure cap | Base | 7d | 120s |
| Recovery base | 100ms | 24h | 2s |
| Recovery cap | Base | 7d | 30s |
| Release delay | 100ms | 1h | 1s |
| Interruption delay | 100ms | 1h | 2s |

Default panic Permanent; timeout Retryable; late success SUCCESS_WINS_IF_OWNED; both default backoffs exponential equal jitter. Reject F>E; L<=T+M; missing explicit effective T/L; unsupported profiles, enums, schema or classifier; overflow; invalid precision; cap below base. V=0 valid: first voluntary release terminalizes. Stricter qualified adapter bounds are allowed, explicit rejection only. These are safety limits, not performance recommendations or a recovery SLA.

Durations must be integral milliseconds at configuration and persistence boundaries; reject sub-ms configured precision, do not truncate. Derived margin M = clamp(T/10, 2s, 30s), rounded upward to ms. Explicit margin overrides replace derivation after field resolution. Derive only when no effective explicit margin exists; an explicit derived-mode override can clear inherited explicit margin (presence-aware representation). Local monotonic observations retain native precision. Round conservative remaining duration down if conversion needed; round persisted eligibility upward, never earlier than backend time plus delay. Check timestamp and duration arithmetic before mutation, saturate exponential multiplication at cap. A positive L−T−M is necessary, not a guarantee of admission; deployment needs additional actual latency headroom.

## 3. Execution observations and classification records

Use bounded local execution observations, not a durable cancellation journal. Record admission/actual invocation, monotonic start/return, configured workload deadline, effective ownership cutoff, first effective cancellation cause and relevant later conditions, handler return/panic and ownership evidence. Capture return at invocation boundary, not when a coordinator eventually receives it. Timer dispatch delay does not move the deadline. Protect concurrent observation publication; first cause is ordered by observed effective event time, not lock acquisition. If order cannot be established, do not assert on-time success or proven lifecycle-only cancellation. For equal deadline and return timestamps, deadline wins for the lateness test. For simultaneous cancellation causes use confirmed ownership loss > ownership cutoff > workload timeout > shutdown as deterministic first-cause tie-break; preserve other conditions. This tie-break affects attribution, not authority or late-success policy.

Logical policy-dependent records used by RetryRequest, FailRequest and InterruptRequest:

```go
type ClassifiedFailure struct {
    Origin FailureOrigin
    Class FailureClass
    Diagnostic Diagnostic
    Conditions ConditionSet
}
type InterruptionEvidence struct {
    Invocation InvocationStatus
    Cause InterruptionCause
    Stopped bool
    Conditions ConditionSet
}
```

FailureOrigin: OrdinaryError, ExplicitPermanent, Panic, ExecutionTimeout. InvocationStatus: NeverInvoked, InvokedReturned (invalid zero; active/unknown cannot form valid interruption evidence). InterruptionCause: Shutdown, InsufficientOwnershipWindow, OwnershipUncertainty, AdmissionStopped (all require applicable evidence and valid authority). Conditions are a bounded set of defined enum values, not arbitrary event history: workload deadline breached, shutdown requested, ownership cutoff, ownership lost, ownership uncertain, E/F/R/V exhaustion, late success, panic observed, independent error observed. Use existing bounded Diagnostic from PBC-ENG01; no raw errors, stack dumps, secrets or payloads in portable durable records. Local time observations are not persisted backend timestamps. Interruption evidence is trusted worker observation, not cryptographic proof of goroutine termination. NeverInvoked requires a closed invocation gate, InvokedReturned requires actual return; Stopped must be true for returned evidence and is redundant but validated. Constructors reject invalid combinations. Adapter validates shape, token, authoritative counters and policy, not local Go execution history. It does not rerun custom business classification.

### 3.1 Classification and authority decision table

Evaluate observed business result independently from permission to commit. Mandatory guards dominate application classifiers; no transition without current valid token, sufficient applicable authority and sound protocol state. Unknown/ambiguous mutation outcomes use PBC-ENG01 reconciliation, never speculative counter changes.

| Observation | Classification / next action when authority permits |
|---|---|
| No confirmed reservation/authorization | No invocation; reconcile or qualified recovery transfer |
| Unknown job type / invalid payload before authorization | RejectDelivery, no E/F |
| Missing required classifier or incompatible persisted policy | Operational compatibility fault; contain admission; no fabricated job-local defect/F |
| Authorized but not invoked due to shutdown or insufficient window | Interrupt if invocation gate closed and valid authority |
| Handler still active after any cancellation | Retain slot; no disposition claiming stopped; no replacement |
| Actual successful return before T, including during shutdown | Ack |
| Actual successful return at/after T, SUCCESS_WINS_IF_OWNED | Ack with timeout-breach telemetry if authority remains valid |
| Actual successful return at/after T, TIMEOUT_WINS | Classify timeout; Retry/Fail by timeout policy |
| Explicit permanent error | Permanent; mandatory, not custom-classified |
| Recovered handler panic | Dedicated panic policy |
| Ordinary error at/after workload deadline | Timeout policy, except proven earlier independent failure observation; preserve observed error as condition |
| Independent ordinary error before workload deadline | Custom ordinary-error classifier or default Retryable |
| Error demonstrably caused solely by shutdown/ownership cutoff before workload timeout | Interrupt if stopped, authority valid and no independent failure |
| Error caused by workload timeout | Timeout policy |
| Unclear cancellation attribution | Do not infer interruption; classify actual ordinary failure if established, or contain unresolved observation |
| Confirmed ownership lost/expired, any handler result | Cancel, prohibit stale disposition; recovery owns abandoned state |
| Queue infrastructure error, protocol/integrity problem | Separate authoritative outcome and integrity condition; reconcile/contain; no automatic F |

Specific permanent errors and actual panic use dedicated classification ahead of generic timeout classification; retain deadline breach as contributing condition. This resolves previously unspecified simultaneous-event ordering; B03 controls confirmed late **success**, not all late errors. A proven shutdown-only return is not retroactively a workload failure merely because later observation occurs; use reliable return/cause evidence, not delayed telemetry. For a shutdown-only return after T, classify timeout unless reliable evidence establishes that termination occurred before T. Conservative ownership cutoff is not workload timeout merely because context reports DeadlineExceeded. If outcome/classification cannot be established (including classifier panic, invalid classification or unavailable classifier), stop affected admission, retain/contain responsibility, do not invent F or success. Allow qualified abandonment recovery if authority expires; this is not a counter-free release. A custom classifier cannot alter mandatory guards, panic/timeout policy, explicit permanent errors, shutdown semantics or budgets. Validate required classifiers before authorization; startup validates known configuration, runtime also validates persisted references. Application must provide bounded/cooperative classifier implementation; a stuck classifier retains responsibility, no unbounded helper goroutines or detached replacements. No automatic fallback to default when a required custom classifier is missing.

### 3.2 Late success and cancellation

Default SUCCESS_WINS_IF_OWNED; override at application/queue/job-type. Do not infer READ/WRITE or inspect SQL/HTTP methods. Both policies cancel at workload deadline, observe breaches and retain occupied slots until actual return. Late success is a positive handler success observation, not evidence of an arbitrary external mutation when its response was lost. Ack only under current valid ownership and within bounded finalization window. TIMEOUT_WINS can intentionally retry work whose business effects completed; application idempotency remains required in either mode. Late success does not renew authority, extend execution, erase timeout telemetry or waive fencing. No handler invocation after observable admission stop. Cancellation alone does not prove return or rollback. Durable evidence is committed with guarded disposition; successful completion receipts remain bounded under D01; no full event history. Crash may lose local observations; recovery records R, not speculative F/cause.

## 4. Terminal reason precedence and accounting

Primary reason is deterministic for the transition that terminalizes. Preserve applicable contributing conditions and final counters. The adapter independently evaluates durable post-transition budgets. Reason names below are the existing taxonomy.

| Transition | Primary reason when terminal |
|---|---|
| RejectDelivery unknown type | UNKNOWN_JOB_TYPE (type lookup before decoding) |
| RejectDelivery invalid payload | INVALID_PAYLOAD |
| Permanent ordinary/explicit failure | PERMANENT_FAILURE |
| Permanently classified panic | HANDLER_PANIC |
| Permanently classified timeout | EXECUTION_TIMEOUT |
| Retryable failure, F reaches max (including simultaneous E exhaustion) | FAILURE_BUDGET_EXHAUSTED |
| Retryable failure, E exhausted but F not | EXECUTION_BUDGET_EXHAUSTED |
| Recover, R reaches max (including simultaneous E exhaustion) | RECOVERY_BUDGET_EXHAUSTED |
| Recover, E exhausted but R not | EXECUTION_BUDGET_EXHAUSTED |
| Release, V exceeds allowance | VOLUNTARY_RELEASE_BUDGET_EXHAUSTED |
| Interrupt, E exhausted | EXECUTION_BUDGET_EXHAUSTED |

Do not use D as a budget or introduce DELIVERY_BUDGET_EXHAUSTED. Structural corruption is integrity failure, not a terminal job reason. Permanent failure increments F once even if F and E simultaneously exhaust; specific reason wins. Ack is allowed for the final authorized execution, regardless of E exhaustion. Existing stable active state must not have exhausted F/R or terminal V; a violation is integrity failure, not an opportunity to choose an arbitrary primary reason.

| Operation | Guard | Delta (D,E,F,R,V) | Result |
|---|---|---|---|
| Submit | Valid admission | initialize all 0 | Ready |
| Reserve | Eligible, not exhausted E/F/R, V<=allowance | (1,0,0,0,0) | Reserved unauthorized |
| Authorize | Valid unauthorized token, budgets and window | (0,1,0,0,0) | Reserved authorized |
| Ack | Authorized confirmed successful observation, current authority | (0,0,0,0,0) | Completed |
| Retry | Authorized classified retryable failure | (0,0,1,0,0) | Delayed or DeadLettered |
| Fail | Authorized classified permanent failure | (0,0,1,0,0) | DeadLettered |
| RejectDelivery | Unauthorized valid delivery, permitted local defect | (0,0,0,0,0) | DeadLettered |
| Release | Unauthorized valid delivery, orderly release | (0,0,0,0,1) | Delayed or DeadLettered |
| Interrupt | Authorized, proven stopped/never invoked, eligible lifecycle cause | (0,0,0,0,0) | Delayed or DeadLettered; E retained |
| Recover | Authoritatively abandoned valid reservation, unresolved | (0,0,0,1,0) | Delayed or DeadLettered |
| Promote | Backend eligibility reached | (0,0,0,0,0) | Ready |
| Cleanup / inspection / reconciliation | Applicable guarded evidence | no duplicate increment | Existing result or explicit uncertainty |

All mutations fenced and atomic at stable protocol boundaries; no double resolution. Reserve does not reset counters. Third default F/R terminalizes, third V release terminalizes, V=2 itself does not prevent reserve/authorize. Retry/Recover/Interrupt cannot restore eligibility once E exhausted; release cannot occur after authorization. Recovery increments R once even if E was previously incremented on same delivery. E is durable authorization, not invocation count. An ambiguous or failed transport operation does not establish whether any delta committed.

### 4.1 Conservation proof

For a single logical lifecycle, each valid delivery increments D once; at most one authorization and one resolution. Each F requires E on same delivery; V excludes E and R on that delivery; R and E can overlap. Thus 0<=F<=E<=D and 0<=R+V<=D. Each resolved nonterminal delivery consumes E or R or V; a preauthorization defect can terminalize without any of those increments. With limits e,r and permitted releases v, each nonterminal resolution leaves E<=e−1, R<=r−1, V<=v. Charge each such delivery to one consumed counter (overlap counted only once). There are at most (e−1)+(r−1)+v nonterminal resolutions, plus at most one final terminal or unresolved active delivery. Hence D<=e+r+v−1 under these stricter stable-state guards; default 9, consistent with the previously locked conservative ceiling of 10. Retain 10 as the historical conservative bound, not a gate or assertion of reachability. No additional D limit. This proof excludes incomplete native registrations that never formed valid deliveries (RED-F03), corruption and identity reuse after evidence expiration; no wall-clock completion or progress guarantee during outages. Under accepted maxima the conservative e+r+v ceiling is 300, safely within uint64; still guard persisted corrupt/overflowing counters rather than wrap.

## 5. Scheduling calculations

Failure uses prospective n=F+1 for that guarded transition; recovery uses n=R+1. If disposition terminalizes, do not schedule another delay. Fixed failure backoff uses Base exactly, no jitter. Exponential delay in integral milliseconds: B=min(Cap, Base*2^(n−1)); compute via saturation before multiplication, n>=1. Uniform discrete equal jitter inclusive [max(Base, ceil(B/2)), B]. Default failure 1=5s, 2=5–10s; recovery 1=2s, 2=2–4s; third event terminal. Release delay fixed 1s by default; interruption fixed 2s by default; both snapshotted overrides, no F/R jitter or additional counter. For surviving transitions these positive delays imply Delayed, not immediate Ready. Adapter validates proposed retry delay against authoritative prospective count and snapshot. Worker draws once per logical disposition and retains original request/reference; recovery uses equivalent common calculations under adapter responsibility. Reconciliation never redraws or extends persisted eligibility. If noncommit proven, retry original operation only when explicitly permitted, retaining proposal; new logical attempt is distinct. Adapter uses authoritative time at committing transition, persists eligibility exactly once. Promotion requires now>=eligibleAt; no client clock dictates eligibility. Native atomicity and repair remain W2.

## 6. Ownership and temporal model (fixed lease)

Three independent timing domains: local monotonic elapsed time, backend authoritative time for persisted expiry/eligibility, bounded transport contexts. No comparison of local wall clock to backend expiry. Backend requires matching token and now<expiry at each ownership-sensitive transition; expiry alone fences. Authorize only if backend remaining duration >=T+M. At local invocation independently require full T+M within conservative remaining duration, confirmed authorization, no observable stop/cancel and local slot. Remote confirmation is not atomic with local invocation. If authorization rejected for insufficient window, use guarded Release when still unauthorized and owned, otherwise recovery; if committed but local window too short, no invocation, Interrupt if valid authority and sufficient finalization time; E retained.

For fresh backend observation b and expiry e within a request bracketed by local monotonic s (start) and r (receipt):

- Candidate safe deadline d=s+(e−b).
- At receipt remaining=max(0,(e−b)−(r−s)).
- At any later local time t remaining=max(0,d−t).
- Reject malformed, stale, unqualified or contradictory observations; no positive inferred window from missing evidence.

This is conservative only within a qualified clock profile: observation fresh within request, bounded relative clock rate/precision and no unaccounted clock discontinuity or suspension. Backend qualification must specify and justify an additional conservative allowance for precision/rate/discontinuity where needed; subtract that allowance from d, never extend. Without qualified assumptions, do not claim safe execution admission. No global time synchronization or arbitrary clock-jump guarantee. Reconciliation of authorization must return a fresh authority observation, not merely historical commit. For fixed lease maintain the minimum of previously established safe deadlines and fresh qualified candidate deadlines; never extend the local window by inspection. Backend expiry must remain the same for that token; unexpected change is a protocol/integrity observation, not implicit renewal. Conservative estimate is a local cutoff, not proof of actual backend expiry.

At invocation start t0, workload deadline w=t0+T. Local ownership execution cutoff c=d−M. Execution context deadline min(w,c), with explicit limiting cause; if equal, both recorded and ownership cutoff governs safety, workload deadline still applies to late-success policy. At initial admission w<=c required. Later qualified observations may shorten c; cancel on cutoff, confirmed loss or unresolved authority concern under the qualified inspection policy. Do not classify a shortened window as timeout solely because context reports DeadlineExceeded. Ownership inspection is bounded and profile-specific; failed inspection is uncertainty not confirmed loss. Initial conservative fail-closed rule: no new invocation on unresolved ownership; for active handler cancel when a required inspection cannot establish authority, retain slot and reconcile. Profile may qualify stricter checks; no tolerated-failure grace silently invented. Never renew implicitly. Backend guards remain decisive even during arbitrary pauses; no promise of preventing all stale external effects.

At workload timeout cancel, irrespective of late-success mode. A cooperative late return may consume part of the finalization margin; no intentional unbounded wait. Finalization uses independent context, deadline min(d, shutdownHardDeadline if applicable, now+operationLimit). If remaining time nonpositive, do not initiate ownership-sensitive disposition; recover or reconcile as appropriate. Authoritative backend may reject even within local window. Reconciliation/read-only evidence inspection may continue under its own bounded operational context after local ownership cutoff, but cannot restore stale authority or authorize mutation merely because historical commit is known. Transport timeout/cancel never implies rollback. RED-EXT01 applies to Redis-specific transport; no native commands in portable code.

## 7. Lifecycle and uncertainty

Stop admission before drain/cancel. Linearize local invocation admission against stop gate; no new invocation after observable stop, and no more than one per confirmed authorization. An authorized value is historical evidence, not a current lease. Preauthorization orderly stop uses Release; postauthorization closed invocation gate or actually returned lifecycle-canceled handler uses Interrupt when current authority permits. Independent success/failure follows classification table. Never interrupt merely because context canceled, timer fired, handler unreachable, or process crashed. Ownership loss cancels locally; backend recovery resolves abandonment. Do not release or interrupt an active uncooperative handler; retain local slot until actual return even if backend recovers elsewhere. No detached replacement or forced goroutine termination claim.

Deployment settings (not snapshot): concurrency, inspection cadence, infrastructure operation deadlines, maintenance intervals/quotas, reconciliation backoff, shutdown mode and total budget H, reserved finalization allowance A. Immediate mode stops admission and cancels active execution immediately; bounded drain mode stops admission and allows execution until hard deadline minus A. Require 0<A<H for bounded drain, finite positive H, bounded operations; immediate mode can allocate entire H to cancellation/finalization. Derive A by configured proportion or explicit override; exact proportion/default and deployment ranges remain W4-E01 (not selected here). Finalization can occur throughout drain. At hard deadline report incomplete termination if any execution or responsibility remains unresolved/unjoined; do not report stopped prematurely. Keep backend alive for permitted finalization; ordinary client closure after worker and maintenance stop/join; HTTP/application sequencing W4. No indefinite cleanup context.

### 7.1 Responsibility slots

One existing configured capacity slot covers reservation invocation, unresolved reservation/authorization, active execution, and unresolved disposition/finalization. The same slot is retained until known resolution, qualified transfer to recovery or actual worker termination; an active local invocation must actually return regardless of transfer. No extra unbounded ambiguity pool. Ambiguous operation reference retained (submission attempt, reservation attempt, delivery/action as PBC-ENG01); never invoke from unconfirmed result, never issue a conflicting disposition while original may commit. Stop gate remains closed on recovery transfer. A confirmed historical authorization after shutdown does not permit execution. If valid authority remains, explicitly dispose according to lifecycle; otherwise recover. If all slots uncertain, admission stops naturally; independent maintenance continues.

Reconciliation has independent operational exponential bounded jitter backoff: initial 100ms, cap 5s; use same equal-jitter formula as section 5 with operational attempt count saturated at cap, reset after resolution (representation choice). Each attempt has bounded operation context; no unlimited goroutines or tight retry loops. No job counters increment for reconciliation attempts. Deadline alone is not recovery-transfer evidence. Transfer requires all: (1) local invocation irrevocably prevented for unresolved reservation/authorization, or handler actually returned; (2) qualified adapter recovery covers all potentially affected native/portable states; (3) outstanding mutation authority safely fenced/contained, including in-flight requests; (4) bounded diagnostic correlation retained; (5) explicit adapter evidence of transfer, not mere maintenance configuration. Original outcome need not be known. Until proof exists, retain slot or terminate honestly; no assumed transfer on timeout. Exact transfer evidence, storage and native repair W2-E02/E03. An unresolved submission is application responsibility, not a worker slot; preserve its original reference and do not create a replacement job ID automatically.

## 8. Boundary cases and qualification requirements

| Case | Required observation |
|---|---|
| T=60s, L=60s, derived M=6s | Reject configuration; L<=66s |
| T=60s, L=66s | Reject equality; no headroom |
| T=60s, L=90s, backend remaining at auth=66s, RTT=1s | Backend may authorize; local window at most 65s, no invocation, E retained |
| Backend remaining 60s, RTT=4s, worker wall clock skew −10s | Safe remaining at most 56s, independent of wall-clock offset; profile allowance may reduce further |
| Return exactly at T, success | Late under both policies; default Ack only if authority remains |
| Late success after confirmed expiry | No Ack; recovery; business effect may exist |
| Shutdown before T, independent handler error before T | Classify actual error, not automatic interruption |
| Timeout then shutdown then late success before expiry | Preserve first cause; configured late-success policy; fenced disposition |
| Ownership cutoff before T | Cancel for ownership-related cause, not automatic F |
| Handler ignores cancellation | Slot remains occupied; incomplete shutdown if deadline reached |
| F=2,E=5, default retryable failure | F=3, terminal FAILURE_BUDGET_EXHAUSTED, E exhaustion contributing |
| E=5, successful authorized execution | Ack permitted if ownership valid |
| R=2,E=5, abandonment | R=3, terminal RECOVERY_BUDGET_EXHAUSTED |
| V=2, fresh valid reservation | Authorization allowed; if voluntary release instead, V=3 terminal |
| Missing classifier after reservation | Operational fault; contain affected admission; guarded release or recovery only, no free release |
| Lost authorization response | No invocation until reconciled and current full window valid |
| Lost disposition response | Preserve reference and proposal; no speculative F/R/V or second disposition |
| Partial native registration | No valid delivery or invented counters; RED-F03 |
| Receipt expired | Missing evidence not proof of noncommit |

L3 deterministic fake time/random, barriers for simultaneous events and actual return, invalid inputs, precision and overflow boundaries, policy snapshot isolation, reason and counter tables, shutdown and ambiguity cases. L4 actual isolated adapters validate backend time, fences, stable eligibility, authoritative counts and transport boundaries; L5 crash/lifecycle tests and noncooperative slot containment. W2-E01 is engineering evidence only; no Q pass claimed. Qualification must include clock discontinuities/suspension assumptions, stale response, near-boundary observations, repeated partial registration, response loss, inspection failure and recovery transfer. Existing I22–I33 and I34–I49 remain authority; Q15–Q20 cover accounting/classification/snapshot/backoff, Q21–Q23 expiry/timing/recovery, Q24–Q26 release/closure/interruption, Q27–Q30 cancellation/slots/shutdown/maintenance; Q11/Q12 relevant ambiguity and cancellation. P-ENG05 conformance fixtures remain open.

## 9. Accepted decision register

IDs below are scoped to W1-E02, not replacements for original architecture D01–D05.

| ID | Choice | Binding selection |
|---|---|---|
| A01 | B | Field-level presence-aware overrides |
| A02 | B | Versioned resolved immutable snapshot |
| A03 | B | Common finite portable limits |
| A04 | B | Stable classifier identities with explicit compatibility |
| B01 | B | Structured observation and classification |
| B02 | B | Authority and mandatory guards dominate |
| B03 | C | Configurable late-success precedence |
| B04 | B | First effective cause with contributing conditions |
| B05 | B | Specific transition cause and relevant budget precedence |
| B06 | B | Restricted ordinary-business-error classifier |
| C01 | B | Bounded proportional margin |
| C02 | B | Explicit timeout and ownership, derived or overridden margin |
| C03 | B | Monotonic request-start anchoring |
| C04 | B | Require full timeout and margin again locally |
| C05 | B | Earliest execution and safe ownership deadline |
| C06 | B | Local deadline plus qualified bounded inspection |
| C07 | B | Independent bounded context |
| D01 | B | Independent fixed release delay |
| D02 | B | Independent fixed interruption delay |
| D03 | B | Typed stopped or never-invoked evidence |
| D04 | B | Reserved cancellation and finalization allowance |
| E01 | B | Exact fixed delay; existing equal-jitter exponential |
| E02 | B | Independent bounded operational backoff |
| E03 | B | Explicit evidence-qualified transfer |
| E04 | B | Preserve existing counters and derived bound |
| S01 | B | Explicit late-success policy per effective job policy |
| S02 | B | SUCCESS_WINS_IF_OWNED default |
| S03 | B | Bounded local observation plus committed disposition evidence |
| S04 | B | Accepted numerical ranges |
| S05 | B | Millisecond durable precision |
| S06 | B | Derived margin and fixed delays |
| S07 | B | Preserve limiting deadline cause |
| S08 | B | Fail closed and contain affected admission |
| S09 | B | Accepted cross-field guards |
| S10 | B | Separate deployment policy with bounded reconciliation |

D05 of the W1-E02 modeling discussion (noncooperative handler behavior) was inherited, not a selectable decision. Total 35 selections: 34 B and 1 C.

## 10. Closure and downstream responsibilities

P-ENG02 classification/precedence, P-ENG03 portable temporal semantics, P-ENG04 release/interruption eligibility closed at portable design level. Native clock and ownership qualification remains part of P-ENG03 downstream evidence and RED-F05. W1-E02 complete at design level, not production implementation. W1-I01 and W2-E02 are eligible under the approved dependency table; implementation authorization remains separate. W1-I02 follows W1-I01; W3 independent engineering remains available. No roadmap dependencies changed.

| Residual item | Owner |
|---|---|
| Concrete Go types, constructors, override presence and validation, policy calculations | W1-I01 |
| Deterministic conformance fixtures and negative self-checks | W1-I02 / P-ENG05 |
| Local execution/cancellation, reconciliation and containment | W1-I03 |
| Maintenance quotas/fairness/progress | W1-I04 |
| Exact native protocol, repair, clock qualification assumptions, attempt correlation and transfer proof | W2-E02/E03; RED-F03–05 / X-ENG01 |
| Actual profile timing, connection budgeting, inspection and transport defaults | W2-E02/Q02, W4-E01 |
| Shutdown allocation proportion/default, composition and operational settings | W4-E01/I01 |
| Production Q evidence and release gates | W1-Q01, W2-Q*, W4-Q*, W3, REL |

Cross-repository references: generator `docs/validation/go_microservice_generator_validation_matrix.md`, `docs/architecture/architecture_decision_register.md`, `docs/architecture/implementation_roadmap.md`. Update closure references separately; no duplicate policy specification. Available CONS-01 and PBC-ENG01 checked; latest repository documentation alignment not independently verified. Supplemental representation choices in this revision: version 1, fixed cap canonicalization, explicit derived-margin reset, bounded classifier IDs, cancellation ties, exact deadline equality, specific panic/permanent precedence, fail-closed inspection uncertainty, operational jitter formula, and proof of tighter bound under stated guards. These resolve gaps conservatively; no new architecture decision series or numerical deployment defaults. If implementation reveals incompatibility, return for narrow review rather than silently weakening guarantees. No runtime tests, repository edits, dependency updates or release actions performed.
