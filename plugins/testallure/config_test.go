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

func TestPlugin_RejectsNilOptions(t *testing.T) {
	assert.PanicsWithValue(t, "testallure: nil option", func() {
		testallure.Plugin(nil)
	})
	assert.PanicsWithValue(t, "testallure: nil Allure option", func() {
		testallure.Plugin(testallure.WithAllureOptions(nil))
	})
}

func TestPlugin_AppliesConfigOptionsOnce(t *testing.T) {
	calls := 0
	plugin := testallure.Plugin(func(c *testallure.Config) {
		calls++
		c.SetupSteps = false
	})

	for range 2 {
		cfg := &axiom.Config{}
		plugin(cfg)
		assert.Empty(t, cfg.Runtime.SetupWraps)
	}
	assert.Equal(t, 1, calls)
}

func TestPlugin_AppliesAllureOptionsInOrderAfterMetadata(t *testing.T) {
	report := writer.NewInMemoryWriter()
	plugin := testallure.Plugin(
		testallure.WithAllureOptions(
			allure.WithWriter(report),
			allure.WithTag("first"),
			allure.WithDisplayName("First name"),
		),
		testallure.WithAllureOptions(
			allure.WithTag("second"),
			allure.WithDisplayName("Final name"),
		),
	)
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(plugin))
	c := axiom.NewCase(
		axiom.WithCaseName("Case name"),
		axiom.WithCaseMeta(axiom.WithMetaTag("case")),
	)

	runner.RunCase(t, c, func(*axiom.Config) {})

	results := report.Snapshot().Results
	require.Len(t, results, 1)
	assert.Equal(t, "Final name", results[0].Name)
	assertLabelValues(t, results[0].Labels, "tag", "case", "first", "second")
}

func TestPlugin_WithoutMetadataKeepsExplicitOptions(t *testing.T) {
	report := writer.NewInMemoryWriter()
	plugin := testallure.Plugin(
		testallure.WithAllureOptions(allure.WithWriter(report), allure.WithTag("explicit")),
		testallure.WithoutMetadata(),
	)
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(plugin))
	c := axiom.NewCase(
		axiom.WithCaseID("AUTH-1"),
		axiom.WithCaseName("Login"),
		axiom.WithCaseDescription("Create a session"),
		axiom.WithCaseMeta(axiom.WithMetaTag("smoke")),
	)

	var testName string
	runner.RunCase(t, c, func(cfg *axiom.Config) {
		testName = cfg.T().Name()
	})

	results := report.Snapshot().Results
	require.Len(t, results, 1)
	result := results[0]
	assert.Equal(t, testName, result.Name)
	assert.Empty(t, result.Description)
	assert.NotEqual(t, "AUTH-1", result.TestCaseID)
	assertLabelValues(t, result.Labels, "ALLURE_ID")
	assertLabelValues(t, result.Labels, "tag", "explicit")
}
