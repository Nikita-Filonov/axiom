package testtracing_test

import (
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testtracing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTrace_Trees(t *testing.T) {
	db := axiom.DefineFixture("db", func(cfg *axiom.Config) (int, func(), error) {
		cfg.Log(axiom.NewInfoLog("ready"))
		return 1, func() {}, nil
	})

	trace := testtracing.NewTrace()
	runner := axiom.NewRunner(
		axiom.WithRunnerFixtures(db),
		axiom.WithRunnerPlugins(
			testtracing.Plugin(testtracing.WithTrace(trace)),
		),
	)
	c := axiom.NewCase(axiom.WithCaseName("registration"), axiom.WithCaseID("C1"))

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Setup("prepare", func() { db.Get(cfg) })
		cfg.Step("request", func() {
			cfg.Step("request", func() {
				db.Get(cfg)
				cfg.Event(axiom.NewEvent("http.response", axiom.WithEventMessage("201")))
			})
			cfg.Assert(axiom.NewEqualAssert(201, 201, "status code"))
			cfg.Artefact(axiom.NewTextArtefact("response", "contents"))
		})
		cfg.Teardown("delete", func() {})
		cfg.T().Cleanup(func() { cfg.Log(axiom.NewInfoLog("last")) })
	})

	records := trace.Snapshot()
	require.Len(t, records, 1)
	attempt := records[0].Attempt
	require.NotNil(t, attempt.Outcome)
	trees := trace.Trees()
	require.Len(t, trees, 1)
	tree := trees[0]
	assert.Equal(t, c.ID, tree.CaseID)
	assert.Equal(t, c.Name, tree.Name)
	assert.NotEmpty(t, tree.RunID)
	assert.Equal(t, attempt.RunID, tree.RunID)
	assert.Equal(t, 1, tree.Attempt)
	assert.Equal(t, attempt.Outcome.TestName, tree.TestName)
	assert.Equal(t, axiom.AttemptPassed, tree.Status)
	assert.Equal(t, attempt.Outcome.CleanupAt.Sub(attempt.Outcome.StartedAt), tree.Duration)

	require.Len(t, tree.Children, 5)
	setup, step := tree.Children[0], tree.Children[1]
	assert.Equal(t, "setup", setup.Kind)
	require.Len(t, setup.Children, 1)
	fixture := setup.Children[0]
	assert.Equal(t, "fixture.setup", fixture.Kind)
	assert.Equal(t, []testtracing.Node{{Kind: "log", Name: "info", Message: "ready"}}, fixture.Children)
	assert.Equal(t, "request", step.Name)
	require.Len(t, step.Children, 3)
	assert.Equal(t, "request", step.Children[0].Name)
	assert.Equal(t, []testtracing.Node{
		{Kind: "fixture.cache.hit", Name: "db"},
		{Kind: "http.response", Message: "201"},
	}, step.Children[0].Children)
	assert.Equal(t, testtracing.Node{Kind: "assert", Name: "equal", Message: "status code"}, step.Children[1])
	assert.Equal(t, testtracing.Node{Kind: "artefact", Name: "text", Message: "response"}, step.Children[2])
	assert.Equal(t, "teardown", tree.Children[2].Kind)
	assert.Equal(t, "fixture.cleanup", tree.Children[3].Kind)
	assert.Equal(t, testtracing.Node{Kind: "log", Name: "info", Message: "last"}, tree.Children[4])
}

func TestTrace_IndependentTrees(t *testing.T) {
	trace := testtracing.NewTrace()
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(testtracing.Plugin(testtracing.WithTrace(trace))),
	)
	runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("registration")), func(cfg *axiom.Config) {
		cfg.Step("request", func() { cfg.Log(axiom.NewInfoLog("sent")) })
	})

	records := trace.Snapshot()
	records[0].Attempt.Outcome.Status = axiom.AttemptFailed
	trees := trace.Trees()
	trees[0].Children[0].Children[0].Message = "changed"

	again := trace.Trees()[0]
	assert.Equal(t, axiom.AttemptPassed, again.Status)
	assert.Equal(t, "sent", again.Children[0].Children[0].Message)
}

func TestTrace_PendingTree(t *testing.T) {
	trace := testtracing.NewTrace()
	cfg := &axiom.Config{}
	testtracing.Plugin(testtracing.WithTrace(trace))(cfg)
	cfg.Event(axiom.Event{Type: axiom.EventTypeStepStart, Name: "first", Time: "2026-01-01T00:00:00Z"})
	before := trace.Trees()[0]
	assert.Empty(t, before.Status)
	assert.True(t, before.Children[0].Incomplete)

	cfg.Event(axiom.Event{Type: axiom.EventTypeStepFinish, Name: "first", Time: "2026-01-01T00:00:01Z"})
	after := trace.Trees()[0]
	assert.False(t, after.Children[0].Incomplete)
	assert.Equal(t, time.Second, after.Children[0].Duration)
	assert.True(t, before.Children[0].Incomplete)
}

func TestTrace_ExcludedCaseIsRawOnly(t *testing.T) {
	trace := testtracing.NewTrace()
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(testtracing.Plugin(testtracing.WithTrace(trace))),
	)
	c := axiom.NewCase(
		axiom.WithCaseName("filtered"),
		axiom.WithCasePlugins(func(cfg *axiom.Config) { cfg.Attempt.Exclude("disabled") }),
	)
	runner.RunCase(t, c, func(*axiom.Config) { t.Error("excluded case ran") })
	records := trace.Snapshot()
	require.Len(t, records, 1)
	assert.Equal(t, axiom.EventTypeCaseExcluded, records[0].Events[0].Type)
	assert.Nil(t, records[0].Attempt.Outcome)
	assert.Empty(t, trace.Trees())
}
