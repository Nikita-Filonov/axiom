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

func TestPlugin_HiddenPhasesStillRun(t *testing.T) {
	tests := []struct {
		name    string
		hide    testallure.ConfigOption
		visible []string
	}{
		{"setup", testallure.WithoutSetupSteps(), []string{"request", "cleanup"}},
		{"teardown", testallure.WithoutTeardownSteps(), []string{"prepare", "request"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			report := writer.NewInMemoryWriter()
			plugin := testallure.Plugin(
				testallure.WithAllureOptions(allure.WithWriter(report)),
				test.hide,
			)
			runner := axiom.NewRunner(axiom.WithRunnerPlugins(plugin))

			var executed []string
			runner.RunCase(t, axiom.NewCase(), func(cfg *axiom.Config) {
				cfg.Setup("prepare", func() { executed = append(executed, "prepare") })
				cfg.Step("request", func() { executed = append(executed, "request") })
				cfg.Teardown("cleanup", func() { executed = append(executed, "cleanup") })
			})

			assert.Equal(t, []string{"prepare", "request", "cleanup"}, executed)
			results := report.Snapshot().Results
			require.Len(t, results, 1)
			var visible []string
			for _, step := range results[0].Steps {
				visible = append(visible, step.Name)
			}
			assert.Equal(t, test.visible, visible)
		})
	}
}

func TestPlugin_HiddenPhasesKeepTheEnclosingContext(t *testing.T) {
	report := writer.NewInMemoryWriter()
	plugin := testallure.Plugin(
		testallure.WithAllureOptions(allure.WithWriter(report)),
		testallure.WithoutSetupSteps(),
		testallure.WithoutTeardownSteps(),
	)
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(plugin))

	runner.RunCase(t, axiom.NewCase(), func(cfg *axiom.Config) {
		cfg.Setup("prepare", func() {
			cfg.Artefact(axiom.NewTextArtefact("Environment", "stable"))
		})
		cfg.Step("request", func() {
			cfg.Teardown("cleanup", func() {
				cfg.Step("close session", func() {})
				cfg.Artefact(axiom.NewTextArtefact("Session", "closed"))
			})
		})
	})

	results := report.Snapshot().Results
	require.Len(t, results, 1)
	result := results[0]
	require.Len(t, result.Attachments, 1)
	assert.Equal(t, "Environment", result.Attachments[0].Name)
	require.Len(t, result.Steps, 1)
	step := result.Steps[0]
	require.Len(t, step.Steps, 1)
	assert.Equal(t, "close session", step.Steps[0].Name)
	require.Len(t, step.Attachments, 1)
	assert.Equal(t, "Session", step.Attachments[0].Name)
}

func TestPlugin_StepOutsideAllureTestStillRuns(t *testing.T) {
	cfg := &axiom.Config{SubT: t}
	testallure.Plugin()(cfg)

	called := false
	cfg.Step("outside test", func() {
		called = true
	})

	assert.True(t, called)
}

func TestPlugin_RestoresTheParentAfterANestedStep(t *testing.T) {
	memory := writer.NewInMemoryWriter()
	runner := newAllureRunner(memory)
	c := axiom.NewCase(axiom.WithCaseName("Create user"))

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Step("Request", func() {
			cfg.Step("Send", func() {})
			cfg.Artefact(axiom.NewTextArtefact("Response", "201 Created"))
		})
		cfg.Artefact(axiom.NewTextArtefact("Summary", "User created"))
	})

	results := memory.Snapshot().Results
	require.Len(t, results, 1)
	result := results[0]
	require.Len(t, result.Steps, 1)
	request := result.Steps[0]
	require.Len(t, request.Steps, 1)
	assert.Empty(t, request.Steps[0].Attachments)
	require.Len(t, request.Attachments, 1)
	assert.Equal(t, "Response", request.Attachments[0].Name)
	require.Len(t, result.Attachments, 1)
	assert.Equal(t, "Summary", result.Attachments[0].Name)
}
