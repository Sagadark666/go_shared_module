// Package contract defines backend-independent task queue values and boundaries.
// Constructors validate representations, not provenance. Adapters must still
// fence operations, validate effective policy and establish authoritative evidence.
package contract

import (
	"fmt"
	"time"
)

type OwnershipProfileID string

const FixedLeaseV1 OwnershipProfileID = "ownership.lease.fixed.v1"
const PolicyVersion uint16 = 1

type LateSuccessPolicy uint8

const (
	LateSuccessInvalid LateSuccessPolicy = iota
	TimeoutWins
	SuccessWinsIfOwned
)

type FailureClass uint8

const (
	FailureClassInvalid FailureClass = iota
	Retryable
	Permanent
)

type BackoffStrategy uint8

const (
	BackoffInvalid BackoffStrategy = iota
	Fixed
	ExponentialEqualJitter
)

type BudgetPolicy struct{ MaxExecutions, MaxFailures, MaxRecoveries, PermittedReleases uint64 }
type ExecutionPolicy struct {
	Timeout               time.Duration
	LateSuccess           LateSuccessPolicy
	Panic, TimeoutFailure FailureClass
	ClassifierID          string
}
type LeasePolicy struct {
	Profile                      OwnershipProfileID
	Duration, FinalizationMargin time.Duration
}
type BackoffPolicy struct {
	Strategy  BackoffStrategy
	Base, Cap time.Duration
}

// PolicySnapshot is a value with no mutable references. Returning or retaining a
// copy cannot alias another job's policy. Deployment settings are intentionally absent.
type PolicySnapshot struct {
	Version                         uint16
	Budgets                         BudgetPolicy
	Execution                       ExecutionPolicy
	Ownership                       LeasePolicy
	FailureBackoff, RecoveryBackoff BackoffPolicy
	ReleaseDelay, InterruptionDelay time.Duration
}

// Validate checks common value invariants, reusable by independent adapters.
// Resolution and all policy decisions live in package policy.
func (p PolicySnapshot) Validate() error {
	if p.Version != PolicyVersion {
		return fmt.Errorf("unsupported policy version %d", p.Version)
	}
	b := p.Budgets
	for _, v := range []uint64{b.MaxExecutions, b.MaxFailures, b.MaxRecoveries} {
		if v < 1 || v > 100 {
			return fmt.Errorf("execution/failure/recovery budget outside 1..100")
		}
	}
	if b.PermittedReleases > 100 || b.MaxFailures > b.MaxExecutions {
		return fmt.Errorf("invalid release allowance or F exceeds E")
	}
	e := p.Execution
	if e.LateSuccess != TimeoutWins && e.LateSuccess != SuccessWinsIfOwned {
		return fmt.Errorf("invalid late-success policy")
	}
	if !ValidFailureClass(e.Panic) || !ValidFailureClass(e.TimeoutFailure) {
		return fmt.Errorf("invalid panic/timeout policy")
	}
	if e.ClassifierID != "" {
		if err := ValidateIdentifier(e.ClassifierID, 128); err != nil {
			return fmt.Errorf("classifier: %w", err)
		}
	}
	if p.Ownership.Profile != FixedLeaseV1 {
		return fmt.Errorf("unsupported ownership profile")
	}
	for _, r := range []struct {
		name        string
		v, min, max time.Duration
	}{
		{"execution timeout", e.Timeout, time.Second, 24 * time.Hour}, {"lease", p.Ownership.Duration, time.Second, 48 * time.Hour},
		{"margin", p.Ownership.FinalizationMargin, 100 * time.Millisecond, 5 * time.Minute},
		{"release", p.ReleaseDelay, 100 * time.Millisecond, time.Hour}, {"interruption", p.InterruptionDelay, 100 * time.Millisecond, time.Hour},
	} {
		if err := DurationRange(r.v, r.min, r.max); err != nil {
			return fmt.Errorf("%s: %w", r.name, err)
		}
	}
	if p.Ownership.Duration <= e.Timeout+p.Ownership.FinalizationMargin {
		return fmt.Errorf("lease must strictly exceed timeout plus finalization margin")
	}
	if err := p.FailureBackoff.Validate(false); err != nil {
		return fmt.Errorf("failure backoff: %w", err)
	}
	if err := p.RecoveryBackoff.Validate(true); err != nil {
		return fmt.Errorf("recovery backoff: %w", err)
	}
	return nil
}
func ValidFailureClass(c FailureClass) bool { return c == Retryable || c == Permanent }
func DurationRange(d, min, max time.Duration) error {
	if d < min || d > max || d%time.Millisecond != 0 {
		return fmt.Errorf("duration outside range or not integral milliseconds")
	}
	return nil
}
func (b BackoffPolicy) Validate(recovery bool) error {
	if b.Strategy != Fixed && b.Strategy != ExponentialEqualJitter {
		return fmt.Errorf("invalid backoff strategy")
	}
	if recovery && b.Strategy != ExponentialEqualJitter {
		return fmt.Errorf("initial recovery profile requires exponential equal jitter")
	}
	if err := DurationRange(b.Base, 100*time.Millisecond, 24*time.Hour); err != nil {
		return err
	}
	if err := DurationRange(b.Cap, b.Base, 7*24*time.Hour); err != nil {
		return err
	}
	if b.Strategy == Fixed && b.Base != b.Cap {
		return fmt.Errorf("fixed cap must equal base")
	}
	return nil
}

type Condition uint8

const (
	ConditionInvalid Condition = iota
	WorkloadDeadlineBreached
	ShutdownRequested
	OwnershipCutoffReached
	OwnershipLostCondition
	OwnershipUncertain
	ExecutionExhausted
	FailureExhausted
	RecoveryExhausted
	ReleasesExhausted
	LateSuccess
	PanicObserved
	IndependentErrorObserved
)

// ConditionSet is a bounded value bitset; it cannot retain mutable event history.
type ConditionSet uint16

func Conditions(cs ...Condition) ConditionSet {
	var s ConditionSet
	for _, c := range cs {
		if c > 0 && c <= IndependentErrorObserved {
			s |= 1 << c
		} else {
			s |= 1
		}
	}
	return s
}
func (s ConditionSet) Has(c Condition) bool {
	return c > 0 && c <= IndependentErrorObserved && s&(1<<c) != 0
}
func (s ConditionSet) With(cs ...Condition) ConditionSet { return s | Conditions(cs...) }
func (s ConditionSet) Validate() error {
	if s & ^ConditionSet((1<<(IndependentErrorObserved+1))-2) != 0 {
		return fmt.Errorf("unknown condition")
	}
	return nil
}

type FailureOrigin uint8

const (
	FailureOriginInvalid FailureOrigin = iota
	OrdinaryError
	ExplicitPermanent
	Panic
	ExecutionTimeout
)

type ClassifiedFailure struct {
	Origin     FailureOrigin
	Class      FailureClass
	Diagnostic Diagnostic
	Conditions ConditionSet
}

func (f ClassifiedFailure) Validate() error {
	if f.Origin < OrdinaryError || f.Origin > ExecutionTimeout || !ValidFailureClass(f.Class) {
		return fmt.Errorf("invalid classified failure")
	}
	if f.Origin == ExplicitPermanent && f.Class != Permanent {
		return fmt.Errorf("explicit permanent cannot be retryable")
	}
	if err := f.Diagnostic.Validate(); err != nil {
		return err
	}
	return f.Conditions.Validate()
}

type InvocationStatus uint8

const (
	InvocationInvalid InvocationStatus = iota
	NeverInvoked
	InvokedReturned
)

type InterruptionCause uint8

const (
	InterruptionInvalid InterruptionCause = iota
	Shutdown
	InsufficientOwnershipWindow
	OwnershipUncertainty
	AdmissionStopped
)

type InterruptionEvidence struct {
	Invocation InvocationStatus
	Cause      InterruptionCause
	Stopped    bool
	GateClosed bool
	Conditions ConditionSet
}

func (e InterruptionEvidence) Validate() error {
	if e.Cause < Shutdown || e.Cause > AdmissionStopped {
		return fmt.Errorf("invalid interruption cause")
	}
	if e.Invocation != NeverInvoked && e.Invocation != InvokedReturned {
		return fmt.Errorf("active/unknown invocation cannot interrupt")
	}
	if e.Invocation == NeverInvoked && !e.GateClosed {
		return fmt.Errorf("never invoked requires closed invocation gate")
	}
	if e.Invocation == InvokedReturned && !e.Stopped {
		return fmt.Errorf("returned invocation requires stopped evidence")
	}
	return e.Conditions.Validate()
}
