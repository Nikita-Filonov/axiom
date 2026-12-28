package testlogger_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testlogger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlugin_OnlyForwardsExplicitLogsByDefault(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{Level: slog.LevelDebug}))
	cfg := &axiom.Config{}
	testlogger.Plugin(testlogger.WithLogger(logger))(cfg)

	cfg.Setup("open", func() {})
	cfg.Step("send", func() {
		cfg.Log(axiom.NewInfoLog("sent"))
		cfg.Artefact(axiom.NewTextArtefact("body", "ok"))
	})
	cfg.Teardown("close", func() {})

	assert.Equal(t, 1, bytes.Count(output.Bytes(), []byte("\n")))
	assert.Contains(t, output.String(), "msg=sent")
}

func TestPlugin_OperationOrderAndContext(t *testing.T) {
	var logs []axiom.Log
	var events []axiom.EventType
	cfg := &axiom.Config{}
	cfg.Runtime.EmitLogSink(func(l axiom.Log) { logs = append(logs, l) })
	cfg.Runtime.EmitEventSink(func(e axiom.Event) { events = append(events, e.Type) })

	recorder := newRecordingHandler(slog.LevelInfo)
	testlogger.Plugin(
		testlogger.WithLogger(slog.New(recorder)),
		testlogger.WithSetupLogs(),
		testlogger.WithStepLogs(),
		testlogger.WithTeardownLogs(),
	)(cfg)

	cfg.Context.Raw = t.Context()
	var actions []string
	cfg.Setup("open", func() { actions = append(actions, "open") })
	cfg.Step("outer", func() {
		actions = append(actions, "outer")
		cfg.Step("inner", func() {
			actions = append(actions, "inner")
			cfg.Log(axiom.NewInfoLog("sent"))
		})
	})

	cleanup, cancel := context.WithCancel(t.Context())
	cancel()
	cfg.Context.Raw = cleanup
	cfg.Teardown("close", func() { actions = append(actions, "close") })

	assert.Equal(t, []string{"open", "outer", "inner", "close"}, actions)

	want := []struct {
		message string
		ctx     context.Context
	}{
		{"open", t.Context()},
		{"outer", t.Context()},
		{"inner", t.Context()},
		{"sent", t.Context()},
		{"close", cleanup},
	}
	require.Len(t, recorder.entries, len(want))
	for i, expected := range want {
		entry := recorder.entries[i]
		assert.Equal(t, slog.LevelInfo, entry.record.Level)
		assert.Equal(t, expected.message, entry.record.Message)
		assert.Same(t, expected.ctx, entry.ctx)
	}

	assert.Equal(t, []axiom.Log{axiom.NewInfoLog("sent")}, logs)
	assert.Equal(t, []axiom.EventType{
		axiom.EventTypeSetupStart, axiom.EventTypeSetupFinish,
		axiom.EventTypeStepStart, axiom.EventTypeStepStart, axiom.EventTypeLog,
		axiom.EventTypeStepFinish, axiom.EventTypeStepFinish,
		axiom.EventTypeTeardownStart, axiom.EventTypeTeardownFinish,
	}, events)
}

func TestPlugin_RunnerAndCaseSelectLogsIndependently(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&output, nil))
	runnerPlugin := testlogger.Plugin(
		testlogger.WithLogger(logger.With("scope", "runner")),
		testlogger.WithStepLogs(),
	)
	casePlugin := testlogger.Plugin(
		testlogger.WithLogger(logger.With("scope", "case")),
		testlogger.WithSetupLogs(),
		testlogger.WithStepLogs(),
	)

	runner := axiom.NewRunner(axiom.WithRunnerPlugins(runnerPlugin))
	c := axiom.NewCase(axiom.WithCasePlugins(casePlugin))
	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Setup("open", func() {})
		cfg.Step("send", func() {})
		cfg.Teardown("close", func() {})
	})

	lines := bytes.Split(bytes.TrimSpace(output.Bytes()), []byte("\n"))
	require.Len(t, lines, 3)
	assert.Contains(t, string(lines[0]), "msg=open scope=case operation=setup")
	assert.Contains(t, string(lines[1]), "msg=send scope=runner operation=step")
	assert.Contains(t, string(lines[2]), "msg=send scope=case operation=step")
}

func TestPlugin_LogAttributeMappersAreLocalToEachInstallation(t *testing.T) {
	id := axiom.NewLogKey[string]("example.request_id")
	mapped := newRecordingHandler(slog.LevelInfo)
	plain := newRecordingHandler(slog.LevelInfo)
	cfg := &axiom.Config{}
	testlogger.Plugin(
		testlogger.WithLogger(slog.New(mapped)),
		testlogger.WithLogAttributeMapper(func(entry axiom.Log) []slog.Attr {
			return []slog.Attr{slog.String("id", id.Get(entry))}
		}),
	)(cfg)
	testlogger.Plugin(testlogger.WithLogger(slog.New(plain)))(cfg)

	status := slog.Int("status", 200)
	cfg.Log(axiom.NewInfoLog("response", id.Value("abc"), testlogger.WithLogAttributes(status)))

	require.Len(t, mapped.entries, 1)
	require.Len(t, plain.entries, 1)
	assert.Equal(t, []slog.Attr{status, slog.String("id", "abc")}, mapped.entries[0].attributes())
	assert.Equal(t, []slog.Attr{status}, plain.entries[0].attributes())
}

func TestPlugin_StepMustReachWrapper(t *testing.T) {
	var output bytes.Buffer
	cfg := &axiom.Config{}
	cfg.Runtime.EmitStepWrap(func(op axiom.Operation, next axiom.StepAction) axiom.StepAction {
		return func() {
			if op.Name() == "allowed" {
				next()
			}
		}
	})
	testlogger.Plugin(
		testlogger.WithLogger(slog.New(slog.NewTextHandler(&output, nil))),
		testlogger.WithStepLogs(),
	)(cfg)

	cfg.Step("skipped", func() { t.Error("outer wrapper skipped this step") })
	cfg.Step("allowed", func() { assert.Contains(t, output.String(), "msg=allowed operation=step") })

	assert.NotContains(t, output.String(), "skipped")
}

func TestPlugin_FilteredOperationsStillRun(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{Level: slog.LevelWarn}))
	cfg := &axiom.Config{}
	testlogger.Plugin(
		testlogger.WithLogger(logger),
		testlogger.WithSetupLogs(),
		testlogger.WithStepLogs(),
		testlogger.WithTeardownLogs(),
	)(cfg)

	var actions []string
	cfg.Setup("open", func() { actions = append(actions, "open") })
	cfg.Step("send", func() { actions = append(actions, "send") })
	cfg.Teardown("close", func() { actions = append(actions, "close") })

	assert.Equal(t, []string{"open", "send", "close"}, actions)
	assert.Empty(t, output.String())
}

func TestPlugin_OperationsRunWhenLoggingPanics(t *testing.T) {
	factory := func(*axiom.Config) *slog.Logger { panic("factory failed") }
	handler := slog.NewTextHandler(io.Discard, &slog.HandlerOptions{
		ReplaceAttr: func([]string, slog.Attr) slog.Attr { panic("handler failed") },
	})

	tests := []struct {
		name   string
		option testlogger.ConfigOption
		want   string
	}{
		{"factory", testlogger.WithLoggerFactory(factory), "factory failed"},
		{"handler", testlogger.WithLogger(slog.New(handler)), "handler failed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &axiom.Config{}
			testlogger.Plugin(
				tt.option,
				testlogger.WithSetupLogs(),
				testlogger.WithStepLogs(),
				testlogger.WithTeardownLogs(),
			)(cfg)

			var order []string
			cfg.Runtime.EmitEventSink(func(event axiom.Event) {
				if event.Type.IsPanic() {
					assert.Equal(t, tt.want, event.Message)
					order = append(order, event.Type.String())
				}
			})

			cfg.Setup("open", func() { order = append(order, "open") })
			cfg.Step("send", func() { order = append(order, "send") })
			cfg.Teardown("close", func() { order = append(order, "close") })

			assert.Equal(t, []string{
				"open", "setup.panic",
				"send", "step.panic",
				"close", "teardown.panic",
			}, order)
		})
	}
}

func TestPlugin_TeardownPanicTakesPrecedenceOverLoggingPanic(t *testing.T) {
	factory := func(*axiom.Config) *slog.Logger { panic("factory failed") }
	cfg := &axiom.Config{}
	testlogger.Plugin(testlogger.WithLoggerFactory(factory), testlogger.WithTeardownLogs())(cfg)

	var failures []string
	cfg.Runtime.EmitEventSink(func(event axiom.Event) {
		if event.Type == axiom.EventTypeTeardownPanic {
			failures = append(failures, event.Message)
		}
	})

	cfg.Teardown("close", func() { panic("close failed") })

	assert.Equal(t, []string{"close failed"}, failures)
}

func TestLoggerFactory_SkipNowStopsAttemptAndAllowsCleanup(t *testing.T) {
	tests := []struct {
		name string
		emit func(*axiom.Config)
	}{
		{"log", func(cfg *axiom.Config) { cfg.Log(axiom.NewInfoLog("started")) }},
		{"artefact", func(cfg *axiom.Config) { cfg.Artefact(axiom.NewTextArtefact("body", "ok")) }},
		{"step", func(cfg *axiom.Config) {
			cfg.Step("send", func() { cfg.T().Error("step ran after SkipNow") })
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calls int
			factory := func(cfg *axiom.Config) *slog.Logger {
				calls++
				cfg.T().SkipNow()
				return nil
			}
			plugin := testlogger.Plugin(
				testlogger.WithLoggerFactory(factory),
				testlogger.WithStepLogs(),
				testlogger.WithArtefactLogs(),
			)
			runner := axiom.NewRunner(axiom.WithRunnerPlugins(plugin))

			var cleanedUp bool
			runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("skip")), func(cfg *axiom.Config) {
				cfg.T().Cleanup(func() {
					assert.True(t, cfg.T().Skipped())
					assert.NotPanics(t, func() { cfg.Log(axiom.NewInfoLog("cleaning up")) })
					cleanedUp = true
				})
				tt.emit(cfg)
				cfg.T().Error("attempt continued after SkipNow")
			})

			assert.True(t, cleanedUp)
			assert.Equal(t, 1, calls)
		})
	}
}

func TestLoggerFactory_FirstLogFromOuterWrapper(t *testing.T) {
	var output bytes.Buffer
	var calls int
	factory := func(cfg *axiom.Config) *slog.Logger {
		calls++
		assert.Same(t, cfg.SubT, cfg.T())
		return slog.New(slog.NewTextHandler(&output, nil))
	}
	outer := func(next axiom.TestAction) axiom.TestAction {
		return func(cfg *axiom.Config) {
			assert.Zero(t, calls)
			cfg.Log(axiom.NewInfoLog("before"))
			assert.Contains(t, output.String(), "msg=before")
			next(cfg)
		}
	}

	runner := axiom.NewRunner(
		axiom.WithRunnerRuntime(axiom.WithRuntimeTestWrap(outer)),
		axiom.WithRunnerPlugins(testlogger.Plugin(testlogger.WithLoggerFactory(factory))),
	)
	runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("early log")), func(cfg *axiom.Config) {
		cfg.Log(axiom.NewInfoLog("body"))
	})

	assert.Equal(t, 1, calls)
	assert.Contains(t, output.String(), "msg=body")
}

func TestLoggerFactory_ParallelCasesAndSilentAttempts(t *testing.T) {
	var calls, cleanups atomic.Int64
	factory := func(cfg *axiom.Config) *slog.Logger {
		calls.Add(1)
		current := cfg.T()
		assert.NotSame(t, cfg.RootT, current)

		var output bytes.Buffer
		current.Cleanup(func() {
			cleanups.Add(1)
			assert.Contains(current, output.String(), "msg="+cfg.Case.Name+" operation=step")
			assert.Equal(current, 1, bytes.Count(output.Bytes(), []byte("operation=step")))
		})
		return slog.New(slog.NewTextHandler(&output, nil))
	}

	const count = 8
	plugin := testlogger.Plugin(testlogger.WithLoggerFactory(factory), testlogger.WithStepLogs())
	t.Run("suite", func(t *testing.T) {
		runner := axiom.NewRunner(
			axiom.WithRunnerPlugins(plugin),
			axiom.WithRunnerParallel(axiom.WithParallelEnabled()),
		)
		runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("silent")), func(cfg *axiom.Config) {
			cfg.Setup("open", func() {})
		})
		for i := range count {
			c := axiom.NewCase(axiom.WithCaseName(fmt.Sprintf("case-%d", i)))
			runner.RunCase(t, c, func(cfg *axiom.Config) {
				cfg.Step(cfg.Case.Name, func() {})
			})
		}
	})

	assert.EqualValues(t, count, calls.Load())
	assert.EqualValues(t, count, cleanups.Load())
}

func TestLoggerFactory_RetryOutput(t *testing.T) {
	// Run the intentional first-attempt failure in a separate test process.
	const child = "AXIOM_LOGGER_RETRY_PROBE"
	if os.Getenv(child) == "1" {
		factory := func(cfg *axiom.Config) *slog.Logger {
			output := slog.NewTextHandler(cfg.T().Output(), nil)
			return slog.New(output).With("attempt", cfg.Attempt.Number)
		}
		runner := axiom.NewRunner(
			axiom.WithRunnerRetry(axiom.WithRetryTimes(2)),
			axiom.WithRunnerPlugins(testlogger.Plugin(testlogger.WithLoggerFactory(factory))),
		)
		runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("retry")), func(cfg *axiom.Config) {
			cfg.Log(axiom.NewInfoLog("started"))
			if cfg.Attempt.Number == 1 {
				cfg.T().Fail()
			}
		})
		return
	}

	exe, err := os.Executable()
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestLoggerFactory_RetryOutput$", "-test.v")
	cmd.Env = append(os.Environ(), child+"=1")
	output, err := cmd.CombinedOutput()
	require.Error(t, err, "Go reports the first attempt as failed")
	require.NoError(t, ctx.Err())
	assert.NotContains(t, string(output), "DATA RACE")
	assert.NotContains(t, string(output), "panic:")
	assert.Equal(t, 1, bytes.Count(output, []byte("msg=started attempt=1")), string(output))
	assert.Equal(t, 1, bytes.Count(output, []byte("msg=started attempt=2")), string(output))
}
