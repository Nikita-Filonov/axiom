package testotel

import (
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

// ConfigOption configures the OpenTelemetry plugin.
type ConfigOption func(*Config)

// Config selects the tracer provider. The global provider is used by default.
type Config struct {
	TracerProvider trace.TracerProvider
}

func newConfig(options ...ConfigOption) Config {
	c := Config{TracerProvider: otel.GetTracerProvider()}
	for _, option := range options {
		if option == nil {
			panic("testotel: nil option")
		}
		option(&c)
	}
	if c.TracerProvider == nil {
		panic("testotel: nil tracer provider")
	}
	return c
}

// WithTracerProvider uses provider instead of the global tracer provider.
// The caller owns its SDK lifecycle, including flushing and shutdown.
func WithTracerProvider(provider trace.TracerProvider) ConfigOption {
	return func(c *Config) { c.TracerProvider = provider }
}
