package contract

import (
	"fmt"
	"regexp"
)

type CapabilityID string

const (
	CallerSuppliedIdentity  CapabilityID = "identity.caller-supplied.v1"
	ScheduledSubmission     CapabilityID = "submission.scheduled.v1"
	BatchSubmission         CapabilityID = "submission.batch.v1"
	TransactionalSubmission CapabilityID = "submission.transactional.v1"
	ProducerDeduplication   CapabilityID = "submission.deduplication.v1"
	PriorityScheduling      CapabilityID = "scheduling.priority.v1"
	OwnershipRenewal        CapabilityID = "ownership.renewal.v1"
	JobCancellation         CapabilityID = "job.cancellation.v1"
	JobReplay               CapabilityID = "job.replay.v1"
	StrictOrdering          CapabilityID = "ordering.strict.v1"
	QueuePartitioning       CapabilityID = "queue.partitioning.v1"
	DownstreamFencing       CapabilityID = "fencing.downstream.v1"
	SubprocessExecution     CapabilityID = "execution.subprocess.v1"
)

type ProviderKind uint8

const (
	ProviderInvalid ProviderKind = iota
	AdapterProvider
	ExecutionEngineProvider
	CompositionProvider
)

type CapabilitySupport struct {
	ID                              CapabilityID
	Implemented, Qualified, Enabled bool
}
type CapabilityDeclaration struct {
	ProviderID         string
	Kind               ProviderKind
	AdapterID          string
	PBCRevision        string
	OwnershipProfile   OwnershipProfileID
	OwnershipQualified bool
	Capabilities       []CapabilitySupport
	Requirements       []string
}
type CapabilityProfile struct{ declaration CapabilityDeclaration }

var adapterCapability = regexp.MustCompile(`^adapter\.[a-z0-9-]+\.[a-z0-9.-]+\.v[1-9][0-9]*$`)

func knownCapability(id CapabilityID) bool {
	switch id {
	case CallerSuppliedIdentity, ScheduledSubmission, BatchSubmission, TransactionalSubmission, ProducerDeduplication, PriorityScheduling, OwnershipRenewal, JobCancellation, JobReplay, StrictOrdering, QueuePartitioning, DownstreamFencing, SubprocessExecution:
		return true
	}
	return adapterCapability.MatchString(string(id))
}
func cloneDeclaration(d CapabilityDeclaration) CapabilityDeclaration {
	d.Capabilities = append([]CapabilitySupport(nil), d.Capabilities...)
	d.Requirements = append([]string(nil), d.Requirements...)
	return d
}
func NewCapabilityProfile(d CapabilityDeclaration) (CapabilityProfile, error) {
	p := CapabilityProfile{cloneDeclaration(d)}
	if e := p.Validate(); e != nil {
		return CapabilityProfile{}, e
	}
	return p, nil
}
func (p CapabilityProfile) Declaration() CapabilityDeclaration {
	return cloneDeclaration(p.declaration)
}
func (p CapabilityProfile) Supports(id CapabilityID) bool {
	for _, c := range p.declaration.Capabilities {
		if c.ID == id {
			return c.Implemented && c.Qualified && c.Enabled
		}
	}
	return false
}
func (p CapabilityProfile) Validate() error {
	d := p.declaration
	if e := ValidateIdentifier(d.ProviderID, 128); e != nil {
		return e
	}
	if d.Kind < AdapterProvider || d.Kind > CompositionProvider || d.PBCRevision == "" {
		return fmt.Errorf("invalid provider/revision")
	}
	if d.Kind == AdapterProvider && d.AdapterID == "" {
		return fmt.Errorf("adapter identity required")
	}
	if d.OwnershipProfile != "" && (d.OwnershipProfile != FixedLeaseV1 || !d.OwnershipQualified) {
		return fmt.Errorf("unsupported/unqualified ownership profile")
	}
	seen := map[CapabilityID]bool{}
	for _, c := range d.Capabilities {
		if !knownCapability(c.ID) || seen[c.ID] {
			return fmt.Errorf("unknown/duplicate capability")
		}
		seen[c.ID] = true
		if (c.Qualified && !c.Implemented) || (c.Enabled && (!c.Implemented || !c.Qualified)) {
			return fmt.Errorf("unimplemented/unqualified enabled capability")
		}
		if c.ID == SubprocessExecution && d.Kind == AdapterProvider {
			return fmt.Errorf("execution capability belongs to execution engine")
		}
		if c.ID == CallerSuppliedIdentity && d.Kind == ExecutionEngineProvider {
			return fmt.Errorf("identity capability belongs to adapter")
		}
	}
	for _, s := range d.Requirements {
		if e := textBound(s, 512); e != nil {
			return e
		}
	}
	return nil
}

// RequireCapabilities checks initialized, provider-qualified declarations. It
// does not implement features, obtain release evidence or consult a registry.
func RequireCapabilities(required []CapabilityID, providers ...CapabilityProfile) error {
	for _, p := range providers {
		if e := p.Validate(); e != nil {
			return e
		}
	}
	for _, id := range required {
		if !knownCapability(id) {
			return fmt.Errorf("unknown required capability %q", id)
		}
		found := false
		for _, p := range providers {
			found = found || p.Supports(id)
		}
		if !found {
			return fmt.Errorf("required capability %q unavailable", id)
		}
	}
	return nil
}
