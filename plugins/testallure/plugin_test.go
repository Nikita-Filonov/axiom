package testallure_test

import (
	"sync"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testallure"
	allure "github.com/allure-framework/allure-go/commons/gotest"
	"github.com/allure-framework/allure-go/commons/model"
	"github.com/allure-framework/allure-go/commons/writer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlugin_AddsAllExpectedRuntimeHooks(t *testing.T) {
	cfg := &axiom.Config{SubT: t}

	testallure.Plugin()(cfg)

	assert.Len(t, cfg.Runtime.TestWraps, 1)
	assert.Len(t, cfg.Runtime.StepWraps, 1)
	assert.Len(t, cfg.Runtime.SetupWraps, 1)
	assert.Len(t, cfg.Runtime.TeardownWraps, 1)
	assert.Len(t, cfg.Runtime.ArtefactSinks, 1)
	assert.Len(t, cfg.Runtime.EventSinks, 1)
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

func TestPlugin_ReportsTestStepsAndArtefacts(t *testing.T) {
	memoryWriter := writer.NewInMemoryWriter()
	c := axiom.NewCase(
		axiom.WithCaseID("AUTH-1"),
		axiom.WithCaseName("user can login"),
		axiom.WithCaseDescription("Valid credentials create a session."),
		axiom.WithCaseMeta(
			axiom.WithMetaOwner("auth-team"),
			axiom.WithMetaFeature("login"),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
		),
	)

	newAllureRunner(memoryWriter).RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Setup("prepare user", func() {})
		cfg.Step("send request", func() {
			cfg.Artefact(axiom.Artefact{
				Name: "request.json",
				Type: axiom.ArtefactTypeJSON,
				Data: []byte(`{"user":"alice"}`),
			})
			cfg.Step("validate status", func() {})
		})
		cfg.Teardown("remove user", func() {})
	})

	snapshot := memoryWriter.Snapshot()
	require.Len(t, snapshot.Results, 1)

	result := snapshot.Results[0]
	assert.Equal(t, "user can login", result.Name)
	assert.Equal(t, "Valid credentials create a session.", result.Description)
	assert.Equal(t, model.StatusPassed, result.Status)
	assertLabelValues(t, result.Labels, "ALLURE_ID", "AUTH-1")
	assertLabelValues(t, result.Labels, "owner", "auth-team")
	assertLabelValues(t, result.Labels, "feature", "login")
	assertLabelValues(t, result.Labels, "severity", "critical")

	require.Len(t, result.Steps, 3)
	assert.Equal(t, "prepare user", result.Steps[0].Name)
	assert.Equal(t, "send request", result.Steps[1].Name)
	assert.Equal(t, "remove user", result.Steps[2].Name)
	require.Len(t, result.Steps[1].Steps, 1)
	assert.Equal(t, "validate status", result.Steps[1].Steps[0].Name)

	require.Len(t, result.Steps[1].Attachments, 1)
	attachment := result.Steps[1].Attachments[0]
	assert.Equal(t, "request.json", attachment.Name)
	assert.Equal(t, "application/json", attachment.Type)
	assert.JSONEq(t, `{"user":"alice"}`, string(snapshot.Attachments[attachment.Source]))
}

func TestPlugin_ReportsFixtureCleanupArtefacts(t *testing.T) {
	memoryWriter := writer.NewInMemoryWriter()
	runner := newAllureRunner(memoryWriter,
		axiom.WithRunnerFixture("report", func(cfg *axiom.Config) (any, func(), error) {
			return struct{}{}, func() {
				cfg.Artefact(axiom.NewTextArtefact("final-report.txt", "finished"))
			}, nil
		}),
	)

	runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("fixture cleanup is reported")), func(cfg *axiom.Config) {
		axiom.GetFixture[struct{}](cfg, "report")
	})

	snapshot := memoryWriter.Snapshot()
	require.Len(t, snapshot.Results, 1)
	require.Len(t, snapshot.Results[0].Attachments, 1)

	attachment := snapshot.Results[0].Attachments[0]
	assert.Equal(t, "final-report.txt", attachment.Name)
	assert.Equal(t, "text/plain", attachment.Type)
	assert.Equal(t, "finished", string(snapshot.Attachments[attachment.Source]))
}

func TestPlugin_ReportsFixtureCleanupAsTeardownStep(t *testing.T) {
	memoryWriter := writer.NewInMemoryWriter()
	runner := newAllureRunner(memoryWriter,
		axiom.WithRunnerFixture("report", func(cfg *axiom.Config) (any, func(), error) {
			return struct{}{}, func() {
				cfg.Teardown("finalize flow report", func() {
					cfg.Artefact(axiom.NewTextArtefact("flow-result.txt", "finished"))
				})
			}, nil
		}),
	)

	runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("fixture cleanup teardown is reported")), func(cfg *axiom.Config) {
		axiom.GetFixture[struct{}](cfg, "report")
	})

	snapshot := memoryWriter.Snapshot()
	require.Len(t, snapshot.Results, 1)
	require.Len(t, snapshot.Results[0].Steps, 1)

	teardown := snapshot.Results[0].Steps[0]
	assert.Equal(t, "finalize flow report", teardown.Name)
	assert.Equal(t, model.StatusPassed, teardown.Status)
	require.Len(t, teardown.Attachments, 1)

	attachment := teardown.Attachments[0]
	assert.Equal(t, "flow-result.txt", attachment.Name)
	assert.Equal(t, "text/plain", attachment.Type)
	assert.Equal(t, "finished", string(snapshot.Attachments[attachment.Source]))
}

func TestPlugin_ReportsSetupAndTeardownCalledFromTestHooks(t *testing.T) {
	memoryWriter := writer.NewInMemoryWriter()
	runner := newAllureRunner(memoryWriter,
		axiom.WithRunnerHooks(
			axiom.WithBeforeTest(func(cfg *axiom.Config) {
				cfg.Setup("prepare hook state", func() {})
			}),
			axiom.WithAfterTest(func(cfg *axiom.Config) {
				cfg.Teardown("release hook state", func() {})
			}),
		),
	)

	runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("hook lifecycle is reported")), func(cfg *axiom.Config) {
		cfg.Step("test body", func() {})
	})

	snapshot := memoryWriter.Snapshot()
	require.Len(t, snapshot.Results, 1)
	require.Len(t, snapshot.Results[0].Steps, 3)
	assert.Equal(t, "prepare hook state", snapshot.Results[0].Steps[0].Name)
	assert.Equal(t, "test body", snapshot.Results[0].Steps[1].Name)
	assert.Equal(t, "release hook state", snapshot.Results[0].Steps[2].Name)
}

func TestPlugin_ParallelCasesKeepContextsIsolated(t *testing.T) {
	memoryWriter := writer.NewInMemoryWriter()
	var started sync.WaitGroup
	started.Add(2)

	runner := axiom.NewRunner(
		axiom.WithRunnerParallel(axiom.WithParallelEnabled()),
		axiom.WithRunnerFixture("report", func(cfg *axiom.Config) (any, func(), error) {
			caseName := cfg.Case.Name
			return struct{}{}, func() {
				cfg.Artefact(axiom.NewTextArtefact(caseName+" cleanup.txt", caseName))
			}, nil
		}),
		axiom.WithRunnerPlugins(
			testallure.Plugin(allure.WithWriter(memoryWriter)),
		),
	)

	t.Run("parallel cases", func(t *testing.T) {
		for _, name := range []string{"alpha", "beta"} {
			name := name
			testCase := axiom.NewCase(axiom.WithCaseName(name))
			runner.RunCase(t, testCase, func(cfg *axiom.Config) {
				axiom.GetFixture[struct{}](cfg, "report")
				started.Done()
				started.Wait()

				cfg.Step(name+" step", func() {
					cfg.Artefact(axiom.Artefact{
						Name: name + ".txt",
						Type: axiom.ArtefactTypeText,
						Data: []byte(name),
					})
				})
			})
		}
	})

	snapshot := memoryWriter.Snapshot()
	require.Len(t, snapshot.Results, 2)

	results := map[string]model.TestResult{}
	for _, result := range snapshot.Results {
		results[result.Name] = result
	}

	for _, name := range []string{"alpha", "beta"} {
		result, ok := results[name]
		require.True(t, ok, "missing result for %q", name)
		require.Len(t, result.Steps, 1)
		assert.Equal(t, name+" step", result.Steps[0].Name)
		require.Len(t, result.Steps[0].Attachments, 1)

		attachment := result.Steps[0].Attachments[0]
		assert.Equal(t, name+".txt", attachment.Name)
		assert.Equal(t, name, string(snapshot.Attachments[attachment.Source]))

		require.Len(t, result.Attachments, 1)
		cleanupAttachment := result.Attachments[0]
		assert.Equal(t, name+" cleanup.txt", cleanupAttachment.Name)
		assert.Equal(t, name, string(snapshot.Attachments[cleanupAttachment.Source]))
	}
}

func newAllureRunner(memoryWriter *writer.InMemoryWriter, options ...axiom.RunnerOption) *axiom.Runner {
	plugin := axiom.WithRunnerPlugins(testallure.Plugin(allure.WithWriter(memoryWriter)))
	return axiom.NewRunner(append(options, plugin)...)
}

func TestPlugin_OperationValuesReachInstalledPluginInsideAllureStep(t *testing.T) {
	role := axiom.NewOperationKey[string]("example/assertions.role")
	memoryWriter := writer.NewInMemoryWriter()
	observer := axiom.Plugin(func(cfg *axiom.Config) {
		cfg.Runtime.EmitStepWrap(func(step axiom.Operation, next axiom.StepAction) axiom.StepAction {
			return func() {
				if value, ok := role.TryGet(step); ok && value == "check" {
					cfg.Artefact(axiom.NewTextArtefact("role", value))
				}
				next()
			}
		})
	})
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(
		testallure.Plugin(allure.WithWriter(memoryWriter)), observer,
	))
	runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("operation values")), func(cfg *axiom.Config) {
		cfg.Step("same name", func() {
			cfg.Step("same name", func() {}, role.Value("check"))
		}, role.Value("group"))
	})
	snapshot := memoryWriter.Snapshot()
	require.Len(t, snapshot.Results, 1)
	require.Len(t, snapshot.Results[0].Steps, 1)
	group := snapshot.Results[0].Steps[0]
	assert.Empty(t, group.Attachments)
	require.Len(t, group.Steps, 1)
	check := group.Steps[0]
	assert.Equal(t, group.Name, check.Name)
	require.Len(t, check.Attachments, 1)
	assert.Equal(t, "check", string(snapshot.Attachments[check.Attachments[0].Source]))
}
