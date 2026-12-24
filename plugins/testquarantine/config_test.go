package testquarantine

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
)

func TestPlugin_RejectsNilOption(t *testing.T) {
	assert.PanicsWithValue(t, "testquarantine: nil option", func() {
		Plugin(nil)
	})
}

func TestNewConfig_Defaults(t *testing.T) {
	cfg := newConfig()

	assert.Equal(t, DefaultTag, cfg.Tag)
	assert.Equal(t, DefaultReason, cfg.Reason)
	assert.False(t, cfg.Run)
	assert.Nil(t, cfg.Predicate)
}

func TestWithTag_Normalizes(t *testing.T) {
	cfg := newConfig(WithTag("  Flaky "))

	assert.Equal(t, "flaky", cfg.Tag)
}

func TestWithReason_LastValueWins(t *testing.T) {
	cfg := newConfig(
		WithReason("flaky"),
		WithReason("JIRA-123"),
	)

	assert.Equal(t, "JIRA-123", cfg.Reason)
}

func TestWithRun(t *testing.T) {
	cfg := newConfig(WithRun(true))

	assert.True(t, cfg.Run)
}

func TestWithPredicate(t *testing.T) {
	cfg := newConfig(WithPredicate(
		func(*axiom.Config) (string, bool) { return "", false },
	))

	assert.NotNil(t, cfg.Predicate)
}

func TestConfigFromEnv_Enables(t *testing.T) {
	t.Setenv(AxiomTestQuarantineRun, "1")

	cfg := newConfig(ConfigFromEnv())

	assert.True(t, cfg.Run)
}

func TestConfigFromEnv_Disables(t *testing.T) {
	t.Setenv(AxiomTestQuarantineRun, "false")

	cfg := newConfig(WithRun(true), ConfigFromEnv())

	assert.False(t, cfg.Run)
}

func TestConfigFromEnv_UnrecognizedKeepsCurrent(t *testing.T) {
	t.Setenv(AxiomTestQuarantineRun, "maybe")

	cfg := newConfig(WithRun(true), ConfigFromEnv())

	assert.True(t, cfg.Run, "an unrecognized value must not override the current setting")
}

func TestConfigFromEnv_EmptyKeepsCurrent(t *testing.T) {
	t.Setenv(AxiomTestQuarantineRun, "")

	cfg := newConfig(WithRun(true), ConfigFromEnv())

	assert.True(t, cfg.Run)
}
