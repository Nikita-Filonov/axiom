package testotel_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testotel"
	"github.com/stretchr/testify/require"
)

func TestPolicySkipSpan(t *testing.T) {
	provider, recorder := recordedProvider(t)
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(testotel.Plugin(testotel.WithTracerProvider(provider))))
	runner.RunCase(t, axiom.NewCase(
		axiom.WithCaseName("skipped"),
		axiom.WithCaseSkip(axiom.SkipBecause("secret reason")),
	), func(cfg *axiom.Config) { cfg.T().Fatal("skipped test body must not run") })

	spans := recorder.Ended()
	require.Len(t, spans, 1)
	attrs := attributes(spans[0])
	require.Equal(t, "skipped", attrs["axiom.test.status"].AsString())
	require.Equal(t, int64(1), attrs["axiom.execution.attempt"].AsInt64())
	require.Equal(t, []string{"case.skip"}, eventNames(spans[0].Events()))
	require.NotContains(t, spans[0].Status().Description, "secret reason")
}

func TestBodySkipSpan(t *testing.T) {
	provider, recorder := recordedProvider(t)
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(testotel.Plugin(testotel.WithTracerProvider(provider))))
	runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("body skip")), func(cfg *axiom.Config) {
		cfg.T().Skip("secret runtime reason")
	})
	spans := recorder.Ended()
	require.Len(t, spans, 1)
	require.Equal(t, "skipped", attributes(spans[0])["axiom.test.status"].AsString())
	require.NotContains(t, fmt.Sprint(spans[0].Attributes(), spans[0].Events()), "secret runtime reason")
}

func TestParallelRetryPolicySkipUsesFirstAttemptConfig(t *testing.T) {
	provider, recorder := recordedProvider(t)
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(testotel.Plugin(testotel.WithTracerProvider(provider))))
	t.Run("group", func(group *testing.T) {
		runner.RunCase(group, axiom.NewCase(
			axiom.WithCaseName("parallel skip"),
			axiom.WithCaseParallel(axiom.WithParallelEnabled()),
			axiom.WithCaseRetry(axiom.WithRetryTimes(2)),
			axiom.WithCaseSkip(axiom.SkipBecause("policy")),
		), func(cfg *axiom.Config) { cfg.T().Fatal("skipped test body must not run") })
	})
	spans := recorder.Ended()
	require.Len(t, spans, 1)
	require.Equal(t, "skipped", attributes(spans[0])["axiom.test.status"].AsString())
	require.Equal(t, int64(1), attributes(spans[0])["axiom.execution.attempt"].AsInt64())
}

type probeSpan struct {
	RunID   string `json:"run_id"`
	Attempt int    `json:"attempt"`
	Status  string `json:"status"`
}

func TestRetryFailureSpans(t *testing.T) {
	for _, mode := range []string{"body-error", "cleanup-error"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "spans.json")
			exe, err := os.Executable()
			require.NoError(t, err)
			cmd := exec.Command(exe, "-test.run=^TestFailureProbe$")
			cmd.Env = append(os.Environ(), "AXIOM_OTEL_PROBE="+path, "AXIOM_OTEL_PROBE_MODE="+mode)
			output, err := cmd.CombinedOutput()
			require.Error(t, err, "the first Go test failure must remain a failure: %s", output)

			data, err := os.ReadFile(path)
			require.NoError(t, err, "%s", output)
			var spans []probeSpan
			require.NoError(t, json.Unmarshal(data, &spans))
			require.Len(t, spans, 2, "%s", output)
			slices.SortFunc(spans, func(a, b probeSpan) int { return a.Attempt - b.Attempt })
			require.NotEmpty(t, spans[0].RunID)
			require.Equal(t, spans[0].RunID, spans[1].RunID)
			require.Equal(t, []probeSpan{
				{RunID: spans[0].RunID, Attempt: 1, Status: "failed"},
				{RunID: spans[0].RunID, Attempt: 2, Status: "passed"},
			}, spans)
		})
	}
}

func TestFailureProbe(t *testing.T) {
	path := os.Getenv("AXIOM_OTEL_PROBE")
	if path == "" {
		t.Skip("subprocess only")
	}
	provider, recorder := recordedProvider(t)
	t.Cleanup(func() {
		var spans []probeSpan
		for _, span := range recorder.Ended() {
			attrs := attributes(span)
			spans = append(spans, probeSpan{
				RunID:   attrs["axiom.execution.id"].AsString(),
				Attempt: int(attrs["axiom.execution.attempt"].AsInt64()),
				Status:  attrs["axiom.test.status"].AsString(),
			})
		}
		data, err := json.Marshal(spans)
		if err != nil {
			t.Error(err)
			return
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Error(err)
		}
	})
	var attempts int
	runner := axiom.NewRunner(
		axiom.WithRunnerRetry(axiom.WithRetryTimes(2)),
		axiom.WithRunnerPlugins(testotel.Plugin(testotel.WithTracerProvider(provider))),
	)
	runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("retry")), func(cfg *axiom.Config) {
		attempts++
		if attempts == 1 {
			if os.Getenv("AXIOM_OTEL_PROBE_MODE") == "cleanup-error" {
				cfg.T().Cleanup(func() { cfg.T().Error("intentional cleanup failure") })
			} else {
				cfg.T().Error("intentional failure")
			}
		}
	})
}
