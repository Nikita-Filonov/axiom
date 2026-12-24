package testtimeout

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestPlugin_RejectsNilOption(t *testing.T) {
	assert.PanicsWithValue(t, "testtimeout: nil option", func() {
		Plugin(nil)
	})
}

func TestNewConfig_Defaults(t *testing.T) {
	cfg := newConfig()

	assert.Equal(t, time.Duration(0), cfg.Timeout)
	assert.False(t, cfg.ContextDeadline)
	assert.True(t, cfg.DumpGoroutines)
	assert.Empty(t, cfg.Message)
}

func TestWithTimeout_LastValueWins(t *testing.T) {
	cfg := newConfig(
		WithTimeout(time.Second),
		WithTimeout(3*time.Second),
	)

	assert.Equal(t, 3*time.Second, cfg.Timeout)
}

func TestWithContextDeadline(t *testing.T) {
	cfg := newConfig(WithContextDeadline())

	assert.True(t, cfg.ContextDeadline)
}

func TestWithoutGoroutineDump(t *testing.T) {
	cfg := newConfig(WithoutGoroutineDump())

	assert.False(t, cfg.DumpGoroutines)
}

func TestWithMessage(t *testing.T) {
	cfg := newConfig(WithMessage("too slow"))

	assert.Equal(t, "too slow", cfg.Message)
}

func TestConfigFromEnv_Valid(t *testing.T) {
	t.Setenv(AxiomTestTimeout, "250ms")

	cfg := newConfig(ConfigFromEnv())

	assert.Equal(t, 250*time.Millisecond, cfg.Timeout)
}

func TestConfigFromEnv_Empty(t *testing.T) {
	t.Setenv(AxiomTestTimeout, "")

	cfg := newConfig(WithTimeout(time.Second), ConfigFromEnv())

	assert.Equal(t, time.Second, cfg.Timeout, "an empty value must not override the current timeout")
}

func TestConfigFromEnv_Invalid(t *testing.T) {
	t.Setenv(AxiomTestTimeout, "not-a-duration")

	cfg := newConfig(WithTimeout(time.Second), ConfigFromEnv())

	assert.Equal(t, time.Second, cfg.Timeout, "an invalid value must not override the current timeout")
}
