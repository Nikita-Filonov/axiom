package axiom_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCleanupPolicy_UnsetFieldsStayInheritable(t *testing.T) {
	assert.Equal(t, axiom.CleanupPolicy{}, axiom.NewCleanupPolicy())

	runner := axiom.NewRunner()
	testCase := axiom.NewCase()
	cfg := runner.BuildConfig(t, &testCase)

	assert.Equal(t, axiom.FixturePolicy{}, cfg.Fixtures.Policy)
	assert.Equal(t, axiom.FixturePolicy{}, runner.Fixtures.Policy)
	assert.Equal(t, axiom.ResourcePolicy{}, runner.Resources.Policy)
}

func TestCleanupPolicy_Merge(t *testing.T) {
	base := axiom.NewCleanupPolicy(
		axiom.WithCleanupOrder(axiom.CleanupOrderFIFO),
		axiom.WithCleanupPanic(axiom.CleanupPanicContinue),
		axiom.WithCleanupPriority(func(string) int { return 5 }),
	)
	override := axiom.NewCleanupPolicy(
		axiom.WithCleanupOrder(axiom.CleanupOrderLIFO),
		axiom.WithCleanupPriority(nil),
	)

	merged := base.Merge(override)
	assert.Equal(t, axiom.CleanupOrderLIFO, merged.Order)
	assert.Equal(t, axiom.CleanupPanicContinue, merged.Panic)
	require.NotNil(t, merged.Priority)
	assert.Equal(t, 5, merged.Priority("db"))

	final := merged.Merge(axiom.NewCleanupPolicy(
		axiom.WithCleanupPanic(axiom.CleanupPanicFailFast),
		axiom.WithCleanupPriority(func(string) int { return -1 }),
	))
	assert.Equal(t, axiom.CleanupOrderLIFO, final.Order)
	assert.Equal(t, axiom.CleanupPanicFailFast, final.Panic)
	require.NotNil(t, final.Priority)
	assert.Equal(t, -1, final.Priority("db"))

	assert.Equal(t, axiom.CleanupOrderFIFO, base.Order)
	assert.Equal(t, 5, merged.Priority("db"))
	assert.Nil(t, override.Priority)
}

func TestCleanupPolicy_InvalidOrder(t *testing.T) {
	assert.PanicsWithValue(t, `axiom: invalid cleanup order "unknown"`, func() {
		axiom.NewCleanupPolicy(axiom.WithCleanupOrder("unknown"))
	})
}

func TestCleanupPolicy_InvalidPanic(t *testing.T) {
	assert.PanicsWithValue(t, `axiom: invalid cleanup panic mode "unknown"`, func() {
		axiom.NewCleanupPolicy(axiom.WithCleanupPanic("unknown"))
	})
}

func TestCleanupPolicy_CopyAndJoin(t *testing.T) {
	cleanup := []axiom.CleanupOption{
		axiom.WithCleanupOrder(axiom.CleanupOrderFIFO),
		axiom.WithCleanupPanic(axiom.CleanupPanicContinue),
	}

	base := axiom.NewRunner(
		axiom.WithRunnerFixturePolicy(axiom.WithFixtureCleanup(cleanup...)),
		axiom.WithRunnerResourcePolicy(
			axiom.WithResourceJoin(axiom.WithJoinMode(axiom.JoinModeBorrow)),
			axiom.WithResourceCleanup(cleanup...),
		),
	)
	overlay := axiom.NewRunner(
		axiom.WithRunnerResourcePolicy(
			axiom.WithResourceCleanup(axiom.WithCleanupOrder(axiom.CleanupOrderLIFO)),
		),
	)

	inherited := base.Copy().Join(axiom.NewRunner())
	assert.Equal(t, base.Fixtures.Policy, inherited.Fixtures.Policy)
	assert.Equal(t, base.Resources.Policy, inherited.Resources.Policy)

	joined := base.Join(overlay)
	assert.Equal(t, axiom.CleanupOrderFIFO, joined.Fixtures.Policy.Cleanup.Order)
	assert.Equal(t, axiom.CleanupOrderLIFO, joined.Resources.Policy.Cleanup.Order)
	assert.Equal(t, axiom.CleanupPanicContinue, joined.Resources.Policy.Cleanup.Panic)
	assert.Equal(t, axiom.JoinModeBorrow, joined.Resources.Policy.Join.Mode)
	assert.Equal(t, axiom.CleanupOrderFIFO, base.Resources.Policy.Cleanup.Order)
}
