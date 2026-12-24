package testtracing

import (
	"io"
	"log"
	"path/filepath"
	"strings"
)

// ConfigOption configures a tracing plugin.
type ConfigOption func(*Config)

// Config selects a trace and optional per-attempt outputs.
type Config struct {
	Trace        *Trace
	OutputDir    string
	PrettyPrint  io.Writer
	FailureOnly  bool
	ErrorHandler func(error)
}

func newConfig(options ...ConfigOption) Config {
	c := Config{ErrorHandler: func(err error) { log.Print(err) }}
	for _, option := range options {
		if option == nil {
			panic("testtracing: nil option")
		}
		option(&c)
	}

	if c.ErrorHandler == nil {
		panic("testtracing: nil error handler")
	}
	if c.OutputDir != "" {
		dir, err := filepath.Abs(c.OutputDir)
		if err != nil {
			panic("testtracing: resolve output directory: " + err.Error())
		}
		c.OutputDir = dir
	}
	return c
}

// WithTrace keeps the full event history for snapshots and manual export.
// By default the plugin releases each record after output. A nil trace panics.
func WithTrace(trace *Trace) ConfigOption {
	if trace == nil {
		panic("testtracing: nil trace")
	}
	return func(c *Config) { c.Trace = trace }
}

// WithPrettyPrint writes one tree per completed attempt to w.
// The caller owns the writer. A nil writer panics.
func WithPrettyPrint(w io.Writer) ConfigOption {
	if w == nil {
		panic("testtracing: nil writer")
	}
	return func(c *Config) { c.PrettyPrint = w }
}

// WithOutputDir writes one JSON file per completed attempt. Relative paths
// resolve when Plugin is called. An empty or blank directory panics.
func WithOutputDir(dir string) ConfigOption {
	if strings.TrimSpace(dir) == "" {
		panic("testtracing: empty output directory")
	}
	return func(c *Config) { c.OutputDir = dir }
}

// WithFailureOnly limits automatic text and JSON output to failed attempts.
// Snapshots, trees and manual exports still include all recorded attempts.
func WithFailureOnly() ConfigOption {
	return func(c *Config) { c.FailureOnly = true }
}

// WithErrorHandler replaces logging of automatic output errors. The handler
// may run concurrently, outside collector locks. Plugin rejects a nil handler.
func WithErrorHandler(handler func(error)) ConfigOption {
	return func(c *Config) { c.ErrorHandler = handler }
}
