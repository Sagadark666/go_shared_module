// Package queue provides local submission preparation and thin admission
// delegation. It owns no storage, worker, maintenance loop or backend resource.
package queue

import (
	"context"
	"fmt"
	c "github.com/Sagadark666/go_shared_module/pkg/queue/contract"
	"github.com/Sagadark666/go_shared_module/pkg/queue/policy"
	"time"
)

type Config struct {
	Binding             c.Binding
	Admission           c.Admission
	Capabilities        c.CapabilityProfile
	PayloadLimit        uint64
	AllowCallerIdentity bool
	Application, Queue  policy.Overrides
	JobTypes            map[c.JobType]policy.Overrides
	// Classifiers declare the exact locally compatible implementations. Preparation
	// validates availability; it does not execute them or serialize executable code.
	Classifiers map[string]policy.Classifier
	Clock       func() time.Time
	Identity    func() (string, error)
}
type Producer struct{ config Config }

var _ c.Producer = (*Producer)(nil)

func New(config Config) (*Producer, error) {
	if e := config.Binding.Validate(); e != nil {
		return nil, e
	}
	if config.Admission == nil || config.PayloadLimit == 0 {
		return nil, fmt.Errorf("admission and explicit payload bound required")
	}
	if e := config.Capabilities.Validate(); e != nil {
		return nil, e
	}
	d := config.Capabilities.Declaration()
	if d.OwnershipProfile != c.FixedLeaseV1 || !d.OwnershipQualified {
		return nil, fmt.Errorf("qualified fixed ownership capability profile required")
	}
	if config.AllowCallerIdentity && !config.Capabilities.Supports(c.CallerSuppliedIdentity) {
		return nil, fmt.Errorf("caller-supplied identity capability unavailable")
	}
	if config.Clock == nil {
		config.Clock = time.Now
	}
	if config.Identity == nil {
		config.Identity = func() (string, error) { return c.UUIDv4(nil) }
	}
	m := make(map[c.JobType]policy.Overrides, len(config.JobTypes))
	for k, v := range config.JobTypes {
		if e := c.ValidateIdentifier(string(k), 128); e != nil {
			return nil, e
		}
		m[k] = v
	}
	config.JobTypes = m
	classifiers := make(map[string]policy.Classifier, len(config.Classifiers))
	for id, fn := range config.Classifiers {
		if e := c.ValidateIdentifier(id, 128); e != nil {
			return nil, e
		}
		classifiers[id] = fn
	}
	config.Classifiers = classifiers
	// A job-type layer may supply the required timing absent from broader
	// layers. Validate each complete effective configuration, not an incomplete parent.
	var p c.PolicySnapshot
	var e error
	if len(m) == 0 {
		p, e = policy.Resolve(config.Application, config.Queue)
		if e != nil {
			return nil, e
		}
		if e = policy.ValidateClassifiers(p, classifiers); e != nil {
			return nil, e
		}
	}
	for _, v := range m {
		p, e = policy.Resolve(config.Application, config.Queue, v)
		if e != nil {
			return nil, e
		}
		if e = policy.ValidateClassifiers(p, classifiers); e != nil {
			return nil, e
		}
	}
	return &Producer{config}, nil
}
func (p *Producer) Prepare(r c.SubmissionRequest) (c.PreparedSubmission, error) {
	cfg := p.config
	id := r.ID
	if id != "" {
		if !cfg.AllowCallerIdentity || !cfg.Capabilities.Supports(c.CallerSuppliedIdentity) {
			return c.PreparedSubmission{}, fmt.Errorf("caller-supplied identity not supported and enabled")
		}
		if e := c.ValidateIdentifier(string(id), 128); e != nil {
			return c.PreparedSubmission{}, e
		}
	} else {
		s, e := cfg.Identity()
		if e != nil {
			return c.PreparedSubmission{}, e
		}
		if e = c.ValidateUUID(s); e != nil {
			return c.PreparedSubmission{}, e
		}
		id = c.JobID(s)
	}
	attempt, e := cfg.Identity()
	if e != nil {
		return c.PreparedSubmission{}, e
	}
	if e = c.ValidateUUID(attempt); e != nil {
		return c.PreparedSubmission{}, e
	}
	if attempt == string(id) {
		return c.PreparedSubmission{}, fmt.Errorf("submission attempt must be independent of job identity")
	}
	snapshot, e := policy.Resolve(cfg.Application, cfg.Queue, cfg.JobTypes[r.Type])
	if e != nil {
		return c.PreparedSubmission{}, e
	}
	if e = policy.ValidateClassifiers(snapshot, cfg.Classifiers); e != nil {
		return c.PreparedSubmission{}, e
	}
	job := c.Job{Envelope: c.Envelope{ID: id, Type: r.Type, CreatedAt: cfg.Clock().UTC(), EnvelopeVersion: 1, PayloadFormat: r.PayloadFormat, PayloadSchemaVersion: r.PayloadSchemaVersion, Payload: r.Payload, CorrelationID: r.CorrelationID, BusinessReference: r.BusinessReference, Metadata: r.Metadata}, EffectivePolicy: snapshot}
	return c.NewPreparedSubmission(cfg.Binding, job, c.SubmissionAttemptID(attempt), cfg.PayloadLimit)
}

// Invalid original references cannot form valid mutation results. They fail
// closed as invalid results without contacting storage. A valid local rejection
// preserves its reference and asserts that this invocation did not submit.
// It does not fabricate historical evidence about earlier use of the reference.
func (p *Producer) Submit(ctx context.Context, s c.PreparedSubmission) c.SubmitResult {
	if e := s.Validate(p.config.Binding); e != nil {
		return p.localRejection(s.Reference())
	}
	r := p.config.Admission.Submit(ctx, s)
	if r.Validate() != nil || r.Reference() != s.Reference() {
		return uncertain(s.Reference())
	}
	return r
}
func (p *Producer) ReconcileSubmission(ctx context.Context, r c.SubmissionReference) c.SubmitResult {
	if r.Validate() != nil || r.Binding() != p.config.Binding {
		return invalidReference(r)
	}
	result := p.config.Admission.ReconcileSubmission(ctx, r)
	if result.Validate() != nil || result.Reference() != r {
		return uncertain(r)
	}
	return result
}
func (p *Producer) localRejection(r c.SubmissionReference) c.SubmitResult {
	if r.Validate() != nil {
		return c.SubmitResult{}
	}
	out, _ := c.NewSubmitResult(c.OutcomeInfo{Outcome: c.ConfirmedRejection, Integrity: c.IntegrityNoKnownViolation, Diagnostic: c.Diagnostic{Code: "INVALID_SUBMISSION", Message: "Submission is invalid for this queue"}}, r, c.None[c.StateObservation](), c.None[c.TransitionEvidence]())
	return out
}
func uncertain(r c.SubmissionReference) c.SubmitResult {
	out, _ := c.NewSubmitResult(c.OutcomeInfo{Outcome: c.Indeterminate, Integrity: c.IntegrityViolated, Diagnostic: c.Diagnostic{Code: "INVALID_ADAPTER_RESULT", Message: "Admission outcome could not be established"}}, r, c.None[c.StateObservation](), c.None[c.TransitionEvidence]())
	return out
}

func invalidReference(r c.SubmissionReference) c.SubmitResult {
	out, _ := c.NewSubmitResult(c.OutcomeInfo{Outcome: c.Indeterminate, Integrity: c.IntegrityUnknown, Diagnostic: c.Diagnostic{Code: "INVALID_REFERENCE", Message: "Original submission cannot be inspected through this queue"}}, r, c.None[c.StateObservation](), c.None[c.TransitionEvidence]())
	return out
}
