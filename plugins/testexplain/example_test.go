package testexplain_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testexplain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExplainExample(t *testing.T) {
	explainer := testexplain.NewExplainer()
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(testexplain.Plugin(explainer)),
		axiom.WithRunnerRetry(axiom.WithRetryTimes(2)),
	)

	c := axiom.NewCase(
		axiom.WithCaseName("Read profile"),
		axiom.WithCaseRetry(axiom.WithRetryTimes(3)),
	)
	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.T().Log("Profile loaded on the first attempt")
	})

	// Compare the original settings with the effective retry limit.
	snapshots := explainer.Snapshot()
	require.Len(t, snapshots, 1)
	snapshot := snapshots[0]
	assert.Equal(t, 2, snapshot.Runner.Retry.Times)
	assert.Equal(t, 3, snapshot.Case.Retry.Times)
	assert.Equal(t, 3, snapshot.Retry.Times)
}
