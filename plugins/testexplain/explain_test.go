package testexplain_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testexplain"
	"github.com/stretchr/testify/require"
)

func explainPluginZ(*axiom.Config)             {}
func explainPluginA(*axiom.Config)             {}
func explainTBWrap(next testing.TB) testing.TB { return next }
func explainAttemptSink(axiom.Attempt)         {}

func TestExplainRunner_IncludesRunnerShape(t *testing.T) {
	runnerPlugin := func(cfg *axiom.Config) {}
	r := axiom.NewRunner(
		axiom.WithRunnerFixture("fixture", func(cfg *axiom.Config) (any, func(), error) {
			return "fixture", nil, nil
		}),
		axiom.WithRunnerResource("resource", func(r *axiom.Runner) (any, func(), error) {
			return "resource", nil, nil
		}),
		axiom.WithRunnerPlugins(runnerPlugin),
		axiom.WithRunnerHooks(
			axiom.WithBeforeAll(func(r *axiom.Runner) {}),
			axiom.WithAfterAll(func(r *axiom.Runner) {}),
		),
		axiom.WithRunnerRuntime(
			axiom.WithRuntimeEventSink(func(e axiom.Event) {}),
		),
		axiom.WithRunnerContext(axiom.WithContextData("key", "value")),
		axiom.WithRunnerRetry(axiom.WithRetryTimes(2)),
		axiom.WithRunnerParallel(axiom.WithParallelEnabled()),
	)

	explanation := testexplain.ExplainRunner(r)

	require.Equal(t, testexplain.ExplanationKindRunner, explanation.Kind)
	require.Len(t, explanation.Runner.Fixtures, 1)
	require.Equal(t, "fixture", explanation.Runner.Fixtures[0])
	require.Len(t, explanation.Runner.Resources, 1)
	require.Equal(t, "resource", explanation.Runner.Resources[0])
	require.Equal(t, 1, explanation.Plugins.Total)
	require.Equal(t, 1, explanation.Hooks.BeforeAll.Count)
	require.Equal(t, 1, explanation.Hooks.AfterAll.Count)
	require.Equal(t, 1, explanation.Runtime.EventSinks.Count)
	require.Equal(t, 2, explanation.Retry.Times)
	require.True(t, explanation.Parallel.Enabled)
	require.Len(t, explanation.Context.DataKeys, 1)
	require.Equal(t, "key", explanation.Context.DataKeys[0])

	explanation.Fixtures[0] = "changed"
	explanation.Resources[0] = "changed"
	require.Equal(t, []string{"fixture"}, explanation.Runner.Fixtures)
	require.Equal(t, []string{"resource"}, explanation.Runner.Resources)
}

func TestExplainRunner_PanicsOnNilRunner(t *testing.T) {
	require.PanicsWithValue(t, "explain: nil *axiom.Runner", func() {
		testexplain.ExplainRunner(nil)
	})
}

func TestExplainRunner_MarksCyclicSource(t *testing.T) {
	runner := axiom.NewRunner()
	runner.Parent = runner

	explanation := testexplain.ExplainRunner(runner)
	require.NotNil(t, explanation.Runner.Parent)
	require.True(t, explanation.Runner.Parent.Runner.Cycle)
}

func TestExplainRunner_PreservesPluginOrderAcrossJoin(t *testing.T) {
	base := axiom.NewRunner(axiom.WithRunnerPlugins(explainPluginZ))
	overlay := axiom.NewRunner(axiom.WithRunnerPlugins(explainPluginA))
	explanation := testexplain.ExplainRunner(base.Join(overlay))

	names := explanation.Plugins.Runner.Names
	require.Len(t, names, 2)
	require.True(t, strings.HasSuffix(names[0], ".explainPluginZ"))
	require.True(t, strings.HasSuffix(names[1], ".explainPluginA"))
	require.Equal(t, 1, explanation.Runner.Parent.Plugins.Runner.Count)
	require.Equal(t, 1, explanation.Runner.Overlay.Plugins.Runner.Count)
}

func TestExplainRunner_SharedSourceAndCycle(t *testing.T) {
	root := axiom.NewRunner()
	shared := axiom.NewRunner()
	root.Parent = shared
	root.Overlay = shared

	explanation := testexplain.ExplainRunner(root)
	require.False(t, explanation.Runner.Parent.Runner.Cycle)
	require.False(t, explanation.Runner.Overlay.Runner.Cycle)

	shared.Parent = root
	explanation = testexplain.ExplainRunner(root)
	require.True(t, explanation.Runner.Parent.Runner.Parent.Runner.Cycle)
	require.True(t, explanation.Runner.Overlay.Runner.Parent.Runner.Cycle)
	_, err := json.Marshal(explanation)
	require.NoError(t, err)
}

func TestExplainConfig_IncludesRuntimeCallbacksInRegistrationOrder(t *testing.T) {
	runner := axiom.NewRunner(
		axiom.WithRunnerRuntime(
			axiom.WithRuntimeTBWrap(explainTBWrap),
			axiom.WithRuntimeEventSink(func(axiom.Event) {}),
			axiom.WithRuntimeAttemptSink(explainAttemptSink),
		),
	)
	c := axiom.NewCase(
		axiom.WithCaseRuntime(
			axiom.WithRuntimeTBWrap(func(next testing.TB) testing.TB { return next }),
			axiom.WithRuntimeAttemptSink(func(axiom.Attempt) {}),
		),
	)

	var explanation testexplain.Explanation
	runner.RunCase(t, c, func(cfg *axiom.Config) { explanation = testexplain.ExplainConfig(cfg) })

	base := explanation.Runner.Runtime
	local := explanation.Case.Runtime
	merged := explanation.Runtime
	require.Equal(t, 1, merged.EventSinks.Count)

	require.Equal(t, 1, base.TBWraps.Count)
	require.Equal(t, 1, local.TBWraps.Count)
	require.Equal(t, 2, merged.TBWraps.Count)
	require.Len(t, merged.TBWraps.Names, 2)
	require.Equal(t, slices.Concat(base.TBWraps.Names, local.TBWraps.Names), merged.TBWraps.Names)

	require.Equal(t, 1, base.AttemptSinks.Count)
	require.Equal(t, 1, local.AttemptSinks.Count)
	require.Equal(t, 2, merged.AttemptSinks.Count)
	require.Len(t, merged.AttemptSinks.Names, 2)
	require.Equal(t, slices.Concat(base.AttemptSinks.Names, local.AttemptSinks.Names), merged.AttemptSinks.Names)

	data, err := json.Marshal(merged)
	require.NoError(t, err)
	require.Contains(t, string(data), `"tbWraps":`)
	require.Contains(t, string(data), `"attemptSinks":`)
}

func TestExplainConfig_IncludesJoinHistory(t *testing.T) {
	base := axiom.NewRunner(
		axiom.WithRunnerMeta(axiom.WithMetaEpic("base")),
		axiom.WithRunnerRetry(axiom.WithRetryTimes(2)),
	)
	overlayBase := axiom.NewRunner()
	overlay := overlayBase.Join(axiom.NewRunner(axiom.WithRunnerRetry(axiom.WithRetryTimes(3))))
	joined := base.Join(overlay)
	base.Retry.Times = 9
	overlay.Retry.Times = 9

	c := axiom.NewCase(
		axiom.WithCaseMeta(axiom.WithMetaStory("case")),
		axiom.WithCaseRetry(axiom.WithRetryTimes(4)),
	)
	var explanation testexplain.Explanation
	joined.RunCase(t, c, func(cfg *axiom.Config) { explanation = testexplain.ExplainConfig(cfg) })

	require.NotNil(t, explanation.Runner.Parent)
	require.NotNil(t, explanation.Runner.Overlay)
	require.NotNil(t, explanation.Runner.Overlay.Runner.Parent)
	require.NotNil(t, explanation.Runner.Overlay.Runner.Overlay)
	require.Equal(t, "base", explanation.Runner.Parent.Meta.Epic)
	require.Equal(t, 2, explanation.Runner.Parent.Retry.Times)
	require.Equal(t, 3, explanation.Runner.Overlay.Retry.Times)
	require.Equal(t, 3, explanation.Runner.Retry.Times)
	require.Equal(t, 4, explanation.Case.Retry.Times)
	require.Equal(t, 4, explanation.Retry.Times)
	require.Equal(t, "case", explanation.Case.Meta.Story)
	require.Equal(t, "case", explanation.Meta.Story)
	require.Equal(t, "base", explanation.Runner.Meta.Epic)
	_, err := json.Marshal(explanation)
	require.NoError(t, err)
}

func TestExplainConfig_PanicsOnNilConfig(t *testing.T) {
	require.PanicsWithValue(t, "explain: nil *axiom.Config", func() {
		testexplain.ExplainConfig(nil)
	})
}

func TestExplainConfig_ReportsParamTypeAndNilPlugin(t *testing.T) {
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(nil))
	c := axiom.NewCase(
		axiom.WithCaseParams(42),
		axiom.WithCasePlugins(explainPluginA),
	)
	explanation := testexplain.ExplainConfig(&axiom.Config{Runner: runner, Case: &c})

	require.Equal(t, "int", explanation.Case.ParamsType)
	require.Equal(t, 1, explanation.Plugins.Runner.Count)
	require.Empty(t, explanation.Plugins.Runner.Names)
	require.Equal(t, 1, explanation.Plugins.Case.Count)
	require.Equal(t, 2, explanation.Plugins.Total)
}

func TestExplainConfig_EmptySourcesAndTypedNilParams(t *testing.T) {
	empty := testexplain.ExplainConfig(&axiom.Config{})
	require.Equal(t, testexplain.ExplanationKindConfig, empty.Kind)
	require.NotNil(t, empty.Runner)
	require.Nil(t, empty.Case)
	require.Equal(t, []string{}, empty.Resources)
	require.Equal(t, []string{}, empty.Fixtures)
	require.Equal(t, 0, empty.Plugins.Total)

	var params *int
	c := axiom.NewCase(axiom.WithCaseParams(params))
	explanation := testexplain.ExplainConfig(&axiom.Config{Case: &c})
	require.Equal(t, "*int", explanation.Case.ParamsType)
}
