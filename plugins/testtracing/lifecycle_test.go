package testtracing_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testtracing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlugin_RunnerAndCaseInstallation(t *testing.T) {
	for _, parallel := range []bool{false, true} {
		t.Run(fmt.Sprintf("parallel=%t", parallel), func(t *testing.T) {
			trace := testtracing.NewTrace()
			plugin := testtracing.Plugin(testtracing.WithTrace(trace))
			t.Run("suite", func(t *testing.T) {
				runner := axiom.NewRunner(axiom.WithRunnerPlugins(plugin))
				if parallel {
					runner.Parallel = axiom.NewParallel(axiom.WithParallelEnabled())
				}
				for i := range 8 {
					runner.RunCase(t, axiom.NewCase(
						axiom.WithCaseName(fmt.Sprintf("case-%d", i)),
						axiom.WithCasePlugins(plugin),
					), func(cfg *axiom.Config) {
						event := axiom.Event{Type: axiom.EventTypeLog, Message: "body"}
						cfg.Event(event)
						cfg.Event(event)
						cfg.T().Cleanup(func() {
							cfg.Event(axiom.Event{Type: axiom.EventTypeLog, Message: "cleanup"})
						})
					})
				}
			})
			records := trace.Snapshot()
			require.Len(t, records, 8, "planning must not create records without events")
			seen := make(map[string]bool)
			for _, record := range records {
				assert.NotContains(t, seen, record.Case.Name)
				seen[record.Case.Name] = true
				require.Len(t, record.Events, 5)
				assert.Equal(t, axiom.EventTypeCaseStart, record.Events[0].Type)
				assert.Equal(t, axiom.EventTypeLog, record.Events[1].Type)
				assert.Equal(t, "body", record.Events[1].Message)
				assert.Equal(t, record.Events[1], record.Events[2])
				assert.Equal(t, axiom.EventTypeCaseFinish, record.Events[3].Type)
				assert.Equal(t, axiom.EventTypeLog, record.Events[4].Type)
				assert.Equal(t, "cleanup", record.Events[4].Message)
			}
		})
	}
}

func TestPlugin_PolicySkipRecordedOnce(t *testing.T) {
	for _, parallel := range []bool{false, true} {
		t.Run(fmt.Sprintf("parallel=%t", parallel), func(t *testing.T) {
			trace := testtracing.NewTrace()
			plugin := testtracing.Plugin(testtracing.WithTrace(trace))
			runner := axiom.NewRunner(
				axiom.WithRunnerPlugins(plugin),
				axiom.WithRunnerRetry(axiom.WithRetryTimes(2)),
			)
			if parallel {
				runner.Parallel = axiom.NewParallel(axiom.WithParallelEnabled())
			}
			runner.RunCase(t, axiom.NewCase(
				axiom.WithCaseName("skipped"),
				axiom.WithCasePlugins(plugin),
				axiom.WithCaseSkip(axiom.SkipBecause("disabled")),
			), func(cfg *axiom.Config) { assert.Fail(cfg.T(), "skipped body ran") })
			records := trace.Snapshot()
			require.Len(t, records, 1)
			require.Len(t, records[0].Events, 1)
			assert.Equal(t, axiom.EventTypeCaseSkip, records[0].Events[0].Type)
			assert.Equal(t, "disabled", records[0].Events[0].Message)
			trees := trace.Trees()
			require.Len(t, trees, 1)
			assert.Equal(t, axiom.AttemptSkipped, trees[0].Status)
			assert.Equal(t, []testtracing.Node{{Kind: "case.skip", Message: "disabled"}}, trees[0].Children)
		})
	}
}

type retrySnapshot struct {
	Trees   []testtracing.Tree
	Emitted []axiom.Event
}

func TestPlugin_RetryAttemptsRemainSeparate(t *testing.T) {
	for _, mode := range []string{"sequential", "parallel"} {
		t.Run(mode, func(t *testing.T) {
			exe, err := os.Executable()
			require.NoError(t, err)
			dir := t.TempDir()
			path := filepath.Join(dir, "events.json")
			cmd := exec.Command(exe, "-test.run=^TestPluginRetryProbe$")
			cmd.Env = append(os.Environ(), "AXIOM_TRACING_RETRY="+mode, "AXIOM_TRACING_PATH="+path)
			output, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			require.ErrorAs(t, err, &exitErr, "probe output: %s", output)
			assert.Equal(t, 1, exitErr.ExitCode())
			require.NotContains(t, string(output), "WARNING: DATA RACE")
			data, err := os.ReadFile(path)
			require.NoError(t, err, "probe output: %s", output)
			var snapshot retrySnapshot
			require.NoError(t, json.Unmarshal(data, &snapshot))
			trees := snapshot.Trees
			require.Len(t, trees, 2)
			assert.Equal(t, axiom.AttemptFailed, trees[0].Status)
			assert.Equal(t, axiom.AttemptPassed, trees[1].Status)
			assert.NotEmpty(t, trees[0].RunID)
			assert.Equal(t, trees[0].RunID, trees[1].RunID)

			files, err := filepath.Glob(filepath.Join(dir, "run-*.json"))
			require.NoError(t, err)
			require.Len(t, files, 2)
			for i, file := range files {
				data, err := os.ReadFile(file)
				require.NoError(t, err)
				var tree testtracing.Tree
				require.NoError(t, json.Unmarshal(data, &tree))
				assert.Equal(t, i+1, tree.Attempt)
				assert.Equal(t, trees[i], tree)
			}

			// The pinned standalone core predates case.retry. Match the runner's actual stream.
			want := []testtracing.Node{{Kind: "log", Message: "1"}}
			if slices.ContainsFunc(snapshot.Emitted, func(e axiom.Event) bool { return e.Type == "case.retry" }) {
				want = append(want, testtracing.Node{Kind: "case.retry"})
				assert.Equal(t, 1, strings.Count(string(output), "case.retry"))
				assert.Contains(t, string(output), "└── case.retry\nPASSED  retried")
			}
			assert.Equal(t, want, trees[0].Children)
			assert.Equal(t, []testtracing.Node{{Kind: "log", Message: "2"}}, trees[1].Children)
		})
	}
}

func TestPluginRetryProbe(t *testing.T) {
	mode := os.Getenv("AXIOM_TRACING_RETRY")
	if mode == "" {
		return
	}
	trace := testtracing.NewTrace()
	plugin := testtracing.Plugin(
		testtracing.WithTrace(trace),
		testtracing.WithPrettyPrint(os.Stdout),
		testtracing.WithOutputDir(filepath.Dir(os.Getenv("AXIOM_TRACING_PATH"))),
	)
	var snapshot retrySnapshot
	t.Cleanup(func() {
		records := trace.Snapshot()
		require.Len(t, records, 2)
		require.Equal(t, snapshot.Emitted, slices.Concat(records[0].Events, records[1].Events))

		snapshot.Trees = trace.Trees()
		data, err := json.Marshal(snapshot)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(os.Getenv("AXIOM_TRACING_PATH"), data, 0600))
	})
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(plugin),
		axiom.WithRunnerRetry(axiom.WithRetryTimes(2)),
	)
	if mode == "parallel" {
		runner.Parallel = axiom.NewParallel(axiom.WithParallelEnabled())
	}
	runner.RunCase(t, axiom.NewCase(
		axiom.WithCaseName("retried"),
		axiom.WithCasePlugins(plugin),
		axiom.WithCaseRuntime(
			axiom.WithRuntimeEventSink(func(e axiom.Event) {
				snapshot.Emitted = append(snapshot.Emitted, e)
			}),
		),
	), func(cfg *axiom.Config) {
		cfg.Event(axiom.Event{Type: axiom.EventTypeLog, Message: strconv.Itoa(cfg.Attempt.Number)})
		if cfg.Attempt.Number == 1 {
			// The exported outcome must include failures after case.finish.
			cfg.T().Cleanup(func() { assert.Fail(cfg.T(), "intentional cleanup failure") })
		}
	})
}
