package testlogger_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testlogger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlugin_EachInstallationForwardsTheLog(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&output, nil))
	plugin := testlogger.Plugin(testlogger.WithLogger(logger))
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(plugin))
	c := axiom.NewCase(axiom.WithCasePlugins(plugin))

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Log(axiom.NewInfoLog("hello"))
	})

	assert.Equal(t, 2, bytes.Count(output.Bytes(), []byte("msg=hello")))
}

func TestPlugin_CustomLoggerFormattingAttributesAndFiltering(t *testing.T) {
	var output bytes.Buffer
	var level slog.LevelVar
	level.Set(slog.LevelWarn)
	logger := slog.New(slog.NewJSONHandler(&output, &slog.HandlerOptions{Level: &level})).
		With("service", "payments").WithGroup("test").With("id", "case-1")

	cfg := &axiom.Config{}
	testlogger.Plugin(testlogger.WithLogger(logger))(cfg)
	assert.Empty(t, output.String(), "installation must not emit logs")

	cfg.Log(axiom.NewInfoLog("filtered"))
	assert.Empty(t, output.String())

	cfg.Log(axiom.NewWarningLog(
		"quoted \"text\"\nnext line",
		testlogger.WithLogAttributes(slog.Group("http", slog.Int("status", 503))),
	))
	var record map[string]any
	require.NoError(t, json.Unmarshal(output.Bytes(), &record))
	assert.Equal(t, "WARN", record["level"])
	assert.Equal(t, "quoted \"text\"\nnext line", record["msg"])
	assert.Equal(t, "payments", record["service"])
	assert.Equal(t, map[string]any{
		"id":   "case-1",
		"http": map[string]any{"status": float64(503)},
	}, record["test"])

	output.Reset()
	level.Set(slog.LevelDebug)
	cfg.Log(axiom.NewDebugLog("enabled dynamically"))
	assert.Contains(t, output.String(), "enabled dynamically")
}

type logEntry struct {
	ctx    context.Context
	record slog.Record
}

func (e logEntry) attributes() []slog.Attr {
	var attrs []slog.Attr
	e.record.Attrs(func(attr slog.Attr) bool {
		attrs = append(attrs, attr)
		return true
	})
	return attrs
}

type recordingHandler struct {
	slog.Handler
	entries []logEntry
}

func newRecordingHandler(level slog.Leveler) *recordingHandler {
	return &recordingHandler{
		Handler: slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: level}),
	}
}

func (h *recordingHandler) Handle(ctx context.Context, record slog.Record) error {
	h.entries = append(h.entries, logEntry{ctx: ctx, record: record.Clone()})
	return nil
}

func TestPlugin_UsesContextAtLogTime(t *testing.T) {
	recorder := newRecordingHandler(slog.LevelInfo)
	cfg := &axiom.Config{}
	testlogger.Plugin(testlogger.WithLogger(slog.New(recorder)))(cfg)

	cfg.Log(axiom.NewInfoLog("nil context"))
	cfg.Context.Raw = t.Context()
	cfg.Log(axiom.NewInfoLog("current context"))

	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	cfg.Context.Raw = canceled
	cfg.Log(axiom.NewInfoLog("cleanup"))

	require.Len(t, recorder.entries, 3)
	assert.NotNil(t, recorder.entries[0].ctx, "slog supplies a background context")
	assert.Same(t, t.Context(), recorder.entries[1].ctx)

	last := recorder.entries[2]
	assert.Same(t, canceled, last.ctx)
	assert.ErrorIs(t, last.ctx.Err(), context.Canceled)
	assert.Equal(t, "cleanup", last.record.Message)
}

func TestPlugin_ConcurrentInstallationsAndLogging(t *testing.T) {
	const count = 32
	var output bytes.Buffer
	source := testlogger.WithLogAttributes(slog.String("source", "client"))
	plugin := testlogger.Plugin(
		testlogger.WithLogger(slog.New(slog.NewJSONHandler(&output, nil))),
		testlogger.WithLogAttributeMapper(func(entry axiom.Log) []slog.Attr {
			return []slog.Attr{slog.String("id", entry.Text)}
		}),
	)
	shared := &axiom.Config{}
	plugin(shared)

	var wg sync.WaitGroup
	for i := range count {
		wg.Go(func() {
			cfg := &axiom.Config{}
			plugin(cfg)
			cfg.Log(axiom.NewInfoLog(fmt.Sprintf("own-%d", i), source))
			shared.Log(axiom.NewInfoLog(fmt.Sprintf("shared-%d", i), source))
		})
	}
	wg.Wait()

	decoder := json.NewDecoder(&output)
	seen := make(map[string]bool)
	for range count * 2 {
		var record struct {
			ID      string `json:"id"`
			Source  string `json:"source"`
			Message string `json:"msg"`
		}
		require.NoError(t, decoder.Decode(&record))
		assert.Equal(t, "client", record.Source)
		assert.Equal(t, record.Message, record.ID)
		assert.False(t, seen[record.Message], "duplicate record %q", record.Message)
		seen[record.Message] = true
	}
	for i := range count {
		assert.True(t, seen[fmt.Sprintf("own-%d", i)])
		assert.True(t, seen[fmt.Sprintf("shared-%d", i)])
	}
	var extra any
	assert.ErrorIs(t, decoder.Decode(&extra), io.EOF)
}
