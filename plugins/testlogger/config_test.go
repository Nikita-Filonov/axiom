package testlogger_test

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testlogger"
	"github.com/stretchr/testify/assert"
)

func TestPlugin_InvalidOptions(t *testing.T) {
	assert.PanicsWithValue(t, "testlogger: nil option", func() { testlogger.Plugin(nil) })
	assert.PanicsWithValue(t, "testlogger: nil logger", func() {
		testlogger.Plugin(testlogger.WithLogger(nil))
	})
	assert.PanicsWithValue(t, "testlogger: nil logger", func() {
		testlogger.Plugin(func(c *testlogger.Config) { c.Logger = nil })
	})
	assert.PanicsWithValue(t, "testlogger: nil logger", func() {
		testlogger.Plugin(testlogger.WithLoggerFactory(nil))
	})
	assert.PanicsWithValue(t, "testlogger: nil log attribute mapper", func() {
		testlogger.Plugin(testlogger.WithLogAttributeMapper(nil))
	})
}

func TestPlugin_CopiesLogAttributeMappers(t *testing.T) {
	mappers := []func(axiom.Log) []slog.Attr{
		func(axiom.Log) []slog.Attr { return []slog.Attr{slog.String("source", "original")} },
		func(axiom.Log) []slog.Attr { return []slog.Attr{slog.Int("status", 200)} },
	}
	var draft *testlogger.Config
	var output bytes.Buffer
	plugin := testlogger.Plugin(
		testlogger.WithLogger(slog.New(slog.NewTextHandler(&output, nil))),
		func(c *testlogger.Config) {
			draft = c
			c.LogAttributeMappers = mappers
		},
	)
	empty := func(axiom.Log) []slog.Attr { return nil }
	mappers[0] = empty
	draft.LogAttributeMappers[1] = empty

	cfg := &axiom.Config{}
	plugin(cfg)
	cfg.Log(axiom.NewInfoLog("sent"))
	assert.Contains(t, output.String(), "msg=sent source=original status=200")
}

func TestWithLogAttributeMapper_PreservesCallerSlice(t *testing.T) {
	defaults := []func(axiom.Log) []slog.Attr{
		func(axiom.Log) []slog.Attr { return []slog.Attr{slog.String("source", "client")} },
		nil,
	}
	status := func(axiom.Log) []slog.Attr { return []slog.Attr{slog.Int("status", 200)} }
	var output bytes.Buffer
	plugin := testlogger.Plugin(
		testlogger.WithLogger(slog.New(slog.NewTextHandler(&output, nil))),
		func(c *testlogger.Config) { c.LogAttributeMappers = defaults[:1] },
		testlogger.WithLogAttributeMapper(status),
	)
	assert.Nil(t, defaults[1])

	cfg := &axiom.Config{}
	plugin(cfg)
	cfg.Log(axiom.NewInfoLog("sent"))
	assert.Contains(t, output.String(), "msg=sent source=client status=200")
}

func TestPlugin_CustomOptionSetsLoggerFactory(t *testing.T) {
	var output bytes.Buffer
	cfg := &axiom.Config{}
	testlogger.Plugin(func(c *testlogger.Config) {
		c.LoggerFactory = func(*axiom.Config) *slog.Logger {
			return slog.New(slog.NewTextHandler(&output, nil))
		}
	})(cfg)

	cfg.Log(axiom.NewInfoLog("sent"))
	assert.Contains(t, output.String(), "msg=sent")
}

func TestPlugin_LastLoggerOrFactoryWins(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&output, nil))
	shared := testlogger.WithLogger(logger.With("source", "shared"))
	calls := 0
	factory := testlogger.WithLoggerFactory(func(*axiom.Config) *slog.Logger {
		calls++
		return logger.With("source", "factory")
	})

	cfg := &axiom.Config{}
	testlogger.Plugin(factory, shared)(cfg)
	cfg.Log(axiom.NewInfoLog("first"))
	assert.Zero(t, calls)
	assert.Contains(t, output.String(), "msg=first source=shared")

	cfg = &axiom.Config{}
	testlogger.Plugin(shared, factory)(cfg)
	assert.Zero(t, calls)
	cfg.Log(axiom.NewInfoLog("second"))
	assert.Equal(t, 1, calls)
	assert.Contains(t, output.String(), "msg=second source=factory")

	assert.PanicsWithValue(t, "testlogger: nil logger", func() {
		testlogger.Plugin(factory, testlogger.WithLogger(nil))
	})
}

func TestPlugin_OptionalLogsAreIndependent(t *testing.T) {
	tests := []struct {
		name   string
		option testlogger.ConfigOption
		want   string
	}{
		{"step", testlogger.WithStepLogs(), "level=INFO msg=send operation=step"},
		{"setup", testlogger.WithSetupLogs(), "level=INFO msg=open operation=setup"},
		{"teardown", testlogger.WithTeardownLogs(), "level=INFO msg=close operation=teardown"},
		{"artefact", testlogger.WithArtefactLogs(), "level=DEBUG msg=ok artefact=body type=text bytes=2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			logger := slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{Level: slog.LevelDebug}))
			cfg := &axiom.Config{}
			testlogger.Plugin(testlogger.WithLogger(logger), tt.option, tt.option)(cfg)

			cfg.Setup("open", func() {})
			cfg.Step("send", func() { cfg.Artefact(axiom.NewTextArtefact("body", "ok")) })
			cfg.Teardown("close", func() {})

			assert.Equal(t, 1, bytes.Count(output.Bytes(), []byte("\n")))
			assert.Contains(t, output.String(), tt.want)
		})
	}
}

func TestPlugin_LastLoggerWinsAndOptionsRunOnce(t *testing.T) {
	var first, second bytes.Buffer
	firstLogger := slog.New(slog.NewTextHandler(&first, nil))
	secondLogger := slog.New(slog.NewTextHandler(&second, nil))
	var calls int
	options := []testlogger.ConfigOption{
		testlogger.WithLogger(firstLogger),
		testlogger.WithLogger(secondLogger),
		func(*testlogger.Config) { calls++ },
	}
	plugin := testlogger.Plugin(options...)
	assert.Equal(t, 1, calls)
	for range 2 {
		cfg := &axiom.Config{}
		plugin(cfg)
		assert.Len(t, cfg.Runtime.LogSinks, 1)
		cfg.Log(axiom.NewInfoLog("hello"))
	}
	assert.Equal(t, 1, calls)
	assert.Empty(t, first.String())
	assert.Equal(t, 2, bytes.Count(second.Bytes(), []byte("msg=hello")))
}
