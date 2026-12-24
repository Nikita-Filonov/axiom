package axiom_test

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/internal/execution"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExecution_TBWrapLifecycle(t *testing.T) {
	var order []string
	var decorated testing.TB
	wrap := func(name string) axiom.WrapTBAction {
		return func(next testing.TB) testing.TB {
			order = append(order, "build:"+name)
			next.Cleanup(func() { order = append(order, "cleanup:"+name) })
			return &loggingTB{
				TB: next,
				onLog: func(message string) {
					order = append(order, name+":"+message)
				},
			}
		}
	}
	check := func(cfg *axiom.Config, stage string) {
		assert.Same(t, cfg.SubT, cfg.T())
		assert.Same(t, decorated, cfg.TB())
		cfg.TB().Logf("%s", stage)
	}
	plugin := func(cfg *axiom.Config) {
		assert.Same(t, cfg.T(), cfg.TB(), "plugin installation must not build the chain")
		cfg.Runtime.EmitTBWrap(wrap("plugin"))
		cfg.Runtime.EmitTestWrap(func(next axiom.TestAction) axiom.TestAction {
			return func(current *axiom.Config) {
				decorated = current.TB()
				check(current, "wrap")
				next(current)
			}
		})
	}
	runner := axiom.NewRunner(
		axiom.WithRunnerRuntime(axiom.WithRuntimeTBWrap(wrap("runner"))),
		axiom.WithRunnerPlugins(plugin),
		axiom.WithRunnerHooks(
			axiom.WithBeforeTest(func(cfg *axiom.Config) { check(cfg, "before") }),
			axiom.WithAfterTest(func(cfg *axiom.Config) { check(cfg, "after") }),
		),
		axiom.WithRunnerFixture("fixture", func(cfg *axiom.Config) (any, func(), error) {
			check(cfg, "fixture")
			return 1, func() { check(cfg, "release") }, nil
		}),
	)
	testCase := axiom.NewCase(
		axiom.WithCaseRuntime(axiom.WithRuntimeTBWrap(wrap("case"))),
	)
	runner.RunCase(t, testCase, func(cfg *axiom.Config) {
		check(cfg, "body")
		assert.Equal(t, 1, axiom.GetFixture[int](cfg, "fixture"))
		cfg.T().Logf("native bypass")
		cfg.TB().Cleanup(func() { check(cfg, "cleanup") })
	})

	want := []string{"build:plugin", "build:case", "build:runner"}
	for _, stage := range []string{"wrap", "before", "body", "fixture", "after", "release", "cleanup"} {
		want = append(want, "runner:"+stage, "case:"+stage, "plugin:"+stage)
	}
	want = append(want, "cleanup:runner", "cleanup:case", "cleanup:plugin")
	assert.Equal(t, want, order)
}

func TestExecution_TBWrapSelection(t *testing.T) {
	for _, excluded := range []bool{false, true} {
		t.Run(fmt.Sprintf("excluded=%t", excluded), func(t *testing.T) {
			var builds, cleanups, bodies int
			runner := axiom.NewRunner(axiom.WithRunnerPlugins(func(cfg *axiom.Config) {
				if excluded {
					cfg.Attempt.Exclude("filtered")
				}
				cfg.Runtime.EmitTBWrap(func(next testing.TB) testing.TB {
					builds++
					assert.Same(t, cfg.SubT, next)
					next.Cleanup(func() { cleanups++ })
					return next
				})
			}))
			runner.RunCase(t, axiom.NewCase(axiom.WithCaseSkip(axiom.SkipBecause("disabled"))), func(*axiom.Config) {
				bodies++
			})
			want := 1
			if excluded {
				want = 0
			}
			assert.Equal(t, want, builds)
			assert.Equal(t, want, cleanups)
			assert.Zero(t, bodies)
		})
	}
}

func TestExecution_TBWrapParallelIsolation(t *testing.T) {
	var wrappers sync.Map
	var builds atomic.Int32
	runner := axiom.NewRunner(
		axiom.WithRunnerParallel(axiom.WithParallelEnabled()),
		axiom.WithRunnerPlugins(func(cfg *axiom.Config) {
			cfg.Runtime.EmitTBWrap(func(next testing.TB) testing.TB {
				builds.Add(1)
				var calls atomic.Int32
				wrapped := &loggingTB{
					TB:    next,
					onLog: func(string) { calls.Add(1) },
				}
				_, loaded := wrappers.LoadOrStore(wrapped, true)
				assert.False(t, loaded)
				next.Cleanup(func() {
					assert.Same(t, wrapped, cfg.TB())
					assert.EqualValues(t, 8, calls.Load())
				})
				return wrapped
			})
		}),
	)
	t.Run("scope", func(t *testing.T) {
		for i := range 4 {
			runner.RunCase(t, axiom.NewCase(axiom.WithCaseName(fmt.Sprint(i))), func(cfg *axiom.Config) {
				var workers sync.WaitGroup
				for range 8 {
					workers.Go(func() {
						assert.Same(t, cfg.TB(), cfg.TB())
						cfg.TB().Logf("worker")
					})
				}
				workers.Wait()
			})
		}
	})
	assert.EqualValues(t, 4, builds.Load())
}

type loggingTB struct {
	testing.TB
	onLog func(string)
}

func (t *loggingTB) Logf(format string, args ...any) {
	t.Helper()
	t.onLog(fmt.Sprintf(format, args...))
	t.TB.Logf(format, args...)
}

func TestExecution_TBWrapNativeOutcomes(t *testing.T) {
	for _, tc := range []struct {
		mode   string
		status string
		fails  bool
	}{
		{mode: "error", status: "failed", fails: true},
		{mode: "fatal", status: "failed", fails: true},
		{mode: "native", status: "failed", fails: true},
		{mode: "panic", status: "failed", fails: true},
		{mode: "nil", status: "failed", fails: true},
		{mode: "skip", status: "skipped"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			output, err := runCaseExecutionHelper(t,
				"TestExecution_TBWrapHelperProcess/selected",
				"AXIOM_TB_WRAP_MODE="+tc.mode,
			)
			if tc.fails {
				require.Error(t, err, output)
			} else {
				require.NoError(t, err, output)
			}
			assert.Contains(t, output, "tb outcome="+tc.status)
			assert.Contains(t, output, "tb builds=1 cleanups=1")
			assert.NotContains(t, output, "unexpected continuation")
			if tc.mode == "nil" {
				assert.Contains(t, output, "axiom: TB wrapper returned nil")
			}
		})
	}
}

func TestExecution_TBWrapHelperProcess(t *testing.T) {
	if os.Getenv(caseExecutionHelperEnv) != "1" {
		t.Skip("helper process")
	}
	mode := os.Getenv("AXIOM_TB_WRAP_MODE")
	var builds, cleanups int
	t.Cleanup(func() { t.Logf("tb builds=%d cleanups=%d", builds, cleanups) })
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(func(cfg *axiom.Config) {
		cfg.Runtime.EmitTBWrap(func(next testing.TB) testing.TB {
			builds++
			next.Cleanup(func() { cleanups++ })
			switch mode {
			case "panic":
				panic("TB constructor panic")
			case "nil":
				return nil
			}
			return &loggingTB{TB: next, onLog: func(string) {}}
		})
		cfg.Runtime.EmitAttemptSink(func(attempt axiom.Attempt) {
			if attempt.Outcome != nil {
				t.Logf("tb outcome=%s", attempt.Outcome.Status)
			}
		})
	}))
	runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("selected")), func(cfg *axiom.Config) {
		switch mode {
		case "error":
			assert.Equal(cfg.TB(), "expected", "actual")
		case "fatal":
			require.Equal(cfg.TB(), "expected", "actual")
			t.Error("unexpected continuation")
		case "native":
			cfg.T().Error("native failure bypasses decorators")
		case "skip":
			cfg.TB().Skip("skip through decorator")
			t.Error("unexpected continuation")
		default:
			t.Error("unexpected continuation")
		}
	})
	runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("filtered")), func(*axiom.Config) {
		t.Error("unexpected continuation")
	})
}

func TestExecutionAdapterReportsOnlyFinalAttempts(t *testing.T) {
	submitted := axiom.Attempt{
		RunID:  "original",
		Number: 2,
		Decision: axiom.Decision{
			Kind:   axiom.DecisionSkip,
			Reason: "disabled",
		},
	}
	var received []axiom.Attempt
	cfg := &axiom.Config{
		Attempt: submitted,
		Runtime: axiom.NewRuntime(axiom.WithRuntimeAttemptSink(func(attempt axiom.Attempt) {
			received = append(received, attempt)
		})),
	}
	spec := cfg.Spec(func(*axiom.Config) {})
	cfg.Attempt = axiom.Attempt{RunID: "changed", Number: 9}

	for _, kind := range []execution.EventType{
		execution.AttemptStarted, execution.AttemptExecutionFinished,
		execution.AttemptPanicRecovered,
	} {
		spec.Observer.OnEvent(execution.Event{Type: kind, Message: "recovered panic"})
	}
	assert.Empty(t, received, "lifecycle facts are not terminal attempts")

	started := time.Now()
	ended := started.Add(time.Second)
	input := execution.Result{
		Kind: execution.ResultCompleted,
		Outcome: &execution.Outcome{
			Status:    execution.AttemptFailed,
			TestName:  "Test/attempt",
			StartedAt: started,
			CleanupAt: ended,
		},
	}
	spec.Observer.OnComplete(input)
	require.Len(t, received, 1)
	got := received[0]
	assert.Equal(t, submitted.RunID, got.RunID)
	assert.Equal(t, submitted.Number, got.Number)
	assert.Equal(t, submitted.Decision, got.Decision)
	assert.Equal(t, &axiom.AttemptOutcome{
		Status:    axiom.AttemptFailed,
		TestName:  "Test/attempt",
		StartedAt: started,
		CleanupAt: ended,
	}, got.Outcome)
	assert.Equal(t, axiom.Attempt{RunID: "changed", Number: 9}, cfg.Attempt,
		"completion must not mutate the prepared Config")

	input.Outcome.Status = execution.AttemptPassed
	assert.Equal(t, axiom.AttemptFailed, got.Outcome.Status)
}

func TestExecutionAdapterPreservesSelectionDecision(t *testing.T) {
	for _, tc := range []struct {
		name     string
		result   execution.ResultKind
		decision axiom.DecisionKind
	}{
		{name: "excluded", result: execution.ResultExcluded, decision: axiom.DecisionExclude},
		{name: "not selected", result: execution.ResultNotSelected, decision: axiom.DecisionRun},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var received []axiom.Attempt
			cfg := &axiom.Config{
				Attempt: axiom.Attempt{Decision: axiom.Decision{Kind: tc.decision}},
				Runtime: axiom.NewRuntime(axiom.WithRuntimeAttemptSink(func(attempt axiom.Attempt) {
					received = append(received, attempt)
				})),
			}
			spec := cfg.Spec(func(*axiom.Config) {})
			spec.Observer.OnComplete(execution.Result{Kind: tc.result})
			require.Len(t, received, 1)
			assert.Equal(t, tc.decision, received[0].Decision.Kind)
			assert.Nil(t, received[0].Outcome)
		})
	}
}

func TestExecution_ParallelUsesPlanningConfig(t *testing.T) {
	for _, tc := range []struct {
		name     string
		parallel bool
	}{
		{name: "enabled only during planning", parallel: true},
		{name: "enabled only on the attempt", parallel: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runner := axiom.NewRunner(axiom.WithRunnerPlugins(func(cfg *axiom.Config) {
				if cfg.Attempt.Number == 0 {
					cfg.Parallel.Enabled = tc.parallel
				} else {
					cfg.Parallel.Enabled = !tc.parallel
				}
			}))

			var ran bool
			t.Run("scope", func(parent *testing.T) {
				runner.RunCase(parent, axiom.NewCase(), func(*axiom.Config) { ran = true })
				assert.Equal(parent, !tc.parallel, ran, "only a planned parallel case suspends")
			})
			assert.True(t, ran)
		})
	}
}

func TestExecution_RetryKeepsInvocationIDAcrossAttempts(t *testing.T) {
	for _, tc := range []struct {
		name     string
		parallel string
	}{
		{name: "sequential", parallel: "0"},
		{name: "parallel", parallel: "1"},
		{name: "parallel enabled only on attempts", parallel: "attempt"},
		{name: "parallel enabled only during planning", parallel: "planning"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			output, err := runCaseExecutionHelper(
				t,
				"TestExecution_RetryIdentityHelperProcess",
				"AXIOM_EXECUTION_PARALLEL="+tc.parallel,
			)

			require.Error(t, err, "the first failed attempt remains visible to Go's testing package")
			assert.Contains(t, output, "execution retry identity verified")
		})
	}
}

func TestExecution_RetryIdentityHelperProcess(t *testing.T) {
	if os.Getenv(caseExecutionHelperEnv) != "1" {
		t.Skip("helper process")
	}

	var pluginConfigs []*axiom.Config
	var actionAttempts []axiom.Attempt
	var events []axiom.Event
	var order []string
	var wrappers []*loggingTB
	runnerOptions := []axiom.RunnerOption{
		axiom.WithRunnerRetry(axiom.WithRetryTimes(3)),
		axiom.WithRunnerRuntime(
			axiom.WithRuntimeEventSink(func(e axiom.Event) {
				if e.Type.IsCase() {
					events = append(events, e)
					order = append(order, e.Type.String())
				}
			}),
			axiom.WithRuntimeAttemptSink(func(attempt axiom.Attempt) {
				order = append(order, string(attempt.Outcome.Status))
			}),
		),
		axiom.WithRunnerPlugins(func(cfg *axiom.Config) {
			pluginConfigs = append(pluginConfigs, cfg)
			cfg.Runtime.EmitTBWrap(func(next testing.TB) testing.TB {
				wrapped := &loggingTB{TB: next, onLog: func(string) {}}
				wrappers = append(wrappers, wrapped)
				return wrapped
			})
		}),
	}
	mode := os.Getenv("AXIOM_EXECUTION_PARALLEL")
	switch mode {
	case "1":
		runnerOptions = append(runnerOptions, axiom.WithRunnerParallel(axiom.WithParallelEnabled()))
	case "attempt":
		runnerOptions = append(runnerOptions, axiom.WithRunnerPlugins(func(cfg *axiom.Config) {
			cfg.Parallel.Enabled = cfg.Attempt.Number > 0
		}))
	case "planning":
		runnerOptions = append(runnerOptions, axiom.WithRunnerPlugins(func(cfg *axiom.Config) {
			cfg.Parallel.Enabled = cfg.Attempt.Number == 0
		}))
	}

	var suspended bool
	t.Cleanup(func() {
		require.Equal(t, mode == "1" || mode == "planning", suspended, "only parallel runs suspend")
		require.Len(t, pluginConfigs, 3, "planning config and two attempt configs")
		require.Len(t, actionAttempts, 2)
		require.Len(t, wrappers, 2, "one chain per attempt, none during planning")
		assert.NotSame(t, wrappers[0], wrappers[1])
		assert.NotSame(t, wrappers[0].TB, wrappers[1].TB)
		runID := pluginConfigs[0].Attempt.RunID
		require.NotEmpty(t, runID)
		require.Equal(t, []string{
			"case.start", "case.finish", "cleanup", "case.retry", "failed",
			"case.start", "case.finish", "cleanup", "passed",
		}, order)
		require.Equal(t, axiom.EventContext{RunID: runID, Attempt: 1}, events[0].Context)
		require.Equal(t, events[0].Context, events[2].Context, "retry identifies the failed attempt")
		require.Equal(t, axiom.EventContext{RunID: runID, Attempt: 2}, events[3].Context)

		matches := true
		for number, cfg := range pluginConfigs {
			matches = assert.Equal(t, runID, cfg.Attempt.RunID) && matches
			matches = assert.Equal(t, number, cfg.Attempt.Number) && matches
			matches = assert.Equal(t, axiom.DecisionRun, cfg.Attempt.Decision.Kind) && matches
		}
		for i, attempt := range actionAttempts {
			prepared := pluginConfigs[i+1].Attempt
			matches = assert.Equal(t, prepared.RunID, attempt.RunID) && matches
			matches = assert.Equal(t, prepared.Number, attempt.Number) && matches
			matches = assert.Equal(t, prepared.Decision, attempt.Decision) && matches
			matches = assert.Nil(t, attempt.Outcome) && matches
			matches = assert.Same(t, wrappers[i], pluginConfigs[i+1].TB()) && matches
		}
		if matches {
			t.Log("execution retry identity verified")
		}
	})

	axiom.NewRunner(runnerOptions...).RunCase(t, axiom.NewCase(), func(cfg *axiom.Config) {
		actionAttempts = append(actionAttempts, cfg.Attempt)
		cfg.T().Cleanup(func() {
			order = append(order, "cleanup")
			if cfg.Attempt.Number == 1 {
				cfg.T().Error("fail the first attempt during cleanup")
			}
		})
	})
	suspended = len(actionAttempts) == 0
}

func TestExecution_PluginSkipOnFirstAttemptStopsRetries(t *testing.T) {
	for _, tc := range []struct {
		name     string
		parallel bool
	}{
		{name: "sequential"},
		{name: "parallel retry", parallel: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var events []axiom.Event
			var pluginInstalls, actions int
			runnerOptions := []axiom.RunnerOption{
				axiom.WithRunnerRetry(axiom.WithRetryTimes(3)),
				axiom.WithRunnerPlugins(func(cfg *axiom.Config) {
					pluginInstalls++
					if cfg.Attempt.Number == 1 {
						cfg.Skip = axiom.NewSkip(axiom.SkipBecause("plugin decision"))
					}
					cfg.Runtime.EmitEventSink(func(event axiom.Event) {
						events = append(events, event)
					})
				}),
			}
			if tc.parallel {
				runnerOptions = append(runnerOptions, axiom.WithRunnerParallel(axiom.WithParallelEnabled()))
			}

			t.Run("scope", func(t *testing.T) {
				axiom.NewRunner(runnerOptions...).RunCase(t, axiom.NewCase(), func(*axiom.Config) {
					actions++
				})
			})

			require.Len(t, events, 1, "a skipped attempt has no start or finish event")
			assert.Equal(t, axiom.EventTypeCaseSkip, events[0].Type)
			assert.Equal(t, "plugin decision", events[0].Message)
			assert.Equal(t, 1, events[0].Context.Attempt)
			assert.Equal(t, 2, pluginInstalls, "the skipped attempt must stop retries")
			assert.Zero(t, actions)
		})
	}
}

func TestExecution_PluginRetryTimesBelowOneRunsOnce(t *testing.T) {
	for _, times := range []int{0, -1} {
		t.Run(strconv.Itoa(times), func(t *testing.T) {
			output, err := runCaseExecutionHelper(
				t,
				"TestExecution_PluginRetryTimesBelowOneHelperProcess",
				"AXIOM_RETRY_TIMES="+strconv.Itoa(times),
			)

			require.Error(t, err, "the only attempt intentionally fails")
			assert.Contains(t, output, "invalid retry attempts=1")
		})
	}
}

func TestExecution_PluginRetryTimesBelowOneHelperProcess(t *testing.T) {
	if os.Getenv(caseExecutionHelperEnv) != "1" {
		t.Skip("helper process")
	}

	times, err := strconv.Atoi(os.Getenv("AXIOM_RETRY_TIMES"))
	require.NoError(t, err)

	var attempts int
	t.Cleanup(func() { t.Logf("invalid retry attempts=%d", attempts) })

	runner := axiom.NewRunner(axiom.WithRunnerPlugins(func(cfg *axiom.Config) {
		cfg.Retry = axiom.NewRetry(axiom.WithRetryTimes(times))
	}))
	runner.RunCase(t, axiom.NewCase(), func(cfg *axiom.Config) {
		attempts++
		if attempts < 3 {
			cfg.T().Error("intentional failure")
		}
	})
}

func TestExecution_PolicySkipEmitsCaseSkip(t *testing.T) {
	for _, tc := range []struct {
		name     string
		parallel bool
		attempt  int
	}{
		{name: "sequential", attempt: 1},
		{name: "parallel retry", parallel: true, attempt: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runner := axiom.NewRunner(axiom.WithRunnerRetry(axiom.WithRetryTimes(2)))
			if tc.parallel {
				runner.Parallel = axiom.NewParallel(axiom.WithParallelEnabled())
			}

			var events []axiom.Event
			c := axiom.NewCase(
				axiom.WithCaseSkip(axiom.SkipBecause("reason")),
				axiom.WithCaseRuntime(
					axiom.WithRuntimeEventSink(func(e axiom.Event) {
						events = append(events, e)
					}),
				),
			)
			runner.RunCase(t, c, func(*axiom.Config) {
				t.Error("skipped action ran")
			})

			require.Len(t, events, 1)
			assert.Equal(t, axiom.EventTypeCaseSkip, events[0].Type)
			assert.Equal(t, "reason", events[0].Message)
			assert.Equal(t, tc.attempt, events[0].Context.Attempt)
		})
	}
}

func TestExecution_CleanupRegisteredOnCaseStartOrSkipRunsLast(t *testing.T) {
	var order []string
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(func(cfg *axiom.Config) {
			cfg.Runtime.EmitEventSink(func(e axiom.Event) {
				if e.Type == axiom.EventTypeCaseStart || e.Type == axiom.EventTypeCaseSkip {
					cfg.T().Cleanup(func() { order = append(order, "observer") })
				}
			})
		}),
		axiom.WithRunnerRuntime(axiom.WithRuntimeTestWrap(func(next axiom.TestAction) axiom.TestAction {
			return func(cfg *axiom.Config) {
				cfg.T().Cleanup(func() { order = append(order, "wrap") })
				next(cfg)
			}
		})),
		axiom.WithRunnerFixture("fixture", func(*axiom.Config) (any, func(), error) {
			return 1, func() { order = append(order, "fixture") }, nil
		}),
	)

	runner.RunCase(t, axiom.NewCase(), func(cfg *axiom.Config) {
		axiom.GetFixture[int](cfg, "fixture")
		cfg.T().Cleanup(func() { order = append(order, "test") })
	})
	runner.RunCase(t, axiom.NewCase(axiom.WithCaseSkip(axiom.SkipBecause("reason"))), func(*axiom.Config) {})

	assert.Equal(t, []string{"fixture", "test", "wrap", "observer", "wrap", "observer"}, order)
}

const caseExecutionHelperEnv = "AXIOM_CASE_EXECUTION_HELPER"

func runCaseExecutionHelper(t *testing.T, testName string, env ...string) (string, error) {
	t.Helper()

	args := []string{"-test.run=^" + testName + "$", "-test.parallel=4", "-test.v"}
	if f := flag.Lookup("test.gocoverdir"); f != nil && f.Value.String() != "" {
		args = append(args, "-test.gocoverdir="+f.Value.String())
	}

	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), caseExecutionHelperEnv+"=1")
	cmd.Env = append(cmd.Env, env...)

	output, err := cmd.CombinedOutput()
	return string(output), err
}

func TestCaseExecution_ParallelRetry_RunsFreshLifecycleForEveryFailureKind(t *testing.T) {
	for _, failure := range []string{"error", "panic", "fail-now"} {
		t.Run(failure, func(t *testing.T) {
			output, err := runCaseExecutionHelper(
				t,
				"TestCaseExecution_ParallelRetry_LifecycleHelperProcess",
				"AXIOM_RETRY_FAILURE="+failure,
			)

			require.Error(t, err, "the first failed attempt must keep the helper process failed")
			assert.Contains(t, output, "=== PAUSE TestCaseExecution_ParallelRetry_LifecycleHelperProcess/parallel_retry_case")
			assert.Contains(t, output,
				"parallel-retry lifecycle failure="+failure+
					" parallel=true attempts=2 plugins=3 wraps=2 before=2 after=2 fixtures=2 cleanups=2 resources=1 resource-cleanups=1 delay=true",
			)
		})
	}
}

func TestCaseExecution_ParallelRetry_StopsAfterConfiguredAttempts(t *testing.T) {
	output, err := runCaseExecutionHelper(
		t,
		"TestCaseExecution_ParallelRetry_LifecycleHelperProcess",
		"AXIOM_RETRY_FAILURE=error",
		"AXIOM_RETRY_FAIL_ALL=1",
	)

	require.Error(t, err, "every attempt intentionally fails")
	assert.Contains(t, output,
		"parallel-retry lifecycle failure=error parallel=true attempts=3 plugins=4 wraps=3 before=3 after=3 fixtures=3 cleanups=3 resources=1 resource-cleanups=1 delay=true",
	)
}

func TestCaseExecution_ParallelRetry_LifecycleHelperProcess(t *testing.T) {
	if os.Getenv(caseExecutionHelperEnv) != "1" {
		t.Skip("helper process")
	}

	const retryDelay = 20 * time.Millisecond

	failure := os.Getenv("AXIOM_RETRY_FAILURE")
	failAll := os.Getenv("AXIOM_RETRY_FAIL_ALL") == "1"
	disableParallel := os.Getenv("AXIOM_DISABLE_PARALLEL") == "1"

	var attempts int
	var pluginInstalls int
	var wrappedActions int
	var beforeTests int
	var afterTests int
	var fixtureSetups int
	var fixtureCleanups int
	var resourceSetups int
	var resourceCleanups int
	var firstAttemptStarted time.Time
	var delayObserved bool
	var effectiveParallel bool
	localKey := axiom.NewLocalKey[int]("retry-attempt")

	runner := axiom.NewRunner(
		axiom.WithRunnerRetry(
			axiom.WithRetryTimes(3),
			axiom.WithRetryDelay(retryDelay),
		),
		axiom.WithRunnerParallel(axiom.WithParallelEnabled()),
		axiom.WithRunnerPlugins(func(cfg *axiom.Config) {
			pluginInstalls++
			cfg.Runtime.EmitTestWrap(func(next axiom.TestAction) axiom.TestAction {
				return func(cfg *axiom.Config) {
					wrappedActions++
					next(cfg)
				}
			})
		}),
		axiom.WithRunnerHooks(
			axiom.WithBeforeTest(func(cfg *axiom.Config) { beforeTests++ }),
			axiom.WithAfterTest(func(cfg *axiom.Config) { afterTests++ }),
		),
		axiom.WithRunnerFixture("value", func(cfg *axiom.Config) (any, func(), error) {
			fixtureSetups++
			return fixtureSetups, func() { fixtureCleanups++ }, nil
		}),
		axiom.WithRunnerResource("shared", func(runner *axiom.Runner) (any, func(), error) {
			resourceSetups++
			return "resource", func() { resourceCleanups++ }, nil
		}),
	)

	caseOptions := []axiom.CaseOption{
		axiom.WithCaseName("parallel retry case"),
		axiom.WithCaseContext(axiom.WithContextData("retry-attempt", "fresh")),
	}
	if disableParallel {
		caseOptions = append(caseOptions,
			axiom.WithCaseParallel(axiom.WithParallelDisabled()),
		)
	}

	t.Cleanup(func() {
		t.Logf(
			"parallel-retry lifecycle failure=%s parallel=%t attempts=%d plugins=%d wraps=%d before=%d after=%d fixtures=%d cleanups=%d resources=%d resource-cleanups=%d delay=%t",
			failure,
			effectiveParallel,
			attempts,
			pluginInstalls,
			wrappedActions,
			beforeTests,
			afterTests,
			fixtureSetups,
			fixtureCleanups,
			resourceSetups,
			resourceCleanups,
			delayObserved,
		)
	})

	runner.RunCase(t, axiom.NewCase(caseOptions...), func(cfg *axiom.Config) {
		attempts++
		effectiveParallel = cfg.Parallel.Enabled
		if value := axiom.MustContextValue[string](&cfg.Context, "retry-attempt"); value != "fresh" {
			cfg.T().Errorf("context leaked between attempts: %q", value)
		}
		if value, exists := axiom.GetLocal(cfg, localKey); exists {
			cfg.T().Errorf("local value leaked between attempts: %d", value)
		}
		cfg.Context.SetData("retry-attempt", "changed")
		axiom.SetLocal(cfg, localKey, attempts)

		fixtureValue := axiom.GetFixture[int](cfg, "value")
		if fixtureValue != attempts {
			cfg.T().Errorf("fixture value leaked between attempts: got %d, attempt %d", fixtureValue, attempts)
		}
		if resource := axiom.MustResource[string](cfg.Runner, "shared"); resource != "resource" {
			cfg.T().Errorf("unexpected shared resource: %q", resource)
		}

		if attempts == 1 {
			firstAttemptStarted = time.Now()
		} else {
			expectedDelay := retryDelay * time.Duration(attempts-1)
			delayObserved = time.Since(firstAttemptStarted) >= expectedDelay
		}

		if failAll {
			cfg.T().Errorf("fail attempt %d", attempts)
			return
		}

		switch attempts {
		case 1:
			switch failure {
			case "error":
				cfg.T().Error("fail the first attempt")
			case "panic":
				panic("fail the first attempt")
			case "fail-now":
				cfg.T().FailNow()
			default:
				cfg.T().Fatalf("unknown failure mode %q", failure)
			}
		default:
			if attempts > 2 {
				cfg.T().Errorf("retry did not stop after the passing attempt: %d", attempts)
			}
		}
	})
}

func TestCaseExecution_CaseDisablesRunnerParallelForRetries(t *testing.T) {
	output, err := runCaseExecutionHelper(
		t,
		"TestCaseExecution_ParallelRetry_LifecycleHelperProcess",
		"AXIOM_RETRY_FAILURE=error",
		"AXIOM_DISABLE_PARALLEL=1",
	)

	require.Error(t, err, "the first failed attempt must keep the helper process failed")
	assert.NotContains(t, output, "=== PAUSE")
	assert.Contains(t, output,
		"parallel-retry lifecycle failure=error parallel=false attempts=2 plugins=3 wraps=2 before=2 after=2 fixtures=2 cleanups=2 resources=1 resource-cleanups=1 delay=true",
	)
}

func TestCaseExecution_ParallelRetry_SkipStopsBeforeAttempts(t *testing.T) {
	output, err := runCaseExecutionHelper(
		t,
		"TestCaseExecution_ParallelRetry_SkipHelperProcess",
	)

	require.NoError(t, err)
	assert.NotContains(t, output, "=== PAUSE")
	assert.Contains(t, output, "parallel-retry skip attempts=0 plugins=2")
}

func TestCaseExecution_ParallelRetry_SkipHelperProcess(t *testing.T) {
	if os.Getenv(caseExecutionHelperEnv) != "1" {
		t.Skip("helper process")
	}

	var pluginInstalls atomic.Int64
	var attempts atomic.Int64

	runner := axiom.NewRunner(
		axiom.WithRunnerRetry(axiom.WithRetryTimes(3)),
		axiom.WithRunnerParallel(axiom.WithParallelEnabled()),
		axiom.WithRunnerPlugins(func(cfg *axiom.Config) {
			pluginInstalls.Add(1)
		}),
	)
	testCase := axiom.NewCase(
		axiom.WithCaseName("skipped"),
		axiom.WithCaseSkip(axiom.SkipBecause("not applicable")),
	)

	t.Cleanup(func() {
		t.Logf(
			"parallel-retry skip attempts=%d plugins=%d",
			attempts.Load(),
			pluginInstalls.Load(),
		)
	})

	runner.RunCase(t, testCase, func(cfg *axiom.Config) {
		attempts.Add(1)
	})
}

func TestCaseExecution_SkipIsScopedToSelectedCase(t *testing.T) {
	runner := axiom.NewRunner()
	skippedActionRan := false
	nextActionRan := false

	runner.RunCase(
		t,
		axiom.NewCase(
			axiom.WithCaseName("skipped"),
			axiom.WithCaseSkip(axiom.SkipBecause("not applicable")),
		),
		func(cfg *axiom.Config) {
			skippedActionRan = true
		},
	)
	runner.RunCase(
		t,
		axiom.NewCase(axiom.WithCaseName("next")),
		func(cfg *axiom.Config) {
			nextActionRan = true
		},
	)

	assert.False(t, skippedActionRan)
	assert.True(t, nextActionRan)
}

func TestCaseExecution_ParallelRetry_NamePluginDoesNotAccumulate(t *testing.T) {
	output, err := runCaseExecutionHelper(
		t,
		"TestCaseExecution_ParallelRetry_NamePluginHelperProcess",
	)

	require.Error(t, err, "the first failed attempt must keep the helper process failed")
	assert.Contains(t, output, "=== PAUSE TestCaseExecution_ParallelRetry_NamePluginHelperProcess/[Feature]_name")
	assert.Contains(t, output,
		"name-plugin source=name attempts=2 applications=3 names=[[Feature] name [Feature] name]",
	)
	assert.NotContains(t, output, "[Feature] [Feature] name")
}

func TestCaseExecution_ParallelRetry_NamePluginHelperProcess(t *testing.T) {
	if os.Getenv(caseExecutionHelperEnv) != "1" {
		t.Skip("helper process")
	}

	runner := axiom.NewRunner(
		axiom.WithRunnerRetry(axiom.WithRetryTimes(2)),
		axiom.WithRunnerParallel(axiom.WithParallelEnabled()),
	)

	var attempts int
	var applications int
	testCase := axiom.NewCase(
		axiom.WithCaseName("name"),
		axiom.WithCaseMeta(axiom.WithMetaFeature("Feature")),
		axiom.WithCasePlugins(func(cfg *axiom.Config) {
			applications++
			cfg.Case.Name = fmt.Sprintf("[%s] %s", cfg.Meta.Feature, cfg.Case.Name)
		}),
	)

	var names []string
	t.Cleanup(func() {
		t.Logf(
			"name-plugin source=%s attempts=%d applications=%d names=%v",
			testCase.Name,
			attempts,
			applications,
			names,
		)
	})

	runner.RunCase(t, testCase, func(cfg *axiom.Config) {
		attempts++
		names = append(names, cfg.Case.Name)

		if cfg.Case.Name != "[Feature] name" {
			cfg.T().Errorf("name plugin accumulated: %q", cfg.Case.Name)
		}
		if attempts == 1 {
			cfg.T().Error("fail the first attempt")
		}
	})
}

func TestCaseExecution_CaseRetryOneUsesRegularParallelExecution(t *testing.T) {
	var attempts atomic.Int64
	var pluginInstalls atomic.Int64
	var actionTestName string

	runner := axiom.NewRunner(
		axiom.WithRunnerRetry(axiom.WithRetryTimes(3)),
		axiom.WithRunnerParallel(axiom.WithParallelEnabled()),
		axiom.WithRunnerPlugins(func(cfg *axiom.Config) {
			pluginInstalls.Add(1)
		}),
	)
	testCase := axiom.NewCase(
		axiom.WithCaseName("name"),
		axiom.WithCaseRetry(axiom.WithRetryTimes(1)),
	)

	t.Run("scope", func(t *testing.T) {
		runner.RunCase(t, testCase, func(cfg *axiom.Config) {
			attempts.Add(1)
			actionTestName = cfg.T().Name()
		})
	})

	assert.Equal(t, int64(1), attempts.Load())
	assert.Equal(t, int64(2), pluginInstalls.Load(), "one base and one attempt config")
	assert.Equal(t, t.Name()+"/scope/name", actionTestName, "Retry.Times=1 must not add a retry wrapper")
}

func TestCaseExecution_CaseParallelEnablesRetryWrapper(t *testing.T) {
	var attempts atomic.Int64
	var actionTestName string
	var effectiveParallel bool

	runner := axiom.NewRunner(
		axiom.WithRunnerRetry(axiom.WithRetryTimes(3)),
	)
	testCase := axiom.NewCase(
		axiom.WithCaseName("name"),
		axiom.WithCaseParallel(axiom.WithParallelEnabled()),
	)

	t.Run("scope", func(t *testing.T) {
		runner.RunCase(t, testCase, func(cfg *axiom.Config) {
			attempts.Add(1)
			actionTestName = cfg.T().Name()
			effectiveParallel = cfg.Parallel.Enabled
		})
	})

	assert.Equal(t, int64(1), attempts.Load(), "a passing first attempt must stop retries")
	assert.True(t, effectiveParallel)
	assert.Equal(t, t.Name()+"/scope/name/name", actionTestName, "parallel retries must run inside the Case wrapper")
}

type parallelRetrySuiteState struct {
	attemptsMu sync.Mutex
	attempts   map[string]int
	ready      chan string
	release    chan struct{}
	overlapped atomic.Bool

	actions          atomic.Int64
	pluginInstalls   atomic.Int64
	wrappedActions   atomic.Int64
	beforeTests      atomic.Int64
	afterTests       atomic.Int64
	fixtureSetups    atomic.Int64
	fixtureCleanups  atomic.Int64
	resourceSetups   atomic.Int64
	resourceCleanups atomic.Int64
}

func newParallelRetrySuiteState() *parallelRetrySuiteState {
	return &parallelRetrySuiteState{
		attempts: map[string]int{},
		ready:    make(chan string, 2),
		release:  make(chan struct{}),
	}
}

func (s *parallelRetrySuiteState) nextAttempt(name string) int {
	s.attemptsMu.Lock()
	defer s.attemptsMu.Unlock()

	s.attempts[name]++
	return s.attempts[name]
}

func (s *parallelRetrySuiteState) attemptCount(name string) int {
	s.attemptsMu.Lock()
	defer s.attemptsMu.Unlock()

	return s.attempts[name]
}

type parallelRetryIntegrationSuite struct {
	axiom.Suite
	state *parallelRetrySuiteState
}

func (s *parallelRetryIntegrationSuite) TestParallelRetries() {
	for _, name := range []string{"first", "second"} {
		testCase := axiom.NewCase(axiom.WithCaseName(name))
		s.RunCase(testCase, func(cfg *axiom.Config) {
			attempt := s.state.nextAttempt(cfg.Case.Name)
			s.state.actions.Add(1)
			_ = axiom.GetFixture[int64](cfg, "value")
			_ = axiom.MustResource[int64](cfg.Runner, "shared")

			if attempt == 1 {
				s.state.ready <- cfg.Case.Name
				<-s.state.release
				cfg.T().Error("fail the first attempt")
			}
		})
	}
}

func TestCaseExecution_SuiteParallelRetry_CasesOverlapAndRetryIndependently(t *testing.T) {
	output, err := runCaseExecutionHelper(
		t,
		"TestCaseExecution_SuiteParallelRetry_HelperProcess",
	)

	require.Error(t, err, "each Case intentionally fails its first attempt")
	assert.Contains(t, output, "=== PAUSE TestCaseExecution_SuiteParallelRetry_HelperProcess/parallel_retry_cases/first")
	assert.Contains(t, output, "=== PAUSE TestCaseExecution_SuiteParallelRetry_HelperProcess/parallel_retry_cases/second")
	assert.Contains(t, output,
		"suite-parallel-retry first=2 second=2 overlapped=true actions=4 plugins=6 wraps=4 before=4 after=4 fixtures=4 cleanups=4 resources=1 resource-cleanups=1",
	)
}

func TestCaseExecution_SuiteParallelRetry_HelperProcess(t *testing.T) {
	if os.Getenv(caseExecutionHelperEnv) != "1" {
		t.Skip("helper process")
	}

	state := newParallelRetrySuiteState()
	runner := axiom.NewRunner(
		axiom.WithRunnerRetry(axiom.WithRetryTimes(2)),
		axiom.WithRunnerParallel(axiom.WithParallelEnabled()),
		axiom.WithRunnerPlugins(func(cfg *axiom.Config) {
			state.pluginInstalls.Add(1)
			cfg.Runtime.EmitTestWrap(func(next axiom.TestAction) axiom.TestAction {
				return func(cfg *axiom.Config) {
					state.wrappedActions.Add(1)
					next(cfg)
				}
			})
		}),
		axiom.WithRunnerHooks(
			axiom.WithBeforeTest(func(cfg *axiom.Config) { state.beforeTests.Add(1) }),
			axiom.WithAfterTest(func(cfg *axiom.Config) { state.afterTests.Add(1) }),
		),
		axiom.WithRunnerFixture("value", func(cfg *axiom.Config) (any, func(), error) {
			value := state.fixtureSetups.Add(1)
			return value, func() { state.fixtureCleanups.Add(1) }, nil
		}),
		axiom.WithRunnerResource("shared", func(runner *axiom.Runner) (any, func(), error) {
			value := state.resourceSetups.Add(1)
			return value, func() { state.resourceCleanups.Add(1) }, nil
		}),
	)

	go func() {
		timer := time.NewTimer(time.Second)
		defer timer.Stop()

		select {
		case first := <-state.ready:
			select {
			case second := <-state.ready:
				state.overlapped.Store(first != second)
			case <-timer.C:
			}
		case <-timer.C:
		}

		close(state.release)
	}()

	t.Cleanup(func() {
		t.Logf(
			"suite-parallel-retry first=%d second=%d overlapped=%t actions=%d plugins=%d wraps=%d before=%d after=%d fixtures=%d cleanups=%d resources=%d resource-cleanups=%d",
			state.attemptCount("first"),
			state.attemptCount("second"),
			state.overlapped.Load(),
			state.actions.Load(),
			state.pluginInstalls.Load(),
			state.wrappedActions.Load(),
			state.beforeTests.Load(),
			state.afterTests.Load(),
			state.fixtureSetups.Load(),
			state.fixtureCleanups.Load(),
			state.resourceSetups.Load(),
			state.resourceCleanups.Load(),
		)
	})

	testSuite := axiom.NewSuiteFactory(
		t,
		func() *parallelRetryIntegrationSuite {
			return &parallelRetryIntegrationSuite{state: state}
		},
		axiom.WithSuiteConfigRunner(runner),
	)
	testSuite.Test(
		"parallel retry cases",
		(*parallelRetryIntegrationSuite).TestParallelRetries,
	)
	testSuite.Run()
}

func TestCaseExecution_KeepsTemplateIsolatedFromBasePlugins(t *testing.T) {
	pluginInstalls := 0
	var sourceNames []string
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(func(cfg *axiom.Config) {
			pluginInstalls++
			sourceNames = append(sourceNames, cfg.Case.Name)
			cfg.Case.Name = "plugin:" + cfg.Case.Name
			cfg.Case.Context.SetData("base-plugin", pluginInstalls)
			cfg.Context.SetData("plugin-install", pluginInstalls)
		}),
	)
	testCase := axiom.NewCase(
		axiom.WithCaseName("case"),
		axiom.WithCaseContext(axiom.WithContextData("source", "original")),
	)

	runner.RunCase(t, testCase, func(cfg *axiom.Config) {
		assert.Equal(t, "plugin:case", cfg.Case.Name)
		assert.Equal(t, 2, axiom.MustContextValue[int](&cfg.Context, "plugin-install"))
	})

	assert.Equal(t, []string{"case", "case"}, sourceNames)
	assert.Equal(t, "case", testCase.Name)
	assert.Equal(t, "original", axiom.MustContextValue[string](&testCase.Context, "source"))
	_, mutated := testCase.Context.Data["base-plugin"]
	assert.False(t, mutated)
	assert.Equal(t, 2, pluginInstalls, "planning and attempt configs install plugins independently")
}

func TestExecutionSelectionAndSkipInheritance(t *testing.T) {
	var outcomes []axiom.Attempt
	var raw []axiom.EventType
	var wrapped, before, after, bodies int
	runner := axiom.NewRunner(
		axiom.WithRunnerSkip(axiom.SkipBecause("runner disabled")),
		axiom.WithRunnerHooks(
			axiom.WithBeforeTest(func(*axiom.Config) { before++ }),
			axiom.WithAfterTest(func(*axiom.Config) { after++ }),
		),
		axiom.WithRunnerRuntime(
			axiom.WithRuntimeAttemptSink(func(e axiom.Attempt) {
				outcomes = append(outcomes, e)
			}),
			axiom.WithRuntimeEventSink(func(e axiom.Event) { raw = append(raw, e.Type) }),
			axiom.WithRuntimeTestWrap(func(next axiom.TestAction) axiom.TestAction {
				return func(c *axiom.Config) {
					wrapped++
					next(c)
				}
			}),
		),
	)
	for _, c := range []axiom.Case{
		axiom.NewCase(axiom.WithCaseName("inherited")),
		axiom.NewCase(axiom.WithCaseName("explicit"), axiom.WithCaseSkip(axiom.SkipBecause("feature disabled"))),
		axiom.NewCase(axiom.WithCaseName("enabled"), axiom.WithCaseSkip(axiom.WithSkipDisabled())),
		axiom.NewCase(axiom.WithCaseName("filtered"), axiom.WithCaseSkip(axiom.WithSkipDisabled()),
			axiom.WithCasePlugins(func(c *axiom.Config) { c.Attempt.Exclude("different country") })),
	} {
		runner.RunCase(t, c, func(*axiom.Config) { bodies++ })
	}
	assert.Equal(t, 3, wrapped)
	assert.Equal(t, 1, before)
	assert.Equal(t, 1, after)
	assert.Equal(t, 1, bodies)
	require.Len(t, outcomes, 4)
	assert.Equal(t, "runner disabled", outcomes[0].Decision.Reason)
	assert.Equal(t, "feature disabled", outcomes[1].Decision.Reason)
	assert.Equal(t, axiom.AttemptSkipped, outcomes[0].Outcome.Status)
	assert.Equal(t, axiom.AttemptSkipped, outcomes[1].Outcome.Status)
	assert.Equal(t, axiom.AttemptPassed, outcomes[2].Outcome.Status)
	assert.Equal(t, axiom.DecisionExclude, outcomes[3].Decision.Kind)
	assert.Nil(t, outcomes[3].Outcome)
	assert.Equal(t, []axiom.EventType{
		axiom.EventTypeRunnerBeforeAllStart, axiom.EventTypeRunnerBeforeAllFinish,
		axiom.EventTypeCaseSkip, axiom.EventTypeCaseSkip,
		axiom.EventTypeCaseStart, axiom.EventTypeCaseFinish, axiom.EventTypeCaseExcluded,
	}, raw)
}

func TestCaseExecution_WrapsCalled(t *testing.T) {
	var order []string

	rt := axiom.NewRuntime(
		axiom.WithRuntimeTestWrap(
			func(next axiom.TestAction) axiom.TestAction {
				return func(c *axiom.Config) {
					order = append(order, "wrap1")
					next(c)
				}
			},
		),
		axiom.WithRuntimeTestWrap(
			func(next axiom.TestAction) axiom.TestAction {
				return func(c *axiom.Config) {
					order = append(order, "wrap2")
					next(c)
				}
			},
		),
	)

	testCase := axiom.Case{
		Runtime: rt,
	}

	axiom.NewRunner().RunCase(t, testCase, func(_ *axiom.Config) {
		order = append(order, "body")
	})

	assert.Equal(t,
		[]string{"wrap1", "wrap2", "body"},
		order,
	)
}

func TestCaseExecution_HooksOrder(t *testing.T) {
	var calls []string

	testCase := axiom.Case{
		Name: "T",
		Hooks: axiom.Hooks{
			BeforeTest: []axiom.TestHook{
				func(_ *axiom.Config) { calls = append(calls, "before") },
			},
			AfterTest: []axiom.TestHook{
				func(_ *axiom.Config) { calls = append(calls, "after") },
			},
		},
	}

	axiom.NewRunner().RunCase(t, testCase, func(_ *axiom.Config) {
		calls = append(calls, "body")
	})

	assert.Equal(t,
		[]string{"before", "body", "after"},
		calls,
	)
}

func TestCaseExecution_EmitsStartAndFinishFacts(t *testing.T) {
	var events []axiom.Event
	testCase := axiom.Case{
		Runtime: axiom.NewRuntime(
			axiom.WithRuntimeEventSink(func(e axiom.Event) {
				events = append(events, e)
			}),
		),
	}

	axiom.NewRunner().RunCase(t, testCase, func(_ *axiom.Config) {})

	require.Len(t, events, 2)
	assert.Equal(t, axiom.EventTypeCaseStart, events[0].Type)
	assert.Equal(t, axiom.EventTypeCaseFinish, events[1].Type)
}
