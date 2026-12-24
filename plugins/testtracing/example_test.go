package testtracing_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testtracing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTracingExample(t *testing.T) {
	trace := testtracing.NewTrace()
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			testtracing.Plugin(testtracing.WithTrace(trace)),
		),
	)
	c := axiom.NewCase(axiom.WithCaseName("registration"))

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Step("Create user", func() {
			cfg.Step("Send request", func() {
				cfg.Log(axiom.NewInfoLog("POST /users"))
			})
		})
	})

	// Raw events and trees are two views of the same attempt.
	records := trace.Snapshot()
	require.Len(t, records, 1)
	assert.Equal(t, axiom.EventTypeCaseStart, records[0].Events[0].Type)

	trees := trace.Trees()
	require.Len(t, trees, 1)
	assert.Equal(t, axiom.AttemptPassed, trees[0].Status)
	assert.Equal(t, "Send request", trees[0].Children[0].Children[0].Name)

	// Export after the parent test finishes when cases run in parallel.
	var text, data bytes.Buffer
	require.NoError(t, trace.WriteText(&text))
	require.NoError(t, trace.WriteJSON(&data))
	assert.Contains(t, text.String(), "└── log info — POST /users")

	var saved []testtracing.Tree
	require.NoError(t, json.Unmarshal(data.Bytes(), &saved))
	assert.Equal(t, trees, saved)
}
