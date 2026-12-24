package testtracing_test

import (
	"bytes"
	"encoding/json"
	"io"
	"testing"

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

func TestTrace_WriteJSONErrors(t *testing.T) {
	trace := testtracing.NewTrace()
	assert.ErrorContains(t, trace.WriteJSON(nil), "testtracing: nil writer")
	assert.ErrorIs(t, trace.WriteJSON(brokenWriter{}), io.ErrClosedPipe)
}
