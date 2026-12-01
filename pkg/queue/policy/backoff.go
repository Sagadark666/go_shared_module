package policy

import (
	"fmt"
	c "github.com/Sagadark666/go_shared_module/pkg/queue/contract"
	"math/rand/v2"
	"time"
)

// Random returns a uniform integer in [0,n). nil uses the standard source.
// Tests may inject endpoints; invalid source results are rejected.
type Random func(n uint64) (uint64, error)

func BackoffBounds(p c.BackoffPolicy, n uint64) (time.Duration, time.Duration, error) {
	if e := p.Validate(false); e != nil {
		return 0, 0, e
	}
	if n == 0 {
		return 0, 0, fmt.Errorf("prospective count must be positive")
	}
	if p.Strategy == c.Fixed {
		return p.Base, p.Base, nil
	}
	base, capMS := uint64(p.Base/time.Millisecond), uint64(p.Cap/time.Millisecond)
	b := base
	for i := uint64(1); i < n && b < capMS; i++ {
		if b > capMS/2 {
			b = capMS
		} else {
			b *= 2
		}
	}
	lo := (b + 1) / 2
	if lo < base {
		lo = base
	}
	return time.Duration(lo) * time.Millisecond, time.Duration(b) * time.Millisecond, nil
}
func SelectBackoff(p c.BackoffPolicy, n uint64, random Random) (time.Duration, error) {
	lo, hi, e := BackoffBounds(p, n)
	if e != nil {
		return 0, e
	}
	width := uint64((hi-lo)/time.Millisecond) + 1
	if width == 1 {
		return lo, nil
	}
	var v uint64
	if random == nil {
		v = rand.Uint64N(width)
	} else {
		v, e = random(width)
		if e != nil {
			return 0, e
		}
		if v >= width {
			return 0, fmt.Errorf("random source outside requested range")
		}
	}
	return lo + time.Duration(v)*time.Millisecond, nil
}

// ValidateRetryDelay accepts zero only when the guarded transition terminalizes.
// A valid positive proposal may be retained, but must not create terminal eligibility.
func ValidateRetryDelay(p c.PolicySnapshot, before c.Counters, delay time.Duration) error {
	if e := p.Validate(); e != nil {
		return e
	}
	if e := before.Validate(); e != nil {
		return e
	}
	if before.F >= p.Budgets.MaxFailures || before.R >= p.Budgets.MaxRecoveries || before.E > p.Budgets.MaxExecutions || before.V > p.Budgets.PermittedReleases {
		return fmt.Errorf("inconsistent active counters")
	}
	if (before.F+1 >= p.Budgets.MaxFailures || before.E >= p.Budgets.MaxExecutions) && delay == 0 {
		return nil
	} // no delay scheduled for terminal result
	if before.F == ^uint64(0) {
		return fmt.Errorf("counter overflow")
	}
	lo, hi, e := BackoffBounds(p.FailureBackoff, before.F+1)
	if e != nil {
		return e
	}
	if delay < lo || delay > hi || delay%time.Millisecond != 0 {
		return fmt.Errorf("retry delay outside prospective snapshot interval")
	}
	return nil
}

// Reconciliation backoff is operational, never snapshotted or job-accounted.
func ReconciliationBackoff(attempt uint64, random Random) (time.Duration, error) {
	return SelectBackoff(c.BackoffPolicy{Strategy: c.ExponentialEqualJitter, Base: 100 * time.Millisecond, Cap: 5 * time.Second}, attempt, random)
}
func ReleaseDelay(p c.PolicySnapshot) (time.Duration, error) {
	if e := p.Validate(); e != nil {
		return 0, e
	}
	return p.ReleaseDelay, nil
}
func InterruptionDelay(p c.PolicySnapshot) (time.Duration, error) {
	if e := p.Validate(); e != nil {
		return 0, e
	}
	return p.InterruptionDelay, nil
}
