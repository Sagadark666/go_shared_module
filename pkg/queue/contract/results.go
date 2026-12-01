package contract

import (
	"fmt"
	"time"
)

type OutcomeKind uint8

const (
	OutcomeInvalid OutcomeKind = iota
	ConfirmedSuccess
	ConfirmedRejection
	OwnershipLost
	TemporarilyUnavailable
	Indeterminate
)

type IntegrityStatus uint8

const (
	IntegrityUnknown IntegrityStatus = iota
	IntegrityNoKnownViolation
	IntegrityViolated
)

type OutcomeInfo struct {
	Outcome    OutcomeKind
	Diagnostic Diagnostic
	Integrity  IntegrityStatus
}

func (o OutcomeInfo) Validate() error {
	if o.Outcome < ConfirmedSuccess || o.Outcome > Indeterminate || o.Integrity > IntegrityViolated {
		return fmt.Errorf("invalid outcome/integrity")
	}
	return o.Diagnostic.Validate()
}
func (o OutcomeInfo) executable() bool {
	return o.Outcome == ConfirmedSuccess && o.Integrity == IntegrityNoKnownViolation
}

type State uint8

const (
	StateInvalid State = iota
	Ready
	Reserved
	Delayed
	Completed
	DeadLettered
)

type StateObservation struct {
	State      State
	Counters   Optional[Counters]
	Authorized Optional[bool]
	EligibleAt Optional[time.Time]
	Reason     Optional[TerminalReason]
}

func (s StateObservation) Validate() error {
	if s.State < Ready || s.State > DeadLettered {
		return fmt.Errorf("unknown state")
	}
	if c, ok := s.Counters.Get(); ok {
		if e := c.Validate(); e != nil {
			return e
		}
	}
	if _, ok := s.Authorized.Get(); ok && s.State != Reserved {
		return fmt.Errorf("authorization observation outside reservation")
	}
	if t, ok := s.EligibleAt.Get(); ok {
		if s.State != Delayed || t.IsZero() || t.Location() != time.UTC || t.Nanosecond()%int(time.Millisecond) != 0 {
			return fmt.Errorf("invalid eligibility observation")
		}
	}
	if r, ok := s.Reason.Get(); ok {
		if s.State != DeadLettered || !ValidReason(string(r)) {
			return fmt.Errorf("invalid terminal reason")
		}
	}
	return nil
}
func validateHistory(info OutcomeInfo, h Optional[TransitionEvidence], matches func(TransitionEvidence) bool) error {
	if err := info.Validate(); err != nil {
		return err
	}
	e, ok := h.Get()
	if !ok {
		return nil
	}
	if err := e.Validate(); err != nil {
		return err
	}
	if !matches(e) {
		return fmt.Errorf("historical evidence does not match original operation")
	}
	if info.Outcome == ConfirmedSuccess && e.commit == ConfirmedNotCommitted {
		return fmt.Errorf("success contradicts non-commit")
	}
	if (info.Outcome == ConfirmedRejection || info.Outcome == TemporarilyUnavailable) && e.commit == ConfirmedCommitted {
		return fmt.Errorf("non-commit outcome contradicts committed evidence")
	}
	return nil
}

// Result constructors validate shape and correlation. The adapter remains
// responsible for proving each asserted outcome against authoritative storage.
type SubmitResult struct {
	info      OutcomeInfo
	reference SubmissionReference
	state     Optional[StateObservation]
	history   Optional[TransitionEvidence]
}

func NewSubmitResult(i OutcomeInfo, r SubmissionReference, s Optional[StateObservation], h Optional[TransitionEvidence]) (SubmitResult, error) {
	v := SubmitResult{i, r, s, h}
	if e := v.Validate(); e != nil {
		return SubmitResult{}, e
	}
	return v, nil
}
func (r SubmitResult) Info() OutcomeInfo                     { return r.info }
func (r SubmitResult) Reference() SubmissionReference        { return r.reference }
func (r SubmitResult) State() Optional[StateObservation]     { return r.state }
func (r SubmitResult) History() Optional[TransitionEvidence] { return r.history }
func (r SubmitResult) Validate() error {
	if e := r.reference.Validate(); e != nil {
		return e
	}
	if e := validateHistory(r.info, r.history, func(e TransitionEvidence) bool { return e.kind == SubmitOperation && e.submission == r.reference }); e != nil {
		return e
	}
	if s, ok := r.state.Get(); ok {
		return s.Validate()
	}
	return nil
}

type ReserveStatus uint8

const (
	ReserveNotApplicable ReserveStatus = iota
	ReserveReserved
	ReserveEmpty
)

// RecoveryTransferEvidence cannot release a live handler slot. All assertions
// must be backed by the qualified adapter protocol, not inferred from an error.
type RecoveryTransferEvidence struct {
	reference                                                                                  TransitionEvidence
	qualifiedRecovery, invocationClosed, noLiveHandler, authorityContained, boundedCorrelation bool
}

func NewRecoveryTransferEvidence(r TransitionEvidence, qualified, gateClosed, noLive, contained, bounded bool) (RecoveryTransferEvidence, error) {
	v := RecoveryTransferEvidence{r, qualified, gateClosed, noLive, contained, bounded}
	if e := v.Validate(); e != nil {
		return RecoveryTransferEvidence{}, e
	}
	return v, nil
}
func (r RecoveryTransferEvidence) Reference() TransitionEvidence { return r.reference }
func (r RecoveryTransferEvidence) Validate() error {
	if e := r.reference.Validate(); e != nil {
		return e
	}
	if r.reference.kind != ReserveOperation && r.reference.kind != AuthorizeOperation {
		return fmt.Errorf("transfer requires reservation/authorization scope")
	}
	if !r.qualifiedRecovery || !r.invocationClosed || !r.noLiveHandler || !r.authorityContained || !r.boundedCorrelation {
		return fmt.Errorf("unqualified recovery transfer")
	}
	return nil
}

type ReserveResult struct {
	info     OutcomeInfo
	binding  Binding
	attempt  ReservationAttemptID
	status   ReserveStatus
	delivery Optional[Delivery]
	history  Optional[TransitionEvidence]
	transfer Optional[RecoveryTransferEvidence]
}

func NewReserveResult(i OutcomeInfo, b Binding, a ReservationAttemptID, s ReserveStatus, d Optional[Delivery], h Optional[TransitionEvidence], t Optional[RecoveryTransferEvidence]) (ReserveResult, error) {
	v := ReserveResult{i, b, a, s, d, h, t}
	if e := v.Validate(); e != nil {
		return ReserveResult{}, e
	}
	return v, nil
}
func (r ReserveResult) Info() OutcomeInfo                                    { return r.info }
func (r ReserveResult) AttemptID() ReservationAttemptID                      { return r.attempt }
func (r ReserveResult) Status() ReserveStatus                                { return r.status }
func (r ReserveResult) Delivery() Optional[Delivery]                         { return r.delivery }
func (r ReserveResult) History() Optional[TransitionEvidence]                { return r.history }
func (r ReserveResult) RecoveryTransfer() Optional[RecoveryTransferEvidence] { return r.transfer }
func (r ReserveResult) Validate() error {
	if e := r.binding.Validate(); e != nil {
		return e
	}
	if e := ValidateUUID(string(r.attempt)); e != nil {
		return e
	}
	match := func(e TransitionEvidence) bool {
		return e.kind == ReserveOperation && e.binding == r.binding && e.attempt == r.attempt
	}
	if e := validateHistory(r.info, r.history, match); e != nil {
		return e
	}
	if r.info.Outcome == ConfirmedSuccess {
		switch r.status {
		case ReserveReserved:
			d, ok := r.delivery.Get()
			if !ok || !r.info.executable() {
				return fmt.Errorf("reservation lacks safe delivery")
			}
			if e := d.Validate(); e != nil {
				return e
			}
			if d.attempt != r.attempt || d.reference.binding != r.binding {
				return fmt.Errorf("reservation delivery mismatch")
			}
		case ReserveEmpty:
			if r.delivery.Present() {
				return fmt.Errorf("empty reservation has delivery")
			}
		default:
			return fmt.Errorf("success lacks reservation status")
		}
	} else if r.status != ReserveNotApplicable || r.delivery.Present() {
		return fmt.Errorf("unconfirmed reserve exposes delivery/status")
	}
	if t, ok := r.transfer.Get(); ok {
		if e := t.Validate(); e != nil {
			return e
		}
		if !match(t.reference) || r.delivery.Present() {
			return fmt.Errorf("invalid transfer correlation")
		}
	}
	return nil
}

type AuthorizationResult struct {
	info       OutcomeInfo
	reference  DeliveryRef
	authorized Optional[AuthorizedDelivery]
	history    Optional[TransitionEvidence]
	transfer   Optional[RecoveryTransferEvidence]
}

func NewAuthorizationResult(i OutcomeInfo, r DeliveryRef, a Optional[AuthorizedDelivery], h Optional[TransitionEvidence], t Optional[RecoveryTransferEvidence]) (AuthorizationResult, error) {
	v := AuthorizationResult{i, r, a, h, t}
	if e := v.Validate(); e != nil {
		return AuthorizationResult{}, e
	}
	return v, nil
}
func (r AuthorizationResult) Info() OutcomeInfo                                    { return r.info }
func (r AuthorizationResult) Reference() DeliveryRef                               { return r.reference }
func (r AuthorizationResult) Authorized() Optional[AuthorizedDelivery]             { return r.authorized }
func (r AuthorizationResult) History() Optional[TransitionEvidence]                { return r.history }
func (r AuthorizationResult) RecoveryTransfer() Optional[RecoveryTransferEvidence] { return r.transfer }
func (r AuthorizationResult) Validate() error {
	if e := r.reference.Validate(); e != nil {
		return e
	}
	match := func(e TransitionEvidence) bool { return e.kind == AuthorizeOperation && e.delivery == r.reference }
	if e := validateHistory(r.info, r.history, match); e != nil {
		return e
	}
	a, ok := r.authorized.Get()
	if r.info.Outcome == ConfirmedSuccess {
		if !ok || !r.info.executable() {
			return fmt.Errorf("authorization success requires current executable value")
		}
		if e := a.Validate(); e != nil {
			return e
		}
		if a.delivery.reference != r.reference {
			return fmt.Errorf("authorization reference mismatch")
		}
	} else if ok {
		return fmt.Errorf("uncertainty/loss cannot expose authorization")
	}
	if t, ok := r.transfer.Get(); ok {
		if e := t.Validate(); e != nil {
			return e
		}
		if !match(t.reference) || r.authorized.Present() {
			return fmt.Errorf("invalid transfer")
		}
	}
	return nil
}

type DispositionResult struct {
	info      OutcomeInfo
	reference DispositionReference
	state     Optional[StateObservation]
	history   Optional[TransitionEvidence]
}

func NewDispositionResult(i OutcomeInfo, r DispositionReference, s Optional[StateObservation], h Optional[TransitionEvidence]) (DispositionResult, error) {
	v := DispositionResult{i, r, s, h}
	if e := v.Validate(); e != nil {
		return DispositionResult{}, e
	}
	return v, nil
}
func (r DispositionResult) Info() OutcomeInfo                     { return r.info }
func (r DispositionResult) Reference() DispositionReference       { return r.reference }
func (r DispositionResult) State() Optional[StateObservation]     { return r.state }
func (r DispositionResult) History() Optional[TransitionEvidence] { return r.history }
func (r DispositionResult) Validate() error {
	if e := r.reference.Validate(); e != nil {
		return e
	}
	if e := validateHistory(r.info, r.history, func(e TransitionEvidence) bool {
		return e.kind == DispositionOperation && e.delivery == r.reference.Delivery && e.disposition == r.reference.Kind
	}); e != nil {
		return e
	}
	s, ok := r.state.Get()
	if ok {
		if e := s.Validate(); e != nil {
			return e
		}
	}
	if r.info.Outcome == ConfirmedSuccess {
		if !ok || !s.Counters.Present() {
			return fmt.Errorf("confirmed disposition requires actual state/counters")
		}
		switch r.reference.Kind {
		case Ack:
			if s.State != Completed {
				return fmt.Errorf("ack state")
			}
		case Fail, RejectDelivery:
			if s.State != DeadLettered {
				return fmt.Errorf("terminal state")
			}
		case Retry:
			if s.State != Delayed && s.State != DeadLettered {
				return fmt.Errorf("retry state")
			}
		case Release, Interrupt:
			if s.State != Ready && s.State != Delayed && s.State != DeadLettered {
				return fmt.Errorf("release/interruption state")
			}
		}
		if s.State == Delayed && !s.EligibleAt.Present() {
			return fmt.Errorf("delayed outcome requires committed eligibility")
		}
	}
	return nil
}

type OwnershipResult struct {
	info        OutcomeInfo
	reference   DeliveryRef
	validity    OwnershipValidity
	observation Optional[OwnershipObservation]
}

func NewOwnershipResult(i OutcomeInfo, r DeliveryRef, v OwnershipValidity, o Optional[OwnershipObservation]) (OwnershipResult, error) {
	x := OwnershipResult{i, r, v, o}
	if e := x.Validate(); e != nil {
		return OwnershipResult{}, e
	}
	return x, nil
}
func (r OwnershipResult) Info() OutcomeInfo                           { return r.info }
func (r OwnershipResult) Reference() DeliveryRef                      { return r.reference }
func (r OwnershipResult) Validity() OwnershipValidity                 { return r.validity }
func (r OwnershipResult) Observation() Optional[OwnershipObservation] { return r.observation }
func (r OwnershipResult) Validate() error {
	if e := r.info.Validate(); e != nil {
		return e
	}
	if e := r.reference.Validate(); e != nil {
		return e
	}
	if r.validity < OwnershipValid || r.validity > OwnershipUnknown {
		return fmt.Errorf("invalid ownership validity")
	}
	o, ok := r.observation.Get()
	if ok {
		if e := o.Validate(); e != nil {
			return e
		}
		if o.reference != r.reference || o.validity != r.validity {
			return fmt.Errorf("ownership observation mismatch")
		}
	}
	if r.validity == OwnershipValid && (!ok || !r.info.executable()) {
		return fmt.Errorf("current ownership lacks confirmed safe observation")
	}
	if r.info.Outcome == OwnershipLost && r.validity != OwnershipInvalid {
		return fmt.Errorf("ownership lost requires invalid authority")
	}
	if (r.info.Outcome == Indeterminate || r.info.Outcome == TemporarilyUnavailable) && r.validity != OwnershipUnknown {
		return fmt.Errorf("uncertain ownership must be unknown")
	}
	return nil
}
