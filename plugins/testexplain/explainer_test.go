package testexplain_test

import (
	"sync"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testexplain"
	"github.com/stretchr/testify/require"
)

func TestExplainerSnapshot_IsIndependent(t *testing.T) {
	explainer := testexplain.NewExplainer()
	runner := axiom.NewRunner(axiom.WithRunnerMeta(axiom.WithMetaEpic("base")))
	joined := runner.Join(axiom.NewRunner(axiom.WithRunnerMeta(axiom.WithMetaFeature("users"))))
	explanation := testexplain.ExplainRunner(joined)
	explainer.Record(explanation)
	explanation.Meta.Epic = "changed before snapshot"

	snapshot := explainer.Snapshot()
	snapshot[0].Kind = testexplain.ExplanationKindConfig
	snapshot[0].Meta.Epic = "changed"
	snapshot[0].Runner.Meta.Epic = "changed"
	snapshot[0].Runner.Parent.Meta.Epic = "changed"

	again := explainer.Snapshot()
	require.Equal(t, testexplain.ExplanationKindRunner, again[0].Kind)
	require.Equal(t, "base", again[0].Meta.Epic)
	require.Equal(t, "base", again[0].Runner.Meta.Epic)
	require.Equal(t, "base", again[0].Runner.Parent.Meta.Epic)
}

func TestExplainer_ConcurrentRecordAndSnapshot(t *testing.T) {
	const count = 32
	explainer := testexplain.NewExplainer()
	var workers sync.WaitGroup
	for range count {
		workers.Go(func() {
			explainer.Record(testexplain.Explanation{Kind: testexplain.ExplanationKindConfig})
			_ = explainer.Snapshot()
		})
	}
	workers.Wait()
	require.Len(t, explainer.Snapshot(), count)
}
