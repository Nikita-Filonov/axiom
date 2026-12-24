package testexplain_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testexplain"
	"github.com/stretchr/testify/require"
)

func TestPlugin_RecordsExplanationBeforeTest(t *testing.T) {
	explainer := testexplain.NewExplainer()
	runner := axiom.NewRunner(
		axiom.WithRunnerMeta(axiom.WithMetaEpic("before")),
		axiom.WithRunnerPlugins(testexplain.Plugin(explainer)),
	)

	called := false
	runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("case")), func(current *axiom.Config) {
		called = true
		current.Meta.Epic = "after"
	})

	require.True(t, called)

	snapshot := explainer.Snapshot()
	require.Len(t, snapshot, 1)
	require.Equal(t, testexplain.ExplanationKindConfig, snapshot[0].Kind)
	require.Equal(t, "before", snapshot[0].Meta.Epic)
}

func TestPlugin_EachInstallationRecordsASnapshot(t *testing.T) {
	explainer := testexplain.NewExplainer()
	plugin := testexplain.Plugin(explainer)
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(plugin))
	c := axiom.NewCase(axiom.WithCasePlugins(plugin))

	runner.RunCase(t, c, func(*axiom.Config) {})

	require.Len(t, explainer.Snapshot(), 2)
}

func TestPlugin_ParallelCasesShareResourceDefinitions(t *testing.T) {
	explainer := testexplain.NewExplainer()
	database := axiom.DefineResource("database", func(*axiom.Runner) (int, func(), error) {
		return 1, func() {}, nil
	})
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(testexplain.Plugin(explainer)),
		axiom.WithRunnerResources(database),
		axiom.WithRunnerParallel(axiom.WithParallelEnabled()),
	)

	t.Run("parallel", func(t *testing.T) {
		runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("read configuration")), func(*axiom.Config) {})
		runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("open database")), func(cfg *axiom.Config) {
			database.Get(cfg.Runner)
		})
	})

	snapshots := explainer.Snapshot()
	require.Len(t, snapshots, 2)
	for _, snapshot := range snapshots {
		require.Equal(t, []string{"database"}, snapshot.Resources)
		require.Equal(t, snapshot.Resources, snapshot.Runner.Resources)
	}
}

func TestPlugin_RecordsRealAttemptAfterCasePlugins(t *testing.T) {
	explainer := testexplain.NewExplainer()
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(testexplain.Plugin(explainer)))
	c := axiom.NewCase(
		axiom.WithCaseName("recorded attempt"),
		axiom.WithCasePlugins(func(cfg *axiom.Config) {
			cfg.Meta.Epic = "set by case plugin"
			cfg.Runtime.EmitTBWrap(explainTBWrap)
			cfg.Runtime.EmitAttemptSink(explainAttemptSink)
		}),
	)
	runner.RunCase(t, c, func(cfg *axiom.Config) {})

	snapshots := explainer.Snapshot()
	require.Len(t, snapshots, 1)
	snapshot := snapshots[0]
	require.Equal(t, "recorded attempt", snapshot.Case.Name)
	require.Equal(t, "set by case plugin", snapshot.Meta.Epic)

	// Callbacks installed by a plugin belong only to the merged runtime.
	require.Equal(t, 1, snapshot.Runtime.TBWraps.Count)
	require.Equal(t, 1, snapshot.Runtime.AttemptSinks.Count)
	require.Zero(t, snapshot.Case.Runtime.TBWraps.Count)
	require.Zero(t, snapshot.Case.Runtime.AttemptSinks.Count)
	require.Zero(t, snapshot.Runner.Runtime.TBWraps.Count)
	require.Zero(t, snapshot.Runner.Runtime.AttemptSinks.Count)
}
