package axiom_test

import (
	"encoding/json"
	"sync"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEventContext_ConfigEmitsSnapshot(t *testing.T) {
	var events []axiom.Event
	cfg := &axiom.Config{
		Case:    &axiom.Case{ID: "C1", Name: "registration"},
		Attempt: axiom.Attempt{RunID: "run", Number: 2},
		Runtime: axiom.NewRuntime(axiom.WithRuntimeEventSink(func(e axiom.Event) {
			events = append(events, e)
		})),
	}

	event := axiom.Event{
		Type:    "http.response",
		Name:    "POST /users",
		Message: "201 Created",
		Context: axiom.EventContext{RunID: "previous"},
	}
	cfg.Event(event)
	cfg.Case = nil
	cfg.Event(event)

	require.Len(t, events, 2)
	assert.Equal(t, axiom.EventContext{RunID: "previous"}, event.Context)
	assert.Equal(t, axiom.EventContext{RunID: "run", Attempt: 2}, events[1].Context)

	data, err := json.Marshal(events[0])
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"type": "http.response",
		"name": "POST /users",
		"message": "201 Created",
		"context": {"run_id": "run", "case_id": "C1", "attempt": 2, "case_name": "registration"}
	}`, string(data))
}

func TestEventContext_FollowsLifecycleScope(t *testing.T) {
	resource := axiom.DefineResource("db", func(*axiom.Runner) (int, func(), error) {
		return 1, func() {}, nil
	})
	fixture := axiom.DefineFixture("user", func(cfg *axiom.Config) (int, func(), error) {
		return resource.Get(cfg.Runner), func() {}, nil
	})

	var attempt axiom.Attempt
	contexts := make(map[axiom.EventType]axiom.EventContext)
	runner := axiom.NewRunner(
		axiom.WithRunnerResources(resource),
		axiom.WithRunnerFixtures(fixture),
		axiom.WithRunnerRuntime(
			axiom.WithRuntimeEventSink(func(e axiom.Event) { contexts[e.Type] = e.Context }),
			axiom.WithRuntimeAttemptSink(func(a axiom.Attempt) { attempt = a }),
		),
	)
	c := axiom.NewCase(axiom.WithCaseID("C1"), axiom.WithCaseName("registration"))

	t.Run("scope", func(t *testing.T) {
		runner.RunCase(t, c, func(cfg *axiom.Config) {
			fixture.Get(cfg)
		})
	})

	require.NotEmpty(t, attempt.RunID)
	want := axiom.EventContext{
		RunID:    attempt.RunID,
		CaseID:   c.ID,
		Attempt:  attempt.Number,
		CaseName: c.Name,
	}

	for _, kind := range []axiom.EventType{
		axiom.EventTypeCaseStart, axiom.EventTypeCaseFinish,
		axiom.EventTypeFixtureSetupStart, axiom.EventTypeFixtureCleanupFinish,
	} {
		assert.Equal(t, want, contexts[kind], "%s", kind)
	}

	for _, kind := range []axiom.EventType{
		axiom.EventTypeRunnerBeforeAllStart, axiom.EventTypeRunnerAfterAllFinish,
		axiom.EventTypeResourceSetupStart, axiom.EventTypeResourceCleanupFinish,
	} {
		require.Contains(t, contexts, kind)
		assert.Zero(t, contexts[kind], "%s", kind)
	}
}

func TestEventContext_DistinguishesParallelRunsOfSameCase(t *testing.T) {
	var mu sync.Mutex
	var steps []axiom.EventContext

	runner := axiom.NewRunner(
		axiom.WithRunnerParallel(axiom.WithParallelEnabled()),
		axiom.WithRunnerRuntime(axiom.WithRuntimeEventSink(func(e axiom.Event) {
			if e.Type == axiom.EventTypeStepStart {
				mu.Lock()
				steps = append(steps, e.Context)
				mu.Unlock()
			}
		})),
	)
	c := axiom.NewCase(axiom.WithCaseName("registration"))

	t.Run("scope", func(t *testing.T) {
		for range 2 {
			runner.RunCase(t, c, func(cfg *axiom.Config) {
				cfg.Step("create user", func() {})
			})
		}
	})

	require.Len(t, steps, 2)
	for _, step := range steps {
		assert.NotEmpty(t, step.RunID)
		assert.Equal(t, 1, step.Attempt)
		assert.Equal(t, c.Name, step.CaseName)
	}
	assert.NotEqual(t, steps[0].RunID, steps[1].RunID)
}
