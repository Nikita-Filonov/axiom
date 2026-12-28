package testlogger_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testlogger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArtefactLogs(t *testing.T) {
	body, err := axiom.NewJSONArtefact("response", map[string]int{"id": 42})
	require.NoError(t, err)

	tests := []struct {
		artefact axiom.Artefact
		message  string
	}{
		{axiom.NewTextArtefact("note", "hello 🌍"), "hello 🌍"},
		{body, string(body.Data)},
		{axiom.NewTextArtefact("empty", ""), ""},
		{axiom.NewBytesArtefact("file", []byte("private")), ""},
		{axiom.Artefact{Name: "other", Type: "custom", Data: []byte("private")}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.artefact.Name, func(t *testing.T) {
			var output bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&output, &slog.HandlerOptions{Level: slog.LevelDebug}))
			cfg := &axiom.Config{}
			testlogger.Plugin(testlogger.WithLogger(logger), testlogger.WithArtefactLogs())(cfg)

			var received []axiom.Artefact
			cfg.Runtime.EmitArtefactSink(func(a axiom.Artefact) { received = append(received, a) })

			original := tt.artefact
			original.Data = bytes.Clone(original.Data)
			cfg.Artefact(tt.artefact)
			assert.Equal(t, []axiom.Artefact{original}, received)

			var record map[string]any
			require.NoError(t, json.Unmarshal(output.Bytes(), &record))
			delete(record, slog.TimeKey)
			assert.Equal(t, map[string]any{
				"level":    "DEBUG",
				"msg":      tt.message,
				"artefact": original.Name,
				"type":     original.Type.String(),
				"bytes":    float64(len(original.Data)),
			}, record)
		})
	}
}

func TestArtefactLogs_RespectCurrentLevelAndContext(t *testing.T) {
	var level slog.LevelVar
	recorder := newRecordingHandler(&level)
	cfg := &axiom.Config{}
	testlogger.Plugin(testlogger.WithLogger(slog.New(recorder)), testlogger.WithArtefactLogs())(cfg)

	cfg.Artefact(axiom.NewTextArtefact("hidden", "one"))
	assert.Empty(t, recorder.entries)

	level.Set(slog.LevelDebug)
	cfg.Context.Raw = t.Context()
	cfg.Artefact(axiom.NewTextArtefact("visible", "two"))

	require.Len(t, recorder.entries, 1)
	entry := recorder.entries[0]
	assert.Same(t, t.Context(), entry.ctx)
	assert.Equal(t, "two", entry.record.Message)
}

func TestArtefactLogs_PanicStopsLaterSinks(t *testing.T) {
	factory := func(*axiom.Config) *slog.Logger { panic("factory failed") }
	plugin := testlogger.Plugin(testlogger.WithLoggerFactory(factory), testlogger.WithArtefactLogs())

	var events []axiom.EventType
	cfg := &axiom.Config{}
	plugin(cfg)
	cfg.Runtime.EmitEventSink(func(event axiom.Event) { events = append(events, event.Type) })
	cfg.Runtime.EmitArtefactSink(func(axiom.Artefact) { t.Error("artefact delivered after panic") })

	assert.PanicsWithValue(t, "factory failed", func() {
		cfg.Artefact(axiom.NewTextArtefact("body", "ok"))
	})
	assert.Equal(t, []axiom.EventType{axiom.EventTypeArtefact}, events)
}
