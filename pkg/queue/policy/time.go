package policy

import (
	"fmt"
	c "github.com/Sagadark666/go_shared_module/pkg/queue/contract"
	"math"
	"time"
)

// ClockQualification is an assertion supplied by the qualified provider, not a
// portable proof of clock behavior. Zero values cannot establish a safe window.
type ClockQualification struct {
	Profile                       c.OwnershipProfileID
	Qualified, FreshWithinRequest bool
	Allowance                     time.Duration
}
type SafeWindow struct {
	deadline, expiry, observedAt time.Time
	reference                    c.DeliveryRef
	valid                        bool
}

func (w SafeWindow) Deadline() time.Time { return w.deadline }
func (w SafeWindow) Remaining(now time.Time) (time.Duration, error) {
	if !w.valid || now.IsZero() || now.Before(w.observedAt) {
		return 0, fmt.Errorf("unestablished local ownership window")
	}
	if !now.Before(w.deadline) {
		return 0, nil
	}
	return exactDifference(w.deadline, now)
}
func exactDifference(a, b time.Time) (time.Duration, error) {
	d := a.Sub(b)
	if !b.Add(d).Equal(a) {
		return 0, fmt.Errorf("time difference overflow")
	}
	return d, nil
}
func addTime(t time.Time, d time.Duration) (time.Time, error) {
	if t.IsZero() {
		return time.Time{}, fmt.Errorf("missing timestamp")
	}
	r := t.Add(d)
	if d == time.Duration(math.MinInt64) || r.Sub(t) != d || !r.Add(-d).Equal(t) {
		return time.Time{}, fmt.Errorf("timestamp overflow")
	}
	return r, nil
}
func ConservativeWindow(o c.OwnershipObservation, start, receipt time.Time, q ClockQualification, previous c.Optional[SafeWindow]) (SafeWindow, error) {
	if e := o.Validate(); e != nil {
		return SafeWindow{}, e
	}
	if o.Validity() != c.OwnershipValid || !q.Qualified || !q.FreshWithinRequest || q.Profile != c.FixedLeaseV1 || q.Profile != o.Profile() || q.Allowance < 0 {
		return SafeWindow{}, fmt.Errorf("fresh qualified authority observation required")
	}
	if start.IsZero() || receipt.IsZero() || receipt.Before(start) {
		return SafeWindow{}, fmt.Errorf("invalid monotonic request bracket")
	}
	l, ok := o.Lease().Get()
	if !ok {
		return SafeWindow{}, fmt.Errorf("lease observation missing")
	}
	remaining, e := exactDifference(l.ExpiresAt, l.BackendObservedAt)
	if e != nil {
		return SafeWindow{}, e
	}
	if remaining <= 0 {
		return SafeWindow{}, fmt.Errorf("expired observation")
	}
	if q.Allowance >= remaining {
		remaining = 0
	} else {
		remaining -= q.Allowance
	}
	deadline, e := addTime(start, remaining)
	if e != nil {
		return SafeWindow{}, e
	}
	if old, ok := previous.Get(); ok {
		if !old.valid || receipt.Before(old.observedAt) || old.reference != o.Reference() || !old.expiry.Equal(l.ExpiresAt) {
			return SafeWindow{}, fmt.Errorf("fixed token expiry changed or mismatched prior observation")
		}
		if old.deadline.Before(deadline) {
			deadline = old.deadline
		}
	}
	return SafeWindow{deadline: deadline, expiry: l.ExpiresAt, observedAt: receipt, reference: o.Reference(), valid: true}, nil
}
func BackendAuthorizationWindow(p c.PolicySnapshot, o c.OwnershipObservation, backendNow time.Time) error {
	if e := p.Validate(); e != nil {
		return e
	}
	if e := o.Validate(); e != nil {
		return e
	}
	l, ok := o.Lease().Get()
	if !ok || o.Validity() != c.OwnershipValid || o.Profile() != p.Ownership.Profile || backendNow.IsZero() || backendNow.Location() != time.UTC || backendNow.Before(l.BackendObservedAt) || !backendNow.Before(l.ExpiresAt) {
		return fmt.Errorf("current backend authority required")
	}
	remaining, e := exactDifference(l.ExpiresAt, backendNow)
	if e != nil {
		return e
	}
	if remaining < p.Execution.Timeout+p.Ownership.FinalizationMargin {
		return fmt.Errorf("insufficient backend authorization window")
	}
	return nil
}

type AdmissionCheck struct{ AuthorizationConfirmed, SlotHeld, Stopped, Canceled bool }

func InvocationWindow(p c.PolicySnapshot, w SafeWindow, now time.Time, a AdmissionCheck) error {
	if e := p.Validate(); e != nil {
		return e
	}
	if !a.AuthorizationConfirmed || !a.SlotHeld || a.Stopped || a.Canceled {
		return fmt.Errorf("invocation admission closed/unconfirmed")
	}
	r, e := w.Remaining(now)
	if e != nil {
		return e
	}
	if r < p.Execution.Timeout+p.Ownership.FinalizationMargin {
		return fmt.Errorf("full local execution and finalization window unavailable")
	}
	return nil
}

type DeadlineCause uint8

const (
	DeadlineCauseInvalid DeadlineCause = iota
	WorkloadDeadline
	OwnershipDeadline
	BothDeadlines
)

type ExecutionDeadlines struct {
	Workload, Cutoff, Effective time.Time
	Cause                       DeadlineCause
}

// ExecutionWindow also supports recalculating a shortened cutoff. Invocation
// admission is checked separately; an earlier cutoff is never a workload timeout.
func ExecutionWindow(p c.PolicySnapshot, start time.Time, w SafeWindow) (ExecutionDeadlines, error) {
	if e := p.Validate(); e != nil {
		return ExecutionDeadlines{}, e
	}
	if !w.valid {
		return ExecutionDeadlines{}, fmt.Errorf("unestablished ownership window")
	}
	work, e := addTime(start, p.Execution.Timeout)
	if e != nil {
		return ExecutionDeadlines{}, e
	}
	cut, e := addTime(w.deadline, -p.Ownership.FinalizationMargin)
	if e != nil {
		return ExecutionDeadlines{}, e
	}
	d := ExecutionDeadlines{Workload: work, Cutoff: cut, Effective: work, Cause: WorkloadDeadline}
	if cut.Before(work) {
		d.Effective = cut
		d.Cause = OwnershipDeadline
	} else if cut.Equal(work) {
		d.Cause = BothDeadlines
	}
	return d, nil
}

// LimitingCancellationCause gives ownership cutoff priority for exact equality.
func (d ExecutionDeadlines) LimitingCancellationCause() CancellationCause {
	if d.Cause == BothDeadlines || d.Cause == OwnershipDeadline {
		return CauseOwnershipCutoff
	}
	if d.Cause == WorkloadDeadline {
		return CauseWorkloadTimeout
	}
	return CauseInvalid
}
func FinalizationDeadline(w SafeWindow, now time.Time, operationLimit time.Duration, shutdown c.Optional[time.Time]) (time.Time, error) {
	if !w.valid || now.Before(w.observedAt) || operationLimit <= 0 {
		return time.Time{}, fmt.Errorf("bounded finalization requires authority window and positive operation limit")
	}
	end, e := addTime(now, operationLimit)
	if e != nil {
		return time.Time{}, e
	}
	if w.deadline.Before(end) {
		end = w.deadline
	}
	if s, ok := shutdown.Get(); ok {
		if s.IsZero() {
			return time.Time{}, fmt.Errorf("invalid shutdown deadline")
		}
		if s.Before(end) {
			end = s
		}
	}
	if !end.After(now) {
		return time.Time{}, fmt.Errorf("no finalization window remains")
	}
	return end, nil
}

// Eligibility uses backend time exclusively and rounds upward to persisted ms.
func Eligibility(backendNow time.Time, delay time.Duration) (time.Time, error) {
	if backendNow.IsZero() || backendNow.Location() != time.UTC || delay <= 0 || delay%time.Millisecond != 0 {
		return time.Time{}, fmt.Errorf("invalid backend time/delay")
	}
	t, e := addTime(backendNow, delay)
	if e != nil {
		return time.Time{}, e
	}
	ns := t.Nanosecond() % int(time.Millisecond)
	if ns != 0 {
		t, e = addTime(t, time.Millisecond-time.Duration(ns))
	}
	return t, e
}
func FloorMilliseconds(d time.Duration) (int64, error) {
	if d < 0 {
		return 0, fmt.Errorf("negative remaining duration")
	}
	return int64(d / time.Millisecond), nil
}
func CheckedDurationSum(a, b time.Duration) (time.Duration, error) {
	if b > 0 && a > time.Duration(math.MaxInt64)-b || b < 0 && a < time.Duration(math.MinInt64)-b {
		return 0, fmt.Errorf("duration overflow")
	}
	return a + b, nil
}
