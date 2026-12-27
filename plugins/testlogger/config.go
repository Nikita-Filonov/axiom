package testlogger

import (
	"log/slog"
	"os"

	"github.com/Nikita-Filonov/axiom"
)

// Config selects the logger and which records to forward. A non-nil
// LoggerFactory takes precedence over Logger when both fields are set.
type Config struct {
	Logger        *slog.Logger
	LoggerFactory func(*axiom.Config) *slog.Logger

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

	return c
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
// Plugin rejects a nil final factory. If factory panics or returns nil,
// every use in that installation panics.
func WithLoggerFactory(factory func(*axiom.Config) *slog.Logger) ConfigOption {
	return func(c *Config) {
		c.Logger = nil
		c.LoggerFactory = factory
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
