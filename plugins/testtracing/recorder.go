package testtracing

import (
	"sync"

	"github.com/Nikita-Filonov/axiom"
)

// A recorder collects one attempt's events until its terminal notification.
type recorder struct {
	cfg    *axiom.Config
	trace  *Trace
	output *outputWriter

	mu     sync.Mutex
	record *TraceRecord
	closed bool
}

func newRecorder(cfg *axiom.Config, trace *Trace, output *outputWriter) *recorder {
	return &recorder{cfg: cfg, trace: trace, output: output}
}

func (r *recorder) observe(event axiom.Event) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.closed {
		return
	}
	if r.record == nil {
		r.record = newTraceRecord(r.cfg)
	}

	r.trace.append(r.record, event)
}

func (r *recorder) complete(attempt axiom.Attempt) {
	r.mu.Lock()
	r.closed = true
	record := r.record
	r.record = nil
	r.mu.Unlock()

	if record == nil {
		return
	}

	r.trace.finish(record, attempt)
	if r.output != nil && attempt.Outcome != nil {
		r.output.publish(record)
	}
}
