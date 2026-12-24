package testtracing

import (
	"bytes"
	"path/filepath"
	"sync"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecorder_RecordsThroughNativeCleanup(t *testing.T) {
	trace := NewTrace()
	// Register before the test wrappers so this cleanup runs after their cleanups.
	onStart := func(cfg *axiom.Config) {
		cfg.Runtime.EmitEventSink(func(e axiom.Event) {
			if e.Type == axiom.EventTypeCaseStart {
				cfg.T().Cleanup(func() { cfg.Log(axiom.NewInfoLog("last cleanup")) })
			}
		})
	}
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(onStart, Plugin(WithTrace(trace))))
	var cfg *axiom.Config

	runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("case")), func(current *axiom.Config) {
		cfg = current
		cfg.Event(axiom.NewEvent(axiom.EventTypeLog))
	})

	cfg.Event(axiom.NewEvent(axiom.EventTypeAssert))

	records := trace.Snapshot()
	require.Len(t, records, 1)
	var types []axiom.EventType
	for _, event := range records[0].Events {
		types = append(types, event.Type)
	}
	require.Equal(t, []axiom.EventType{
		axiom.EventTypeCaseStart, axiom.EventTypeLog, axiom.EventTypeCaseFinish, axiom.EventTypeLog,
	}, types)
	assert.Equal(t, "last cleanup", records[0].Events[3].Message)
}

func TestRecorder_WithoutTestingT(t *testing.T) {
	trace := NewTrace()
	cfg := &axiom.Config{Runtime: axiom.NewRuntime()}
	Plugin(WithTrace(trace))(cfg)

	cfg.Event(axiom.NewEvent(axiom.EventTypeLog))

	records := trace.Snapshot()
	require.Len(t, records, 1)
	require.Len(t, records[0].Events, 1)
	require.Equal(t, axiom.EventTypeLog, records[0].Events[0].Type)
}

func TestRecorder_NoEvents(t *testing.T) {
	cfg := &axiom.Config{}
	trace := NewTrace()
	dir := filepath.Join(t.TempDir(), "no-events")
	Plugin(
		WithTrace(trace),
		WithOutputDir(dir),
	)(cfg)
	cfg.Runtime.AttemptSinks[0](axiom.Attempt{})
	cfg.Log(axiom.NewInfoLog("too late"))
	assert.Empty(t, trace.Snapshot())
	assert.NoDirExists(t, dir)
}

func TestRecorder_ReleasesAttemptAfterOutput(t *testing.T) {
	var printed bytes.Buffer
	settings := newConfig(WithPrettyPrint(&printed))
	cfg := &axiom.Config{Case: &axiom.Case{Name: "login"}}
	r := newRecorder(cfg, settings.Trace, newOutputWriter(settings))

	r.observe(axiom.Event{Type: axiom.EventTypeLog, Message: "body"})
	r.observe(axiom.Event{Type: axiom.EventTypeCaseFinish})
	r.observe(axiom.Event{Type: "case.retry"})
	require.NotNil(t, r.record, "output still needs the events until native completion")

	attempt := axiom.Attempt{Number: 1, Outcome: &axiom.AttemptOutcome{Status: axiom.AttemptFailed}}
	r.complete(attempt)
	r.observe(axiom.Event{Type: axiom.EventTypeLog, Message: "too late"})
	r.complete(attempt)

	assert.Nil(t, r.record)
	assert.Equal(t, "FAILED  login  ·  attempt #1\n├── log — body\n└── case.retry\n", printed.String())
}

func TestRecorder_ConcurrentCompletion(t *testing.T) {
	trace := NewTrace()
	r := newRecorder(&axiom.Config{}, trace, nil)
	r.observe(axiom.Event{Type: axiom.EventTypeCaseStart})

	var workers sync.WaitGroup
	for range 10 {
		workers.Go(func() {
			r.observe(axiom.Event{Type: axiom.EventTypeLog})
			_ = trace.Snapshot()
		})
	}
	workers.Go(func() {
		r.complete(axiom.Attempt{Outcome: &axiom.AttemptOutcome{Status: axiom.AttemptPassed}})
	})
	workers.Wait()

	records := trace.Snapshot()
	require.Len(t, records, 1)
	require.NotNil(t, records[0].Attempt.Outcome)
	assert.Equal(t, axiom.AttemptPassed, records[0].Attempt.Outcome.Status)
	r.observe(axiom.Event{Type: axiom.EventTypeStepStart})
	assert.Equal(t, records, trace.Snapshot())
}
