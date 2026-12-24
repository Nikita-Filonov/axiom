package teststats_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/teststats"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlugin_SharesOneRecorderAcrossCollectors(t *testing.T) {
	first, second := teststats.NewStats(), teststats.NewStats()
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			teststats.Plugin(teststats.WithStats(first)),
			teststats.Plugin(teststats.WithStats(second)),
		),
	)
	c := axiom.NewCase(
		axiom.WithCasePlugins(teststats.Plugin(teststats.WithStats(first))),
	)

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		assert.Len(cfg.T(), cfg.Runtime.EventSinks, 1)
	})

	require.Len(t, first.Attempts(), 1)
	require.Len(t, second.Attempts(), 1)
	assert.Equal(t, first.Attempts()[0].RunID, second.Attempts()[0].RunID)
}
