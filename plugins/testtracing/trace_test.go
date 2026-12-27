package testtracing_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testtracing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTrace_SnapshotCopiesRecords(t *testing.T) {
	trace := testtracing.NewTrace()
	cfg := &axiom.Config{
		Case: &axiom.Case{
			Name: "case",
			Meta: axiom.NewMeta(
				axiom.WithMetaLabel("case", "value"),
			),
		},
		Meta: axiom.NewMeta(
			axiom.WithMetaEpic("epic"),
			axiom.WithMetaLabel("k", "v"),
		),
	}
	testtracing.Plugin(testtracing.WithTrace(trace))(cfg)
	cfg.Event(axiom.NewEvent(axiom.EventTypeLog))

	snapshot := trace.Snapshot()
	snapshot[0].Case.Name = "changed"
	snapshot[0].Case.Meta.Labels["case"][0] = "changed"
	snapshot[0].Meta.Epic = "changed"
	snapshot[0].Meta.Labels["k"][0] = "changed"
	snapshot[0].Events[0].Type = axiom.EventTypeAssert

	again := trace.Snapshot()
	require.Equal(t, "case", again[0].Case.Name)
	require.Equal(t, []string{"value"}, again[0].Case.Meta.Labels["case"])
	require.Equal(t, "epic", again[0].Meta.Epic)
	require.Equal(t, []string{"v"}, again[0].Meta.Labels["k"])
	require.Equal(t, axiom.EventTypeLog, again[0].Events[0].Type)
}

func TestTrace_ConcurrentConfigsAndSnapshots(t *testing.T) {
	trace := testtracing.NewTrace()
	plug := testtracing.Plugin(testtracing.WithTrace(trace))
	event := axiom.Event{Type: axiom.EventTypeLog, Message: "repeated"}
	var workers sync.WaitGroup
	for i := range 16 {
		workers.Go(func() {
			cfg := &axiom.Config{Case: &axiom.Case{Name: fmt.Sprintf("case-%d", i)}}
			plug(cfg)
			plug(cfg)
			assert.Len(t, cfg.Runtime.EventSinks, 1)
			assert.Len(t, cfg.Runtime.AttemptSinks, 1)
			cfg.Event(event)
			_ = trace.Snapshot()
			_ = trace.Trees()
			cfg.Event(event)
		})
	}
	workers.Wait()
	records := trace.Snapshot()
	require.Len(t, records, 16)
	seen := make(map[string]bool)
	for _, record := range records {
		assert.NotContains(t, seen, record.Case.Name)
		seen[record.Case.Name] = true
		require.Len(t, record.Events, 2)
		assert.Equal(t, event.Type, record.Events[0].Type)
		assert.Equal(t, event.Message, record.Events[0].Message)
		assert.Equal(t, record.Events[0], record.Events[1])
	}
}
