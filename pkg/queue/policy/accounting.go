package policy

import (
	"fmt"
	c "github.com/Sagadark666/go_shared_module/pkg/queue/contract"
)

type AccountingOperation uint8

const (
	AccountingInvalid AccountingOperation = iota
	Admit
	Reserve
	Authorize
	Acknowledge
	RetryFailure
	PermanentFailure
	Reject
	VoluntaryRelease
	ControlledInterrupt
	Recover
	Promote
)

// AccountingInput describes trusted facts to be checked at a guarded
// transition. It is not evidence that any storage operation has committed.
type AccountingInput struct {
	Operation                                                                                      AccountingOperation
	Counters                                                                                       c.Counters
	State                                                                                          c.State
	Authorized                                                                                     bool
	CurrentAuthority, IntegritySound, WindowSufficient, AbandonmentEstablished, EligibilityReached bool
	Failure                                                                                        c.ClassifiedFailure
	Rejection                                                                                      c.TerminalReason
	Interruption                                                                                   c.InterruptionEvidence
}
type AccountingDecision struct {
	Counters   c.Counters
	State      c.State
	Reason     c.TerminalReason
	Conditions c.ConditionSet
}

func add(v *uint64) error {
	if *v == ^uint64(0) {
		return fmt.Errorf("counter overflow")
	}
	*v++
	return nil
}
func budgetConditions(p c.PolicySnapshot, n c.Counters) c.ConditionSet {
	var s c.ConditionSet
	if n.E >= p.Budgets.MaxExecutions {
		s = s.With(c.ExecutionExhausted)
	}
	if n.F >= p.Budgets.MaxFailures {
		s = s.With(c.FailureExhausted)
	}
	if n.R >= p.Budgets.MaxRecoveries {
		s = s.With(c.RecoveryExhausted)
	}
	if n.V > p.Budgets.PermittedReleases {
		s = s.With(c.ReleasesExhausted)
	}
	return s
}

// DecideAccounting proposes post-transition values. Adapters independently fence,
// establish guards and commit them atomically. Reconciliation does not call this
// function to invent a second increment: it reads the original transition evidence.
func DecideAccounting(p c.PolicySnapshot, in AccountingInput) (AccountingDecision, error) {
	if e := p.Validate(); e != nil {
		return AccountingDecision{}, e
	}
	if e := in.Counters.Validate(); e != nil {
		return AccountingDecision{}, e
	}
	if !in.IntegritySound {
		return AccountingDecision{}, fmt.Errorf("integrity not established")
	}
	d := AccountingDecision{Counters: in.Counters, State: in.State}
	n := &d.Counters
	b := p.Budgets
	if in.Operation == Admit {
		if *n != (c.Counters{}) {
			return AccountingDecision{}, fmt.Errorf("admission counters must be zero")
		}
		d.State = c.Ready
		return d, nil
	}
	if in.State != c.Ready && in.State != c.Delayed && in.State != c.Reserved {
		return AccountingDecision{}, fmt.Errorf("transition requires active stable state")
	}
	if n.F >= b.MaxFailures || n.R >= b.MaxRecoveries || n.V > b.PermittedReleases || n.E > b.MaxExecutions {
		return AccountingDecision{}, fmt.Errorf("inconsistent active counters")
	}
	if in.State == c.Reserved && (n.D == 0 || n.R >= n.D-n.V || (!in.Authorized && (n.E >= n.D || n.E >= b.MaxExecutions)) || (in.Authorized && n.E == 0)) {
		return AccountingDecision{}, fmt.Errorf("invalid reservation accounting")
	}
	reserved := func(auth bool) error {
		if in.State != c.Reserved || in.Authorized != auth || !in.CurrentAuthority {
			return fmt.Errorf("current matching reservation authority required")
		}
		return nil
	}
	switch in.Operation {
	case Reserve:
		if in.State != c.Ready || n.E >= b.MaxExecutions {
			return AccountingDecision{}, fmt.Errorf("reservation requires ready eligible execution budget")
		}
		if e := add(&n.D); e != nil {
			return AccountingDecision{}, e
		}
		d.State = c.Reserved
	case Authorize:
		if in.State != c.Reserved || !in.CurrentAuthority || !in.WindowSufficient {
			return AccountingDecision{}, fmt.Errorf("current reservation and authorization window required")
		}
		if in.Authorized {
			break
		} // already confirmed for this delivery; no second E
		if n.E >= b.MaxExecutions {
			return AccountingDecision{}, fmt.Errorf("authorization budget unavailable")
		}
		if e := add(&n.E); e != nil {
			return AccountingDecision{}, e
		}
	case Acknowledge:
		if e := reserved(true); e != nil {
			return AccountingDecision{}, e
		}
		d.State = c.Completed
	case RetryFailure, PermanentFailure:
		if e := reserved(true); e != nil {
			return AccountingDecision{}, e
		}
		if e := in.Failure.Validate(); e != nil {
			return AccountingDecision{}, e
		}
		want := c.Retryable
		if in.Operation == PermanentFailure {
			want = c.Permanent
		}
		if in.Failure.Class != want {
			return AccountingDecision{}, fmt.Errorf("failure classification/action mismatch")
		}
		if e := add(&n.F); e != nil {
			return AccountingDecision{}, e
		}
		d.Conditions = in.Failure.Conditions
		d.State = c.Delayed
		if in.Operation == PermanentFailure {
			d.State = c.DeadLettered
			switch in.Failure.Origin {
			case c.Panic:
				d.Reason = c.HandlerPanic
			case c.ExecutionTimeout:
				d.Reason = c.ExecutionTimeoutReason
			default:
				d.Reason = c.PermanentFailure
			}
		} else if n.F >= b.MaxFailures {
			d.State = c.DeadLettered
			d.Reason = c.FailureBudgetExhausted
		} else if n.E >= b.MaxExecutions {
			d.State = c.DeadLettered
			d.Reason = c.ExecutionBudgetExhausted
		}
	case Reject:
		if e := reserved(false); e != nil {
			return AccountingDecision{}, e
		}
		if in.Rejection != c.UnknownJobType && in.Rejection != c.InvalidPayload {
			return AccountingDecision{}, fmt.Errorf("invalid job-local rejection")
		}
		d.State = c.DeadLettered
		d.Reason = in.Rejection
	case VoluntaryRelease:
		if e := reserved(false); e != nil {
			return AccountingDecision{}, e
		}
		if e := add(&n.V); e != nil {
			return AccountingDecision{}, e
		}
		d.State = c.Delayed
		if n.V > b.PermittedReleases {
			d.State = c.DeadLettered
			d.Reason = c.VoluntaryReleaseBudgetExhausted
		}
	case ControlledInterrupt:
		if e := reserved(true); e != nil {
			return AccountingDecision{}, e
		}
		if e := in.Interruption.Validate(); e != nil {
			return AccountingDecision{}, e
		}
		d.State = c.Delayed
		d.Conditions = in.Interruption.Conditions
		if n.E >= b.MaxExecutions {
			d.State = c.DeadLettered
			d.Reason = c.ExecutionBudgetExhausted
		}
	case Recover:
		if in.State != c.Reserved || !in.AbandonmentEstablished {
			return AccountingDecision{}, fmt.Errorf("authoritative unresolved abandonment required")
		}
		if e := add(&n.R); e != nil {
			return AccountingDecision{}, e
		}
		d.State = c.Delayed
		if n.R >= b.MaxRecoveries {
			d.State = c.DeadLettered
			d.Reason = c.RecoveryBudgetExhausted
		} else if n.E >= b.MaxExecutions {
			d.State = c.DeadLettered
			d.Reason = c.ExecutionBudgetExhausted
		}
	case Promote:
		if in.State != c.Delayed || !in.EligibilityReached || n.E >= b.MaxExecutions {
			return AccountingDecision{}, fmt.Errorf("promotion requires authoritative eligibility and execution budget")
		}
		d.State = c.Ready
	default:
		return AccountingDecision{}, fmt.Errorf("unknown accounting operation")
	}
	if e := n.Validate(); e != nil {
		return AccountingDecision{}, e
	}
	d.Conditions |= budgetConditions(p, *n)
	return d, nil
}

// ReservationBounds are proof bounds, never independent admission limits.
func ReservationBounds(p c.PolicySnapshot) (conservative, tighter uint64, err error) {
	if e := p.Validate(); e != nil {
		return 0, 0, e
	}
	b := p.Budgets
	n := b.MaxExecutions + b.MaxRecoveries + b.PermittedReleases
	return n, n - 1, nil
}
