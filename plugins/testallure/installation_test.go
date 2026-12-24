package testallure_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testallure"
	allure "github.com/allure-framework/allure-go/commons/gotest"
	"github.com/allure-framework/allure-go/commons/writer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlugin_KeepsTheOptionsSuppliedAtConstruction(t *testing.T) {
	original := writer.NewInMemoryWriter()
	replacement := writer.NewInMemoryWriter()
	options := []allure.Option{allure.WithWriter(original)}
	option := testallure.WithAllureOptions(options...)
	options[0] = allure.WithWriter(replacement)

	plugin := testallure.Plugin(option)
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(plugin))
	runner.RunCase(t, axiom.NewCase(), func(*axiom.Config) {})

	require.Len(t, original.Snapshot().Results, 1)
	assert.Empty(t, replacement.Snapshot().Results)
}

func TestPlugin_KeepsAttemptStateOutOfContextData(t *testing.T) {
	cfg := &axiom.Config{SubT: t}
	cfg.Context.SetData("owner", "payments")

	testallure.Plugin()(cfg)

	assert.Equal(t, map[string]any{"owner": "payments"}, cfg.Context.Data)
	assert.NotNil(t, testallure.T(cfg))
}

func TestPlugin_EachInstallationAddsATestWrapper(t *testing.T) {
	cfg := &axiom.Config{}
	plugin := testallure.Plugin()

	plugin(cfg)
	plugin(cfg)

	assert.Len(t, cfg.Runtime.TestWraps, 2)
}
