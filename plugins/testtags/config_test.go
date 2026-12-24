package testtags

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPlugin_RejectsNilOption(t *testing.T) {
	assert.PanicsWithValue(t, "testtags: nil option", func() {
		Plugin(nil)
	})
}

func TestNewConfig_Defaults(t *testing.T) {
	cfg := newConfig()

	assert.Empty(t, cfg.Include)
	assert.Empty(t, cfg.Exclude)
}

func TestWithConfigInclude_Normalizes(t *testing.T) {
	cfg := newConfig(
		WithConfigInclude(" FAST ", "Api", "db"),
	)

	assert.Equal(t, []string{"fast", "api", "db"}, cfg.Include)
	assert.Empty(t, cfg.Exclude)
}

func TestWithConfigExclude_Normalizes(t *testing.T) {
	cfg := newConfig(
		WithConfigExclude(" slow ", "   UI "),
	)

	assert.Equal(t, []string{"slow", "ui"}, cfg.Exclude)
	assert.Empty(t, cfg.Include)
}

func TestWithConfigInclude_MultipleCalls(t *testing.T) {
	cfg := newConfig(
		WithConfigInclude("a"),
		WithConfigInclude("b", "C"),
	)

	assert.Equal(t, []string{"a", "b", "c"}, cfg.Include)
}

func TestWithConfigExclude_MultipleCalls(t *testing.T) {
	cfg := newConfig(
		WithConfigExclude("x"),
		WithConfigExclude("Y", "  Z "),
	)

	assert.Equal(t, []string{"x", "y", "z"}, cfg.Exclude)
}

func TestConfigFromEnv_ParsesIncludeExclude(t *testing.T) {
	t.Setenv(AxiomTestTagsInclude, "fast, api , DB ")
	t.Setenv(AxiomTestTagsExclude, "slow,  ui")

	cfg := newConfig(
		ConfigFromEnv(),
	)

	assert.Equal(t, []string{"fast", "api", "db"}, cfg.Include)
	assert.Equal(t, []string{"slow", "ui"}, cfg.Exclude)
}

func TestConfigFromEnv_EmptyValues(t *testing.T) {
	t.Setenv(AxiomTestTagsInclude, "")
	t.Setenv(AxiomTestTagsExclude, "")

	cfg := newConfig(
		ConfigFromEnv(),
	)

	assert.Empty(t, cfg.Include)
	assert.Empty(t, cfg.Exclude)
}

func TestConfig_CombinedOptions(t *testing.T) {
	t.Setenv(AxiomTestTagsInclude, "net")

	cfg := newConfig(
		WithConfigInclude("api"),
		ConfigFromEnv(),
		WithConfigExclude("slow"),
	)

	assert.Equal(t, []string{"api", "net"}, cfg.Include)
	assert.Equal(t, []string{"slow"}, cfg.Exclude)
}
