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

func TestAllureExample(t *testing.T) {
	// Inspect the report without writing Allure files.
	report := writer.NewInMemoryWriter()
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			testallure.Plugin(
				testallure.WithAllureOptions(allure.WithWriter(report)),
				testallure.WithoutSetupSteps(),
			),
		),
	)

	c := axiom.NewCase(axiom.WithCaseName("Create user"))
	runner.RunCase(t, c, func(cfg *axiom.Config) {
		// Preparation still runs. Only the request appears as a step.
		var name string
		cfg.Setup("Prepare user", func() {
			name = "Alice"
		})
		cfg.Step("Send request", func() {
			cfg.Artefact(axiom.NewTextArtefact("Response", "Created "+name))
		})
	})

	snapshot := report.Snapshot()
	require.Len(t, snapshot.Results, 1)
	require.Len(t, snapshot.Results[0].Steps, 1)
	step := snapshot.Results[0].Steps[0]
	assert.Equal(t, "Send request", step.Name)
	require.Len(t, step.Attachments, 1)
	assert.Equal(t, "Created Alice", string(snapshot.Attachments[step.Attachments[0].Source]))
}
