package testexplain_test

import (
	"encoding/json"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testexplain"
	"github.com/stretchr/testify/require"
)

func explainBeforeTest(*axiom.Config) {}
func explainEventSink(axiom.Event)    {}

func TestExplainerSnapshot_ClonesRunnerAndCaseDetails(t *testing.T) {
	fixture := func(*axiom.Config) (any, func(), error) { return nil, nil, nil }
	base := axiom.NewRunner(
		axiom.WithRunnerMeta(axiom.WithMetaLabel("owner", "runner")),
		axiom.WithRunnerContext(axiom.WithContextData("z", 1), axiom.WithContextData("a", 2)),
		axiom.WithRunnerFixture("runner", fixture),
		axiom.WithRunnerPlugins(explainPluginZ),
		axiom.WithRunnerHooks(axiom.WithBeforeTest(explainBeforeTest)),
		axiom.WithRunnerRuntime(
			axiom.WithRuntimeTBWrap(explainTBWrap),
			axiom.WithRuntimeEventSink(explainEventSink),
			axiom.WithRuntimeAttemptSink(explainAttemptSink),
		),
	)
	joined := base.Join(axiom.NewRunner())
	c := axiom.NewCase(
		axiom.WithCaseMeta(axiom.WithMetaLabel("owner", "case")),
		axiom.WithCaseContext(axiom.WithContextData("case", 3)),
		axiom.WithCaseFixture("case", fixture),
		axiom.WithCasePlugins(explainPluginA),
		axiom.WithCaseHooks(axiom.WithBeforeTest(explainBeforeTest)),
		axiom.WithCaseRuntime(
			axiom.WithRuntimeTBWrap(explainTBWrap),
			axiom.WithRuntimeEventSink(explainEventSink),
			axiom.WithRuntimeAttemptSink(explainAttemptSink),
		),
	)
	var explanation testexplain.Explanation
	joined.RunCase(t, c, func(cfg *axiom.Config) { explanation = testexplain.ExplainConfig(cfg) })
	require.Equal(t, []string{"case", "runner"}, explanation.Fixtures)
	require.Equal(t, []string{"a", "z"}, explanation.Runner.Context.DataKeys)

	joined.Meta.Labels["owner"][0] = "changed runner"
	c.Meta.Labels["owner"][0] = "changed case"
	delete(joined.Fixtures.Registry, "runner")
	require.Equal(t, []string{"runner"}, explanation.Runner.Meta.Labels["owner"])
	require.Equal(t, []string{"case"}, explanation.Case.Meta.Labels["owner"])
	require.Equal(t, []string{"runner"}, explanation.Runner.Fixtures)

	explainer := testexplain.NewExplainer()
	explainer.Record(explanation)
	expected, err := json.Marshal(explainer.Snapshot())
	require.NoError(t, err)

	explanation.Meta.Labels["owner"][0] = "changed"
	explanation.Runner.Parent.Meta.Labels["owner"][0] = "changed"
	explanation.Case.Meta.Labels["owner"][0] = "changed"
	explanation.Context.DataKeys[0] = "changed"
	explanation.Runner.Fixtures[0] = "changed"
	explanation.Case.Fixtures[0] = "changed"
	explanation.Hooks.BeforeTest.Names[0] = "changed"
	explanation.Runtime.TBWraps.Names[0] = "changed"
	explanation.Runtime.EventSinks.Names[0] = "changed"
	explanation.Runtime.AttemptSinks.Names[0] = "changed"
	explanation.Plugins.Runner.Names[0] = "changed"

	snapshot := explainer.Snapshot()
	snapshot[0].Runner.Meta.Labels["owner"][0] = "changed again"
	snapshot[0].Case.Meta.Labels["owner"][0] = "changed again"
	snapshot[0].Runner.Parent.Meta.Labels["owner"][0] = "changed again"
	snapshot[0].Case.Context.DataKeys[0] = "changed again"
	snapshot[0].Case.Plugins.Names[0] = "changed again"
	snapshot[0].Case.Hooks.BeforeTest.Names[0] = "changed again"
	snapshot[0].Case.Runtime.TBWraps.Names[0] = "changed again"
	snapshot[0].Case.Runtime.EventSinks.Names[0] = "changed again"
	snapshot[0].Case.Runtime.AttemptSinks.Names[0] = "changed again"
	actual, err := json.Marshal(explainer.Snapshot())
	require.NoError(t, err)
	require.Equal(t, expected, actual)
}
