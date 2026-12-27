package testlogger_test

import (
	"bytes"
	"context"
	"log/slog"
	"testing"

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

	recorder := newRecordingHandler(16)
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
	require.Len(t, recorder.entries, 5)
	for _, want := range []string{"open", "outer", "inner", "sent"} {
		entry := <-recorder.entries
		assert.Equal(t, slog.LevelInfo, entry.record.Level)
		assert.Equal(t, want, entry.record.Message)
		assert.Same(t, t.Context(), entry.ctx)
	}

	last := <-recorder.entries
	assert.Same(t, cleanup, last.ctx)
	assert.Equal(t, "close", last.record.Message)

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
