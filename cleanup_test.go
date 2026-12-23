package axiom_test

import (
	"cmp"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func fixtureWithCleanup(name string, cleanup func()) axiom.FixtureDef[string] {
	return axiom.DefineFixture(name, func(*axiom.Config) (string, func(), error) {
		return name, cleanup, nil
	})
}

func resourceWithCleanup(name string, cleanup func()) axiom.ResourceDef[string] {
	return axiom.DefineResource(name, func(*axiom.Runner) (string, func(), error) {
		return name, cleanup, nil
	})
}

func TestCleanup_OnlyRanksRegisteredCallbacks(t *testing.T) {
	var ranked []string
	var cleaned []string

	priority := func(name string) int {
		assert.Empty(t, cleaned)
		ranked = append(ranked, name)
		return 0
	}

	unused := resourceWithCleanup("unused", func() { cleaned = append(cleaned, "unused") })
	readOnly := resourceWithCleanup("read-only", nil)
	db := resourceWithCleanup("db", func() { cleaned = append(cleaned, "db") })
	broken := axiom.DefineResource("broken", func(*axiom.Runner) (string, func(), error) {
		return "", func() { cleaned = append(cleaned, "broken") }, errors.New("setup failed")
	})

	runner := axiom.NewRunner(
		axiom.WithRunnerResources(unused, readOnly, db, broken),
		axiom.WithRunnerResourcePolicy(
			axiom.WithResourceCleanup(axiom.WithCleanupPriority(priority)),
		),
	)

	readOnly.Get(runner)
	_, err := broken.TryGet(runner)
	require.Error(t, err)
	db.Get(runner)
	db.Get(runner)
	assert.Empty(t, ranked)

	runner.ApplyFinish()
	assert.Equal(t, []string{"db"}, ranked)
	assert.Equal(t, []string{"db"}, cleaned)
}

func TestCleanup_PriorityExtremesAndTies(t *testing.T) {
	var cleaned []string
	var resources []axiom.ResourceRegistrar

	names := strings.Fields("api1 db1 api2 db2 api3 db3 api4 db4 api5 db5 api6 db6 api7 db7 api8 db8")
	for _, name := range names {
		resource := resourceWithCleanup(name, func() { cleaned = append(cleaned, name) })
		resources = append(resources, resource)
	}

	priority := func(name string) int {
		assert.Empty(t, cleaned)
		if strings.HasPrefix(name, "api") {
			return math.MinInt
		}
		return math.MaxInt
	}

	runner := axiom.NewRunner(
		axiom.WithRunnerResources(resources...),
		axiom.WithRunnerResourcePolicy(
			axiom.WithResourceCleanup(axiom.WithCleanupPriority(priority)),
		),
	)

	axiom.UseResources(names...)(runner)
	runner.ApplyFinish()

	expected := strings.Fields("api8 api7 api6 api5 api4 api3 api2 api1 db8 db7 db6 db5 db4 db3 db2 db1")
	assert.Equal(t, expected, cleaned)
}

func TestCleanup_PanicAfterSuccessfulCallback(t *testing.T) {
	for _, tc := range []struct {
		mode    axiom.CleanupPanic
		cleaned []string
	}{
		{"", []string{"worker", "api"}},
		{axiom.CleanupPanicFailFast, []string{"worker", "api"}},
		{axiom.CleanupPanicContinue, []string{"worker", "api", "db"}},
	} {
		t.Run(cmp.Or(string(tc.mode), "default"), func(t *testing.T) {
			var cleaned []string
			failure := errors.New("close api")

			worker := resourceWithCleanup("worker", func() { cleaned = append(cleaned, "worker") })
			api := resourceWithCleanup("api", func() {
				cleaned = append(cleaned, "api")
				panic(failure)
			})
			db := resourceWithCleanup("db", func() { cleaned = append(cleaned, "db") })

			runner := axiom.NewRunner(
				axiom.WithRunnerResources(db, api, worker),
				axiom.WithRunnerResourcePolicy(
					axiom.WithResourceCleanup(axiom.WithCleanupPanic(tc.mode)),
				),
			)

			axiom.UseResources("db", "api", "worker")(runner)
			assert.PanicsWithValue(t, failure, runner.ApplyFinish)
			assert.Equal(t, tc.cleaned, cleaned)
			assert.Empty(t, runner.Resources.Cleanups())

			runner.Resources.Teardown(runner)
			assert.Equal(t, tc.cleaned, cleaned)
		})
	}
}

func TestCleanup_ResourcePanics(t *testing.T) {
	var events []axiom.Event

	client := resourceWithCleanup("client", func() { panic("close client") })
	worker := resourceWithCleanup("worker", func() { panic("stop worker") })
	db := resourceWithCleanup("db", func() {})

	runner := axiom.NewRunner(
		axiom.WithRunnerResources(client, worker, db),
		axiom.WithRunnerResourcePolicy(
			axiom.WithResourceCleanup(
				axiom.WithCleanupOrder(axiom.CleanupOrderFIFO),
				axiom.WithCleanupPanic(axiom.CleanupPanicContinue),
			),
		),
		axiom.WithRunnerRuntime(axiom.WithRuntimeEventSink(func(event axiom.Event) {
			switch event.Type {
			case axiom.EventTypeResourceCleanupPanic, axiom.EventTypeResourceCleanupFinish:
				events = append(events, event)
			}
		})),
	)

	axiom.UseResources("client", "worker", "db")(runner)

	assert.PanicsWithValue(t, "close client", runner.ApplyFinish)
	runner.ApplyFinish()

	requireEventTypes(t, events,
		axiom.EventTypeResourceCleanupPanic,
		axiom.EventTypeResourceCleanupPanic,
		axiom.EventTypeResourceCleanupFinish,
	)
	assert.Equal(t, "client", events[0].Name)
	assert.Equal(t, "close client", events[0].Message)
	assert.Equal(t, "worker", events[1].Name)
	assert.Equal(t, "stop worker", events[1].Message)
	assert.Equal(t, "db", events[2].Name)
	assert.Empty(t, runner.Resources.Cleanups())
}

func TestCleanup_SingleCallbackPriorityPanic(t *testing.T) {
	failure := errors.New("rank db")
	priority := func(string) int { panic(failure) }

	runner := axiom.NewRunner(
		axiom.WithRunnerFixturePolicy(
			axiom.WithFixtureCleanup(axiom.WithCleanupPriority(priority)),
		),
	)

	for _, tc := range []struct {
		mode    axiom.CleanupPanic
		cleaned bool
	}{
		{"", false},
		{axiom.CleanupPanicFailFast, false},
		{axiom.CleanupPanicContinue, true},
	} {
		t.Run(cmp.Or(string(tc.mode), "default"), func(t *testing.T) {
			var cleaned bool
			db := fixtureWithCleanup("db", func() { cleaned = true })

			testCase := axiom.NewCase(
				axiom.WithCaseFixtures(db),
				axiom.WithCaseFixturePolicy(
					axiom.WithFixtureCleanup(axiom.WithCleanupPanic(tc.mode)),
				),
			)

			cfg := runner.BuildConfig(t, &testCase)
			db.Get(cfg)

			assert.PanicsWithValue(t, failure, func() { cfg.Fixtures.Teardown(cfg) })
			assert.Equal(t, tc.cleaned, cleaned)
			assert.Empty(t, cfg.Fixtures.Cleanups())
		})
	}
}

func TestCleanup_PriorityPanicContinue(t *testing.T) {
	priority := func(name string) int {
		if name == "api" {
			panic("rank api")
		}
		return len(name)
	}

	for _, tc := range []struct {
		order    axiom.CleanupOrder
		expected []string
	}{
		{axiom.CleanupOrderFIFO, []string{"worker", "db", "api"}},
		{axiom.CleanupOrderLIFO, []string{"api", "db", "worker"}},
	} {
		t.Run(string(tc.order), func(t *testing.T) {
			var cleaned []string

			worker := resourceWithCleanup("worker", func() { cleaned = append(cleaned, "worker") })
			db := resourceWithCleanup("db", func() {
				cleaned = append(cleaned, "db")
				panic("close db")
			})
			api := resourceWithCleanup("api", func() { cleaned = append(cleaned, "api") })

			runner := axiom.NewRunner(
				axiom.WithRunnerResources(worker, db, api),
				axiom.WithRunnerResourcePolicy(
					axiom.WithResourceCleanup(
						axiom.WithCleanupOrder(tc.order),
						axiom.WithCleanupPanic(axiom.CleanupPanicContinue),
						axiom.WithCleanupPriority(priority),
					),
				),
			)

			axiom.UseResources("worker", "db", "api")(runner)

			assert.PanicsWithValue(t, "rank api", runner.ApplyFinish)
			assert.Equal(t, tc.expected, cleaned)
			assert.Empty(t, runner.Resources.Cleanups())
		})
	}
}

func TestCleanup_ContinueWithoutPanic(t *testing.T) {
	var calls int

	runner := axiom.NewRunner(
		axiom.WithRunnerResourcePolicy(
			axiom.WithResourceCleanup(axiom.WithCleanupPanic(axiom.CleanupPanicContinue)),
		),
	)
	runner.Resources.AddCleanup(func(*axiom.Runner) { calls++ })

	runner.ApplyFinish()

	assert.Equal(t, 1, calls)
}

func TestCleanup_ResourceOrderAfterJoin(t *testing.T) {
	var events []string
	var ranked []string
	var finished []string

	priorities := map[string]int{"consumer": -1}
	priority := func(name string) int {
		ranked = append(ranked, name)
		return priorities[name]
	}

	leftResource := resourceWithCleanup("left", func() { events = append(events, "left") })
	rightResource := resourceWithCleanup("right", func() { events = append(events, "right") })
	consumer := resourceWithCleanup("consumer", func() { events = append(events, "consumer") })

	left := axiom.NewRunner(
		axiom.WithRunnerResources(leftResource),
		axiom.WithRunnerHooks(axiom.WithAfterAll(func(*axiom.Runner) {
			events = append(events, "after all")
		})),
	)
	right := axiom.NewRunner(
		axiom.WithRunnerResources(rightResource, consumer),
		axiom.WithRunnerRuntime(axiom.WithRuntimeEventSink(func(event axiom.Event) {
			if event.Type == axiom.EventTypeResourceCleanupFinish {
				finished = append(finished, event.Name)
			}
		})),
		axiom.WithRunnerResourcePolicy(
			axiom.WithResourceCleanup(
				axiom.WithCleanupOrder(axiom.CleanupOrderFIFO),
				axiom.WithCleanupPanic(axiom.CleanupPanicContinue),
				axiom.WithCleanupPriority(priority),
			),
		),
	)

	axiom.UseResources("left")(left)
	axiom.UseResources("right", "consumer")(right)

	joined := left.Join(right)
	joined.ApplyFinish()
	joined.ApplyFinish()

	assert.ElementsMatch(t, []string{"left", "right", "consumer"}, ranked)
	assert.Equal(t, []string{"consumer", "left", "right"}, finished)
	assert.Equal(t, []string{"after all", "consumer", "left", "right"}, events)
}
