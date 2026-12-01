package policy_test

import (
	"context"
	"errors"
	c "github.com/Sagadark666/go_shared_module/pkg/queue/contract"
	p "github.com/Sagadark666/go_shared_module/pkg/queue/policy"
	"testing"
	"time"
)

func observation() p.ExecutionObservation {
	start := time.Now()
	return p.ExecutionObservation{ReservationConfirmed: true, AuthorizationConfirmed: true, Ownership: c.OwnershipValid, Integrity: c.IntegrityNoKnownViolation, Invoked: true, Returned: true, OrderingEstablished: true, StartedAt: start, ReturnedAt: start.Add(time.Second), WorkloadDeadline: start.Add(time.Minute), OwnershipCutoff: start.Add(84 * time.Second), FinalizationWindow: true}
}
func TestClassificationPrecedenceAndLateSuccess(t *testing.T) {
	s := snapshot(t)
	business := errors.New("business error")
	for _, tt := range []struct {
		name   string
		edit   func(*p.ExecutionObservation)
		action p.Action
		origin c.FailureOrigin
		class  c.FailureClass
	}{
		{"success", func(o *p.ExecutionObservation) {}, p.ActionAck, 0, 0},
		{"success during shutdown", func(o *p.ExecutionObservation) { o.Conditions = c.Conditions(c.ShutdownRequested) }, p.ActionAck, 0, 0},
		{"late default", func(o *p.ExecutionObservation) { o.ReturnedAt = o.WorkloadDeadline }, p.ActionAck, 0, 0},
		{"ordinary", func(o *p.ExecutionObservation) { o.HandlerError = business }, p.ActionRetry, c.OrdinaryError, c.Retryable},
		{"late error", func(o *p.ExecutionObservation) { o.HandlerError = business; o.ReturnedAt = o.WorkloadDeadline }, p.ActionRetry, c.ExecutionTimeout, c.Retryable},
		{"earlier independent beats timeout", func(o *p.ExecutionObservation) {
			o.HandlerError = business
			o.ReturnedAt = o.WorkloadDeadline.Add(time.Second)
			o.IndependentErrorAt = c.Some(o.StartedAt.Add(time.Second))
		}, p.ActionRetry, c.OrdinaryError, c.Retryable},
		{"permanent beats timeout", func(o *p.ExecutionObservation) {
			o.HandlerError = p.PermanentError{Err: business}
			o.ReturnedAt = o.WorkloadDeadline
		}, p.ActionFail, c.ExplicitPermanent, c.Permanent},
		{"panic beats timeout", func(o *p.ExecutionObservation) { o.Panic = true; o.ReturnedAt = o.WorkloadDeadline }, p.ActionFail, c.Panic, c.Permanent},
		{"permanent beats panic", func(o *p.ExecutionObservation) { o.Permanent = true; o.Panic = true; o.ReturnedAt = o.WorkloadDeadline }, p.ActionFail, c.ExplicitPermanent, c.Permanent},
		{"shutdown solely", func(o *p.ExecutionObservation) { o.HandlerError = business; o.SoleCancellationCause = p.CauseShutdown }, p.ActionInterrupt, 0, 0},
		{"cutoff not workload timeout", func(o *p.ExecutionObservation) {
			o.HandlerError = business
			o.OwnershipCutoff = o.StartedAt.Add(time.Second)
			o.SoleCancellationCause = p.CauseOwnershipCutoff
		}, p.ActionInterrupt, 0, 0},
		{"independent failure during shutdown", func(o *p.ExecutionObservation) {
			o.HandlerError = business
			o.SoleCancellationCause = p.CauseShutdown
			o.IndependentErrorAt = c.Some(o.ReturnedAt)
		}, p.ActionRetry, c.OrdinaryError, c.Retryable},
		{"late shutdown is timeout", func(o *p.ExecutionObservation) {
			o.HandlerError = business
			o.ReturnedAt = o.WorkloadDeadline
			o.SoleCancellationCause = p.CauseShutdown
		}, p.ActionRetry, c.ExecutionTimeout, c.Retryable},
		{"active retains slot", func(o *p.ExecutionObservation) { o.Returned = false; o.Ownership = c.OwnershipInvalid }, p.ActionRetain, 0, 0},
		{"lost ownership late success", func(o *p.ExecutionObservation) { o.Ownership = c.OwnershipInvalid; o.ReturnedAt = o.WorkloadDeadline }, p.ActionOwnershipLost, 0, 0},
		{"uncertain ownership", func(o *p.ExecutionObservation) { o.Ownership = c.OwnershipUnknown }, p.ActionContain, 0, 0},
		{"integrity", func(o *p.ExecutionObservation) { o.Integrity = c.IntegrityViolated }, p.ActionContain, 0, 0},
		{"unconfirmed", func(o *p.ExecutionObservation) { o.ReservationConfirmed = false; o.Invoked = false }, p.ActionReconcile, 0, 0},
		{"no return ordering", func(o *p.ExecutionObservation) { o.OrderingEstablished = false }, p.ActionContain, 0, 0},
		{"no finalization", func(o *p.ExecutionObservation) { o.FinalizationWindow = false }, p.ActionContain, 0, 0},
		{"unknown type first", func(o *p.ExecutionObservation) {
			o.Invoked = false
			o.AuthorizationConfirmed = false
			o.UnknownType = true
			o.InvalidPayload = true
		}, p.ActionReject, 0, 0},
		{"closed gate shutdown", func(o *p.ExecutionObservation) {
			o.Invoked = false
			o.GateClosed = true
			o.SoleCancellationCause = p.CauseShutdown
		}, p.ActionInterrupt, 0, 0},
		{"open gate cannot interrupt", func(o *p.ExecutionObservation) { o.Invoked = false; o.SoleCancellationCause = p.CauseShutdown }, p.ActionContain, 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o := observation()
			tt.edit(&o)
			d, e := p.Classify(s, o, nil)
			if e != nil {
				t.Fatal(e)
			}
			if d.Action != tt.action {
				t.Fatalf("got %+v want action %v", d, tt.action)
			}
			if f, ok := d.Failure.Get(); tt.origin != 0 {
				if !ok || f.Origin != tt.origin || f.Class != tt.class {
					t.Fatalf("failure %+v %v", f, ok)
				}
			} else if ok {
				t.Fatal("invented execution failure")
			}
			if tt.name == "late default" && (!d.Conditions.Has(c.WorkloadDeadlineBreached) || !d.Conditions.Has(c.LateSuccess)) {
				t.Fatal("late success erased breach")
			}
			if tt.name == "unknown type first" && d.Rejection != c.UnknownJobType {
				t.Fatal("decode before lookup")
			}
		})
	}
	s.Execution.LateSuccess = c.TimeoutWins
	o := observation()
	o.ReturnedAt = o.WorkloadDeadline
	d, e := p.Classify(s, o, nil)
	f, ok := d.Failure.Get()
	if e != nil || d.Action != p.ActionRetry || !ok || f.Origin != c.ExecutionTimeout {
		t.Fatalf("timeout wins %+v %v", d, e)
	}
}
func TestClassifierCompatibilityAndMandatoryGuards(t *testing.T) {
	s := snapshot(t)
	s.Execution.ClassifierID = "business.v1"
	o := observation()
	o.HandlerError = errors.New("secret raw error must not be in diagnostic")
	for _, fn := range []p.Classifier{nil, func(error) c.FailureClass { return 0 }, func(error) c.FailureClass { panic("secret") }} {
		d, e := p.Classify(s, o, map[string]p.Classifier{"business.v1": fn})
		if e != nil || d.Action != p.ActionContain || d.Failure.Present() {
			t.Fatalf("classifier fault %+v %v", d, e)
		}
	}
	calls := 0
	classifiers := map[string]p.Classifier{"business.v1": func(error) c.FailureClass { calls++; return c.Permanent }}
	d, e := p.Classify(s, o, classifiers)
	if e != nil || d.Action != p.ActionFail || calls != 1 {
		t.Fatal(d, e, calls)
	}
	o.Panic = true
	if _, e = p.Classify(s, o, classifiers); e != nil || calls != 1 {
		t.Fatal("custom classified panic")
	}
	o.Panic = false
	o.Permanent = true
	if _, e = p.Classify(s, o, classifiers); e != nil || calls != 1 {
		t.Fatal("custom classified permanent")
	}
	o.Permanent = false
	o.ReturnedAt = o.WorkloadDeadline
	if _, e = p.Classify(s, o, classifiers); e != nil || calls != 1 {
		t.Fatal("custom classified timeout")
	}
}
func TestCancellationEffectiveTimeAndTies(t *testing.T) {
	at := time.Now()
	events := []p.CancellationEvent{{Cause: p.CauseShutdown, At: at}, {Cause: p.CauseWorkloadTimeout, At: at}, {Cause: p.CauseOwnershipCutoff, At: at}, {Cause: p.CauseOwnershipLost, At: at}}
	for n := 1; n <= 4; n++ {
		v, e := p.FirstCancellation(events[:n]...)
		first, ok := v.Get()
		if e != nil || !ok || first.Cause != p.CancellationCause(n) {
			t.Fatal(first, e)
		}
	}
	events[3].At = at.Add(time.Second)
	v, e := p.FirstCancellation(events...)
	first, _ := v.Get()
	if e != nil || first.Cause != p.CauseOwnershipCutoff {
		t.Fatal("ordered by coordinator, not effective time")
	}
	if _, e := p.FirstCancellation(p.CancellationEvent{}); e == nil {
		t.Fatal("invalid event")
	}
}

func TestCancellationUncertaintyAndInfrastructureDoNotFabricateFailures(t *testing.T) {
	s := snapshot(t)
	for _, edit := range []func(*p.ExecutionObservation){
		func(o *p.ExecutionObservation) { o.HandlerError = context.Canceled },
		func(o *p.ExecutionObservation) { o.HandlerError = context.DeadlineExceeded },
		func(o *p.ExecutionObservation) {
			o.InfrastructureFault = true
			o.HandlerError = errors.New("infrastructure")
		},
		func(o *p.ExecutionObservation) { o.ProtocolFault = true },
	} {
		o := observation()
		edit(&o)
		d, e := p.Classify(s, o, nil)
		if e != nil || d.Action != p.ActionContain || d.Failure.Present() {
			t.Fatalf("fabricated failure %+v %v", d, e)
		}
	}
	o := observation()
	o.ReturnedAt = o.WorkloadDeadline
	o.Ownership = c.OwnershipInvalid
	d, e := p.Classify(s, o, nil)
	if e != nil || d.Action != p.ActionOwnershipLost || !d.Conditions.Has(c.WorkloadDeadlineBreached) || !d.Conditions.Has(c.LateSuccess) {
		t.Fatal("lost ownership erased return telemetry", d, e)
	}
	at := time.Now()
	summary, e := p.SummarizeCancellation(p.CancellationEvent{Cause: p.CauseShutdown, At: at}, p.CancellationEvent{Cause: p.CauseWorkloadTimeout, At: at}, p.CancellationEvent{Cause: p.CauseOwnershipCutoff, At: at}, p.CancellationEvent{Cause: p.CauseOwnershipLost, At: at})
	if e != nil {
		t.Fatal(e)
	}
	first, ok := summary.First.Get()
	if !ok || first.Cause != p.CauseOwnershipLost {
		t.Fatal(first)
	}
	for _, cnd := range []c.Condition{c.ShutdownRequested, c.WorkloadDeadlineBreached, c.OwnershipCutoffReached, c.OwnershipLostCondition} {
		if !summary.Conditions.Has(cnd) {
			t.Fatal("condition lost", cnd)
		}
	}
}

func TestDedicatedPanicAndTimeoutOverrides(t *testing.T) {
	s := snapshot(t)
	s.Execution.Panic = c.Retryable
	s.Execution.TimeoutFailure = c.Permanent
	o := observation()
	o.Panic = true
	d, e := p.Classify(s, o, nil)
	f, ok := d.Failure.Get()
	if e != nil || !ok || d.Action != p.ActionRetry || f.Origin != c.Panic {
		t.Fatal(d, e)
	}
	o.Panic = false
	o.ReturnedAt = o.WorkloadDeadline
	o.HandlerError = errors.New("late")
	d, e = p.Classify(s, o, nil)
	f, ok = d.Failure.Get()
	if e != nil || !ok || d.Action != p.ActionFail || f.Origin != c.ExecutionTimeout {
		t.Fatal(d, e)
	}
	o = observation()
	o.WorkloadDeadline = o.WorkloadDeadline.Add(time.Second)
	d, e = p.Classify(s, o, nil)
	if e != nil || d.Action != p.ActionContain {
		t.Fatal("incorrect workload deadline accepted", d, e)
	}
}
