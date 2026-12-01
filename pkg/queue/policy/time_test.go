package policy_test

import (
	c "github.com/Sagadark666/go_shared_module/pkg/queue/contract"
	p "github.com/Sagadark666/go_shared_module/pkg/queue/policy"
	"math"
	"testing"
	"time"
)

func ownership(t *testing.T, b, expiry time.Time) c.OwnershipObservation {
	t.Helper()
	r, e := c.NewDeliveryRef(c.Binding{Namespace: c.Namespace{Application: "app", Environment: "test", Protocol: "v1"}, Name: "tasks"}, "job", "token")
	if e != nil {
		t.Fatal(e)
	}
	o, e := c.NewOwnershipObservation(r, c.FixedLeaseV1, c.OwnershipValid, c.Some(c.LeaseObservation{BackendObservedAt: b, ExpiresAt: expiry}))
	if e != nil {
		t.Fatal(e)
	}
	return o
}
func clock() p.ClockQualification {
	return p.ClockQualification{Profile: c.FixedLeaseV1, Qualified: true, FreshWithinRequest: true}
}
func TestOwnershipWindowAdmissionAndStaleResponses(t *testing.T) {
	s := snapshot(t)
	backend := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	local := time.Now()
	o := ownership(t, backend, backend.Add(66*time.Second))
	if e := p.BackendAuthorizationWindow(s, o, backend); e != nil {
		t.Fatal("backend equality should allow", e)
	}
	w, e := p.ConservativeWindow(o, local, local.Add(time.Second), clock(), c.None[p.SafeWindow]())
	if e != nil {
		t.Fatal(e)
	}
	r, e := w.Remaining(local.Add(time.Second))
	if e != nil || r != 65*time.Second {
		t.Fatal(r, e)
	}
	admitted := p.AdmissionCheck{AuthorizationConfirmed: true, SlotHeld: true}
	if p.InvocationWindow(s, w, local.Add(time.Second), admitted) == nil {
		t.Fatal("authorization alone allowed stale invocation")
	}
	o = ownership(t, backend, backend.Add(90*time.Second))
	w, e = p.ConservativeWindow(o, local, local, clock(), c.None[p.SafeWindow]())
	if e != nil {
		t.Fatal(e)
	}
	if e := p.InvocationWindow(s, w, local.Add(24*time.Second), admitted); e != nil {
		t.Fatal("local equality should allow", e)
	}
	if p.InvocationWindow(s, w, local.Add(24*time.Second+time.Nanosecond), admitted) == nil {
		t.Fatal("short local window")
	}
	for _, a := range []p.AdmissionCheck{{SlotHeld: true}, {AuthorizationConfirmed: true}, {AuthorizationConfirmed: true, SlotHeld: true, Stopped: true}, {AuthorizationConfirmed: true, SlotHeld: true, Canceled: true}} {
		if p.InvocationWindow(s, w, local, a) == nil {
			t.Fatal("admission guard ignored")
		}
	}
	later := ownership(t, backend.Add(2*time.Second), backend.Add(90*time.Second))
	short, e := p.ConservativeWindow(later, local.Add(3*time.Second), local.Add(4*time.Second), clock(), c.Some(w))
	if e != nil || !short.Deadline().Equal(w.Deadline()) {
		t.Fatal("inspection extended fixed lease", e)
	}
	changed := ownership(t, backend.Add(2*time.Second), backend.Add(91*time.Second))
	if _, e := p.ConservativeWindow(changed, local.Add(3*time.Second), local.Add(4*time.Second), clock(), c.Some(w)); e == nil {
		t.Fatal("implicit renewal")
	}
	for _, q := range []p.ClockQualification{{}, {Profile: c.FixedLeaseV1, Qualified: true}, {Profile: c.FixedLeaseV1, FreshWithinRequest: true}, {Profile: c.FixedLeaseV1, Qualified: true, FreshWithinRequest: true, Allowance: -1}} {
		if _, e := p.ConservativeWindow(o, local, local, q, c.None[p.SafeWindow]()); e == nil {
			t.Fatal("manufactured qualified observation")
		}
	}
	q := clock()
	q.Allowance = time.Second
	reduced, e := p.ConservativeWindow(o, local, local, q, c.None[p.SafeWindow]())
	if e != nil || !reduced.Deadline().Equal(w.Deadline().Add(-time.Second)) {
		t.Fatal("allowance not subtracted", e)
	}
	if _, e := p.ConservativeWindow(o, local.Add(time.Second), local, clock(), c.None[p.SafeWindow]()); e == nil {
		t.Fatal("reversed bracket")
	}
	if p.BackendAuthorizationWindow(s, o, backend.Add(90*time.Second)) == nil {
		t.Fatal("expiry equality granted authority")
	}
	expired, e := w.Remaining(local.Add(100 * time.Second))
	if e != nil || expired != 0 {
		t.Fatal(expired, e)
	}
}
func TestExecutionAndIndependentFinalizationDeadlines(t *testing.T) {
	s := snapshot(t)
	backend := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)
	local := time.Now()
	o := ownership(t, backend, backend.Add(66*time.Second))
	w, e := p.ConservativeWindow(o, local, local, clock(), c.None[p.SafeWindow]())
	if e != nil {
		t.Fatal(e)
	}
	d, e := p.ExecutionWindow(s, local, w)
	if e != nil || d.Cause != p.BothDeadlines || d.LimitingCancellationCause() != p.CauseOwnershipCutoff || !d.Workload.Equal(local.Add(time.Minute)) {
		t.Fatalf("equality %+v %v", d, e)
	}
	d, e = p.ExecutionWindow(s, local.Add(time.Second), w)
	if e != nil || d.Cause != p.OwnershipDeadline || d.LimitingCancellationCause() != p.CauseOwnershipCutoff {
		t.Fatal(d, e)
	}
	d, e = p.ExecutionWindow(s, local.Add(-time.Second), w)
	if e != nil || d.Cause != p.WorkloadDeadline {
		t.Fatal(d, e)
	}
	for _, tt := range []struct {
		now      time.Time
		limit    time.Duration
		shutdown c.Optional[time.Time]
		want     time.Time
	}{{local, 2 * time.Second, c.None[time.Time](), local.Add(2 * time.Second)}, {local, 100 * time.Second, c.None[time.Time](), local.Add(66 * time.Second)}, {local, 2 * time.Second, c.Some(local.Add(time.Second)), local.Add(time.Second)}} {
		got, e := p.FinalizationDeadline(w, tt.now, tt.limit, tt.shutdown)
		if e != nil || !got.Equal(tt.want) {
			t.Fatal(got, e)
		}
	}
	if _, e := p.FinalizationDeadline(w, local.Add(66*time.Second), time.Second, c.None[time.Time]()); e == nil {
		t.Fatal("expired finalization")
	}
	if _, e := p.FinalizationDeadline(w, local, 0, c.None[time.Time]()); e == nil {
		t.Fatal("unbounded finalization")
	}
}
func TestTemporalPrecisionAndOverflow(t *testing.T) {
	b := time.Date(2026, 11, 26, 0, 0, 0, 1, time.UTC)
	got, e := p.Eligibility(b, time.Millisecond)
	want := time.Date(2026, 11, 26, 0, 0, 0, 2*int(time.Millisecond), time.UTC)
	if e != nil || !got.Equal(want) || got.Before(b.Add(time.Millisecond)) {
		t.Fatal(got, e)
	}
	if _, e := p.Eligibility(b, time.Nanosecond); e == nil {
		t.Fatal("submillisecond persistence")
	}
	if n, e := p.FloorMilliseconds(time.Millisecond + 999*time.Microsecond); e != nil || n != 1 {
		t.Fatal(n, e)
	}
	// time.Time.Sub saturates; portable arithmetic must reject instead of treating
	// saturation as an authoritative duration.
	old := time.Date(2, 1, 1, 0, 0, 0, 0, time.UTC)
	future := time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)
	o := ownership(t, old, future)
	if _, e := p.ConservativeWindow(o, time.Now(), time.Now(), clock(), c.None[p.SafeWindow]()); e == nil {
		t.Fatal("saturating time difference accepted")
	}
	if _, e := p.CheckedDurationSum(time.Duration(math.MaxInt64), time.Second); e == nil {
		t.Fatal("overflow ignored")
	}
}

func TestWindowRejectsObservationReuseAndEarlierLocalTime(t *testing.T) {
	backend := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)
	start := time.Now()
	o := ownership(t, backend, backend.Add(90*time.Second))
	w, e := p.ConservativeWindow(o, start, start.Add(time.Second), clock(), c.None[p.SafeWindow]())
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.Remaining(start); e == nil {
		t.Fatal("time before observation used for admission")
	}
	if _, e := p.ConservativeWindow(o, start, start, clock(), c.Some(w)); e == nil {
		t.Fatal("old response replaced newer observation")
	}
	if _, e := (p.SafeWindow{}).Remaining(start); e == nil {
		t.Fatal("zero window executable")
	}
}
