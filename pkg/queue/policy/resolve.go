// Package policy implements pure portable task queue decisions. A calculation
// never establishes a durable transition, current token ownership or clock qualification.
package policy

import (
	"fmt"
	c "github.com/Sagadark666/go_shared_module/pkg/queue/contract"
	"time"
)

type Field[T any] struct {
	Present bool
	Value   T
}

func Set[T any](v T) Field[T] { return Field[T]{true, v} }

type MarginOverride struct {
	Present, Derived bool
	Value            time.Duration
}
type BudgetOverrides struct{ MaxExecutions, MaxFailures, MaxRecoveries, PermittedReleases Field[uint64] }
type ExecutionOverrides struct {
	Timeout               Field[time.Duration]
	LateSuccess           Field[c.LateSuccessPolicy]
	Panic, TimeoutFailure Field[c.FailureClass]
	ClassifierID          Field[string]
}
type OwnershipOverrides struct {
	Profile  Field[c.OwnershipProfileID]
	Duration Field[time.Duration]
	Margin   MarginOverride
}
type BackoffOverrides struct {
	Strategy  Field[c.BackoffStrategy]
	Base, Cap Field[time.Duration]
}
type Overrides struct {
	Version                         Field[uint16]
	Budgets                         BudgetOverrides
	Execution                       ExecutionOverrides
	Ownership                       OwnershipOverrides
	FailureBackoff, RecoveryBackoff BackoffOverrides
	ReleaseDelay, InterruptionDelay Field[time.Duration]
}

func assign[T any](to *T, f Field[T]) {
	if f.Present {
		*to = f.Value
	}
}

// Resolve applies complete leaf-level inheritance. Timeout and lease have no
// defaults. Callers validate classifier availability separately with ValidateClassifiers.
func Resolve(layers ...Overrides) (c.PolicySnapshot, error) {
	p := c.PolicySnapshot{Version: 1, Budgets: c.BudgetPolicy{MaxExecutions: 5, MaxFailures: 3, MaxRecoveries: 3, PermittedReleases: 2}, Execution: c.ExecutionPolicy{LateSuccess: c.SuccessWinsIfOwned, Panic: c.Permanent, TimeoutFailure: c.Retryable}, Ownership: c.LeasePolicy{Profile: c.FixedLeaseV1}, FailureBackoff: c.BackoffPolicy{Strategy: c.ExponentialEqualJitter, Base: 5 * time.Second, Cap: 120 * time.Second}, RecoveryBackoff: c.BackoffPolicy{Strategy: c.ExponentialEqualJitter, Base: 2 * time.Second, Cap: 30 * time.Second}, ReleaseDelay: time.Second, InterruptionDelay: 2 * time.Second}
	explicitMargin := false
	explicitFailureCap := false
	for _, o := range layers {
		assign(&p.Version, o.Version)
		assign(&p.Budgets.MaxExecutions, o.Budgets.MaxExecutions)
		assign(&p.Budgets.MaxFailures, o.Budgets.MaxFailures)
		assign(&p.Budgets.MaxRecoveries, o.Budgets.MaxRecoveries)
		assign(&p.Budgets.PermittedReleases, o.Budgets.PermittedReleases)
		assign(&p.Execution.Timeout, o.Execution.Timeout)
		assign(&p.Execution.LateSuccess, o.Execution.LateSuccess)
		assign(&p.Execution.Panic, o.Execution.Panic)
		assign(&p.Execution.TimeoutFailure, o.Execution.TimeoutFailure)
		assign(&p.Execution.ClassifierID, o.Execution.ClassifierID)
		assign(&p.Ownership.Profile, o.Ownership.Profile)
		assign(&p.Ownership.Duration, o.Ownership.Duration)
		if o.Ownership.Margin.Present {
			explicitMargin = !o.Ownership.Margin.Derived
			if explicitMargin {
				p.Ownership.FinalizationMargin = o.Ownership.Margin.Value
			} else if o.Ownership.Margin.Value != 0 {
				return c.PolicySnapshot{}, fmt.Errorf("derived margin cannot include explicit value")
			}
		}
		assign(&p.FailureBackoff.Strategy, o.FailureBackoff.Strategy)
		assign(&p.FailureBackoff.Base, o.FailureBackoff.Base)
		assign(&p.FailureBackoff.Cap, o.FailureBackoff.Cap)
		explicitFailureCap = explicitFailureCap || o.FailureBackoff.Cap.Present
		assign(&p.RecoveryBackoff.Strategy, o.RecoveryBackoff.Strategy)
		assign(&p.RecoveryBackoff.Base, o.RecoveryBackoff.Base)
		assign(&p.RecoveryBackoff.Cap, o.RecoveryBackoff.Cap)
		assign(&p.ReleaseDelay, o.ReleaseDelay)
		assign(&p.InterruptionDelay, o.InterruptionDelay)
	}
	if !explicitMargin {
		m, e := DerivedMargin(p.Execution.Timeout)
		if e != nil {
			return c.PolicySnapshot{}, e
		}
		p.Ownership.FinalizationMargin = m
	}
	if p.FailureBackoff.Strategy == c.Fixed {
		if explicitFailureCap && p.FailureBackoff.Cap != p.FailureBackoff.Base {
			return c.PolicySnapshot{}, fmt.Errorf("explicit fixed cap contradicts base")
		}
		p.FailureBackoff.Cap = p.FailureBackoff.Base
	}
	if e := p.Validate(); e != nil {
		return c.PolicySnapshot{}, e
	}
	return p, nil
}
func Validate(p c.PolicySnapshot) error { return p.Validate() }
func ValidateClassifiers(p c.PolicySnapshot, classifiers map[string]Classifier) error {
	if e := p.Validate(); e != nil {
		return e
	}
	if p.Execution.ClassifierID != "" && classifiers[p.Execution.ClassifierID] == nil {
		return fmt.Errorf("required classifier %q unavailable/incompatible", p.Execution.ClassifierID)
	}
	return nil
}
func DerivedMargin(timeout time.Duration) (time.Duration, error) {
	if e := c.DurationRange(timeout, time.Second, 24*time.Hour); e != nil {
		return 0, e
	}
	m := timeout / 10
	if m < 2*time.Second {
		m = 2 * time.Second
	}
	if m > 30*time.Second {
		m = 30 * time.Second
	}
	return ceilDurationMS(m), nil
}
func ceilDurationMS(d time.Duration) time.Duration {
	if d%time.Millisecond == 0 {
		return d
	}
	return d + (time.Millisecond - d%time.Millisecond)
}
