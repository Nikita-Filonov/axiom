package testtracing_test

import (
	"bytes"
	"encoding/json"
	"io"
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testtracing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTrace_WriteJSON(t *testing.T) {
	trace := testtracing.NewTrace()
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(testtracing.Plugin(testtracing.WithTrace(trace))),
	)
	for _, name := range []string{"login", "logout"} {
		runner.RunCase(t, axiom.NewCase(axiom.WithCaseName(name)), func(cfg *axiom.Config) {
			cfg.Step("request", func() { cfg.Log(axiom.NewInfoLog(name)) })
		})
	}

	var buf bytes.Buffer
	require.NoError(t, trace.WriteJSON(&buf))
	var saved []testtracing.Tree
	require.NoError(t, json.Unmarshal(buf.Bytes(), &saved))
	assert.Equal(t, trace.Trees(), saved)

	buf.Reset()
	require.NoError(t, testtracing.NewTrace().WriteJSON(&buf))
	assert.JSONEq(t, "[]", buf.String())
}

func TestTrace_WriteJSONBeforeAndAfterCompletion(t *testing.T) {
	trace := testtracing.NewTrace()
	cfg := &axiom.Config{
		Case:    &axiom.Case{ID: "C1", Name: "login"},
		Attempt: axiom.Attempt{RunID: "r1", Number: 2},
	}
	testtracing.Plugin(testtracing.WithTrace(trace))(cfg)

	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cfg.Event(axiom.Event{Type: axiom.EventTypeStepStart, Name: "send", Time: start.Format(time.RFC3339Nano)})
	var buf bytes.Buffer
	require.NoError(t, trace.WriteJSON(&buf))
	assert.JSONEq(t, `[{
		"run_id": "r1", "case_id": "C1", "name": "login", "attempt": 2,
		"children": [{"kind": "step", "name": "send", "incomplete": true}]
	}]`, buf.String())

	status := axiom.NewEventAttributeKey[int]("http.status")
	cfg.Event(
		axiom.NewEvent(
			"http.response",
			axiom.WithEventMessage("Created"),
			axiom.WithEventAttributes(status.Value(201)),
		),
	)
	cfg.Artefact(axiom.NewTextArtefact("response", "raw body"))
	cfg.Event(axiom.Event{
		Type: axiom.EventTypeStepFinish,
		Name: "send",
		Time: start.Add(time.Millisecond).Format(time.RFC3339Nano),
	})

	attempt := cfg.Attempt
	attempt.Outcome = &axiom.AttemptOutcome{
		Status:    axiom.AttemptPassed,
		TestName:  "TestAuth/login",
		StartedAt: start,
		CleanupAt: start.Add(2 * time.Millisecond),
	}
	cfg.Runtime.AttemptSinks[0](attempt)

	buf.Reset()
	require.NoError(t, trace.WriteJSON(&buf))
	assert.JSONEq(t, `[{
		"run_id": "r1", "case_id": "C1", "name": "login", "attempt": 2,
		"test_name": "TestAuth/login", "status": "passed", "duration_ns": 2000000,
		"children": [{
			"kind": "step", "name": "send", "duration_ns": 1000000,
			"children": [
				{"kind": "http.response", "message": "Created"},
				{"kind": "artefact", "name": "text", "message": "response"}
			]
		}]
	}]`, buf.String())
	assert.Equal(t, 201, status.Get(trace.Snapshot()[0].Events[1].Attributes))
}

func TestTrace_WriteJSONErrors(t *testing.T) {
	trace := testtracing.NewTrace()
	assert.ErrorContains(t, trace.WriteJSON(nil), "testtracing: nil writer")
	assert.ErrorIs(t, trace.WriteJSON(brokenWriter{}), io.ErrClosedPipe)
}
