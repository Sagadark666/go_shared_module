package policy_test

import (
	c "github.com/Sagadark666/go_shared_module/pkg/queue/contract"
	p "github.com/Sagadark666/go_shared_module/pkg/queue/policy"
	"testing"
	"time"
)

func TestAccountingBoundariesAndReasonPrecedence(t *testing.T) {
	s := snapshot(t)
	for _, tt := range []struct {
		name       string
		op         p.AccountingOperation
		n          c.Counters
		authorized bool
		origin     c.FailureOrigin
		class      c.FailureClass
		want       c.State
		reason     c.TerminalReason
		after      c.Counters
	}{
		{"last execution succeeds", p.Acknowledge, c.Counters{D: 5, E: 5}, true, 0, 0, c.Completed, "", c.Counters{D: 5, E: 5}},
		{"failure over execution", p.RetryFailure, c.Counters{D: 5, E: 5, F: 2}, true, c.OrdinaryError, c.Retryable, c.DeadLettered, c.FailureBudgetExhausted, c.Counters{D: 5, E: 5, F: 3}},
		{"execution budget", p.RetryFailure, c.Counters{D: 5, E: 5, F: 1}, true, c.OrdinaryError, c.Retryable, c.DeadLettered, c.ExecutionBudgetExhausted, c.Counters{D: 5, E: 5, F: 2}},
		{"retry survives", p.RetryFailure, c.Counters{D: 1, E: 1}, true, c.OrdinaryError, c.Retryable, c.Delayed, "", c.Counters{D: 1, E: 1, F: 1}},
		{"permanent beats budgets", p.PermanentFailure, c.Counters{D: 5, E: 5, F: 2}, true, c.ExplicitPermanent, c.Permanent, c.DeadLettered, c.PermanentFailure, c.Counters{D: 5, E: 5, F: 3}},
		{"panic reason", p.PermanentFailure, c.Counters{D: 1, E: 1}, true, c.Panic, c.Permanent, c.DeadLettered, c.HandlerPanic, c.Counters{D: 1, E: 1, F: 1}},
		{"timeout reason", p.PermanentFailure, c.Counters{D: 1, E: 1}, true, c.ExecutionTimeout, c.Permanent, c.DeadLettered, c.ExecutionTimeoutReason, c.Counters{D: 1, E: 1, F: 1}},
		{"recovery beats execution", p.Recover, c.Counters{D: 5, E: 5, R: 2}, true, 0, 0, c.DeadLettered, c.RecoveryBudgetExhausted, c.Counters{D: 5, E: 5, R: 3}},
		{"authorized recovery retains E", p.Recover, c.Counters{D: 1, E: 1}, true, 0, 0, c.Delayed, "", c.Counters{D: 1, E: 1, R: 1}},
		{"third release", p.VoluntaryRelease, c.Counters{D: 3, V: 2}, false, 0, 0, c.DeadLettered, c.VoluntaryReleaseBudgetExhausted, c.Counters{D: 3, V: 3}},
		{"second release", p.VoluntaryRelease, c.Counters{D: 2, V: 1}, false, 0, 0, c.Delayed, "", c.Counters{D: 2, V: 2}},
		{"interrupt retains E", p.ControlledInterrupt, c.Counters{D: 1, E: 1}, true, 0, 0, c.Delayed, "", c.Counters{D: 1, E: 1}},
		{"interrupt execution exhausted", p.ControlledInterrupt, c.Counters{D: 5, E: 5}, true, 0, 0, c.DeadLettered, c.ExecutionBudgetExhausted, c.Counters{D: 5, E: 5}},
		{"V allowance does not bar auth", p.Authorize, c.Counters{D: 3, V: 2}, false, 0, 0, c.Reserved, "", c.Counters{D: 3, E: 1, V: 2}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			in := p.AccountingInput{Operation: tt.op, Counters: tt.n, State: c.Reserved, Authorized: tt.authorized, CurrentAuthority: true, IntegritySound: true, WindowSufficient: true, AbandonmentEstablished: true, Failure: c.ClassifiedFailure{Origin: tt.origin, Class: tt.class}, Interruption: c.InterruptionEvidence{Invocation: c.NeverInvoked, GateClosed: true, Cause: c.Shutdown}}
			got, e := p.DecideAccounting(s, in)
			if e != nil {
				t.Fatal(e)
			}
			if got.State != tt.want || got.Reason != tt.reason || got.Counters != tt.after {
				t.Fatalf("got %+v want %v %s %+v", got, tt.want, tt.reason, tt.after)
			}
			if tt.name == "failure over execution" && (!got.Conditions.Has(c.ExecutionExhausted) || !got.Conditions.Has(c.FailureExhausted)) {
				t.Fatal("lost contributing budgets")
			}
			if in.Counters != tt.n {
				t.Fatal("input mutated")
			}
		})
	}
	zero := s
	zero.Budgets.PermittedReleases = 0
	got, e := p.DecideAccounting(zero, p.AccountingInput{Operation: p.VoluntaryRelease, Counters: c.Counters{D: 1}, State: c.Reserved, CurrentAuthority: true, IntegritySound: true})
	if e != nil || got.Reason != c.VoluntaryReleaseBudgetExhausted {
		t.Fatalf("zero releases %v %+v", e, got)
	}
	for _, bad := range []c.Counters{{D: 1, E: 2}, {D: 3, E: 2, F: 3}, {D: 2, R: 2, V: 1}, {D: 2, E: 2, V: 1}} {
		if bad.Validate() == nil {
			t.Errorf("invalid counters %+v", bad)
		}
	}
}
func TestAccountingRejectsMissingAuthorityAndSpeculation(t *testing.T) {
	s := snapshot(t)
	base := p.AccountingInput{Operation: p.Acknowledge, Counters: c.Counters{D: 1, E: 1}, State: c.Reserved, Authorized: true, CurrentAuthority: true, IntegritySound: true}
	for _, edit := range []func(*p.AccountingInput){func(i *p.AccountingInput) { i.CurrentAuthority = false }, func(i *p.AccountingInput) { i.IntegritySound = false }, func(i *p.AccountingInput) { i.Authorized = false }, func(i *p.AccountingInput) { i.Counters.F = 3; i.Counters.E = 3; i.Counters.D = 3 }, func(i *p.AccountingInput) { i.Counters.R = 3; i.Counters.D = 3 }, func(i *p.AccountingInput) { i.Counters.V = 3; i.Counters.D = 4 }, func(i *p.AccountingInput) { i.Operation = 0 }, func(i *p.AccountingInput) { i.State = c.Completed }} {
		in := base
		edit(&in)
		if _, e := p.DecideAccounting(s, in); e == nil {
			t.Fatalf("unjustified calculation %+v", in)
		}
	}
	for _, op := range []p.AccountingOperation{p.RetryFailure, p.PermanentFailure, p.Recover, p.ControlledInterrupt, p.VoluntaryRelease} {
		in := base
		in.Operation = op
		if _, e := p.DecideAccounting(s, in); e == nil {
			t.Fatalf("missing transition evidence op=%v", op)
		}
	}
}

// Exhaustively explore all resolved legal transitions under small budgets. The
// bound is a consequence, never a D admission guard. Recover may overlap E.
func TestReservationAccountingConservationProof(t *testing.T) {
	s := snapshot(t)
	s.Budgets = c.BudgetPolicy{MaxExecutions: 2, MaxFailures: 2, MaxRecoveries: 2, PermittedReleases: 1}
	conservative, bound, e := p.ReservationBounds(s)
	if e != nil || conservative != 5 || bound != 4 {
		t.Fatal(conservative, bound, e)
	}
	type node struct {
		n     c.Counters
		state c.State
		auth  bool
	}
	seen := map[node]bool{}
	var explore func(node)
	explore = func(x node) {
		if seen[x] {
			return
		}
		seen[x] = true
		if x.n.Validate() != nil || x.n.D > bound {
			t.Fatalf("proof violated %+v", x)
		}
		if x.state == c.Completed || x.state == c.DeadLettered {
			return
		}
		ops := []p.AccountingOperation{p.Reserve, p.Authorize, p.Acknowledge, p.RetryFailure, p.PermanentFailure, p.Reject, p.VoluntaryRelease, p.ControlledInterrupt, p.Recover, p.Promote}
		for _, op := range ops {
			in := p.AccountingInput{Operation: op, Counters: x.n, State: x.state, Authorized: x.auth, CurrentAuthority: true, IntegritySound: true, WindowSufficient: true, AbandonmentEstablished: true, EligibilityReached: true, Rejection: c.InvalidPayload, Failure: c.ClassifiedFailure{Origin: c.OrdinaryError, Class: c.Retryable}, Interruption: c.InterruptionEvidence{Invocation: c.NeverInvoked, GateClosed: true, Cause: c.Shutdown}}
			if op == p.PermanentFailure {
				in.Failure.Class = c.Permanent
			}
			d, e := p.DecideAccounting(s, in)
			if e != nil {
				continue
			}
			auth := x.auth
			if op == p.Authorize {
				auth = true
			}
			if op == p.Reserve || d.State != c.Reserved {
				auth = false
			}
			explore(node{d.Counters, d.State, auth})
		}
	}
	explore(node{state: c.Ready})
	if len(seen) < 15 {
		t.Fatal("insufficient paths", len(seen))
	}
	s = snapshot(t)
	a, b, e := p.ReservationBounds(s)
	if e != nil || a != 10 || b != 9 {
		t.Fatal(a, b, e)
	}
}

func TestAccountingAuthorizationIdempotenceAndOverflow(t *testing.T) {
	s := snapshot(t)
	in := p.AccountingInput{Operation: p.Authorize, Counters: c.Counters{D: 1, E: 1}, State: c.Reserved, Authorized: true, CurrentAuthority: true, IntegritySound: true, WindowSufficient: true}
	d, e := p.DecideAccounting(s, in)
	if e != nil || d.Counters != in.Counters {
		t.Fatal("confirmed authorization counted again", d, e)
	}
	in = p.AccountingInput{Operation: p.Reserve, Counters: c.Counters{D: ^uint64(0)}, State: c.Ready, IntegritySound: true}
	if _, e := p.DecideAccounting(s, in); e == nil {
		t.Fatal("D overflow")
	}
	for _, reason := range []c.TerminalReason{c.UnknownJobType, c.InvalidPayload} {
		in = p.AccountingInput{Operation: p.Reject, Counters: c.Counters{D: 1}, State: c.Reserved, IntegritySound: true, CurrentAuthority: true, Rejection: reason}
		d, e = p.DecideAccounting(s, in)
		if e != nil || d.Reason != reason || d.Counters != in.Counters {
			t.Fatal("preauthorization rejection accounting", d, e)
		}
	}
	if got, e := p.ReleaseDelay(s); e != nil || got != time.Second {
		t.Fatal(got, e)
	}
	if got, e := p.InterruptionDelay(s); e != nil || got != 2*time.Second {
		t.Fatal(got, e)
	}
}
