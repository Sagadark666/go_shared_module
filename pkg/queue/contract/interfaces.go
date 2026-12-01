package contract

import (
	"context"
	"fmt"
	"time"
)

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
type CapabilityProvider interface{ Capabilities() CapabilityProfile }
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
type Handler func(context.Context, HandlerJob) error

// Binding configuration contains portable choices only. Native connection
// options and resource lifecycle belong to the application/runtime constructor.
type QueueBindingConfig struct {
	Binding           Binding
	Required, Enabled []CapabilityID
	Policy            PolicySnapshot
	PayloadLimit      uint64
}

func (c QueueBindingConfig) Validate() error {
	if e := c.Binding.Validate(); e != nil {
		return e
	}
	if e := c.Policy.Validate(); e != nil {
		return e
	}
	if c.PayloadLimit == 0 {
		return fmt.Errorf("explicit payload limit required")
	}
	for _, ids := range [][]CapabilityID{c.Required, c.Enabled} {
		seen := map[CapabilityID]bool{}
		for _, id := range ids {
			if !knownCapability(id) || seen[id] {
				return fmt.Errorf("unknown/duplicate selected capability")
			}
			seen[id] = true
		}
	}
	return nil
}
func (c QueueBindingConfig) Clone() QueueBindingConfig {
	c.Required = append([]CapabilityID(nil), c.Required...)
	c.Enabled = append([]CapabilityID(nil), c.Enabled...)
	return c
}

type ContinuationState uint8

const (
	ContinuationInvalid ContinuationState = iota
	MoreKnown
	NoneKnown
	ContinuationUnknown
)

type Continuation struct {
	binding Binding
	state   ContinuationState
	cursor  string
}

func NewContinuation(b Binding, s ContinuationState, cursor []byte) (Continuation, error) {
	v := Continuation{b, s, string(cursor)}
	if e := v.Validate(b); e != nil {
		return Continuation{}, e
	}
	return v, nil
}
func (c Continuation) Cursor() []byte           { return []byte(c.cursor) }
func (c Continuation) State() ContinuationState { return c.state }
func (c Continuation) Validate(b Binding) error {
	if e := b.Validate(); e != nil {
		return e
	}
	if c.binding != b || c.state < MoreKnown || c.state > ContinuationUnknown {
		return fmt.Errorf("invalid/cross-binding continuation")
	}
	if c.state == NoneKnown && len(c.cursor) != 0 {
		return fmt.Errorf("finished continuation has cursor")
	}
	return nil
}

type MaintenanceRequest struct {
	Allowance    uint64
	Continuation Optional[Continuation]
}

func (r MaintenanceRequest) Validate(b Binding) error {
	if r.Allowance == 0 {
		return fmt.Errorf("positive bounded work allowance required")
	}
	if c, ok := r.Continuation.Get(); ok {
		return c.Validate(b)
	}
	return b.Validate()
}

type ActivityProgress struct{ Examined, Changed, Failed, Uncertain uint64 }

func (p ActivityProgress) Validate() error {
	if p.Changed > p.Examined || p.Failed > p.Examined-p.Changed || p.Uncertain > p.Examined-p.Changed-p.Failed {
		return fmt.Errorf("progress exceeds examined work")
	}
	return nil
}

type RecoveryProgress struct {
	ActivityProgress
	Restored, Terminalized uint64
}
type ObservationCompleteness uint8

const (
	CompletenessUnknown ObservationCompleteness = iota
	ObservationPartial
	ObservationComplete
)

type LagObservation struct {
	Eligible, Expired time.Duration
	Completeness      ObservationCompleteness
}
type MaintenanceResult struct {
	Recovery                                RecoveryProgress
	Promotion, Retention, IntegrityProgress ActivityProgress
	Integrity                               IntegrityStatus
	Continuation                            Continuation
	Lag                                     LagObservation
	Completeness                            ObservationCompleteness
	Diagnostic                              Diagnostic
}

func (r MaintenanceResult) Validate(b Binding) error {
	for _, p := range []ActivityProgress{r.Recovery.ActivityProgress, r.Promotion, r.Retention, r.IntegrityProgress} {
		if e := p.Validate(); e != nil {
			return e
		}
	}
	if r.Recovery.Restored > r.Recovery.Changed || r.Recovery.Terminalized != r.Recovery.Changed-r.Recovery.Restored {
		return fmt.Errorf("recovery progress must distinguish all confirmed transitions")
	}
	if r.Integrity > IntegrityViolated || r.Completeness > ObservationComplete || r.Lag.Completeness > ObservationComplete || r.Lag.Eligible < 0 || r.Lag.Expired < 0 {
		return fmt.Errorf("invalid maintenance observations")
	}
	if e := r.Continuation.Validate(b); e != nil {
		return e
	}
	return r.Diagnostic.Validate()
}

type HealthStatus uint8

const (
	HealthUnknown HealthStatus = iota
	Healthy
	Unhealthy
)

type HealthReport struct {
	Connectivity, Readiness HealthStatus
	Integrity               IntegrityStatus
	Completeness            ObservationCompleteness
	Maintenance             Optional[MaintenanceResult]
	Diagnostic              Diagnostic
}

func (r HealthReport) Ready() bool {
	return r.Connectivity == Healthy && r.Readiness == Healthy && r.Integrity == IntegrityNoKnownViolation && r.Completeness == ObservationComplete
}
func (r HealthReport) Validate(b Binding) error {
	if r.Connectivity > Unhealthy || r.Readiness > Unhealthy || r.Integrity > IntegrityViolated || r.Completeness > ObservationComplete {
		return fmt.Errorf("invalid health observation")
	}
	if m, ok := r.Maintenance.Get(); ok {
		if e := m.Validate(b); e != nil {
			return e
		}
	}
	return r.Diagnostic.Validate()
}
