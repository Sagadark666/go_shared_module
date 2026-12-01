package contract

import (
	"crypto/rand"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type QueueName string
type JobID string
type JobType string
type SubmissionAttemptID string
type ReservationAttemptID string
type OwnershipToken string
type ConsumerID string

var identifier = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)
var uuid4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func ValidateIdentifier(s string, max int) error {
	if len(s) < 1 || (max > 0 && len(s) > max) || !identifier.MatchString(s) {
		return fmt.Errorf("invalid identifier (maximum %d ASCII bytes)", max)
	}
	return nil
}
func ValidateUUID(s string) error {
	if !uuid4.MatchString(s) {
		return fmt.Errorf("expected canonical lowercase UUID v4")
	}
	return nil
}

// UUIDv4 permits a controlled reader in tests; nil uses crypto/rand.Reader.
func UUIDv4(source io.Reader) (string, error) {
	if source == nil {
		source = rand.Reader
	}
	var b [16]byte
	if _, err := io.ReadFull(source, b[:]); err != nil {
		return "", err
	}
	b[6] = b[6]&15 | 64
	b[8] = b[8]&63 | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}
func NewReservationAttemptID(source io.Reader) (ReservationAttemptID, error) {
	s, e := UUIDv4(source)
	return ReservationAttemptID(s), e
}
func printableASCII(s string, max int, required bool) error {
	if (required && len(s) == 0) || len(s) > max {
		return fmt.Errorf("ASCII field length")
	}
	for _, c := range []byte(s) {
		if c > 127 {
			return fmt.Errorf("invalid ASCII field")
		}
	}
	return nil
}
func textBound(s string, max int) error {
	if !utf8.ValidString(s) || len(s) > max {
		return fmt.Errorf("invalid UTF-8 or field exceeds %d bytes", max)
	}
	return nil
}

type Namespace struct{ Application, Environment, Protocol string }
type Binding struct {
	Namespace Namespace
	Name      QueueName
}

func (b Binding) Validate() error {
	if e := ValidateIdentifier(string(b.Name), 64); e != nil {
		return e
	}
	for _, s := range []string{b.Namespace.Application, b.Namespace.Environment, b.Namespace.Protocol} {
		if e := ValidateIdentifier(s, 0); e != nil {
			return fmt.Errorf("namespace: %w", e)
		}
	}
	return nil
}

type Envelope struct {
	ID                                  JobID
	Type                                JobType
	CreatedAt                           time.Time
	EnvelopeVersion                     uint32
	PayloadFormat, PayloadSchemaVersion string
	Payload                             []byte
	CorrelationID, BusinessReference    string
	Metadata                            map[string]string
}

func (e Envelope) Clone() Envelope {
	e.Payload = append([]byte(nil), e.Payload...)
	if e.Metadata != nil {
		m := make(map[string]string, len(e.Metadata))
		for k, v := range e.Metadata {
			m[k] = v
		}
		e.Metadata = m
	}
	return e
}
func (e Envelope) Validate(payloadLimit uint64) error {
	if err := ValidateIdentifier(string(e.ID), 128); err != nil {
		return fmt.Errorf("job ID: %w", err)
	}
	if err := ValidateIdentifier(string(e.Type), 128); err != nil {
		return fmt.Errorf("job type: %w", err)
	}
	if e.EnvelopeVersion != 1 || e.CreatedAt.IsZero() || e.CreatedAt.Location() != time.UTC {
		return fmt.Errorf("invalid envelope version/UTC creation time")
	}
	if err := printableASCII(e.PayloadFormat, 64, true); err != nil {
		return err
	}
	if err := printableASCII(e.PayloadSchemaVersion, 64, false); err != nil {
		return err
	}
	if payloadLimit == 0 || uint64(len(e.Payload)) > payloadLimit {
		return fmt.Errorf("explicit payload admission bound missing/exceeded")
	}
	if err := textBound(e.CorrelationID, 128); err != nil {
		return err
	}
	if err := textBound(e.BusinessReference, 256); err != nil {
		return err
	}
	if len(e.Metadata) > 16 {
		return fmt.Errorf("too many metadata entries")
	}
	total := 0
	for k, v := range e.Metadata {
		if err := printableASCII(k, 64, true); err != nil {
			return err
		}
		if err := textBound(v, 512); err != nil {
			return err
		}
		total += len(k) + len(v)
	}
	if total > 4096 {
		return fmt.Errorf("metadata aggregate exceeds 4096 bytes")
	}
	return nil
}

type Job struct {
	Envelope        Envelope
	EffectivePolicy PolicySnapshot
}

func (j Job) Clone() Job { j.Envelope = j.Envelope.Clone(); return j }
func (j Job) Validate(limit uint64) error {
	if err := j.Envelope.Validate(limit); err != nil {
		return err
	}
	return j.EffectivePolicy.Validate()
}

type SubmissionRequest struct {
	ID                                  JobID
	Type                                JobType
	PayloadFormat, PayloadSchemaVersion string
	Payload                             []byte
	CorrelationID, BusinessReference    string
	Metadata                            map[string]string
}
type SubmissionReference struct {
	JobID     JobID
	AttemptID SubmissionAttemptID
	binding   Binding
}

func NewSubmissionReference(b Binding, id JobID, a SubmissionAttemptID) (SubmissionReference, error) {
	v := SubmissionReference{id, a, b}
	return v, v.Validate()
}
func (r SubmissionReference) Binding() Binding { return r.binding }
func (r SubmissionReference) Validate() error {
	if e := r.binding.Validate(); e != nil {
		return e
	}
	if e := ValidateIdentifier(string(r.JobID), 128); e != nil {
		return e
	}
	return ValidateUUID(string(r.AttemptID))
}

type PreparedSubmission struct {
	job          Job
	reference    SubmissionReference
	payloadLimit uint64
}

func NewPreparedSubmission(b Binding, j Job, a SubmissionAttemptID, limit uint64) (PreparedSubmission, error) {
	r, e := NewSubmissionReference(b, j.Envelope.ID, a)
	if e != nil {
		return PreparedSubmission{}, e
	}
	p := PreparedSubmission{j.Clone(), r, limit}
	if e = p.Validate(b); e != nil {
		return PreparedSubmission{}, e
	}
	return p, nil
}
func (p PreparedSubmission) Job() Job                       { return p.job.Clone() }
func (p PreparedSubmission) Reference() SubmissionReference { return p.reference }
func (p PreparedSubmission) Validate(b Binding) error {
	if e := p.reference.Validate(); e != nil {
		return e
	}
	if b != p.reference.binding || p.job.Envelope.ID != p.reference.JobID {
		return fmt.Errorf("submission binding/reference mismatch")
	}
	return p.job.Validate(p.payloadLimit)
}

type TerminalReason string

const (
	ExecutionBudgetExhausted        TerminalReason = "EXECUTION_BUDGET_EXHAUSTED"
	FailureBudgetExhausted          TerminalReason = "FAILURE_BUDGET_EXHAUSTED"
	RecoveryBudgetExhausted         TerminalReason = "RECOVERY_BUDGET_EXHAUSTED"
	VoluntaryReleaseBudgetExhausted TerminalReason = "VOLUNTARY_RELEASE_BUDGET_EXHAUSTED"
	PermanentFailure                TerminalReason = "PERMANENT_FAILURE"
	HandlerPanic                    TerminalReason = "HANDLER_PANIC"
	ExecutionTimeoutReason          TerminalReason = "EXECUTION_TIMEOUT"
	InvalidPayload                  TerminalReason = "INVALID_PAYLOAD"
	UnknownJobType                  TerminalReason = "UNKNOWN_JOB_TYPE"
)

func ValidReason(s string) bool {
	switch TerminalReason(s) {
	case ExecutionBudgetExhausted, FailureBudgetExhausted, RecoveryBudgetExhausted, VoluntaryReleaseBudgetExhausted, PermanentFailure, HandlerPanic, ExecutionTimeoutReason, InvalidPayload, UnknownJobType:
		return true
	}
	return false
}

type Diagnostic struct{ Code, Message, Reason, Reference string }

var secrets = regexp.MustCompile(`(?i)(bearer\s+\S+|(?:password|token|secret|authorization|cookie)\s*[:=]\s*\S+)`)

// SanitizeMessage provides bounded log hygiene, not a secret-detection guarantee.
// Callers must supply safe summaries, never raw payloads, credentials or stacks.
func SanitizeMessage(s string) string {
	s = strings.ToValidUTF8(s, "�")
	s = secrets.ReplaceAllString(s, "[REDACTED]")
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	for len(s) > 512 {
		_, n := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-n]
	}
	return s
}
func NewDiagnostic(code, safeSummary, reason, reference string) (Diagnostic, error) {
	d := Diagnostic{code, SanitizeMessage(safeSummary), reason, reference}
	return d, d.Validate()
}
func (d Diagnostic) Validate() error {
	if d == (Diagnostic{}) {
		return nil
	}
	if e := ValidateIdentifier(d.Code, 128); e != nil {
		return fmt.Errorf("diagnostic code: %w", e)
	}
	if e := textBound(d.Message, 512); e != nil {
		return e
	}
	for _, r := range d.Message {
		if unicode.IsControl(r) {
			return fmt.Errorf("unsanitized diagnostic")
		}
	}
	if d.Reason != "" && !ValidReason(d.Reason) {
		return fmt.Errorf("unknown diagnostic reason")
	}
	return textBound(d.Reference, 128)
}
