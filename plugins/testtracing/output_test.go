package testtracing_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testtracing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlugin_ParallelOutputMatchesTrees(t *testing.T) {
	trace := testtracing.NewTrace()
	var printed bytes.Buffer
	dir := filepath.Join(t.TempDir(), "trees")
	plugin := testtracing.Plugin(
		testtracing.WithTrace(trace),
		testtracing.WithPrettyPrint(&printed),
		testtracing.WithOutputDir(dir),
	)
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(plugin),
		axiom.WithRunnerParallel(axiom.WithParallelEnabled()),
	)

	require.NoDirExists(t, dir)
	t.Run("suite", func(t *testing.T) {
		for i := range 8 {
			c := axiom.NewCase(
				axiom.WithCaseName(fmt.Sprintf("case-%d", i)),
				axiom.WithCasePlugins(plugin),
			)
			runner.RunCase(t, c, func(cfg *axiom.Config) {
				cfg.Step("send", func() {
					cfg.Log(axiom.NewInfoLog(cfg.Case.Name))
				})
				cfg.T().Cleanup(func() { cfg.Log(axiom.NewInfoLog("cleanup")) })
			})
		}
	})

	trees := trace.Trees()
	require.Len(t, trees, 8)
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, len(trees))
	assert.Equal(t, len(trees), bytes.Count(printed.Bytes(), []byte("PASSED  ")))

	for _, tree := range trees {
		assert.Equal(t, axiom.AttemptPassed, tree.Status)
		assert.Contains(t, printed.String(), "PASSED  "+tree.Name+"  ·  attempt #1")
		require.Len(t, tree.Children, 2)
		assert.Equal(t, tree.Name, tree.Children[0].Children[0].Message)
		assert.Equal(t, "cleanup", tree.Children[1].Message)

		path := filepath.Join(dir, "run-"+tree.RunID+"-attempt-1.json")
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		var saved testtracing.Tree
		require.NoError(t, json.Unmarshal(data, &saved))
		assert.Equal(t, tree, saved)
	}
}

func TestPlugin_FailureOnlyKeepsAllAttempts(t *testing.T) {
	trace := testtracing.NewTrace()
	var printed bytes.Buffer
	dir := t.TempDir()
	plugin := testtracing.Plugin(
		testtracing.WithTrace(trace),
		testtracing.WithPrettyPrint(&printed),
		testtracing.WithOutputDir(dir),
		testtracing.WithFailureOnly(),
	)

	for i, status := range []axiom.AttemptStatus{axiom.AttemptFailed, axiom.AttemptPassed, axiom.AttemptSkipped} {
		cfg := &axiom.Config{
			Case:    &axiom.Case{Name: "login"},
			Attempt: axiom.Attempt{RunID: "abc", Number: i + 1},
		}
		plugin(cfg)
		cfg.Event(axiom.NewEvent(axiom.EventTypeCaseStart))
		cfg.Event(axiom.NewEvent(axiom.EventTypeCaseFinish))
		attempt := cfg.Attempt
		attempt.Outcome = &axiom.AttemptOutcome{Status: status}
		cfg.Runtime.AttemptSinks[0](attempt)
		attempt.Outcome.Status = axiom.AttemptPassed
	}

	assert.Equal(t, "FAILED  login  ·  attempt #1\n", printed.String())
	files, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, files, 1)
	assert.Equal(t, "run-abc-attempt-1.json", files[0].Name())
	assert.Len(t, trace.Trees(), 3)

	var manual bytes.Buffer
	require.NoError(t, trace.WriteText(&manual))
	assert.Equal(t, `FAILED  login  ·  attempt #1
PASSED  login  ·  attempt #2
SKIPPED  login  ·  attempt #3
`, manual.String())
}

func TestPlugin_ReportsOutputErrorsIndependently(t *testing.T) {
	trace := testtracing.NewTrace()
	file := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(file, nil, 0600))
	var failures []error
	plugin := testtracing.Plugin(
		testtracing.WithTrace(trace),
		testtracing.WithPrettyPrint(brokenWriter{}),
		testtracing.WithOutputDir(file),
		testtracing.WithErrorHandler(func(err error) {
			// The collector is available from the handler.
			assert.Equal(t, axiom.AttemptPassed, trace.Trees()[0].Status)
			failures = append(failures, err)
		}),
	)
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(plugin))
	runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("login")), func(*axiom.Config) {})
	require.Len(t, failures, 2)
	assert.ErrorIs(t, failures[0], io.ErrClosedPipe)
	assert.ErrorContains(t, failures[1], file)
}

func TestPlugin_DefaultErrorHandler(t *testing.T) {
	dir := t.TempDir()
	var logs bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(previous) })

	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			testtracing.Plugin(
				testtracing.WithPrettyPrint(brokenWriter{}),
				testtracing.WithOutputDir(dir),
			),
		),
	)
	runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("login")), func(*axiom.Config) {})
	assert.Contains(t, logs.String(), "testtracing: print run")

	// A failed print must still allow the JSON export.
	files, err := filepath.Glob(filepath.Join(dir, "run-*.json"))
	require.NoError(t, err)
	assert.Len(t, files, 1)
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
