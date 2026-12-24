package testtracing_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testtracing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlugin_CollectsConfigEvents(t *testing.T) {
	trace := testtracing.NewTrace()
	var emitted axiom.Event
	cfg := &axiom.Config{
		Case:    &axiom.Case{ID: "id", Name: "case"},
		Meta:    axiom.NewMeta(axiom.WithMetaEpic("epic")),
		Attempt: axiom.Attempt{RunID: "run", Number: 2},
	}

	cfg.Runtime.EmitEventSink(func(e axiom.Event) { emitted = e })
	testtracing.Plugin(testtracing.WithTrace(trace))(cfg)

	cfg.Event(axiom.NewEvent(axiom.EventTypeCaseStart))

	records := trace.Snapshot()
	require.Len(t, records, 1)
	require.Equal(t, "id", records[0].Case.ID)
	require.Equal(t, "case", records[0].Case.Name)
	require.Equal(t, "epic", records[0].Meta.Epic)
	require.Equal(t, axiom.EventTypeCaseStart, emitted.Type)
	require.Equal(t, []axiom.Event{emitted}, records[0].Events)
}

func TestPlugin_PreservesConfigEventsAsIs(t *testing.T) {
	trace := testtracing.NewTrace()
	cfg := &axiom.Config{}

	testtracing.Plugin(testtracing.WithTrace(trace))(cfg)

	cfg.Event(axiom.Event{Type: axiom.EventTypeLog, Message: "raw"})

	records := trace.Snapshot()
	require.Len(t, records, 1)
	require.Len(t, records[0].Events, 1)
	require.Equal(t, axiom.Event{Type: axiom.EventTypeLog, Message: "raw"}, records[0].Events[0])
}

func TestPlugin_GroupsEventsByConfig(t *testing.T) {
	trace := testtracing.NewTrace()
	cfgA := &axiom.Config{
		Case: &axiom.Case{Name: "A"},
	}
	cfgB := &axiom.Config{
		Case: &axiom.Case{Name: "B"},
	}

	plugin := testtracing.Plugin(testtracing.WithTrace(trace))
	plugin(cfgA)
	plugin(cfgB)

	cfgA.Event(axiom.NewEvent(axiom.EventTypeCaseStart))
	cfgB.Event(axiom.NewEvent(axiom.EventTypeCaseStart))
	cfgA.Event(axiom.NewEvent(axiom.EventTypeCaseFinish))
	cfgB.Event(axiom.NewEvent(axiom.EventTypeCaseFinish))

	records := trace.Snapshot()
	require.Len(t, records, 2)
	require.Equal(t, "A", records[0].Case.Name)
	require.Equal(t, "B", records[1].Case.Name)
	require.Len(t, records[0].Events, 2)
	require.Equal(t, axiom.EventTypeCaseStart, records[0].Events[0].Type)
	require.Equal(t, axiom.EventTypeCaseFinish, records[0].Events[1].Type)
	require.Len(t, records[1].Events, 2)
	require.Equal(t, axiom.EventTypeCaseStart, records[1].Events[0].Type)
	require.Equal(t, axiom.EventTypeCaseFinish, records[1].Events[1].Type)
}

func TestPlugin_DoesNotCollectRunnerRuntimeEvents(t *testing.T) {
	trace := testtracing.NewTrace()
	runner := axiom.NewRunner(
		axiom.WithRunnerResource("resource", func(r *axiom.Runner) (any, func(), error) {
			return "ok", nil, nil
		}),
	)
	cfg := &axiom.Config{Runner: runner, Case: &axiom.Case{Name: "case"}}

	testtracing.Plugin(testtracing.WithTrace(trace))(cfg)

	value := axiom.MustResource[string](runner, "resource")
	require.Equal(t, "ok", value)

	records := trace.Snapshot()
	require.Empty(t, records)
}

func TestPlugin_NilInputs(t *testing.T) {
	assert.PanicsWithValue(t, "testtracing: nil trace", func() { testtracing.WithTrace(nil) })
	assert.PanicsWithValue(t, "testtracing: nil config", func() {
		testtracing.Plugin()(nil)
	})
}

func TestPlugin_NoDestinations(t *testing.T) {
	cfg := &axiom.Config{}
	testtracing.Plugin()(cfg)
	assert.Empty(t, cfg.Runtime.TestWraps)
	assert.Empty(t, cfg.Runtime.EventSinks)
	assert.Empty(t, cfg.Runtime.AttemptSinks)
}
