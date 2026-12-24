package testtracing

import (
	"slices"
	"sync"

	"github.com/Nikita-Filonov/axiom"
)

// Trace collects per-attempt event records. Its zero value is ready to use.
// Collection and snapshots are safe for concurrent use. Do not copy a Trace
// after first use.
type Trace struct {
	mu      sync.Mutex
	records []*TraceRecord
}

// TraceRecord stores one config's metadata, events and attempt. The outcome
// arrives at native completion and is nil for excluded or unfinished attempts.
type TraceRecord struct {
	Case    axiom.Case
	Meta    axiom.Meta
	Events  []axiom.Event
	Attempt axiom.Attempt
}

// NewTrace returns an empty event collector.
func NewTrace() *Trace {
	return &Trace{}
}

func newTraceRecord(cfg *axiom.Config) *TraceRecord {
	record := &TraceRecord{
		Meta:    cfg.Meta.Copy(),
		Attempt: copyAttempt(cfg.Attempt),
	}
	if cfg.Case != nil {
		record.Case = cfg.Case.Copy()
	}
	return record
}

func copyAttempt(attempt axiom.Attempt) axiom.Attempt {
	if attempt.Outcome != nil {
		outcome := *attempt.Outcome
		attempt.Outcome = &outcome
	}
	return attempt
}

// A nil trace leaves the record private to its recorder. Shared records
// become visible to Snapshot together with their first event.
func (t *Trace) append(record *TraceRecord, event axiom.Event) {
	if t != nil {
		t.mu.Lock()
		defer t.mu.Unlock()

		if len(record.Events) == 0 {
			t.records = append(t.records, record)
		}
	}
	record.Events = append(record.Events, event)
}

func (t *Trace) finish(record *TraceRecord, attempt axiom.Attempt) {
	if t != nil {
		t.mu.Lock()
		defer t.mu.Unlock()
	}
	record.Attempt = copyAttempt(attempt)
}

// Snapshot returns records in first-event order with independent event
// slices, metadata and outcomes. Event payloads retain their original ownership.
func (t *Trace) Snapshot() []TraceRecord {
	t.mu.Lock()
	defer t.mu.Unlock()

	records := make([]TraceRecord, len(t.records))
	for i, record := range t.records {
		records[i] = TraceRecord{
			Case:    record.Case.Copy(),
			Meta:    record.Meta.Copy(),
			Events:  slices.Clone(record.Events),
			Attempt: copyAttempt(record.Attempt),
		}
	}
	return records
}
