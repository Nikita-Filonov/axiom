package testlogger_test

import (
	"bytes"
	"log/slog"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testlogger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoggerFactory_ConcurrentFirstUse(t *testing.T) {
	var calls atomic.Int64
	var output bytes.Buffer
	cfg := &axiom.Config{}
	factory := func(current *axiom.Config) *slog.Logger {
		calls.Add(1)
		assert.Same(t, cfg, current)
		return slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{Level: slog.LevelDebug}))
	}
	testlogger.Plugin(
		testlogger.WithLoggerFactory(factory),
		testlogger.WithStepLogs(),
		testlogger.WithArtefactLogs(),
	)(cfg)
	assert.Zero(t, calls.Load())

	const count = 32
	var group sync.WaitGroup
	for range count {
		group.Go(func() { cfg.Log(axiom.NewInfoLog("sent")) })
		group.Go(func() { cfg.Step("send", func() {}) })
		group.Go(func() { cfg.Artefact(axiom.NewTextArtefact("body", "ok")) })
	}
	group.Wait()

	assert.EqualValues(t, 1, calls.Load())
	assert.Equal(t, count, bytes.Count(output.Bytes(), []byte("msg=sent")))
	assert.Equal(t, count, bytes.Count(output.Bytes(), []byte("msg=send operation=step")))
	assert.Equal(t, count, bytes.Count(output.Bytes(), []byte("msg=ok artefact=body")))
}

func TestLoggerFactory_GoexitStopsOnlyTheFirstCaller(t *testing.T) {
	factory := func(*axiom.Config) *slog.Logger {
		runtime.Goexit()
		return nil
	}
	plugin := testlogger.Plugin(
		testlogger.WithLoggerFactory(factory),
		testlogger.WithLogAttributeMapper(func(axiom.Log) []slog.Attr {
			t.Error("mapper ran after the factory exited")
			return nil
		}),
	)
	cfg := &axiom.Config{}
	plugin(cfg)

	const count = 32
	var returned atomic.Int64
	var group sync.WaitGroup
	for range count {
		group.Go(func() {
			cfg.Log(axiom.NewInfoLog("sent"))
			returned.Add(1)
		})
	}
	group.Wait()

	assert.EqualValues(t, count-1, returned.Load())
}

func TestLoggerFactory_FirstRecordCanBeFiltered(t *testing.T) {
	calls := 0
	recorder := newRecordingHandler(slog.LevelInfo)
	factory := func(*axiom.Config) *slog.Logger {
		calls++
		return slog.New(recorder)
	}
	cfg := &axiom.Config{}
	testlogger.Plugin(testlogger.WithLoggerFactory(factory), testlogger.WithArtefactLogs())(cfg)

	cfg.Artefact(axiom.NewTextArtefact("body", "ok"))
	assert.Equal(t, 1, calls)
	assert.Empty(t, recorder.entries)

	cfg.Context.Raw = t.Context()
	cfg.Log(axiom.NewInfoLog("sent"))

	assert.Equal(t, 1, calls)
	require.Len(t, recorder.entries, 1)
	assert.Same(t, t.Context(), recorder.entries[0].ctx)
}

func TestLoggerFactory_ArtefactUsesContextAfterInitialization(t *testing.T) {
	recorder := newRecordingHandler(slog.LevelDebug)
	factory := func(cfg *axiom.Config) *slog.Logger {
		cfg.Context.Raw = t.Context()
		return slog.New(recorder)
	}
	cfg := &axiom.Config{}
	testlogger.Plugin(testlogger.WithLoggerFactory(factory), testlogger.WithArtefactLogs())(cfg)

	cfg.Artefact(axiom.NewTextArtefact("body", "ok"))

	require.Len(t, recorder.entries, 1)
	assert.Same(t, t.Context(), recorder.entries[0].ctx)
}

func TestLoggerFactory_FailureIsLocalToInstallation(t *testing.T) {
	for _, tt := range []struct {
		name string
		fail func() *slog.Logger
		want string
	}{
		{"nil", func() *slog.Logger { return nil }, "testlogger: logger factory returned nil"},
		{"panic", func() *slog.Logger { panic("failed") }, "failed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			calls := 0
			plugin := testlogger.Plugin(testlogger.WithLoggerFactory(func(*axiom.Config) *slog.Logger {
				calls++
				if calls == 1 {
					return tt.fail()
				}
				return slog.New(slog.NewTextHandler(&output, nil))
			}))

			cfg := &axiom.Config{}
			plugin(cfg)
			for range 2 {
				assert.PanicsWithValue(t, tt.want, func() { cfg.Log(axiom.NewInfoLog("first")) })
			}
			assert.Equal(t, 1, calls)

			cfg = &axiom.Config{}
			plugin(cfg)
			cfg.Log(axiom.NewInfoLog("second"))
			assert.Contains(t, output.String(), "msg=second")
		})
	}
}
