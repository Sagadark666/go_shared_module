package contract

import (
	"fmt"
	"time"
)

type Optional[T any] struct {
	value   T
	present bool
}

func Some[T any](v T) Optional[T]    { return Optional[T]{v, true} }
func None[T any]() Optional[T]       { return Optional[T]{} }
func (o Optional[T]) Get() (T, bool) { return o.value, o.present }
func (o Optional[T]) Present() bool  { return o.present }

type Counters struct{ D, E, F, R, V uint64 }

func (c Counters) Validate() error {
	if c.F > c.E || c.E > c.D || c.R > c.D || c.V > c.D-c.R || c.V > c.D-c.E {
		return fmt.Errorf("invalid D/E/F/R/V conservation")
	}
	return nil
}

type DeliveryRef struct {
	JobID   JobID
	Token   OwnershipToken
	binding Binding
}

func NewDeliveryRef(b Binding, id JobID, t OwnershipToken) (DeliveryRef, error) {
	v := DeliveryRef{id, t, b}
	if e := v.Validate(); e != nil {
		return DeliveryRef{}, e
	}
	return v, nil
}
func (r DeliveryRef) Binding() Binding { return r.binding }
func (r DeliveryRef) Validate() error {
	if e := r.binding.Validate(); e != nil {
		return e
	}
	if e := ValidateIdentifier(string(r.JobID), 128); e != nil {
		return e
	}
	if len(r.Token) == 0 || len(r.Token) > 256 {
		return fmt.Errorf("ownership token must contain 1..256 opaque bytes")
	}
	return nil
}

type ReserveRequest struct {
	AttemptID  ReservationAttemptID
	ConsumerID ConsumerID
}

func (r ReserveRequest) Validate() error {
	if e := ValidateUUID(string(r.AttemptID)); e != nil {
		return e
	}
	return ValidateIdentifier(string(r.ConsumerID), 128)
}

type OwnershipValidity uint8

const (
	OwnershipValidityInvalid OwnershipValidity = iota
	OwnershipValid
	OwnershipInvalid
	OwnershipUnknown
)

type LeaseObservation struct{ BackendObservedAt, ExpiresAt time.Time }
type OwnershipObservation struct {
	reference DeliveryRef
	profile   OwnershipProfileID
	validity  OwnershipValidity
	lease     Optional[LeaseObservation]
}

func NewOwnershipObservation(r DeliveryRef, p OwnershipProfileID, v OwnershipValidity, l Optional[LeaseObservation]) (OwnershipObservation, error) {
	o := OwnershipObservation{r, p, v, l}
	if e := o.Validate(); e != nil {
		return OwnershipObservation{}, e
	}
	return o, nil
}
func (o OwnershipObservation) Reference() DeliveryRef            { return o.reference }
func (o OwnershipObservation) Profile() OwnershipProfileID       { return o.profile }
func (o OwnershipObservation) Validity() OwnershipValidity       { return o.validity }
func (o OwnershipObservation) Lease() Optional[LeaseObservation] { return o.lease }
func (o OwnershipObservation) Validate() error {
	if e := o.reference.Validate(); e != nil {
		return e
	}
	if o.profile != FixedLeaseV1 {
		return fmt.Errorf("unqualified ownership profile")
	}
	if o.validity < OwnershipValid || o.validity > OwnershipUnknown {
		return fmt.Errorf("invalid ownership evidence status")
	}
	l, has := o.lease.Get()
	if o.validity == OwnershipValid && !has {
		return fmt.Errorf("valid fixed lease requires observation")
	}
	if has {
		if l.BackendObservedAt.IsZero() || l.ExpiresAt.IsZero() || l.BackendObservedAt.Location() != time.UTC || l.ExpiresAt.Location() != time.UTC {
			return fmt.Errorf("missing/non-UTC lease timestamp")
		}
		if o.validity == OwnershipValid && !l.ExpiresAt.After(l.BackendObservedAt) {
			return fmt.Errorf("expired observation cannot grant authority")
		}
	}
	return nil
}

// Delivery snapshots are constructed only after a valid native registration.
// They are not leases that become perpetually valid merely by existing in Go.
type Delivery struct {
	job          Job
	reference    DeliveryRef
	ownership    OwnershipObservation
	counters     Counters
	attempt      ReservationAttemptID
	authorized   bool
	payloadLimit uint64
}

func NewDelivery(j Job, r DeliveryRef, o OwnershipObservation, c Counters, a ReservationAttemptID, limit uint64) (Delivery, error) {
	d := Delivery{j.Clone(), r, o, c, a, false, limit}
	if e := d.Validate(); e != nil {
		return Delivery{}, e
	}
	return d, nil
}
func (d Delivery) Job() Job                        { return d.job.Clone() }
func (d Delivery) Reference() DeliveryRef          { return d.reference }
func (d Delivery) Ownership() OwnershipObservation { return d.ownership }
func (d Delivery) Counters() Counters              { return d.counters }
func (d Delivery) AttemptID() ReservationAttemptID { return d.attempt }
func (d Delivery) Authorized() bool                { return d.authorized }
func (d Delivery) Validate() error {
	if e := d.job.Validate(d.payloadLimit); e != nil {
		return e
	}
	if e := d.reference.Validate(); e != nil {
		return e
	}
	if e := d.ownership.Validate(); e != nil {
		return e
	}
	if e := d.counters.Validate(); e != nil {
		return e
	}
	if e := ValidateUUID(string(d.attempt)); e != nil {
		return e
	}
	if d.reference.JobID != d.job.Envelope.ID || d.ownership.reference != d.reference || d.ownership.validity != OwnershipValid || d.job.EffectivePolicy.Ownership.Profile != d.ownership.profile {
		return fmt.Errorf("delivery/current ownership mismatch")
	}
	if d.counters.D == 0 || d.counters.R >= d.counters.D-d.counters.V || (!d.authorized && d.counters.E >= d.counters.D) || (d.authorized && d.counters.E == 0) {
		return fmt.Errorf("invalid delivery authorization counters")
	}
	p := d.job.EffectivePolicy.Budgets
	if (!d.authorized && d.counters.E >= p.MaxExecutions) || d.counters.E > p.MaxExecutions || d.counters.F >= p.MaxFailures || d.counters.R >= p.MaxRecoveries || d.counters.V > p.PermittedReleases {
		return fmt.Errorf("exhausted or corrupt active delivery counters")
	}
	return nil
}

type CommitStatus uint8

const (
	CommitUnknown CommitStatus = iota
	ConfirmedCommitted
	ConfirmedNotCommitted
)

type OperationKind uint8

const (
	OperationInvalid OperationKind = iota
	SubmitOperation
	ReserveOperation
	AuthorizeOperation
	DispositionOperation
)

type DispositionKind uint8

const (
	DispositionInvalid DispositionKind = iota
	Ack
	Retry
	Fail
	RejectDelivery
	Release
	Interrupt
)

type DispositionReference struct {
	Delivery DeliveryRef
	Kind     DispositionKind
}

func (r DispositionReference) Validate() error {
	if e := r.Delivery.Validate(); e != nil {
		return e
	}
	if r.Kind < Ack || r.Kind > Interrupt {
		return fmt.Errorf("invalid disposition kind")
	}
	return nil
}

type TransitionEvidence struct {
	kind        OperationKind
	commit      CommitStatus
	binding     Binding
	submission  SubmissionReference
	attempt     ReservationAttemptID
	delivery    DeliveryRef
	disposition DispositionKind
}

func SubmissionEvidence(r SubmissionReference, c CommitStatus) (TransitionEvidence, error) {
	e := TransitionEvidence{kind: SubmitOperation, commit: c, binding: r.binding, submission: r}
	return e, e.Validate()
}
func ReservationEvidence(b Binding, a ReservationAttemptID, c CommitStatus) (TransitionEvidence, error) {
	e := TransitionEvidence{kind: ReserveOperation, commit: c, binding: b, attempt: a}
	return e, e.Validate()
}
func AuthorizationEvidence(r DeliveryRef, c CommitStatus) (TransitionEvidence, error) {
	e := TransitionEvidence{kind: AuthorizeOperation, commit: c, binding: r.binding, delivery: r}
	return e, e.Validate()
}
func DispositionEvidence(r DispositionReference, c CommitStatus) (TransitionEvidence, error) {
	e := TransitionEvidence{kind: DispositionOperation, commit: c, binding: r.Delivery.binding, delivery: r.Delivery, disposition: r.Kind}
	return e, e.Validate()
}
func (e TransitionEvidence) Commit() CommitStatus     { return e.commit }
func (e TransitionEvidence) Operation() OperationKind { return e.kind }
func (e TransitionEvidence) Validate() error {
	if e.commit > ConfirmedNotCommitted {
		return fmt.Errorf("invalid commit evidence")
	}
	if err := e.binding.Validate(); err != nil {
		return err
	}
	switch e.kind {
	case SubmitOperation:
		return e.submission.Validate()
	case ReserveOperation:
		return ValidateUUID(string(e.attempt))
	case AuthorizeOperation:
		return e.delivery.Validate()
	case DispositionOperation:
		return (DispositionReference{e.delivery, e.disposition}).Validate()
	}
	return fmt.Errorf("invalid evidence operation")
}

type AuthorizedDelivery struct {
	delivery Delivery
	evidence TransitionEvidence
}

// NewAuthorizedDelivery requires confirmed evidence for this token, refreshed
// current ownership and the authoritative post-authorization counters.
func NewAuthorizedDelivery(d Delivery, c Counters, o OwnershipObservation, e TransitionEvidence) (AuthorizedDelivery, error) {
	if err := d.Validate(); err != nil {
		return AuthorizedDelivery{}, err
	}
	if err := e.Validate(); err != nil {
		return AuthorizedDelivery{}, err
	}
	if e.kind != AuthorizeOperation || e.delivery != d.reference || e.commit != ConfirmedCommitted {
		return AuthorizedDelivery{}, fmt.Errorf("confirmed matching authorization required")
	}
	beforeLease, hadLease := d.ownership.Lease().Get()
	afterLease, hasLease := o.Lease().Get()
	if !hadLease || !hasLease || !beforeLease.ExpiresAt.Equal(afterLease.ExpiresAt) {
		return AuthorizedDelivery{}, fmt.Errorf("fixed ownership expiry cannot change on authorization")
	}
	old := d.counters
	if c.D != old.D || c.F != old.F || c.R != old.R || c.V != old.V || (!d.authorized && (old.E == ^uint64(0) || c.E != old.E+1)) || (d.authorized && c.E != old.E) {
		return AuthorizedDelivery{}, fmt.Errorf("invalid authorization counter evidence")
	}
	d.counters = c
	d.ownership = o
	d.authorized = true
	a := AuthorizedDelivery{d, e}
	if err := a.Validate(); err != nil {
		return AuthorizedDelivery{}, err
	}
	return a, nil
}
func (a AuthorizedDelivery) Delivery() Delivery           { return a.delivery }
func (a AuthorizedDelivery) Evidence() TransitionEvidence { return a.evidence }
func (a AuthorizedDelivery) Validate() error {
	if err := a.delivery.Validate(); err != nil {
		return err
	}
	if !a.delivery.authorized || a.evidence.kind != AuthorizeOperation || a.evidence.delivery != a.delivery.reference || a.evidence.commit != ConfirmedCommitted {
		return fmt.Errorf("invalid authorized delivery")
	}
	return a.evidence.Validate()
}

type AckRequest struct{ AuthorizedDelivery AuthorizedDelivery }

func (r AckRequest) Validate() error { return r.AuthorizedDelivery.Validate() }

// RetryRequest.Validate checks shape and snapshot-wide bounds. The adapter must
// additionally validate the prospective failure count through policy.ValidateRetryDelay.
type RetryRequest struct {
	AuthorizedDelivery AuthorizedDelivery
	Failure            ClassifiedFailure
	Delay              time.Duration
}

func (r RetryRequest) Validate() error {
	if e := r.AuthorizedDelivery.Validate(); e != nil {
		return e
	}
	if e := r.Failure.Validate(); e != nil {
		return e
	}
	p := r.AuthorizedDelivery.delivery.job.EffectivePolicy
	before := r.AuthorizedDelivery.delivery.counters
	if r.Failure.Class == Retryable && (before.F+1 >= p.Budgets.MaxFailures || before.E >= p.Budgets.MaxExecutions) && r.Delay == 0 {
		return nil
	} // terminal transition has no scheduling proposal
	b := p.FailureBackoff
	if r.Failure.Class != Retryable || r.Delay < b.Base || r.Delay > b.Cap || r.Delay%time.Millisecond != 0 {
		return fmt.Errorf("retry requires retryable failure and integral positive delay")
	}
	return nil
}

type FailRequest struct {
	AuthorizedDelivery AuthorizedDelivery
	Failure            ClassifiedFailure
}

func (r FailRequest) Validate() error {
	if e := r.AuthorizedDelivery.Validate(); e != nil {
		return e
	}
	if e := r.Failure.Validate(); e != nil {
		return e
	}
	if r.Failure.Class != Permanent {
		return fmt.Errorf("Fail requires permanent classification")
	}
	return nil
}

type RejectDeliveryRequest struct {
	Delivery   Delivery
	Reason     TerminalReason
	Diagnostic Diagnostic
}

func (r RejectDeliveryRequest) Validate() error {
	if e := r.Delivery.Validate(); e != nil {
		return e
	}
	if r.Delivery.authorized || (r.Reason != InvalidPayload && r.Reason != UnknownJobType) {
		return fmt.Errorf("invalid unauthorized rejection")
	}
	return r.Diagnostic.Validate()
}

type ReleaseRequest struct{ Delivery Delivery }

func (r ReleaseRequest) Validate() error {
	if e := r.Delivery.Validate(); e != nil {
		return e
	}
	if r.Delivery.authorized {
		return fmt.Errorf("cannot release authorized delivery")
	}
	return nil
}

type InterruptRequest struct {
	AuthorizedDelivery AuthorizedDelivery
	Evidence           InterruptionEvidence
}

func (r InterruptRequest) Validate() error {
	if e := r.AuthorizedDelivery.Validate(); e != nil {
		return e
	}
	return r.Evidence.Validate()
}

type HandlerJob struct {
	ID                                                                    JobID
	Type                                                                  JobType
	Payload                                                               []byte
	PayloadFormat, PayloadSchemaVersion, CorrelationID, BusinessReference string
	Metadata                                                              map[string]string
}

func (j Job) HandlerJob() HandlerJob {
	e := j.Envelope.Clone()
	return HandlerJob{e.ID, e.Type, e.Payload, e.PayloadFormat, e.PayloadSchemaVersion, e.CorrelationID, e.BusinessReference, e.Metadata}
}

func (e TransitionEvidence) Binding() Binding { return e.binding }
func (e TransitionEvidence) Submission() Optional[SubmissionReference] {
	if e.kind == SubmitOperation {
		return Some(e.submission)
	}
	return None[SubmissionReference]()
}
func (e TransitionEvidence) ReservationAttempt() Optional[ReservationAttemptID] {
	if e.kind == ReserveOperation {
		return Some(e.attempt)
	}
	return None[ReservationAttemptID]()
}
func (e TransitionEvidence) Delivery() Optional[DeliveryRef] {
	if e.kind == AuthorizeOperation || e.kind == DispositionOperation {
		return Some(e.delivery)
	}
	return None[DeliveryRef]()
}
func (e TransitionEvidence) Disposition() Optional[DispositionReference] {
	if e.kind == DispositionOperation {
		return Some(DispositionReference{e.delivery, e.disposition})
	}
	return None[DispositionReference]()
}

// NewConfirmedAuthorizedDelivery reconstructs a persisted authorization without
// inventing pre-authorization counters. Historical evidence alone is insufficient:
// a fresh matching current ownership observation is required too.
func NewConfirmedAuthorizedDelivery(j Job, r DeliveryRef, o OwnershipObservation, c Counters, a ReservationAttemptID, limit uint64, e TransitionEvidence) (AuthorizedDelivery, error) {
	v := AuthorizedDelivery{delivery: Delivery{job: j.Clone(), reference: r, ownership: o, counters: c, attempt: a, authorized: true, payloadLimit: limit}, evidence: e}
	if err := v.Validate(); err != nil {
		return AuthorizedDelivery{}, err
	}
	return v, nil
}
