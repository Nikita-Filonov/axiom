package testtracing_test

import (
	"bytes"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testtracing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlugin_IndependentTraces(t *testing.T) {
	var first, second testtracing.Trace
	cfg := &axiom.Config{}
	testtracing.Plugin(testtracing.WithTrace(&first))(cfg)
	testtracing.Plugin(testtracing.WithTrace(&second))(cfg)
	testtracing.Plugin(testtracing.WithTrace(&first))(cfg)
	testtracing.Plugin(testtracing.WithTrace(&second))(cfg)
	event := axiom.Event{Type: axiom.EventTypeLog, Message: "shared"}
	cfg.Event(event)
	assert.Len(t, cfg.Runtime.EventSinks, 2)
	assert.Len(t, cfg.Runtime.AttemptSinks, 2)
	assert.Empty(t, cfg.Runtime.TestWraps)
	for _, trace := range []*testtracing.Trace{&first, &second} {
		records := trace.Snapshot()
		require.Len(t, records, 1)
		assert.Equal(t, []axiom.Event{event}, records[0].Events)
	}

	other := &axiom.Config{}
	testtracing.Plugin(testtracing.WithTrace(&first))(other)
	other.Event(event)
	assert.Len(t, first.Snapshot(), 2)
	assert.Len(t, second.Snapshot(), 1)
}

func TestPlugin_DuplicateApplicationsRecordEventsOnce(t *testing.T) {
	trace := testtracing.NewTrace()
	cfg := &axiom.Config{
		Case: &axiom.Case{Name: "case"},
	}
	plugin := testtracing.Plugin(testtracing.WithTrace(trace))

	plugin(cfg)
	plugin(cfg)
	event := axiom.Event{Type: axiom.EventTypeLog, Message: "repeated event"}
	cfg.Event(event)
	// A separately constructed plugin using the same Trace is also a duplicate.
	testtracing.Plugin(testtracing.WithTrace(trace))(cfg)
	cfg.Event(event)

	records := trace.Snapshot()
	require.Len(t, records, 1)
	assert.Equal(t, "case", records[0].Case.Name)
	require.Len(t, records[0].Events, 2)
	assert.Equal(t, event.Type, records[0].Events[0].Type)
	assert.Equal(t, event.Message, records[0].Events[0].Message)
	assert.Equal(t, records[0].Events[0], records[0].Events[1])
	assert.Len(t, cfg.Runtime.EventSinks, 1)
	assert.Len(t, cfg.Runtime.AttemptSinks, 1)
}

func TestPlugin_ReinstallationAfterCompletionKeepsRecorderClosed(t *testing.T) {
	trace := testtracing.NewTrace()
	plug := testtracing.Plugin(testtracing.WithTrace(trace))
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(plug))
	var cfg *axiom.Config
	runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("case")), func(current *axiom.Config) {
		cfg = current
	})
	before := trace.Snapshot()
	require.Len(t, before, 1)
	plug(cfg)
	cfg.Event(axiom.Event{Type: axiom.EventTypeLog, Message: "too late"})
	assert.Equal(t, before, trace.Snapshot())
	assert.Len(t, cfg.Runtime.EventSinks, 1)
	assert.Len(t, cfg.Runtime.AttemptSinks, 1)
}

func TestPlugin_FirstInstallationSelectsOutputs(t *testing.T) {
	trace := testtracing.NewTrace()
	var first, second bytes.Buffer
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			testtracing.Plugin(
				testtracing.WithTrace(trace),
				testtracing.WithPrettyPrint(&first),
			),
		),
	)
	c := axiom.NewCase(
		axiom.WithCaseName("login"),
		axiom.WithCasePlugins(
			testtracing.Plugin(
				testtracing.WithTrace(trace),
				testtracing.WithPrettyPrint(&second),
			),
		),
	)

	runner.RunCase(t, c, func(*axiom.Config) {})

	assert.Len(t, trace.Snapshot(), 1)
	assert.Contains(t, first.String(), "PASSED  login")
	assert.Empty(t, second.String())
}

func TestPlugin_IndependentOutputsWithoutTrace(t *testing.T) {
	var first, second bytes.Buffer
	plugin := testtracing.Plugin(testtracing.WithPrettyPrint(&first))
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(plugin))
	c := axiom.NewCase(
		axiom.WithCaseName("login"),
		axiom.WithCasePlugins(plugin, testtracing.Plugin(testtracing.WithPrettyPrint(&second))),
	)

	runner.RunCase(t, c, func(*axiom.Config) {})

	assert.Equal(t, 1, bytes.Count(first.Bytes(), []byte("PASSED  login")))
	assert.Equal(t, first.String(), second.String())
}
