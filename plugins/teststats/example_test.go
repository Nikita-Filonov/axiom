package teststats_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/teststats"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatsExample(t *testing.T) {
	dir := t.TempDir()
	stats := teststats.NewStats()
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			teststats.Plugin(
				teststats.WithStats(stats),
				teststats.WithOutputDir(dir),
			),
		),
	)

	t.Run("Profiles", func(t *testing.T) {
		c := axiom.NewCase(axiom.WithCaseName("Read profile"))
		runner.RunCase(t, c, func(cfg *axiom.Config) {
			cfg.T().Log("Profile loaded")
		})
		assert.Equal(t, 1, stats.Summary().Runs.Passed)
	})

	// The parent test has finished its cleanups. The saved attempt is now final.
	results, err := teststats.Load(dir)
	require.NoError(t, err)
	require.False(t, results.Incomplete())
	assert.Equal(t, 1, results.Stats.Summary().Runs.Passed)
}
