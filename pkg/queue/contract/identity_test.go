package contract_test

import (
	"bytes"
	c "github.com/Sagadark666/go_shared_module/pkg/queue/contract"
	"github.com/Sagadark666/go_shared_module/pkg/queue/policy"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

const attempt = "00000000-0000-4000-8000-000000000001"

func binding() c.Binding {
	return c.Binding{Namespace: c.Namespace{Application: "app", Environment: "test", Protocol: "v1"}, Name: "tasks"}
}
func job(t *testing.T) c.Job {
	t.Helper()
	p, e := policy.Resolve(policy.Overrides{Execution: policy.ExecutionOverrides{Timeout: policy.Set(time.Minute)}, Ownership: policy.OwnershipOverrides{Duration: policy.Set(90 * time.Second)}})
	if e != nil {
		t.Fatal(e)
	}
	return c.Job{Envelope: c.Envelope{ID: "job", Type: "email", EnvelopeVersion: 1, CreatedAt: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC), PayloadFormat: "json", Payload: []byte(`{}`), Metadata: map[string]string{"key": "original"}}, EffectivePolicy: p}
}
func delivery(t *testing.T) (c.Delivery, c.AuthorizedDelivery) {
	t.Helper()
	j := job(t)
	r, e := c.NewDeliveryRef(binding(), j.Envelope.ID, c.OwnershipToken("opaque\x00\xff"))
	if e != nil {
		t.Fatal(e)
	}
	o, e := c.NewOwnershipObservation(r, c.FixedLeaseV1, c.OwnershipValid, c.Some(c.LeaseObservation{BackendObservedAt: j.Envelope.CreatedAt, ExpiresAt: j.Envelope.CreatedAt.Add(90 * time.Second)}))
	if e != nil {
		t.Fatal(e)
	}
	d, e := c.NewDelivery(j, r, o, c.Counters{D: 1}, attempt, 1024)
	if e != nil {
		t.Fatal(e)
	}
	h, e := c.AuthorizationEvidence(r, c.ConfirmedCommitted)
	if e != nil {
		t.Fatal(e)
	}
	a, e := c.NewAuthorizedDelivery(d, c.Counters{D: 1, E: 1}, o, h)
	if e != nil {
		t.Fatal(e)
	}
	return d, a
}
func TestIdentifierAndEnvelopeBoundaries(t *testing.T) {
	for _, tc := range []struct {
		s   string
		max int
		ok  bool
	}{{"a", 1, true}, {strings.Repeat("A", 128), 128, true}, {strings.Repeat("a", 129), 128, false}, {"a._-0", 128, true}, {"", 128, false}, {" a", 128, false}, {"a/", 128, false}, {"é", 128, false}, {"a\n", 128, false}} {
		if e := c.ValidateIdentifier(tc.s, tc.max); (e == nil) != tc.ok {
			t.Errorf("identifier %q: %v", tc.s, e)
		}
	}
	for _, tc := range []struct {
		name string
		edit func(*c.Envelope)
		ok   bool
	}{
		{"minimum", func(e *c.Envelope) { e.Payload = nil }, true},
		{"id boundary", func(e *c.Envelope) { e.ID = c.JobID(strings.Repeat("a", 128)) }, true}, {"id too long", func(e *c.Envelope) { e.ID = c.JobID(strings.Repeat("a", 129)) }, false},
		{"type boundary", func(e *c.Envelope) { e.Type = c.JobType(strings.Repeat("a", 128)) }, true}, {"type too long", func(e *c.Envelope) { e.Type = c.JobType(strings.Repeat("a", 129)) }, false},
		{"format boundary", func(e *c.Envelope) { e.PayloadFormat = strings.Repeat("x", 64) }, true}, {"format empty", func(e *c.Envelope) { e.PayloadFormat = "" }, false}, {"format too long", func(e *c.Envelope) { e.PayloadFormat = strings.Repeat("x", 65) }, false},
		{"schema boundary", func(e *c.Envelope) { e.PayloadSchemaVersion = strings.Repeat("x", 64) }, true}, {"schema too long", func(e *c.Envelope) { e.PayloadSchemaVersion = strings.Repeat("x", 65) }, false}, {"nonascii", func(e *c.Envelope) { e.PayloadFormat = "é" }, false},
		{"correlation bytes", func(e *c.Envelope) { e.CorrelationID = strings.Repeat("é", 64) }, true}, {"correlation too long", func(e *c.Envelope) { e.CorrelationID = strings.Repeat("é", 65) }, false},
		{"business bytes", func(e *c.Envelope) { e.BusinessReference = strings.Repeat("é", 128) }, true}, {"business too long", func(e *c.Envelope) { e.BusinessReference = strings.Repeat("é", 129) }, false}, {"invalid utf8", func(e *c.Envelope) { e.CorrelationID = "\xff" }, false},
		{"version zero", func(e *c.Envelope) { e.EnvelopeVersion = 0 }, false}, {"version unknown", func(e *c.Envelope) { e.EnvelopeVersion = 2 }, false}, {"zero time", func(e *c.Envelope) { e.CreatedAt = time.Time{} }, false}, {"nonutc", func(e *c.Envelope) { e.CreatedAt = e.CreatedAt.In(time.FixedZone("other", 3600)) }, false},
		{"metadata key", func(e *c.Envelope) { e.Metadata = map[string]string{strings.Repeat("x", 64): strings.Repeat("x", 512)} }, true}, {"metadata key too long", func(e *c.Envelope) { e.Metadata = map[string]string{strings.Repeat("x", 65): ""} }, false}, {"metadata value too long", func(e *c.Envelope) { e.Metadata = map[string]string{"x": strings.Repeat("x", 513)} }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := job(t).Envelope
			tc.edit(&e)
			if err := e.Validate(1024); (err == nil) != tc.ok {
				t.Fatalf("valid=%v: %v", tc.ok, err)
			}
		})
	}
	e := job(t).Envelope
	e.Metadata = map[string]string{}
	for i := 0; i < 16; i++ {
		e.Metadata[string(rune('a'+i))] = strings.Repeat("x", 255)
	}
	if err := e.Validate(1024); err != nil {
		t.Fatal(err)
	} // 4096 exactly
	e.Metadata["a"] += "x"
	if e.Validate(1024) == nil {
		t.Fatal("aggregate overflow accepted")
	}
	e.Metadata["q"] = ""
	if e.Validate(1024) == nil {
		t.Fatal("17 entries accepted")
	}
	for _, n := range []int{0, 1, 64, 65} {
		b := binding()
		b.Name = c.QueueName(strings.Repeat("a", n))
		if (b.Validate() == nil) != (n >= 1 && n <= 64) {
			t.Errorf("queue length %d", n)
		}
	}
	if job(t).Envelope.Validate(0) == nil || job(t).Envelope.Validate(1) == nil {
		t.Fatal("payload admission bound ignored")
	}
}
func TestUUIDAndAttemptIdentity(t *testing.T) {
	s, e := c.UUIDv4(bytes.NewReader(make([]byte, 16)))
	if e != nil || s != "00000000-0000-4000-8000-000000000000" {
		t.Fatalf("uuid %q %v", s, e)
	}
	if _, e = c.UUIDv4(bytes.NewReader(nil)); e == nil {
		t.Fatal("entropy error ignored")
	}
	for _, s := range []string{attempt, strings.ToUpper(attempt), "00000000-0000-5000-8000-000000000001", "00000000-0000-4000-7000-000000000001", "bad"} {
		want := s == attempt
		if (c.ValidateUUID(s) == nil) != want {
			t.Errorf("uuid %q", s)
		}
	}
	for _, n := range []int{0, 1, 128, 129} {
		r := c.ReserveRequest{AttemptID: attempt, ConsumerID: c.ConsumerID(strings.Repeat("x", n))}
		if (r.Validate() == nil) != (n >= 1 && n <= 128) {
			t.Errorf("consumer %d", n)
		}
	}
}
func TestPreparedAndDeliverySnapshots(t *testing.T) {
	j := job(t)
	p, e := c.NewPreparedSubmission(binding(), j, attempt, 1024)
	if e != nil {
		t.Fatal(e)
	}
	j.Envelope.Payload[0] = 'x'
	j.Envelope.Metadata["key"] = "mutated"
	copy := p.Job()
	copy.Envelope.Payload[0] = 'y'
	copy.Envelope.Metadata["key"] = "again"
	if string(p.Job().Envelope.Payload) != "{}" || p.Job().Envelope.Metadata["key"] != "original" {
		t.Fatal("mutable prepared aliases")
	}
	other := binding()
	other.Name = "other"
	if p.Validate(other) == nil {
		t.Fatal("cross binding accepted")
	}
	d, a := delivery(t)
	copy = d.Job()
	copy.Envelope.Payload[0] = 'x'
	h := a.Delivery().Job().HandlerJob()
	h.Payload[0] = 'y'
	h.Metadata["key"] = "changed"
	if string(d.Job().Envelope.Payload) != "{}" || a.Delivery().Job().Envelope.Metadata["key"] != "original" {
		t.Fatal("delivery/handler aliases")
	}
	for _, n := range []int{0, 1, 256, 257} {
		_, e := c.NewDeliveryRef(binding(), "job", c.OwnershipToken(strings.Repeat("\xff", n)))
		if (e == nil) != (n >= 1 && n <= 256) {
			t.Errorf("opaque token %d: %v", n, e)
		}
	}
}
func TestDiagnosticBoundsAndSanitization(t *testing.T) {
	d, e := c.NewDiagnostic("FAILED", "Bearer token-value\npassword=secret-value "+strings.Repeat("é", 400), "", strings.Repeat("x", 128))
	if e != nil {
		t.Fatal(e)
	}
	if len(d.Message) > 512 || !utf8.ValidString(d.Message) || strings.Contains(d.Message, "token-value") || strings.Contains(d.Message, "secret-value") || strings.Contains(d.Message, "\n") {
		t.Fatalf("unsafe diagnostic %q", d.Message)
	}
	d.Message = strings.Repeat("x", 513)
	if d.Validate() == nil {
		t.Fatal("oversize diagnostic")
	}
	d.Message = "ok"
	d.Reason = "invented"
	if d.Validate() == nil {
		t.Fatal("unknown reason")
	}
	d.Reason = ""
	d.Reference = strings.Repeat("x", 129)
	if d.Validate() == nil {
		t.Fatal("reference bound")
	}
	if c.Conditions(c.Condition(99)).Validate() == nil {
		t.Fatal("unknown condition disappeared")
	}
}

func TestExplicitPayloadBoundaryAndAttemptConstruction(t *testing.T) {
	e := job(t).Envelope
	e.Payload = make([]byte, 1024)
	if err := e.Validate(1024); err != nil {
		t.Fatal(err)
	}
	e.Payload = append(e.Payload, 0)
	if e.Validate(1024) == nil {
		t.Fatal("payload bound exceeded")
	}
	a, err := c.NewReservationAttemptID(bytes.NewReader(make([]byte, 16)))
	if err != nil || c.ValidateUUID(string(a)) != nil {
		t.Fatal(a, err)
	}
	if c.ValidateUUID("AAAAAAAA-AAAA-4AAA-8AAA-AAAAAAAAAAAA") == nil {
		t.Fatal("generated canonical UUID accepted uppercase")
	}
}
