package testlogger

import (
	"log/slog"
	"os"
)

// Config selects the logger and which operations and artefacts to log.
type Config struct {
	Logger       *slog.Logger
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

	if c.Logger == nil {
		panic("testlogger: nil logger")
	}

	return c
}

// WithLogger uses logger for log output, filtering, formatting, and attributes.
// The caller owns its handler and output, including flushing and closing them.
// The handler must support concurrent calls. Plugin rejects a nil final logger.
func WithLogger(logger *slog.Logger) ConfigOption {
	return func(c *Config) { c.Logger = logger }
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
