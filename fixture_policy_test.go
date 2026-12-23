package axiom_test

import (
	"errors"
	"os"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFixturePolicy_InvalidCleanup(t *testing.T) {
	const message = `axiom: invalid cleanup order "unknown"`

	invalid := func(p *axiom.FixturePolicy) { p.Cleanup.Order = "unknown" }
	assert.PanicsWithValue(t, message, func() { axiom.NewFixturePolicy(invalid) })

	var fixtures axiom.Fixtures
	invalid(&fixtures.Policy)
	assert.PanicsWithValue(t, message, fixtures.Normalize)
}

func TestFixturePolicy_RepeatedOptions(t *testing.T) {
	policy := axiom.NewFixturePolicy(
		axiom.WithFixtureCleanup(axiom.WithCleanupOrder(axiom.CleanupOrderFIFO)),
		axiom.WithFixtureCleanup(axiom.WithCleanupPanic(axiom.CleanupPanicContinue)),
	)

	assert.Equal(t, axiom.CleanupOrderFIFO, policy.Cleanup.Order)
	assert.Equal(t, axiom.CleanupPanicContinue, policy.Cleanup.Panic)
}

func TestFixturePolicy_Panic(t *testing.T) {
	var cleaned []string

	db := fixtureWithCleanup("db", func() { cleaned = append(cleaned, "db") })
	client := fixtureWithCleanup("client", func() { panic("close client") })

	runner := axiom.NewRunner(
		axiom.WithRunnerFixtures(db, client),
		axiom.WithRunnerFixturePolicy(
			axiom.WithFixtureCleanup(axiom.WithCleanupPanic(axiom.CleanupPanicContinue)),
		),
	)

	use := axiom.UseFixtures("db", "client")

	inherited := axiom.NewCase()
	cfg := runner.BuildConfig(t, &inherited)
	use(cfg)

	assert.PanicsWithValue(t, "close client", func() { cfg.Fixtures.Teardown(cfg) })
	assert.Equal(t, []string{"db"}, cleaned)
	assert.Empty(t, cfg.Fixtures.Cleanups())

	override := axiom.NewCase(
		axiom.WithCaseFixturePolicy(
			axiom.WithFixtureCleanup(axiom.WithCleanupPanic(axiom.CleanupPanicFailFast)),
		),
	)

	cleaned = nil
	cfg = runner.BuildConfig(t, &override)
	use(cfg)

	assert.PanicsWithValue(t, "close client", func() { cfg.Fixtures.Teardown(cfg) })
	assert.Empty(t, cleaned)
	assert.Empty(t, cfg.Fixtures.Cleanups())
}

func TestFixturePolicy_OrderPerCase(t *testing.T) {
	var cleaned []string

	first := fixtureWithCleanup("first", func() { cleaned = append(cleaned, "first") })
	second := fixtureWithCleanup("second", func() { cleaned = append(cleaned, "second") })

	runner := axiom.NewRunner(
		axiom.WithRunnerFixtures(first, second),
		axiom.WithRunnerFixturePolicy(
			axiom.WithFixtureCleanup(axiom.WithCleanupOrder(axiom.CleanupOrderFIFO)),
		),
	)

	override := axiom.NewCase(
		axiom.WithCaseName("override"),
		axiom.WithCaseFixturePolicy(
			axiom.WithFixtureCleanup(axiom.WithCleanupOrder(axiom.CleanupOrderLIFO)),
		),
	)

	use := axiom.UseFixtures("second", "first", "second")
	runner.RunCase(t, override.Copy(), use)
	assert.Equal(t, []string{"first", "second"}, cleaned)

	cleaned = nil
	runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("inherit")), use)
	assert.Equal(t, []string{"second", "first"}, cleaned)
}

func TestFixturePolicy_PriorityPerCase(t *testing.T) {
	var cleaned []string

	fixture := func(name string) axiom.FixtureDef[string] {
		return fixtureWithCleanup(name, func() { cleaned = append(cleaned, name) })
	}

	priority := map[string]int{"consumer": -1, "database": 1}

	runner := axiom.NewRunner(
		axiom.WithRunnerFixtures(fixture("api"), fixture("database"), fixture("consumer"), fixture("worker")),
		axiom.WithRunnerFixturePolicy(
			axiom.WithFixtureCleanup(
				axiom.WithCleanupPriority(func(name string) int { return priority[name] }),
			),
		),
	)

	use := axiom.UseFixtures("api", "database", "consumer", "worker", "api")
	runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("default order")), use)
	assert.Equal(t, []string{"consumer", "worker", "api", "database"}, cleaned)

	fifo := axiom.NewCase(
		axiom.WithCaseName("inherited priority"),
		axiom.WithCaseFixturePolicy(
			axiom.WithFixtureCleanup(axiom.WithCleanupOrder(axiom.CleanupOrderFIFO)),
		),
	)

	cleaned = nil
	runner.RunCase(t, fifo, use)
	assert.Equal(t, []string{"consumer", "api", "worker", "database"}, cleaned)

	equal := axiom.NewCase(
		axiom.WithCaseName("equal priority"),
		axiom.WithCaseFixturePolicy(
			axiom.WithFixtureCleanup(axiom.WithCleanupPriority(func(string) int { return 0 })),
		),
	)

	cleaned = nil
	runner.RunCase(t, equal, use)
	assert.Equal(t, []string{"worker", "consumer", "database", "api"}, cleaned)
}

func TestFixturePolicy_ParallelCases(t *testing.T) {
	priorities := map[string]int{"worker": -1}
	priority := func(name string) int { return priorities[name] }

	runner := axiom.NewRunner(
		axiom.WithRunnerParallel(axiom.WithParallelEnabled()),
		axiom.WithRunnerFixturePolicy(
			axiom.WithFixtureCleanup(axiom.WithCleanupOrder(axiom.CleanupOrderFIFO)),
		),
		axiom.WithRunnerFixturePolicy(
			axiom.WithFixtureCleanup(axiom.WithCleanupPriority(priority)),
		),
	)

	for _, tc := range []struct {
		name     string
		order    axiom.CleanupOrder
		expected []string
	}{
		{"inherit", "", []string{"worker", "db", "api"}},
		{"override", axiom.CleanupOrderLIFO, []string{"worker", "api", "db"}},
	} {
		var cleaned []string

		fixture := func(name string) axiom.FixtureDef[string] {
			return fixtureWithCleanup(name, func() { cleaned = append(cleaned, name) })
		}

		testCase := axiom.NewCase(
			axiom.WithCaseName(tc.name),
			axiom.WithCaseFixtures(fixture("db"), fixture("api"), fixture("worker")),
			axiom.WithCaseFixturePolicy(
				axiom.WithFixtureCleanup(axiom.WithCleanupOrder(tc.order)),
			),
			axiom.WithCaseFixturePolicy(
				axiom.WithFixtureCleanup(axiom.WithCleanupPanic(axiom.CleanupPanicContinue)),
			),
		)

		runner.RunCase(t, testCase, func(cfg *axiom.Config) {
			cfg.T().Cleanup(func() { assert.Equal(cfg.T(), tc.expected, cleaned) })
			axiom.UseFixtures("db", "api", "worker")(cfg)
		})
	}
}

func TestFixturePolicy_RetryAfterPartialSetup(t *testing.T) {
	output, err := runCaseExecutionHelper(t, "TestFixturePolicy_RetryHelperProcess")

	require.Error(t, err, "the first failed attempt must fail the native test")
	assert.Contains(t, output, `fixture "worker" failed: setup failed`)
	assert.Contains(t, output, "cleanup order=[after db api failed after worker db api passed after-all shared]")
	assert.NotContains(t, output, "WARNING: DATA RACE")
}

func TestFixturePolicy_RetryHelperProcess(t *testing.T) {
	if os.Getenv(caseExecutionHelperEnv) != "1" {
		t.Skip("helper process")
	}

	var order []string
	t.Cleanup(func() { t.Logf("cleanup order=%v", order) })

	shared := resourceWithCleanup("shared", func() { order = append(order, "shared") })
	db := fixtureWithCleanup("db", func() { order = append(order, "db") })
	api := fixtureWithCleanup("api", func() { order = append(order, "api") })
	worker := axiom.DefineFixture("worker", func(cfg *axiom.Config) (string, func(), error) {
		if cfg.Attempt.Number == 1 {
			return "", func() { order = append(order, "failed worker") }, errors.New("setup failed")
		}
		return "worker", func() { order = append(order, "worker") }, nil
	})

	priorities := map[string]int{"worker": -1}

	runner := axiom.NewRunner(
		axiom.WithRunnerRetry(axiom.WithRetryTimes(2)),
		axiom.WithRunnerResources(shared),
		axiom.WithRunnerFixtures(db, api, worker),
		axiom.WithRunnerRuntime(axiom.WithRuntimeAttemptSink(func(attempt axiom.Attempt) {
			order = append(order, string(attempt.Outcome.Status))
		})),
		axiom.WithRunnerHooks(
			axiom.WithAfterTest(func(*axiom.Config) { order = append(order, "after") }),
			axiom.WithAfterAll(func(*axiom.Runner) { order = append(order, "after-all") }),
		),
		axiom.WithRunnerFixturePolicy(
			axiom.WithFixtureCleanup(
				axiom.WithCleanupPriority(func(name string) int { return priorities[name] }),
			),
		),
	)

	testCase := axiom.NewCase(
		axiom.WithCaseName("partial setup"),
		axiom.WithCaseFixturePolicy(
			axiom.WithFixtureCleanup(axiom.WithCleanupOrder(axiom.CleanupOrderFIFO)),
		),
	)

	runner.RunCase(t, testCase, func(cfg *axiom.Config) {
		shared.Get(cfg.Runner)
		db.Get(cfg)
		api.Get(cfg)
		worker.Get(cfg)
	})
}
