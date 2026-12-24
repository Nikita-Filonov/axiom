package axiom_test

import (
	"errors"
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResourceSetup_RetryOnNextLookup(t *testing.T) {
	failure := errors.New("database starting")
	var events []axiom.Event
	var calls, cleanups int

	build := func(*axiom.Runner) (*int, func(), error) {
		calls++
		if calls == 1 {
			return nil, func() { t.Error("cleanup after failed setup") }, failure
		}
		return new(int), func() { cleanups++ }, nil
	}
	db := axiom.DefineResource(
		"db",
		build,
		axiom.WithResourceSetup(axiom.WithSetupFailure(axiom.SetupFailureModeRetry)),
	)
	runner := axiom.NewRunner(
		axiom.WithRunnerResources(db),
		axiom.WithRunnerRuntime(axiom.WithRuntimeEventSink(func(e axiom.Event) {
			events = append(events, e)
		})),
	)

	value, err := db.TryGet(runner)
	require.ErrorIs(t, err, failure)
	assert.Nil(t, value)
	assert.Equal(t, 1, calls)
	assert.Empty(t, runner.Resources.Cleanups())

	value = db.Key().Get(runner)
	assert.Same(t, value, axiom.MustResource[*int](runner, "db"))
	assert.Equal(t, 2, calls)

	runner.ApplyFinish()
	assert.Equal(t, 1, cleanups)
	requireEventTypes(t, events,
		axiom.EventTypeResourceSetupStart,
		axiom.EventTypeResourceSetupFailed,
		axiom.EventTypeResourceSetupRetry,
		axiom.EventTypeResourceSetupStart,
		axiom.EventTypeResourceSetupFinish,
		axiom.EventTypeResourceCacheHit,
		axiom.EventTypeRunnerAfterAllStart,
		axiom.EventTypeResourceCleanupStart,
		axiom.EventTypeResourceCleanupFinish,
		axiom.EventTypeRunnerAfterAllFinish,
	)
	assert.Equal(t, "db", events[2].Name)
	assert.Zero(t, events[2].Context)
}

func TestResourceSetup_IndependentDefinitions(t *testing.T) {
	failure := errors.New("unavailable")
	var cachedCalls, retryCalls int
	retry := axiom.WithResourceSetup(axiom.WithSetupFailure(axiom.SetupFailureModeRetry))
	key := axiom.NewResourceKey[int]("db")
	runner := axiom.NewRunner(
		axiom.WithRunnerResource("config", func(*axiom.Runner) (any, func(), error) {
			cachedCalls++
			return nil, nil, failure
		}),
		axiom.WithRunnerResourceKey(
			key,
			func(*axiom.Runner) (int, func(), error) {
				retryCalls++
				return 0, nil, failure
			},
			retry,
			axiom.WithResourceSetup(),
		),
	)

	for range 3 {
		_, err := axiom.GetResource[int](runner, "config")
		assert.ErrorIs(t, err, failure)
		assert.PanicsWithError(t, `resource "db" failed: unavailable`, func() { key.Get(runner) })
	}

	assert.Equal(t, 1, cachedCalls)
	assert.Equal(t, 3, retryCalls)
}

func TestResourceSetup_TypeMismatchKeepsSuccessfulValue(t *testing.T) {
	var calls int
	db := axiom.DefineResource(
		"db",
		func(*axiom.Runner) (int, func(), error) {
			calls++
			return 42, nil, nil
		},
		axiom.WithResourceSetup(axiom.WithSetupFailure(axiom.SetupFailureModeRetry)),
	)
	runner := axiom.NewRunner(axiom.WithRunnerResources(db))

	_, err := axiom.GetResource[string](runner, "db")
	require.EqualError(t, err, `resource "db" has unexpected type`)
	assert.Equal(t, 42, db.Get(runner))
	assert.Equal(t, 1, calls)
}

func TestResourceSetup_ConcurrentCallersShareEachAttempt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		failure := errors.New("unavailable")
		var calls atomic.Int32
		var release chan struct{}
		build := func(*axiom.Runner) (int, func(), error) {
			attempt := calls.Add(1)
			<-release
			if attempt == 1 {
				return 0, nil, failure
			}
			return 42, nil, nil
		}
		db := axiom.DefineResource(
			"db",
			build,
			axiom.WithResourceSetup(axiom.WithSetupFailure(axiom.SetupFailureModeRetry)),
		)
		var waits, retries atomic.Int32
		sink := func(e axiom.Event) {
			assert.Equal(t, "db", e.Name)
			assert.Zero(t, e.Context)
			switch e.Type {
			case axiom.EventTypeResourceSetupWait:
				waits.Add(1)
			case axiom.EventTypeResourceSetupRetry:
				retries.Add(1)
			}
		}
		runner := axiom.NewRunner(
			axiom.WithRunnerResources(db),
			axiom.WithRunnerRuntime(axiom.WithRuntimeEventSink(sink)),
		)

		for _, want := range []struct {
			err   error
			value int
		}{
			{err: failure},
			{value: 42},
		} {
			release = make(chan struct{})
			for range 20 {
				go func() {
					value, err := db.TryGet(runner)
					assert.ErrorIs(t, err, want.err)
					assert.Equal(t, want.value, value)
				}()
			}
			// Let every caller join this setup before the constructor returns.
			synctest.Wait()
			assert.Equal(t, int32(19), waits.Swap(0))
			close(release)
			synctest.Wait()
		}

		assert.Equal(t, int32(2), calls.Load())
		assert.Equal(t, int32(1), retries.Load())
	})
}

func TestResourceSetup_RetryWaitsForFailureEvent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		failure := errors.New("offline")
		var calls int
		build := func(*axiom.Runner) (int, func(), error) {
			calls++
			if calls == 1 {
				return 0, nil, failure
			}
			return 42, nil, nil
		}
		db := axiom.DefineResource(
			"db",
			build,
			axiom.WithResourceSetup(axiom.WithSetupFailure(axiom.SetupFailureModeRetry)),
		)

		var events []axiom.Event
		release := make(chan struct{})
		sink := func(e axiom.Event) {
			if e.Type == axiom.EventTypeResourceSetupFailed {
				<-release
			}
			events = append(events, e)
		}
		runner := axiom.NewRunner(
			axiom.WithRunnerResources(db),
			axiom.WithRunnerRuntime(axiom.WithRuntimeEventSink(sink)),
		)

		go func() {
			_, err := db.TryGet(runner)
			assert.ErrorIs(t, err, failure)
		}()
		synctest.Wait()

		// A lookup during notification can read the failure without starting a retry.
		_, err := db.TryGet(runner)
		assert.ErrorIs(t, err, failure)
		assert.Equal(t, 1, calls)
		close(release)
		synctest.Wait()

		assert.Equal(t, 42, db.Get(runner))
		requireEventTypes(t, events,
			axiom.EventTypeResourceSetupStart,
			axiom.EventTypeResourceSetupFailed,
			axiom.EventTypeResourceSetupRetry,
			axiom.EventTypeResourceSetupStart,
			axiom.EventTypeResourceSetupFinish,
		)
	})
}

type goexitError struct{}

func (goexitError) Error() string {
	runtime.Goexit()
	return ""
}

func TestResourceSetup_AbortedConstructor(t *testing.T) {
	for _, tc := range []struct {
		name       string
		mode       axiom.SetupFailureMode
		err        error
		panicValue any
	}{
		{name: "panic", mode: axiom.SetupFailureModeCache, panicValue: "offline"},
		{name: "panic with retry", mode: axiom.SetupFailureModeRetry, panicValue: "offline"},
		{name: "goexit", mode: axiom.SetupFailureModeCache},
		{name: "goexit with retry", mode: axiom.SetupFailureModeRetry},
		{name: "goexit in Error", mode: axiom.SetupFailureModeCache, err: goexitError{}},
		{name: "goexit in Error with retry", mode: axiom.SetupFailureModeRetry, err: goexitError{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var calls int
				release := make(chan struct{})
				build := func(*axiom.Runner) (int, func(), error) {
					calls++
					if calls > 1 {
						return 42, nil, nil
					}

					<-release
					if tc.err != nil {
						return 0, nil, tc.err
					}
					if tc.panicValue == nil {
						runtime.Goexit()
					}
					panic(tc.panicValue)
				}
				db := axiom.DefineResource(
					"db",
					build,
					axiom.WithResourceSetup(axiom.WithSetupFailure(tc.mode)),
				)
				var retries int
				runner := axiom.NewRunner(
					axiom.WithRunnerResources(db),
					axiom.WithRunnerRuntime(axiom.WithRuntimeEventSink(func(e axiom.Event) {
						if e.Type == axiom.EventTypeResourceSetupRetry {
							retries++
						}
					})),
				)

				go func() {
					defer func() { assert.Equal(t, tc.panicValue, recover()) }()
					_, _ = db.TryGet(runner)
					t.Error("the interrupted constructor returned")
				}()
				synctest.Wait()

				const aborted = `resource "db" setup aborted`
				go func() {
					value, err := db.TryGet(runner)
					assert.Zero(t, value)
					assert.EqualError(t, err, aborted)
				}()
				synctest.Wait()
				close(release)
				synctest.Wait()

				require.Equal(t, 1, calls)
				assert.Empty(t, runner.Resources.Cache())
				assert.Empty(t, runner.Resources.Cleanups())

				value, err := db.TryGet(runner)
				if tc.mode == axiom.SetupFailureModeRetry {
					require.NoError(t, err)
					assert.Equal(t, 42, value)
					assert.Equal(t, 2, calls)
					assert.Equal(t, 1, retries)
				} else {
					assert.EqualError(t, err, aborted)
					assert.Equal(t, 1, calls)
					assert.Zero(t, retries)
				}
			})
		})
	}
}

func TestResourceSetup_RetryAfterFailureSinkPanics(t *testing.T) {
	var calls int
	build := func(*axiom.Runner) (int, func(), error) {
		calls++
		if calls == 1 {
			return 0, nil, errors.New("offline")
		}
		return 42, nil, nil
	}
	db := axiom.DefineResource(
		"db",
		build,
		axiom.WithResourceSetup(axiom.WithSetupFailure(axiom.SetupFailureModeRetry)),
	)
	runner := axiom.NewRunner(
		axiom.WithRunnerResources(db),
		axiom.WithRunnerRuntime(axiom.WithRuntimeEventSink(func(e axiom.Event) {
			if e.Type == axiom.EventTypeResourceSetupFailed {
				panic("sink failed")
			}
		})),
	)

	require.PanicsWithValue(t, "sink failed", func() { _, _ = db.TryGet(runner) })
	value, err := db.TryGet(runner)
	require.NoError(t, err)
	assert.Equal(t, 42, value)
	assert.Equal(t, 2, calls)
}

func TestResourceSetup_InterruptedRetryReleasesWaiters(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		offline := errors.New("offline")
		var calls int
		build := func(*axiom.Runner) (int, func(), error) {
			calls++
			if calls == 1 {
				return 0, nil, offline
			}
			return 42, nil, nil
		}
		db := axiom.DefineResource(
			"db",
			build,
			axiom.WithResourceSetup(axiom.WithSetupFailure(axiom.SetupFailureModeRetry)),
		)

		var events []axiom.Event
		interrupt := make(chan struct{})
		sink := func(e axiom.Event) {
			events = append(events, e)
			if e.Type == axiom.EventTypeResourceSetupRetry && interrupt != nil {
				<-interrupt
				panic("retry interrupted")
			}
		}
		runner := axiom.NewRunner(
			axiom.WithRunnerResources(db),
			axiom.WithRunnerRuntime(axiom.WithRuntimeEventSink(sink)),
		)

		_, err := db.TryGet(runner)
		require.ErrorIs(t, err, offline)

		go func() {
			assert.PanicsWithValue(t, "retry interrupted", func() { db.Get(runner) })
		}()
		synctest.Wait()
		go func() {
			_, err := db.TryGet(runner)
			assert.EqualError(t, err, `resource "db" setup aborted`)
		}()
		synctest.Wait()
		close(interrupt)
		synctest.Wait()

		interrupt = nil
		assert.Equal(t, 1, calls, "the interrupted retry never reached the constructor")
		assert.Equal(t, 42, db.Get(runner))
		assert.Equal(t, 2, calls)
		requireEventTypes(t, events,
			axiom.EventTypeResourceSetupStart,
			axiom.EventTypeResourceSetupFailed,
			axiom.EventTypeResourceSetupRetry,
			axiom.EventTypeResourceSetupWait,
			axiom.EventTypeResourceSetupRetry,
			axiom.EventTypeResourceSetupStart,
			axiom.EventTypeResourceSetupFinish,
		)
	})
}

func TestResourceSetup_CopyAndJoin(t *testing.T) {
	baseErr := errors.New("base offline")
	otherErr := errors.New("replacement offline")
	var calls int
	build := func(err error) axiom.Resource {
		return func(*axiom.Runner) (any, func(), error) {
			calls++
			return nil, nil, err
		}
	}

	retry := axiom.WithResourceSetup(axiom.WithSetupFailure(axiom.SetupFailureModeRetry))
	cache := axiom.WithResourceSetup(axiom.WithSetupFailure(axiom.SetupFailureModeCache))
	base := axiom.NewRunner(axiom.WithRunnerResource("db", build(baseErr), retry))
	other := axiom.NewRunner(axiom.WithRunnerResource("db", build(otherErr)))
	explicit := axiom.NewRunner(
		axiom.WithRunnerResource(
			"db",
			build(baseErr),
			retry,
			cache,
		),
	)

	replaced := base.Copy()
	axiom.WithResourcesMap(map[string]axiom.Resource{"db": build(otherErr)})(&replaced.Resources)

	for _, tc := range []struct {
		name      string
		runner    *axiom.Runner
		wantErr   error
		wantCalls int
	}{
		{"copy", base.Copy(), baseErr, 2},
		{"copy with replacement", replaced, otherErr, 1},
		{"inherited", base.Join(axiom.NewRunner()), baseErr, 2},
		{"replaced", base.Join(other), otherErr, 1},
		{"added", other.Join(base), baseErr, 2},
		{"explicit cache", explicit, baseErr, 1},
		{"original", base, baseErr, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls = 0
			for range 2 {
				_, err := axiom.GetResource[int](tc.runner, "db")
				require.ErrorIs(t, err, tc.wantErr)
			}
			assert.Equal(t, tc.wantCalls, calls)
		})
	}
}

func TestResourceSetup_ReplacementPreservesCachedResults(t *testing.T) {
	failure := errors.New("offline")
	ready := func(*axiom.Runner) (any, func(), error) { return 42, nil, nil }
	offline := func(*axiom.Runner) (any, func(), error) { return nil, nil, failure }
	runner := axiom.NewRunner(
		axiom.WithRunnerResource("api", ready),
		axiom.WithRunnerResource("db", offline),
	)

	require.Equal(t, 42, axiom.MustResource[int](runner, "api"))
	_, err := axiom.GetResource[int](runner, "db")
	require.ErrorIs(t, err, failure)

	axiom.WithResourcesMap(map[string]axiom.Resource{"api": offline, "db": ready})(&runner.Resources)

	assert.Equal(t, 42, axiom.MustResource[int](runner, "api"))
	_, err = axiom.GetResource[int](runner, "db")
	assert.ErrorIs(t, err, failure)
}

func TestResourceSetup_CachedFailureStaysWithOriginalRunner(t *testing.T) {
	failure := errors.New("offline")
	var calls int
	db := axiom.DefineResource("db", func(*axiom.Runner) (int, func(), error) {
		calls++
		if calls == 1 {
			return 0, nil, failure
		}
		return calls, nil, nil
	})
	runner := axiom.NewRunner(axiom.WithRunnerResources(db))

	_, err := db.TryGet(runner)
	require.ErrorIs(t, err, failure)

	assert.Equal(t, 2, db.Get(runner.Copy()))
	assert.Equal(t, 3, db.Get(runner.Join(axiom.NewRunner())))

	_, err = db.TryGet(runner)
	assert.ErrorIs(t, err, failure)
	assert.Equal(t, 3, calls)
}
