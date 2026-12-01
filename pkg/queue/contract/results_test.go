package contract_test

import (
	c "github.com/Sagadark666/go_shared_module/pkg/queue/contract"
	"testing"
	"time"
)

func info(k c.OutcomeKind) c.OutcomeInfo {
	return c.OutcomeInfo{Outcome: k, Integrity: c.IntegrityNoKnownViolation}
}
func TestResultsFailClosedAndSeparateHistory(t *testing.T) {
	for name, e := range map[string]error{"outcome": (c.OutcomeInfo{}).Validate(), "submit": (c.SubmitResult{}).Validate(), "reserve": (c.ReserveResult{}).Validate(), "auth": (c.AuthorizationResult{}).Validate(), "disposition": (c.DispositionResult{}).Validate(), "ownership": (c.OwnershipResult{}).Validate(), "delivery": (c.Delivery{}).Validate(), "authorized": (c.AuthorizedDelivery{}).Validate()} {
		if e == nil {
			t.Errorf("zero %s accepted", name)
		}
	}
	d, a := delivery(t)
	r := d.Reference()
	ah, _ := c.AuthorizationEvidence(r, c.ConfirmedCommitted)
	if _, e := c.NewAuthorizationResult(info(c.ConfirmedSuccess), r, c.Some(a), c.Some(ah), c.None[c.RecoveryTransferEvidence]()); e != nil {
		t.Fatal(e)
	}
	for _, k := range []c.OutcomeKind{c.ConfirmedRejection, c.OwnershipLost, c.TemporarilyUnavailable, c.Indeterminate} {
		if _, e := c.NewAuthorizationResult(info(k), r, c.Some(a), c.None[c.TransitionEvidence](), c.None[c.RecoveryTransferEvidence]()); e == nil {
			t.Errorf("%v exposed executable authority", k)
		}
	}
	lost, e := c.NewAuthorizationResult(info(c.OwnershipLost), r, c.None[c.AuthorizedDelivery](), c.Some(ah), c.None[c.RecoveryTransferEvidence]())
	if e != nil || lost.Authorized().Present() {
		t.Fatalf("historical committed/lost %v", e)
	}
	bad, _ := c.AuthorizationEvidence(r, c.ConfirmedNotCommitted)
	if _, e := c.NewAuthorizationResult(info(c.ConfirmedSuccess), r, c.Some(a), c.Some(bad), c.None[c.RecoveryTransferEvidence]()); e == nil {
		t.Fatal("contradictory history")
	}
	r2, _ := c.NewDeliveryRef(binding(), "other", "other-token")
	h2, _ := c.AuthorizationEvidence(r2, c.ConfirmedCommitted)
	if _, e := c.NewAuthorizationResult(info(c.ConfirmedSuccess), r, c.Some(a), c.Some(h2), c.None[c.RecoveryTransferEvidence]()); e == nil {
		t.Fatal("different operation reference accepted")
	}
	for _, commit := range []c.CommitStatus{c.ConfirmedCommitted, c.ConfirmedNotCommitted, c.CommitUnknown} {
		h, _ := c.SubmissionEvidence(mustSubmission(t), commit)
		for _, k := range []c.OutcomeKind{c.ConfirmedSuccess, c.ConfirmedRejection, c.OwnershipLost, c.TemporarilyUnavailable, c.Indeterminate} {
			_, e := c.NewSubmitResult(info(k), mustSubmission(t), c.None[c.StateObservation](), c.Some(h))
			bad := k == c.ConfirmedSuccess && commit == c.ConfirmedNotCommitted || (k == c.ConfirmedRejection || k == c.TemporarilyUnavailable) && commit == c.ConfirmedCommitted
			if (e != nil) != bad {
				t.Errorf("commit %v outcome %v: %v", commit, k, e)
			}
		}
	}
}
func mustSubmission(t *testing.T) c.SubmissionReference {
	t.Helper()
	r, e := c.NewSubmissionReference(binding(), "job", attempt)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func TestReservationAndDispositionEvidence(t *testing.T) {
	d, _ := delivery(t)
	h, _ := c.ReservationEvidence(binding(), attempt, c.ConfirmedCommitted)
	if _, e := c.NewReserveResult(info(c.ConfirmedSuccess), binding(), attempt, c.ReserveReserved, c.Some(d), c.Some(h), c.None[c.RecoveryTransferEvidence]()); e != nil {
		t.Fatal(e)
	}
	if _, e := c.NewReserveResult(info(c.ConfirmedSuccess), binding(), attempt, c.ReserveEmpty, c.None[c.Delivery](), c.None[c.TransitionEvidence](), c.None[c.RecoveryTransferEvidence]()); e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		k   c.OutcomeKind
		s   c.ReserveStatus
		has bool
	}{{c.ConfirmedSuccess, c.ReserveEmpty, true}, {c.ConfirmedSuccess, c.ReserveReserved, false}, {c.Indeterminate, c.ReserveReserved, true}, {c.ConfirmedRejection, c.ReserveEmpty, false}} {
		v := c.None[c.Delivery]()
		if tc.has {
			v = c.Some(d)
		}
		if _, e := c.NewReserveResult(info(tc.k), binding(), attempt, tc.s, v, c.None[c.TransitionEvidence](), c.None[c.RecoveryTransferEvidence]()); e == nil {
			t.Errorf("malformed reservation accepted %+v", tc)
		}
	}
	ref := c.DispositionReference{Delivery: d.Reference(), Kind: c.Retry}
	hist, _ := c.DispositionEvidence(ref, c.ConfirmedCommitted)
	state := c.StateObservation{State: c.DeadLettered, Counters: c.Some(c.Counters{D: 5, E: 5, F: 3}), Reason: c.Some(c.FailureBudgetExhausted)}
	if _, e := c.NewDispositionResult(info(c.ConfirmedSuccess), ref, c.Some(state), c.Some(hist)); e != nil {
		t.Fatal(e)
	} // Retry's actual result can be terminal.
	ref.Kind = c.Fail
	if _, e := c.NewDispositionResult(info(c.ConfirmedSuccess), ref, c.Some(state), c.Some(hist)); e == nil {
		t.Fatal("different terminal actions equated")
	}
	ref.Kind = c.Retry
	state.State = c.Delayed
	state.Reason = c.None[c.TerminalReason]()
	if _, e := c.NewDispositionResult(info(c.ConfirmedSuccess), ref, c.Some(state), c.Some(hist)); e == nil {
		t.Fatal("missing eligibility")
	}
	state.EligibleAt = c.Some(time.Date(2026, 11, 26, 0, 0, 1, 0, time.UTC))
	if _, e := c.NewDispositionResult(info(c.ConfirmedSuccess), ref, c.Some(state), c.Some(hist)); e != nil {
		t.Fatal(e)
	}
}
func TestOwnershipAndRecoveryTransfer(t *testing.T) {
	d, a := delivery(t)
	r := d.Reference()
	if _, e := c.NewOwnershipResult(info(c.ConfirmedSuccess), r, c.OwnershipValid, c.Some(d.Ownership())); e != nil {
		t.Fatal(e)
	}
	if _, e := c.NewOwnershipResult(info(c.Indeterminate), r, c.OwnershipValid, c.Some(d.Ownership())); e == nil {
		t.Fatal("uncertain ownership valid")
	}
	if _, e := c.NewOwnershipResult(info(c.OwnershipLost), r, c.OwnershipUnknown, c.None[c.OwnershipObservation]()); e == nil {
		t.Fatal("loss without invalidation")
	}
	h, _ := c.ReservationEvidence(binding(), attempt, c.CommitUnknown)
	for i := 0; i < 5; i++ {
		flags := []bool{true, true, true, true, true}
		flags[i] = false
		if _, e := c.NewRecoveryTransferEvidence(h, flags[0], flags[1], flags[2], flags[3], flags[4]); e == nil {
			t.Errorf("missing transfer proof %d", i)
		}
	}
	tr, e := c.NewRecoveryTransferEvidence(h, true, true, true, true, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e := c.NewReserveResult(info(c.Indeterminate), binding(), attempt, c.ReserveNotApplicable, c.None[c.Delivery](), c.Some(h), c.Some(tr)); e != nil {
		t.Fatal(e)
	}
	ev, _ := c.AuthorizationEvidence(r, c.ConfirmedNotCommitted)
	if _, e := c.NewAuthorizedDelivery(d, a.Delivery().Counters(), d.Ownership(), ev); e == nil {
		t.Fatal("noncommit authorization accepted")
	}
	for _, e := range []c.InterruptionEvidence{{Invocation: c.NeverInvoked, Cause: c.Shutdown}, {Invocation: c.InvokedReturned, Cause: c.Shutdown}, {Invocation: c.InvocationInvalid, Cause: c.Shutdown, Stopped: true}} {
		if e.Validate() == nil {
			t.Fatal("insufficient stopped evidence")
		}
	}
}
func TestCapabilitiesAndMaintenanceSnapshots(t *testing.T) {
	decl := c.CapabilityDeclaration{ProviderID: "redis", Kind: c.AdapterProvider, AdapterID: "redis", PBCRevision: "1", OwnershipProfile: c.FixedLeaseV1, OwnershipQualified: true, Capabilities: []c.CapabilitySupport{{ID: c.CallerSuppliedIdentity, Implemented: true, Qualified: true, Enabled: true}}, Requirements: []string{"isolated"}}
	p, e := c.NewCapabilityProfile(decl)
	if e != nil {
		t.Fatal(e)
	}
	decl.Capabilities[0].Enabled = false
	copy := p.Declaration()
	copy.Capabilities[0].Enabled = false
	copy.Requirements[0] = "changed"
	if !p.Supports(c.CallerSuppliedIdentity) || p.Declaration().Requirements[0] != "isolated" {
		t.Fatal("capability alias")
	}
	if e := c.RequireCapabilities([]c.CapabilityID{c.CallerSuppliedIdentity}, p); e != nil {
		t.Fatal(e)
	}
	if c.RequireCapabilities([]c.CapabilityID{c.OwnershipRenewal}, p) == nil {
		t.Fatal("unsupported optional feature")
	}
	for _, cap := range []c.CapabilitySupport{{ID: "mandatory.fencing", Implemented: true, Qualified: true, Enabled: true}, {ID: c.CallerSuppliedIdentity, Enabled: true}, {ID: c.CallerSuppliedIdentity, Qualified: true}} {
		copy := p.Declaration()
		copy.Capabilities = []c.CapabilitySupport{cap}
		if _, e := c.NewCapabilityProfile(copy); e == nil {
			t.Fatal("bad capability declaration")
		}
	}
	cursor := []byte("opaque")
	continuation, e := c.NewContinuation(binding(), c.MoreKnown, cursor)
	if e != nil {
		t.Fatal(e)
	}
	cursor[0] = 'x'
	copyCursor := continuation.Cursor()
	copyCursor[0] = 'y'
	if string(continuation.Cursor()) != "opaque" {
		t.Fatal("cursor alias")
	}
	other := binding()
	other.Name = "other"
	if continuation.Validate(other) == nil {
		t.Fatal("cross scope cursor")
	}
	if (c.MaintenanceRequest{}).Validate(binding()) == nil {
		t.Fatal("unbounded allowance")
	}
	m := c.MaintenanceResult{Recovery: c.RecoveryProgress{ActivityProgress: c.ActivityProgress{Examined: 2, Changed: 1, Uncertain: 1}, Restored: 1}, Continuation: continuation, Completeness: c.ObservationPartial}
	if e := m.Validate(binding()); e != nil {
		t.Fatal(e)
	}
	m.Recovery.Terminalized = 1
	if m.Validate(binding()) == nil {
		t.Fatal("speculative progress")
	}
	if (c.HealthReport{}).Ready() {
		t.Fatal("unknown health ready")
	}
}

func TestAuthorizationReconstructionAndGuardedRequests(t *testing.T) {
	d, a := delivery(t)
	restored, e := c.NewConfirmedAuthorizedDelivery(d.Job(), d.Reference(), d.Ownership(), a.Delivery().Counters(), d.AttemptID(), 1024, a.Evidence())
	if e != nil || restored.Validate() != nil {
		t.Fatal("cannot reconstruct confirmed durable authorization", e)
	}
	committed, e := c.AuthorizationEvidence(d.Reference(), c.ConfirmedCommitted)
	if e != nil {
		t.Fatal(e)
	}
	unknown, e := c.NewOwnershipObservation(d.Reference(), c.FixedLeaseV1, c.OwnershipUnknown, c.None[c.LeaseObservation]())
	if e != nil {
		t.Fatal(e)
	}
	if _, e := c.NewConfirmedAuthorizedDelivery(d.Job(), d.Reference(), unknown, a.Delivery().Counters(), d.AttemptID(), 1024, committed); e == nil {
		t.Fatal("history used as current authority")
	}
	for _, tc := range []struct {
		name string
		err  error
		ok   bool
	}{
		{"ack", (c.AckRequest{AuthorizedDelivery: a}).Validate(), true},
		{"retry", (c.RetryRequest{AuthorizedDelivery: a, Failure: c.ClassifiedFailure{Origin: c.OrdinaryError, Class: c.Retryable}, Delay: 5 * time.Second}).Validate(), true},
		{"fail", (c.FailRequest{AuthorizedDelivery: a, Failure: c.ClassifiedFailure{Origin: c.ExplicitPermanent, Class: c.Permanent}}).Validate(), true},
		{"reject", (c.RejectDeliveryRequest{Delivery: d, Reason: c.UnknownJobType}).Validate(), true},
		{"release", (c.ReleaseRequest{Delivery: d}).Validate(), true},
		{"interrupt", (c.InterruptRequest{AuthorizedDelivery: a, Evidence: c.InterruptionEvidence{Invocation: c.InvokedReturned, Stopped: true, Cause: c.Shutdown}}).Validate(), true},
		{"release authorized", (c.ReleaseRequest{Delivery: a.Delivery()}).Validate(), false},
		{"reject authorized", (c.RejectDeliveryRequest{Delivery: a.Delivery(), Reason: c.InvalidPayload}).Validate(), false},
		{"retry permanent", (c.RetryRequest{AuthorizedDelivery: a, Failure: c.ClassifiedFailure{Origin: c.ExplicitPermanent, Class: c.Permanent}, Delay: time.Second}).Validate(), false},
		{"fail retryable", (c.FailRequest{AuthorizedDelivery: a, Failure: c.ClassifiedFailure{Origin: c.OrdinaryError, Class: c.Retryable}}).Validate(), false},
		{"interrupt active", (c.InterruptRequest{AuthorizedDelivery: a, Evidence: c.InterruptionEvidence{Cause: c.Shutdown}}).Validate(), false},
	} {
		if (tc.err == nil) != tc.ok {
			t.Errorf("%s %v", tc.name, tc.err)
		}
	}
}
