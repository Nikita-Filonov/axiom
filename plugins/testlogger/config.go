package testlogger

import (
	"log/slog"
	"os"
	"slices"

	"github.com/Nikita-Filonov/axiom"
)

// Config selects the logger, log attribute mappers and records to forward.
// A non-nil LoggerFactory takes precedence over Logger when both fields are set.
type Config struct {
	Logger        *slog.Logger
	LoggerFactory func(*axiom.Config) *slog.Logger

	LogAttributeMappers []func(axiom.Log) []slog.Attr

	StepLogs     bool
	SetupLogs    bool
	TeardownLogs bool
	ArtefactLogs bool
}

// ConfigOption configures the logging plugin.
type ConfigOption func(*Config)

func newConfig(options ...ConfigOption) Config {
	output := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	c := Config{Logger: slog.New(output)}

	for _, option := range options {
		if option == nil {
			panic("testlogger: nil option")
		}
		option(&c)
	}

	if c.Logger == nil && c.LoggerFactory == nil {
		panic("testlogger: nil logger")
	}

	for _, mapper := range c.LogAttributeMappers {
		if mapper == nil {
			panic("testlogger: nil log attribute mapper")
		}
	}

	// A custom option may retain both c and its slice.
	settings := c
	settings.LogAttributeMappers = slices.Clone(c.LogAttributeMappers)
	return settings
}

// WithLogger shares logger across attempts. The last of [WithLogger] and
// [WithLoggerFactory] wins. [Plugin] rejects a nil final logger. The handler
// must support concurrent calls. The caller owns flushing and closing outputs.
func WithLogger(logger *slog.Logger) ConfigOption {
	return func(c *Config) {
		c.Logger = logger
		c.LoggerFactory = nil
	}
}

// WithLoggerFactory creates a logger on the first record per installation
// in each attempt, before level filtering. Silent attempts skip the factory.
// The last of [WithLogger] and [WithLoggerFactory] wins.
//
// Parallel attempts may call factory concurrently. Use cfg.T().Cleanup for
// attempt-owned resources. The factory must not log through this plugin.
// [Plugin] rejects a nil final factory. If factory panics or returns nil,
// every use in that installation panics. If factory calls SkipNow or FailNow,
// the calling goroutine exits and this installation discards later records.
func WithLoggerFactory(factory func(*axiom.Config) *slog.Logger) ConfigOption {
	return func(c *Config) {
		c.Logger = nil
		c.LoggerFactory = factory
	}
}

// WithLogAttributeMapper registers a mapper for cfg.Log messages. It runs
// when the initial [slog.Logger.Enabled] check passes. The handler can still
// filter the record.
//
// Mapper results follow [WithLogAttributes] fields in registration order.
// Return nil to add nothing. The mapper may run concurrently. A panic stops
// delivery of the message and propagates to the caller. [Plugin] rejects nil.
func WithLogAttributeMapper(mapper func(axiom.Log) []slog.Attr) ConfigOption {
	return func(c *Config) {
		// A custom option may have supplied a subslice of shared defaults.
		c.LogAttributeMappers = append(slices.Clip(c.LogAttributeMappers), mapper)
	}
}

// WithStepLogs logs each step name at Info when the step reaches the wrapper.
func WithStepLogs() ConfigOption {
	return func(c *Config) { c.StepLogs = true }
}

// WithSetupLogs logs each setup name at Info when the setup reaches the wrapper.
func WithSetupLogs() ConfigOption {
	return func(c *Config) { c.SetupLogs = true }
}

// WithTeardownLogs logs each teardown name at Info when the teardown reaches the wrapper.
func WithTeardownLogs() ConfigOption {
	return func(c *Config) { c.TeardownLogs = true }
}

// WithArtefactLogs logs the artefact name, type and byte count at Debug.
// Text and JSON contents become the full message. Other types omit the
// contents. Redact sensitive data before calling cfg.Artefact.
func WithArtefactLogs() ConfigOption {
	return func(c *Config) { c.ArtefactLogs = true }
}
