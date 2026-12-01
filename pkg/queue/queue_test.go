package queue_test

import (
	"context"
	"errors"
	"fmt"
	q "github.com/Sagadark666/go_shared_module/pkg/queue"
	c "github.com/Sagadark666/go_shared_module/pkg/queue/contract"
	p "github.com/Sagadark666/go_shared_module/pkg/queue/policy"
	"sync"
	"testing"
	"time"
)

type admission struct {
	submit, reconcile int
	reference         c.SubmissionReference
	malformed         bool
}

func (a *admission) Submit(_ context.Context, s c.PreparedSubmission) c.SubmitResult {
	a.submit++
	a.reference = s.Reference()
	if a.malformed {
		return c.SubmitResult{}
	}
	h, _ := c.SubmissionEvidence(s.Reference(), c.ConfirmedCommitted)
	r, _ := c.NewSubmitResult(c.OutcomeInfo{Outcome: c.ConfirmedSuccess, Integrity: c.IntegrityNoKnownViolation}, s.Reference(), c.None[c.StateObservation](), c.Some(h))
	return r
}
func (a *admission) ReconcileSubmission(_ context.Context, r c.SubmissionReference) c.SubmitResult {
	a.reconcile++
	a.reference = r
	h, _ := c.SubmissionEvidence(r, c.ConfirmedCommitted)
	result, _ := c.NewSubmitResult(c.OutcomeInfo{Outcome: c.ConfirmedSuccess, Integrity: c.IntegrityNoKnownViolation}, r, c.None[c.StateObservation](), c.Some(h))
	return result
}
func config(t *testing.T, a *admission) q.Config {
	t.Helper()
	cap, e := c.NewCapabilityProfile(c.CapabilityDeclaration{ProviderID: "test", Kind: c.AdapterProvider, AdapterID: "test", PBCRevision: "1", OwnershipProfile: c.FixedLeaseV1, OwnershipQualified: true})
	if e != nil {
		t.Fatal(e)
	}
	return q.Config{Binding: c.Binding{Namespace: c.Namespace{Application: "app", Environment: "test", Protocol: "v1"}, Name: "jobs"}, Admission: a, Capabilities: cap, PayloadLimit: 1024, Application: p.Overrides{Execution: p.ExecutionOverrides{Timeout: p.Set(time.Minute)}, Ownership: p.OwnershipOverrides{Duration: p.Set(90 * time.Second)}}}
}
func request() c.SubmissionRequest {
	return c.SubmissionRequest{Type: "email", PayloadFormat: "json", Payload: []byte("original"), Metadata: map[string]string{"key": "original"}}
}
func TestPreparationAndOriginalOperationDelegation(t *testing.T) {
	a := &admission{}
	cfg := config(t, a)
	n := 0
	cfg.Identity = func() (string, error) { n++; return fmt.Sprintf("00000000-0000-4000-8000-%012d", n), nil }
	now := time.Now()
	cfg.Clock = func() time.Time { return now }
	cfg.JobTypes = map[c.JobType]p.Overrides{"email": {Budgets: p.BudgetOverrides{PermittedReleases: p.Set(uint64(0))}}}
	producer, e := q.New(cfg)
	if e != nil {
		t.Fatal(e)
	}
	delete(cfg.JobTypes, "email")
	r := request()
	prepared, e := producer.Prepare(r)
	if e != nil {
		t.Fatal(e)
	}
	if n != 2 || a.submit != 0 || prepared.Reference().JobID == c.JobID(prepared.Reference().AttemptID) || prepared.Job().EffectivePolicy.Budgets.PermittedReleases != 0 || !prepared.Job().Envelope.CreatedAt.Equal(now) {
		t.Fatal("preparation changed original contracts")
	}
	r.Payload[0] = 'x'
	r.Metadata["key"] = "mutated"
	j := prepared.Job()
	j.Envelope.Payload[0] = 'y'
	if string(prepared.Job().Envelope.Payload) != "original" || prepared.Job().Envelope.Metadata["key"] != "original" {
		t.Fatal("request aliases")
	}
	result := producer.Submit(context.Background(), prepared)
	if result.Validate() != nil || result.Info().Outcome != c.ConfirmedSuccess || a.submit != 1 {
		t.Fatal("submit delegation")
	}
	result = producer.ReconcileSubmission(context.Background(), prepared.Reference())
	if result.Validate() != nil || a.reconcile != 1 || a.reference != prepared.Reference() || n != 2 {
		t.Fatal("reconciliation regenerated identity")
	}
	a.malformed = true
	result = producer.Submit(context.Background(), prepared)
	if result.Info().Outcome != c.Indeterminate || result.Info().Integrity != c.IntegrityViolated || a.submit != 2 {
		t.Fatal("malformed adapter result became success/noncommit")
	}
	other := cfg
	other.Binding.Name = "other"
	p2, e := q.New(other)
	if e != nil {
		t.Fatal(e)
	}
	result = p2.Submit(context.Background(), prepared)
	if result.Info().Outcome != c.ConfirmedRejection || a.submit != 2 {
		t.Fatal("cross binding storage call")
	}
	result = p2.ReconcileSubmission(context.Background(), prepared.Reference())
	if result.Info().Outcome != c.Indeterminate || a.reconcile != 1 {
		t.Fatal("cross binding reconcile fabricated noncommit")
	}
}
func TestCallerIdentityAndPreparationFailures(t *testing.T) {
	a := &admission{}
	cfg := config(t, a)
	producer, e := q.New(cfg)
	if e != nil {
		t.Fatal(e)
	}
	r := request()
	r.ID = "EXACT.Case"
	if _, e := producer.Prepare(r); e == nil {
		t.Fatal("unsupported caller identity")
	}
	cfg.AllowCallerIdentity = true
	if _, e := q.New(cfg); e == nil {
		t.Fatal("capability silently downgraded")
	}
	declaration := cfg.Capabilities.Declaration()
	declaration.Capabilities = []c.CapabilitySupport{{ID: c.CallerSuppliedIdentity, Implemented: true, Qualified: true, Enabled: true}}
	cfg.Capabilities, e = c.NewCapabilityProfile(declaration)
	if e != nil {
		t.Fatal(e)
	}
	producer, e = q.New(cfg)
	if e != nil {
		t.Fatal(e)
	}
	prepared, e := producer.Prepare(r)
	if e != nil || prepared.Reference().JobID != r.ID {
		t.Fatal("caller ID rewritten", e)
	}
	for _, id := range []c.JobID{" leading", "bad/name"} {
		r.ID = id
		if _, e := producer.Prepare(r); e == nil {
			t.Fatal("invalid caller ID")
		}
	}
	cfg.Identity = func() (string, error) { return "", errors.New("entropy unavailable") }
	producer, e = q.New(cfg)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = producer.Prepare(request()); e == nil {
		t.Fatal("identity failure ignored")
	}
	cfg.Identity = func() (string, error) { return "00000000-0000-4000-8000-000000000001", nil }
	producer, e = q.New(cfg)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = producer.Prepare(request()); e == nil {
		t.Fatal("attempt aliases job ID")
	}
	if a.submit != 0 || a.reconcile != 0 {
		t.Fatal("preparation contacted storage")
	}
}
func TestConcurrentPreparationHasIndependentIdentitiesAndSnapshots(t *testing.T) {
	producer, e := q.New(config(t, &admission{}))
	if e != nil {
		t.Fatal(e)
	}
	const count = 64
	out := make(chan c.PreparedSubmission, count)
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, e := producer.Prepare(request())
			if e != nil {
				t.Error(e)
				return
			}
			out <- v
		}()
	}
	wg.Wait()
	close(out)
	seen := map[string]bool{}
	for v := range out {
		for _, id := range []string{string(v.Reference().JobID), string(v.Reference().AttemptID)} {
			if seen[id] {
				t.Fatal("identity reused")
			}
			seen[id] = true
		}
		j := v.Job()
		j.Envelope.Metadata["key"] = "mutated"
		if v.Job().Envelope.Metadata["key"] != "original" {
			t.Fatal("shared snapshot")
		}
	}
	if len(seen) != 2*count {
		t.Fatal("missing preparations")
	}
}

func TestRequiredTimingMayBeResolvedAtJobType(t *testing.T) {
	cfg := config(t, &admission{})
	timing := cfg.Application
	cfg.Application = p.Overrides{}
	cfg.JobTypes = map[c.JobType]p.Overrides{"email": timing}
	producer, e := q.New(cfg)
	if e != nil {
		t.Fatal("valid job-type effective timing rejected", e)
	}
	if _, e := producer.Prepare(request()); e != nil {
		t.Fatal(e)
	}
	r := request()
	r.Type = "unconfigured"
	if _, e := producer.Prepare(r); e == nil {
		t.Fatal("missing effective timing accepted")
	}
}
