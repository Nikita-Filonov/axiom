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

func TestPlugin_WithoutAttachmentsKeepsOtherArtefactSinks(t *testing.T) {
	report := writer.NewInMemoryWriter()
	var received []string
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			testallure.Plugin(
				testallure.WithAllureOptions(allure.WithWriter(report)),
				testallure.WithoutAttachments(),
			),
		),
		axiom.WithRunnerRuntime(
			axiom.WithRuntimeArtefactSink(func(a axiom.Artefact) {
				received = append(received, a.Name)
			}),
		),
	)

	runner.RunCase(t, axiom.NewCase(), func(cfg *axiom.Config) {
		cfg.Artefact(axiom.NewTextArtefact("Request", "GET /users"))
		cfg.Step("send", func() {
			cfg.Artefact(axiom.NewTextArtefact("Response", "200 OK"))
		})
	})

	assert.Equal(t, []string{"Request", "Response"}, received)
	snapshot := report.Snapshot()
	assert.Empty(t, snapshot.Attachments)
	require.Len(t, snapshot.Results, 1)
	result := snapshot.Results[0]
	assert.Empty(t, result.Attachments)
	require.Len(t, result.Steps, 1)
	assert.Empty(t, result.Steps[0].Attachments)
}

func TestPlugin_UnsupportedArtefactDoesNothing(t *testing.T) {
	var logs []axiom.Log
	cfg := &axiom.Config{
		SubT: t,
		Runtime: axiom.NewRuntime(
			axiom.WithRuntimeLogSink(func(log axiom.Log) {
				logs = append(logs, log)
			}),
		),
	}
	testallure.Plugin()(cfg)

	cfg.Artefact(axiom.Artefact{
		Name: "unsupported",
		Type: axiom.ArtefactType("unsupported"),
		Data: []byte("123"),
	})

	assert.Empty(t, logs)
}

func TestPlugin_SupportedArtefactOutsideTestLogsWarning(t *testing.T) {
	var logs []axiom.Log
	cfg := &axiom.Config{
		SubT: t,
		Runtime: axiom.NewRuntime(
			axiom.WithRuntimeLogSink(func(log axiom.Log) {
				logs = append(logs, log)
			}),
		),
	}
	testallure.Plugin()(cfg)

	cfg.Artefact(axiom.Artefact{
		Name: "orphan.json",
		Type: axiom.ArtefactTypeJSON,
		Data: []byte(`{"ok":true}`),
	})

	require.Len(t, logs, 1)
	assert.Equal(t, axiom.LogLevelWarning, logs[0].Level)
	assert.Contains(t, logs[0].Text, "no active allure test context")
}
