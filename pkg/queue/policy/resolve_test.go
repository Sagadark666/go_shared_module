package policy_test

import (
	c "github.com/Sagadark666/go_shared_module/pkg/queue/contract"
	p "github.com/Sagadark666/go_shared_module/pkg/queue/policy"
	"math"
	"testing"
	"time"
)

func timing() p.Overrides {
	return p.Overrides{Execution: p.ExecutionOverrides{Timeout: p.Set(time.Minute)}, Ownership: p.OwnershipOverrides{Duration: p.Set(90 * time.Second)}}
}
func snapshot(t *testing.T) c.PolicySnapshot {
	t.Helper()
	s, e := p.Resolve(timing())
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func TestPolicyHierarchyAndPresence(t *testing.T) {
	base := timing()
	base.Budgets.PermittedReleases = p.Set(uint64(7))
	base.Ownership.Margin = p.MarginOverride{Present: true, Value: time.Second}
	queue := p.Overrides{Budgets: p.BudgetOverrides{PermittedReleases: p.Set(uint64(0))}, Ownership: p.OwnershipOverrides{Margin: p.MarginOverride{Present: true, Derived: true}}}
	typ := p.Overrides{Execution: p.ExecutionOverrides{LateSuccess: p.Set(c.TimeoutWins)}}
	s, e := p.Resolve(base, queue, typ)
	if e != nil {
		t.Fatal(e)
	}
	if s.Budgets.PermittedReleases != 0 || s.Ownership.FinalizationMargin != 6*time.Second || s.Execution.LateSuccess != c.TimeoutWins {
		t.Fatalf("inheritance %+v", s)
	}
	base.Ownership.Margin.Value = 2 * time.Second
	queue.Ownership.Margin = p.MarginOverride{Present: true, Value: 3 * time.Second}
	s, e = p.Resolve(base, queue)
	if e != nil || s.Ownership.FinalizationMargin != 3*time.Second {
		t.Fatalf("explicit margin %v", e)
	}
	s = snapshot(t)
	if s.Budgets != (c.BudgetPolicy{MaxExecutions: 5, MaxFailures: 3, MaxRecoveries: 3, PermittedReleases: 2}) || s.Execution.Panic != c.Permanent || s.Execution.TimeoutFailure != c.Retryable || s.Execution.LateSuccess != c.SuccessWinsIfOwned {
		t.Fatal("defaults")
	}
	if _, e := p.Resolve(); e == nil {
		t.Fatal("missing timing accepted")
	}
	base = timing()
	base.Execution.Timeout = p.Set(time.Duration(0))
	if _, e := p.Resolve(base); e == nil {
		t.Fatal("explicit zero omitted")
	}
	base = timing()
	base.FailureBackoff.Strategy = p.Set(c.Fixed)
	s, e = p.Resolve(base)
	if e != nil || s.FailureBackoff.Base != s.FailureBackoff.Cap {
		t.Fatalf("fixed canonicalization %v", e)
	}
	base.FailureBackoff.Cap = p.Set(6 * time.Second)
	if _, e := p.Resolve(base); e == nil {
		t.Fatal("contradictory fixed cap")
	}
	for _, tt := range []struct{ t, want time.Duration }{{time.Second, 2 * time.Second}, {60 * time.Second, 6 * time.Second}, {60*time.Second + time.Millisecond, 6*time.Second + time.Millisecond}, {24 * time.Hour, 30 * time.Second}} {
		m, e := p.DerivedMargin(tt.t)
		if e != nil || m != tt.want {
			t.Errorf("derived %v got %v %v", tt.t, m, e)
		}
	}
}
func TestPolicyNumericalBoundaries(t *testing.T) {
	type rangeCase struct {
		name     string
		set      func(*c.PolicySnapshot, time.Duration)
		min, max time.Duration
	}
	for _, r := range []rangeCase{
		{"timeout", func(s *c.PolicySnapshot, d time.Duration) {
			s.Execution.Timeout = d
			s.Ownership.Duration = 48 * time.Hour
		}, time.Second, 24 * time.Hour},
		{"lease", func(s *c.PolicySnapshot, d time.Duration) {
			s.Execution.Timeout = time.Second
			s.Ownership.FinalizationMargin = 100 * time.Millisecond
			s.Ownership.Duration = d
		}, time.Second, 48 * time.Hour},
		{"margin", func(s *c.PolicySnapshot, d time.Duration) {
			s.Ownership.FinalizationMargin = d
			s.Ownership.Duration = time.Hour
		}, 100 * time.Millisecond, 5 * time.Minute},
		{"failure base", func(s *c.PolicySnapshot, d time.Duration) {
			s.FailureBackoff.Base = d
			s.FailureBackoff.Cap = 7 * 24 * time.Hour
		}, 100 * time.Millisecond, 24 * time.Hour},
		{"failure cap", func(s *c.PolicySnapshot, d time.Duration) {
			s.FailureBackoff.Base = 100 * time.Millisecond
			s.FailureBackoff.Cap = d
		}, 100 * time.Millisecond, 7 * 24 * time.Hour},
		{"recovery base", func(s *c.PolicySnapshot, d time.Duration) {
			s.RecoveryBackoff.Base = d
			s.RecoveryBackoff.Cap = 7 * 24 * time.Hour
		}, 100 * time.Millisecond, 24 * time.Hour},
		{"recovery cap", func(s *c.PolicySnapshot, d time.Duration) {
			s.RecoveryBackoff.Base = 100 * time.Millisecond
			s.RecoveryBackoff.Cap = d
		}, 100 * time.Millisecond, 7 * 24 * time.Hour},
		{"release", func(s *c.PolicySnapshot, d time.Duration) { s.ReleaseDelay = d }, 100 * time.Millisecond, time.Hour}, {"interruption", func(s *c.PolicySnapshot, d time.Duration) { s.InterruptionDelay = d }, 100 * time.Millisecond, time.Hour},
	} {
		for _, d := range []time.Duration{r.min - time.Millisecond, r.min, r.max, r.max + time.Millisecond, r.min + time.Nanosecond} {
			t.Run(r.name+"/"+d.String(), func(t *testing.T) {
				s := snapshot(t)
				r.set(&s, d)
				want := d >= r.min && d <= r.max && d%time.Millisecond == 0
				if r.name == "lease" && d == r.min {
					want = false
				}
				if e := s.Validate(); (e == nil) != want {
					t.Fatalf("want valid=%v got %v", want, e)
				}
			})
		}
	}
	for _, field := range []string{"E", "F", "R", "V"} {
		for _, v := range []uint64{0, 1, 100, 101, math.MaxUint64} {
			s := snapshot(t)
			s.Budgets.MaxExecutions = 100
			switch field {
			case "E":
				s.Budgets.MaxExecutions = v
				s.Budgets.MaxFailures = 1
			case "F":
				s.Budgets.MaxFailures = v
			case "R":
				s.Budgets.MaxRecoveries = v
			case "V":
				s.Budgets.PermittedReleases = v
			}
			want := v <= 100 && (v >= 1 || field == "V")
			if e := s.Validate(); (e == nil) != want {
				t.Errorf("%s %d %v", field, v, e)
			}
		}
	}
	for _, edit := range []func(*c.PolicySnapshot){func(s *c.PolicySnapshot) { s.Version = 0 }, func(s *c.PolicySnapshot) { s.Version = 2 }, func(s *c.PolicySnapshot) { s.Budgets.MaxFailures = 6 }, func(s *c.PolicySnapshot) { s.Ownership.Duration = 66 * time.Second }, func(s *c.PolicySnapshot) { s.Ownership.Profile = "renewable" }, func(s *c.PolicySnapshot) { s.Execution.LateSuccess = 0 }, func(s *c.PolicySnapshot) { s.Execution.Panic = 0 }, func(s *c.PolicySnapshot) { s.Execution.TimeoutFailure = 0 }, func(s *c.PolicySnapshot) { s.FailureBackoff.Strategy = 0 }, func(s *c.PolicySnapshot) { s.RecoveryBackoff.Strategy = c.Fixed }, func(s *c.PolicySnapshot) { s.FailureBackoff.Cap = s.FailureBackoff.Base - time.Millisecond }, func(s *c.PolicySnapshot) { s.Execution.ClassifierID = "bad/name" }} {
		s := snapshot(t)
		edit(&s)
		if s.Validate() == nil {
			t.Fatal("invalid cross-field/enum accepted", s)
		}
	}
}
func TestBackoffEndpointsSaturationAndProposal(t *testing.T) {
	s := snapshot(t)
	for _, tc := range []struct {
		b      c.BackoffPolicy
		n      uint64
		lo, hi time.Duration
	}{{s.FailureBackoff, 1, 5 * time.Second, 5 * time.Second}, {s.FailureBackoff, 2, 5 * time.Second, 10 * time.Second}, {s.RecoveryBackoff, 1, 2 * time.Second, 2 * time.Second}, {s.RecoveryBackoff, 2, 2 * time.Second, 4 * time.Second}, {s.FailureBackoff, math.MaxUint64, 60 * time.Second, 120 * time.Second}, {c.BackoffPolicy{Strategy: c.ExponentialEqualJitter, Base: 100 * time.Millisecond, Cap: 201 * time.Millisecond}, 9, 101 * time.Millisecond, 201 * time.Millisecond}, {c.BackoffPolicy{Strategy: c.Fixed, Base: time.Second, Cap: time.Second}, 100, time.Second, time.Second}} {
		lo, hi, e := p.BackoffBounds(tc.b, tc.n)
		if e != nil || lo != tc.lo || hi != tc.hi {
			t.Fatalf("bounds %+v: %v %v %v", tc, lo, hi, e)
		}
		for _, last := range []bool{false, true} {
			v, e := p.SelectBackoff(tc.b, tc.n, func(n uint64) (uint64, error) {
				if last {
					return n - 1, nil
				}
				return 0, nil
			})
			want := lo
			if last {
				want = hi
			}
			if e != nil || v != want {
				t.Fatalf("jitter endpoint got %v want %v %v", v, want, e)
			}
		}
	}
	if _, _, e := p.BackoffBounds(s.FailureBackoff, 0); e == nil {
		t.Fatal("zero prospective count")
	}
	if _, e := p.SelectBackoff(s.FailureBackoff, 2, func(n uint64) (uint64, error) { return n, nil }); e == nil {
		t.Fatal("invalid randomness")
	}
	if v, e := p.ReconciliationBackoff(math.MaxUint64, func(n uint64) (uint64, error) { return n - 1, nil }); e != nil || v != 5*time.Second {
		t.Fatalf("operational saturation %v %v", v, e)
	}
	for _, delay := range []time.Duration{5 * time.Second, 10 * time.Second, 4 * time.Second, 10*time.Second + time.Millisecond, 5*time.Second + time.Nanosecond} {
		e := p.ValidateRetryDelay(s, c.Counters{D: 2, E: 2, F: 1}, delay)
		want := delay >= 5*time.Second && delay <= 10*time.Second && delay%time.Millisecond == 0
		if (e == nil) != want {
			t.Errorf("delay %v: %v", delay, e)
		}
	}
	if _, e := p.CheckedDurationSum(time.Duration(math.MaxInt64), time.Nanosecond); e == nil {
		t.Fatal("overflow")
	}
	if _, e := p.CheckedDurationSum(time.Duration(math.MinInt64), -time.Nanosecond); e == nil {
		t.Fatal("underflow")
	}
}

func TestTerminalRetryDoesNotRequireSamplingOrScheduling(t *testing.T) {
	s := snapshot(t)
	for _, n := range []c.Counters{{D: 3, E: 3, F: 2}, {D: 5, E: 5, F: 1}} {
		if e := p.ValidateRetryDelay(s, n, 0); e != nil {
			t.Fatal("terminal retry required a scheduling proposal", e)
		}
	}
	if p.ValidateRetryDelay(s, c.Counters{D: 1, E: 1}, 0) == nil {
		t.Fatal("surviving retry omitted delay")
	}
}
