package testlogger_test

import (
	"errors"
	"log/slog"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testlogger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithLogAttributes_CopiesInputOnCreation(t *testing.T) {
	recorder := newRecordingHandler(slog.LevelInfo)
	cfg := &axiom.Config{}
	testlogger.Plugin(testlogger.WithLogger(slog.New(recorder)))(cfg)

	attrs := []slog.Attr{slog.String("source", "client")}
	source := testlogger.WithLogAttributes(attrs...)
	attrs[0] = slog.String("source", "changed")

	cfg.Log(axiom.NewInfoLog("response", source, testlogger.WithLogAttributes()))
	cfg.Log(axiom.NewInfoLog("another", source))
	cfg.Log(axiom.NewInfoLog("plain", testlogger.WithLogAttributes()))

	require.Len(t, recorder.entries, 3)
	want := []slog.Attr{slog.String("source", "client")}
	assert.Equal(t, want, recorder.entries[0].attributes())
	assert.Equal(t, want, recorder.entries[1].attributes())
	assert.Empty(t, recorder.entries[2].attributes())
}

func TestWithLogAttributes_PreservesOriginalLog(t *testing.T) {
	recorder := newRecordingHandler(slog.LevelInfo)
	cfg := &axiom.Config{}
	testlogger.Plugin(testlogger.WithLogger(slog.New(recorder)))(cfg)

	source := slog.String("source", "client")
	original := axiom.NewInfoLog("response", testlogger.WithLogAttributes(source))
	updated := original
	addStatus := testlogger.WithLogAttributes(slog.Int("status", 201))
	addStatus(&updated)

	cfg.Log(updated)
	cfg.Log(original)

	require.Len(t, recorder.entries, 2)
	assert.Equal(t, []slog.Attr{source, slog.Int("status", 201)}, recorder.entries[0].attributes())
	assert.Equal(t, []slog.Attr{source}, recorder.entries[1].attributes())
}

func TestWithLogAttributeMapper_OrderAndTypedValues(t *testing.T) {
	status := axiom.NewLogKey[int]("http.status")
	private := axiom.NewLogKey[string]("http.token")
	statusAttributes := func(entry axiom.Log) []slog.Attr {
		code, ok := status.TryGet(entry)
		if !ok {
			return nil
		}
		return []slog.Attr{slog.Int("status", code)}
	}

	recorder := newRecordingHandler(slog.LevelInfo)
	plugin := testlogger.Plugin(
		testlogger.WithLogger(slog.New(recorder)),
		testlogger.WithLogAttributeMapper(statusAttributes),
		testlogger.WithLogAttributeMapper(func(entry axiom.Log) []slog.Attr {
			return []slog.Attr{slog.String("source", "mapper"), slog.String("axiom_level", entry.Level.String())}
		}),
	)

	cause := errors.New("timeout")
	cfg := &axiom.Config{}
	plugin(cfg)
	cfg.Log(axiom.NewErrorLog(
		"failed",
		testlogger.WithLogAttributes(slog.String("source", "caller")),
		status.Value(0),
		testlogger.WithLogAttributes(slog.Any("error", cause)),
		private.Value("secret"),
	))
	cfg.Log(axiom.NewInfoLog("ready"))

	require.Len(t, recorder.entries, 2)
	assert.Equal(t, []slog.Attr{
		slog.String("source", "caller"),
		slog.Any("error", cause),
		slog.Int("status", 0),
		slog.String("source", "mapper"),
		slog.String("axiom_level", "error"),
	}, recorder.entries[0].attributes())
	assert.Equal(t, []slog.Attr{
		slog.String("source", "mapper"),
		slog.String("axiom_level", "info"),
	}, recorder.entries[1].attributes())
}

func TestWithLogAttributeMapper_SkipsDisabledLevelsAndOptionalRecords(t *testing.T) {
	var level slog.LevelVar
	recorder := newRecordingHandler(&level)
	var calls []string
	plugin := testlogger.Plugin(
		testlogger.WithLoggerFactory(func(*axiom.Config) *slog.Logger {
			calls = append(calls, "factory")
			return slog.New(recorder)
		}),
		testlogger.WithLogAttributeMapper(func(entry axiom.Log) []slog.Attr {
			calls = append(calls, entry.Text)
			return nil
		}),
		testlogger.WithStepLogs(),
		testlogger.WithArtefactLogs(),
	)

	cfg := &axiom.Config{}
	plugin(cfg)
	cfg.Log(axiom.NewDebugLog("filtered"))
	assert.Equal(t, []string{"factory"}, calls)
	assert.Empty(t, recorder.entries)

	level.Set(slog.LevelDebug)
	cfg.Step("send", func() {
		cfg.Log(axiom.NewDebugLog("sent"))
		cfg.Artefact(axiom.NewTextArtefact("body", "ok"))
	})
	assert.Equal(t, []string{"factory", "sent"}, calls)
	assert.Len(t, recorder.entries, 3)
}

func TestWithLogAttributeMapper_PanicStopsOnlyCurrentMessage(t *testing.T) {
	recorder := newRecordingHandler(slog.LevelInfo)
	var mapped, delivered []string
	plugin := testlogger.Plugin(
		testlogger.WithLogger(slog.New(recorder)),
		testlogger.WithLogAttributeMapper(func(entry axiom.Log) []slog.Attr {
			if entry.Text == "first" {
				panic("mapper failed")
			}
			return nil
		}),
		testlogger.WithLogAttributeMapper(func(entry axiom.Log) []slog.Attr {
			mapped = append(mapped, entry.Text)
			return nil
		}),
	)

	cfg := &axiom.Config{}
	plugin(cfg)
	cfg.Runtime.EmitLogSink(func(entry axiom.Log) { delivered = append(delivered, entry.Text) })

	assert.PanicsWithValue(t, "mapper failed", func() {
		cfg.Log(axiom.NewInfoLog("first"))
	})
	cfg.Log(axiom.NewInfoLog("second"))

	assert.Equal(t, []string{"second"}, mapped)
	assert.Equal(t, []string{"second"}, delivered)
	require.Len(t, recorder.entries, 1)
	assert.Equal(t, "second", recorder.entries[0].record.Message)
}
