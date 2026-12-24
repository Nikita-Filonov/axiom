package testallure

import (
	"slices"

	allure "github.com/allure-framework/allure-go/commons/gotest"
)

// ConfigOption configures the Allure plugin.
type ConfigOption func(*Config)

// Config selects what Axiom reports and which options it passes to Allure.
type Config struct {
	Metadata      bool
	Attachments   bool
	SetupSteps    bool
	TeardownSteps bool
	AllureOptions []allure.Option
}

func newConfig(options ...ConfigOption) Config {
	c := Config{
		Metadata:      true,
		Attachments:   true,
		SetupSteps:    true,
		TeardownSteps: true,
	}

	for _, option := range options {
		if option == nil {
			panic("testallure: nil option")
		}
		option(&c)
	}

	for _, option := range c.AllureOptions {
		if option == nil {
			panic("testallure: nil Allure option")
		}
	}

	return c
}

// WithAllureOptions appends native Allure options in call order.
// Each attempt applies them after the options derived from the case and metadata.
func WithAllureOptions(options ...allure.Option) ConfigOption {
	options = slices.Clone(options)
	return func(c *Config) {
		c.AllureOptions = append(c.AllureOptions, options...)
	}
}

// WithoutSetupSteps runs setup actions without opening Allure steps for them.
func WithoutSetupSteps() ConfigOption {
	return func(c *Config) { c.SetupSteps = false }
}

// WithoutTeardownSteps runs teardown actions without opening Allure steps for them.
func WithoutTeardownSteps() ConfigOption {
	return func(c *Config) { c.TeardownSteps = false }
}

// WithoutAttachments disables forwarding Axiom artefacts to Allure.
// Use WithStackAttachment(false) on T to omit assertion stacks separately.
func WithoutAttachments() ConfigOption {
	return func(c *Config) { c.Attachments = false }
}

// WithoutMetadata skips automatic mapping of Case and Meta fields.
// Explicit options supplied through WithAllureOptions still apply.
func WithoutMetadata() ConfigOption {
	return func(c *Config) { c.Metadata = false }
}
