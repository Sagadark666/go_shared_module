package policy

import (
	"context"
	"errors"
	"fmt"
	c "github.com/Sagadark666/go_shared_module/pkg/queue/contract"
	"time"
)

type Classifier func(error) c.FailureClass

// PermanentError marks application-established permanent business failure. Its
// underlying error is local observation only and is never copied to diagnostics.
type PermanentError struct{ Err error }

func (e PermanentError) Error() string          { return "permanent business failure" }
func (e PermanentError) Unwrap() error          { return e.Err }
func (e PermanentError) PermanentFailure() bool { return true }

type CancellationCause uint8

const (
	CauseInvalid CancellationCause = iota
	CauseShutdown
	CauseWorkloadTimeout
	CauseOwnershipCutoff
	CauseOwnershipLost
)

type CancellationEvent struct {
	Cause CancellationCause
	At    time.Time
}

func FirstCancellation(events ...CancellationEvent) (c.Optional[CancellationEvent], error) {
	var first CancellationEvent
	for _, e := range events {
		if e.Cause < CauseShutdown || e.Cause > CauseOwnershipLost || e.At.IsZero() {
			return c.None[CancellationEvent](), fmt.Errorf("invalid cancellation observation")
		}
		if first.At.IsZero() || e.At.Before(first.At) || (e.At.Equal(first.At) && e.Cause > first.Cause) {
			first = e
		}
	}
	if first.At.IsZero() {
		return c.None[CancellationEvent](), nil
	}
	return c.Some(first), nil
}

type Action uint8

const (
	ActionInvalid Action = iota
	ActionReconcile
	ActionReject
	ActionAck
	ActionRetry
	ActionFail
	ActionInterrupt
	ActionRetain
	ActionContain
	ActionOwnershipLost
)

type ExecutionObservation struct {
	InfrastructureFault, ProtocolFault                       bool
	ReservationConfirmed, AuthorizationConfirmed             bool
	Ownership                                                c.OwnershipValidity
	Integrity                                                c.IntegrityStatus
	UnknownType, InvalidPayload, CompatibilityFault          bool
	Invoked, Returned, GateClosed                            bool
	StartedAt, ReturnedAt, WorkloadDeadline, OwnershipCutoff time.Time
	// OrderingEstablished is explicit: delayed coordinator receipt is not return time.
	OrderingEstablished bool
	HandlerError        error
	Permanent, Panic    bool
	IndependentErrorAt  c.Optional[time.Time]
	// SoleCancellationCause must be positively established, not inferred from ctx.Err().
	SoleCancellationCause CancellationCause
	FirstCause            c.Optional[CancellationEvent]
	Conditions            c.ConditionSet
	FinalizationWindow    bool
}
type ClassificationDecision struct {
	Action       Action
	Failure      c.Optional[c.ClassifiedFailure]
	Interruption c.Optional[c.InterruptionEvidence]
	Rejection    c.TerminalReason
	Conditions   c.ConditionSet
	Diagnostic   c.Diagnostic
}

func classifyOrdinary(fn Classifier, err error) (out c.FailureClass, e error) {
	defer func() {
		if recover() != nil {
			out = c.FailureClassInvalid
			e = fmt.Errorf("classifier panicked")
		}
	}()
	out = fn(err)
	if !c.ValidFailureClass(out) {
		return out, fmt.Errorf("classifier returned invalid classification")
	}
	return out, nil
}

// Classify evaluates trusted observations without executing a handler, modifying
// counters or claiming a committed disposition. Missing evidence fails closed.
func Classify(p c.PolicySnapshot, o ExecutionObservation, classifiers map[string]Classifier) (ClassificationDecision, error) {
	d := ClassificationDecision{Conditions: o.Conditions}
	if o.SoleCancellationCause > CauseOwnershipLost {
		return d, fmt.Errorf("invalid cancellation cause")
	}
	if e := p.Validate(); e != nil {
		return d, e
	}
	if e := o.Conditions.Validate(); e != nil {
		return d, e
	}
	if o.Ownership > c.OwnershipUnknown || o.Integrity > c.IntegrityViolated {
		return d, fmt.Errorf("invalid authority observation")
	}
	if f, ok := o.FirstCause.Get(); ok {
		if _, e := FirstCancellation(f); e != nil {
			return d, e
		}
		switch f.Cause {
		case CauseShutdown:
			d.Conditions = d.Conditions.With(c.ShutdownRequested)
		case CauseWorkloadTimeout:
			d.Conditions = d.Conditions.With(c.WorkloadDeadlineBreached)
		case CauseOwnershipCutoff:
			d.Conditions = d.Conditions.With(c.OwnershipCutoffReached)
		case CauseOwnershipLost:
			d.Conditions = d.Conditions.With(c.OwnershipLostCondition)
		}
	}
	if o.Invoked && o.Returned && o.OrderingEstablished && !o.WorkloadDeadline.IsZero() && !o.ReturnedAt.Before(o.WorkloadDeadline) {
		d.Conditions = d.Conditions.With(c.WorkloadDeadlineBreached)
		if o.HandlerError == nil && !o.Permanent && !o.Panic {
			d.Conditions = d.Conditions.With(c.LateSuccess)
		}
	}
	if o.Panic {
		d.Conditions = d.Conditions.With(c.PanicObserved)
	}
	if o.IndependentErrorAt.Present() {
		d.Conditions = d.Conditions.With(c.IndependentErrorObserved)
	}
	if o.Ownership == c.OwnershipInvalid {
		d.Conditions = d.Conditions.With(c.OwnershipLostCondition)
	}
	if o.Ownership == c.OwnershipUnknown {
		d.Conditions = d.Conditions.With(c.OwnershipUncertain)
	}
	if o.Invoked && !o.Returned {
		d.Action = ActionRetain
		return d, nil
	}
	if o.Ownership == c.OwnershipInvalid {
		d.Action = ActionOwnershipLost
		d.Conditions = d.Conditions.With(c.OwnershipLostCondition)
		return d, nil
	}
	if !o.ReservationConfirmed {
		d.Action = ActionReconcile
		return d, nil
	}
	if o.Integrity != c.IntegrityNoKnownViolation || o.Ownership != c.OwnershipValid {
		d.Action = ActionContain
		return d, nil
	}
	if o.InfrastructureFault || o.ProtocolFault {
		d.Action = ActionContain
		return d, nil
	}
	if o.CompatibilityFault || ValidateClassifiers(p, classifiers) != nil {
		d.Action = ActionContain
		d.Diagnostic = c.Diagnostic{Code: "CLASSIFIER_COMPATIBILITY", Message: "Required execution policy is unavailable"}
		return d, nil
	}
	if !o.AuthorizationConfirmed {
		if o.Invoked {
			return d, fmt.Errorf("invocation without confirmed authorization")
		}
		if o.UnknownType || o.InvalidPayload {
			d.Action = ActionReject
			d.Rejection = c.InvalidPayload
			if o.UnknownType {
				d.Rejection = c.UnknownJobType
			}
		} else {
			d.Action = ActionReconcile
		}
		return d, nil
	}
	if !o.FinalizationWindow {
		d.Action = ActionContain
		return d, nil
	}
	interrupt := func(cause c.InterruptionCause) ClassificationDecision {
		e := c.InterruptionEvidence{Cause: cause, Invocation: c.NeverInvoked, GateClosed: o.GateClosed, Conditions: d.Conditions}
		if o.Invoked {
			e.Invocation = c.InvokedReturned
			e.Stopped = o.Returned
		}
		if e.Validate() != nil {
			d.Action = ActionContain
			return d
		}
		d.Action = ActionInterrupt
		d.Interruption = c.Some(e)
		return d
	}
	if !o.Invoked {
		if o.SoleCancellationCause == CauseShutdown {
			return interrupt(c.Shutdown), nil
		}
		if o.SoleCancellationCause == CauseOwnershipCutoff {
			return interrupt(c.InsufficientOwnershipWindow), nil
		}
		d.Action = ActionContain
		return d, nil
	}
	if !o.OrderingEstablished || o.StartedAt.IsZero() || o.ReturnedAt.Before(o.StartedAt) || o.WorkloadDeadline.IsZero() || !o.WorkloadDeadline.Equal(o.StartedAt.Add(p.Execution.Timeout)) || o.OwnershipCutoff.IsZero() {
		d.Action = ActionContain
		return d, nil
	}
	late := !o.ReturnedAt.Before(o.WorkloadDeadline)
	if late {
		d.Conditions = d.Conditions.With(c.WorkloadDeadlineBreached)
	}
	if !o.ReturnedAt.Before(o.OwnershipCutoff) {
		d.Conditions = d.Conditions.With(c.OwnershipCutoffReached)
	}
	fail := func(origin c.FailureOrigin, class c.FailureClass) ClassificationDecision {
		d.Action = ActionRetry
		if class == c.Permanent {
			d.Action = ActionFail
		}
		d.Failure = c.Some(c.ClassifiedFailure{Origin: origin, Class: class, Conditions: d.Conditions})
		return d
	}
	var permanent interface{ PermanentFailure() bool }
	if o.Permanent || (errors.As(o.HandlerError, &permanent) && permanent.PermanentFailure()) {
		d.Conditions = d.Conditions.With(c.IndependentErrorObserved)
		return fail(c.ExplicitPermanent, c.Permanent), nil
	}
	if o.Panic {
		d.Conditions = d.Conditions.With(c.PanicObserved)
		return fail(c.Panic, p.Execution.Panic), nil
	}
	if o.HandlerError == nil {
		if late {
			d.Conditions = d.Conditions.With(c.LateSuccess)
			if p.Execution.LateSuccess == c.TimeoutWins {
				return fail(c.ExecutionTimeout, p.Execution.TimeoutFailure), nil
			}
		}
		d.Action = ActionAck
		return d, nil
	}
	earlierIndependent := false
	if t, ok := o.IndependentErrorAt.Get(); ok {
		if t.IsZero() || t.Before(o.StartedAt) || t.After(o.ReturnedAt) {
			return d, fmt.Errorf("invalid independent failure time")
		}
		earlierIndependent = t.Before(o.WorkloadDeadline)
		d.Conditions = d.Conditions.With(c.IndependentErrorObserved)
	}
	if late && !earlierIndependent {
		return fail(c.ExecutionTimeout, p.Execution.TimeoutFailure), nil
	}
	if !earlierIndependent && (o.SoleCancellationCause == CauseShutdown || o.SoleCancellationCause == CauseOwnershipCutoff) {
		cause := c.Shutdown
		if o.SoleCancellationCause == CauseOwnershipCutoff {
			cause = c.InsufficientOwnershipWindow
		}
		return interrupt(cause), nil
	}
	if !earlierIndependent && o.SoleCancellationCause == CauseWorkloadTimeout {
		d.Action = ActionContain // a reliable pre-deadline return cannot be workload-timeout-caused
		return d, nil
	}
	if !earlierIndependent && o.SoleCancellationCause == CauseInvalid && (errors.Is(o.HandlerError, context.Canceled) || errors.Is(o.HandlerError, context.DeadlineExceeded)) {
		d.Action = ActionContain
		return d, nil
	}
	class := c.Retryable
	if p.Execution.ClassifierID != "" {
		var e error
		class, e = classifyOrdinary(classifiers[p.Execution.ClassifierID], o.HandlerError)
		if e != nil {
			d.Action = ActionContain
			d.Diagnostic = c.Diagnostic{Code: "CLASSIFIER_INVALID", Message: "Execution classification could not be established"}
			return d, nil
		}
	}
	return fail(c.OrdinaryError, class), nil
}

// CancellationSummary retains bounded contributing conditions without persisting
// an arbitrary event journal. First cause uses effective times, never lock order.
type CancellationSummary struct {
	First      c.Optional[CancellationEvent]
	Conditions c.ConditionSet
}

func SummarizeCancellation(events ...CancellationEvent) (CancellationSummary, error) {
	first, e := FirstCancellation(events...)
	if e != nil {
		return CancellationSummary{}, e
	}
	s := CancellationSummary{First: first}
	for _, event := range events {
		switch event.Cause {
		case CauseShutdown:
			s.Conditions = s.Conditions.With(c.ShutdownRequested)
		case CauseWorkloadTimeout:
			s.Conditions = s.Conditions.With(c.WorkloadDeadlineBreached)
		case CauseOwnershipCutoff:
			s.Conditions = s.Conditions.With(c.OwnershipCutoffReached)
		case CauseOwnershipLost:
			s.Conditions = s.Conditions.With(c.OwnershipLostCondition)
		}
	}
	return s, nil
}
