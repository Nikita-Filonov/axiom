package execution

import (
	"encoding/json"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests exercise the engine with plain callbacks, without a Runner or
// Config. Public integration tests cover the separate Axiom adapter.
func TestEngineAttemptLifecycle(t *testing.T) {
	var calls []string
	var events []Event
	var completed []Result
	var native *testing.T
	spec := Spec{
		Name:     "attempt",
		Decision: Decision{Kind: DecisionRun},
		Bind:     func(t *testing.T) { native = t },
		Lifecycle: Lifecycle{
			Around: func(next func()) {
				calls = append(calls, "enter")
				defer func() { calls = append(calls, "exit") }()
				next()
			},
			Before: func() { calls = append(calls, "before") },
			Body: func() {
				calls = append(calls, "body")
				native.Cleanup(func() { calls = append(calls, "native cleanup") })
			},
			After:   func() { calls = append(calls, "after") },
			Release: func() { calls = append(calls, "release") },
		},
		Observer: Observer{
			OnEvent:    func(e Event) { events = append(events, e) },
			OnComplete: func(r Result) { completed = append(completed, r) },
		},
	}

	a := &attempt{spec: spec}
	result, ready := a.run(t)
	require.True(t, ready)
	assert.Empty(t, completed, "the scheduler has not decided whether to retry yet")
	a.publish(completion{result: result})

	assert.Equal(t, []string{"enter", "before", "body", "after", "release", "exit", "native cleanup"}, calls)

	require.Len(t, completed, 1)
	assert.Equal(t, result, completed[0])
	require.NotNil(t, result.Outcome)
	assert.Equal(t, AttemptPassed, result.Outcome.Status)
	assert.Equal(t, t.Name()+"/attempt", result.Outcome.TestName)
	assert.False(t, result.Outcome.CleanupAt.Before(result.Outcome.StartedAt))
	assert.Equal(t, []Event{
		{Type: AttemptStarted, Decision: spec.Decision},
		{Type: AttemptExecutionFinished, Decision: spec.Decision},
	}, events)

	// Changes to the delivered result and late work cannot reopen an attempt.
	result.Outcome.Status = AttemptFailed
	a.emit(Event{Type: AttemptStarted})
	a.completePending()
	assert.Len(t, events, 2)
	assert.Len(t, completed, 1)
}

func TestEngineWrapperSkipsBeforeCallingNext(t *testing.T) {
	var native *testing.T
	var order []string
	unexpected := func() { t.Error("lifecycle ran despite the wrapper skipping the attempt") }
	spec := Spec{
		Name:     "wrapped",
		Decision: Decision{Kind: DecisionRun},
		Bind:     func(t *testing.T) { native = t },
		Lifecycle: Lifecycle{
			Around: func(func()) {
				native.Cleanup(func() { order = append(order, "cleanup") })
				native.Skip("dependency unavailable")
			},
			Before:  unexpected,
			Body:    unexpected,
			After:   unexpected,
			Release: unexpected,
		},
		Observer: Observer{
			OnEvent: func(e Event) { order = append(order, string(e.Type)) },
			OnComplete: func(r Result) {
				order = append(order, string(r.Outcome.Status))
			},
		},
	}

	Run(t, Plan{MaxAttempts: 2, Prepare: func(PrepareContext) Spec { return spec }})

	assert.Equal(t, []string{"attempt.started", "attempt.execution.finished", "cleanup", "skipped"}, order)
}

func TestEngineSelectionBranches(t *testing.T) {
	for _, kind := range []DecisionKind{DecisionSkip, DecisionExclude} {
		t.Run(string(kind), func(t *testing.T) {
			var wrapped, cleaned bool
			var events []Event
			var completed []Result
			var native *testing.T
			unexpected := func() { t.Error("execution callback ran") }
			runParallelAttempt(t, Spec{
				Name: "selected",
				Decision: Decision{
					Kind:   kind,
					Reason: "disabled",
				},
				Bind: func(t *testing.T) { native = t },
				Lifecycle: Lifecycle{
					Around: func(next func()) {
						wrapped = true
						native.Cleanup(func() { cleaned = true })
						next()
					},
					Before:  unexpected,
					Body:    unexpected,
					After:   unexpected,
					Release: unexpected,
				},
				Observer: Observer{
					OnEvent:    func(e Event) { events = append(events, e) },
					OnComplete: func(r Result) { completed = append(completed, r) },
				},
			})

			require.Len(t, completed, 1, "terminal policy must not suspend in Parallel")
			result := completed[0]
			if kind == DecisionExclude {
				assert.False(t, wrapped)
				assert.False(t, cleaned)
				assert.Equal(t, ResultExcluded, result.Kind)
				assert.Nil(t, result.Outcome)
				assert.Empty(t, events)
			} else {
				assert.True(t, wrapped)
				assert.True(t, cleaned)
				assert.Equal(t, AttemptSkipped, result.Outcome.Status)
				require.Len(t, events, 2)
				assert.Equal(t, AttemptStarted, events[0].Type)
				assert.Equal(t, AttemptExecutionFinished, events[1].Type)
			}
		})
	}
}

func TestEngineParallelCompletion(t *testing.T) {
	var events []Event
	var completed []Result
	var cleaned bool
	t.Run("parent", func(parent *testing.T) {
		var native *testing.T
		runParallelAttempt(parent, Spec{
			Name:     "parallel",
			Decision: Decision{Kind: DecisionRun},
			Bind:     func(t *testing.T) { native = t },
			Lifecycle: Lifecycle{
				Body: func() { native.Cleanup(func() { cleaned = true }) },
			},
			Observer: Observer{
				OnEvent:    func(e Event) { events = append(events, e) },
				OnComplete: func(r Result) { completed = append(completed, r) },
			},
		})
		assert.False(parent, cleaned)
		assert.Empty(parent, events, "a paused attempt has not started execution")
		assert.Empty(parent, completed)
	})

	require.Len(t, completed, 1)
	assert.True(t, cleaned)
	assert.Equal(t, AttemptPassed, completed[0].Outcome.Status)
	assert.Equal(t, AttemptStarted, events[0].Type)
	assert.Equal(t, AttemptExecutionFinished, events[len(events)-1].Type)
}

func TestEngineNativeParallelIsNotAnEarlyPass(t *testing.T) {
	var completed []Result
	t.Run("parent", func(t *testing.T) {
		var native *testing.T
		spec := Spec{
			Name:      "direct",
			Decision:  Decision{Kind: DecisionRun},
			Bind:      func(t *testing.T) { native = t },
			Lifecycle: Lifecycle{Body: func() { native.Parallel() }},
			Observer: Observer{
				OnComplete: func(r Result) { completed = append(completed, r) },
			},
		}
		Run(t, Plan{
			MaxAttempts: 2,
			Prepare:     func(PrepareContext) Spec { return spec },
		})
		assert.Empty(t, completed)
	})

	require.Len(t, completed, 1)
	assert.Equal(t, AttemptPassed, completed[0].Outcome.Status)
}

func TestRunParallelRetryUsesOneContainer(t *testing.T) {
	var names []string
	var prepared []int

	t.Run("parent", func(parent *testing.T) {
		Run(parent, Plan{
			Name:        "case",
			Parallel:    true,
			MaxAttempts: 2,

			Prepare: func(ctx PrepareContext) Spec {
				prepared = append(prepared, ctx.Number)

				return Spec{
					Name:     "attempt",
					Decision: Decision{Kind: DecisionRun},
					Bind:     func(t *testing.T) { names = append(names, t.Name()) },
				}
			},
		})

		assert.Empty(parent, names, "the container has not resumed")
	})

	assert.Equal(t, []int{1}, prepared, "a passing attempt stops retries")
	assert.Equal(t, []string{t.Name() + "/parent/case/attempt"}, names)
}

func TestRunnerShouldRetry(t *testing.T) {
	r := runner{plan: Plan{MaxAttempts: 2}}
	failed := Result{Kind: ResultCompleted, Outcome: &Outcome{Status: AttemptFailed}}

	for _, tc := range []struct {
		name     string
		number   int
		decision DecisionKind
		result   Result
		want     bool
	}{
		{
			name:     "failed with attempts left",
			number:   1,
			decision: DecisionRun,
			result:   failed,
			want:     true,
		},
		{
			name:     "failed on last attempt",
			number:   2,
			decision: DecisionRun,
			result:   failed,
		},
		{
			name:     "passed",
			number:   1,
			decision: DecisionRun,
			result:   Result{Kind: ResultCompleted, Outcome: &Outcome{Status: AttemptPassed}},
		},
		{
			name:     "runtime skip",
			number:   1,
			decision: DecisionRun,
			result:   Result{Kind: ResultCompleted, Outcome: &Outcome{Status: AttemptSkipped}},
		},
		{
			name:     "policy skip with cleanup failure",
			number:   1,
			decision: DecisionSkip,
			result:   failed,
		},
		{
			name:     "excluded",
			number:   1,
			decision: DecisionExclude,
			result:   Result{Kind: ResultExcluded},
		},
		{
			name:     "native deselection",
			number:   1,
			decision: DecisionRun,
			result:   Result{Kind: ResultNotSelected},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, r.shouldRetry(tc.number, Decision{Kind: tc.decision}, tc.result))
		})
	}
}

func TestEnginePreparesRetriesLazily(t *testing.T) {
	var prepared []int
	plan := Plan{
		MaxAttempts: 2,
		Prepare: func(ctx PrepareContext) Spec {
			prepared = append(prepared, ctx.Number)

			return Spec{Decision: Decision{Kind: DecisionRun}}
		},
	}

	Run(t, plan)
	assert.Equal(t, []int{1}, prepared)
}

func TestEngineNativeOutcomes(t *testing.T) {
	for _, mode := range []string{
		"cleanup", "cleanup-panic", "child", "runtime-skip", "fail-skip", "policy-skip-fail",
		"panic", "retry", "retry-exclude", "retry-filter", "filter", "concurrent", "suspended",
	} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "events.json")
			pattern := "^TestEngineProbe$"
			if mode == "filter" || mode == "retry-filter" {
				// Match Go's #NN suffix too if a retry accidentally reuses the first name.
				pattern += "/^selected"
			}
			args := []string{"-test.run=" + pattern}
			// Share Go's coverage directory so subprocess-only failure paths
			// contribute to the same package coverage report.
			if f := flag.Lookup("test.gocoverdir"); f != nil && f.Value.String() != "" {
				args = append(args, "-test.gocoverdir="+f.Value.String())
			}

			cmd := exec.Command(os.Args[0], args...)
			cmd.Env = append(os.Environ(), "AXIOM_ENGINE_PROBE="+mode, "AXIOM_ENGINE_OUTPUT="+path)

			output, err := cmd.CombinedOutput()
			if mode == "runtime-skip" || mode == "filter" || mode == "concurrent" {
				require.NoError(t, err, "%s", output)
			} else {
				require.Error(t, err, "%s", output)
			}

			data, err := os.ReadFile(path)
			require.NoError(t, err, "%s", output)
			var snapshot engineProbeSnapshot
			require.NoError(t, json.Unmarshal(data, &snapshot))
			require.NotEmpty(t, snapshot.Results)
			if mode == "concurrent" {
				require.Len(t, snapshot.Results, 10, "each parallel case must complete once")
				assert.Len(t, snapshot.Events, 20, "each case must emit start and finish")
			}

			var retries int
			for _, event := range snapshot.Events {
				if event.Type == AttemptRetryScheduled {
					assert.Equal(t, DecisionRun, event.Decision.Kind)
					retries++
				}
			}
			switch mode {
			case "cleanup", "child", "fail-skip", "panic":
				assert.Equal(t, 2, retries)
			case "retry", "retry-exclude", "retry-filter":
				assert.Equal(t, 1, retries)
			default:
				assert.Zero(t, retries)
			}

			last := snapshot.Results[len(snapshot.Results)-1]
			if mode == "retry-exclude" || mode == "retry-filter" {
				require.Len(t, snapshot.Results, 2)
				assert.Equal(t, AttemptFailed, snapshot.Results[0].Outcome.Status)
				require.Len(t, snapshot.Events, 3, "only the failed attempt emits events")
				assert.Equal(t, AttemptStarted, snapshot.Events[0].Type)
				assert.Equal(t, AttemptExecutionFinished, snapshot.Events[1].Type)
				assert.Equal(t, AttemptRetryScheduled, snapshot.Events[2].Type)
			}
			switch mode {
			case "retry-exclude":
				assert.Equal(t, ResultExcluded, last.Kind)
				assert.Nil(t, last.Outcome)
				return
			case "filter", "retry-filter":
				assert.Equal(t, ResultNotSelected, last.Kind)
				assert.Nil(t, last.Outcome)
				return
			}
			assert.Equal(t, ResultCompleted, last.Kind)
			status := AttemptFailed
			switch mode {
			case "runtime-skip", "retry":
				status = AttemptSkipped
			case "concurrent":
				status = AttemptPassed
			}
			assert.Equal(t, status, last.Outcome.Status)
			if mode == "policy-skip-fail" || mode == "suspended" {
				assert.Len(t, snapshot.Results, 1, "a skipped or suspended attempt must not retry")
			}
			if mode == "retry" {
				require.Len(t, snapshot.Results, 2)
				assert.Equal(t, AttemptFailed, snapshot.Results[0].Outcome.Status)
				assert.GreaterOrEqual(t, snapshot.Results[1].Outcome.StartedAt.Sub(snapshot.Results[0].Outcome.CleanupAt), time.Millisecond)
			}
		})
	}
}

func TestEngineParallelCleanupPanicDoesNotCompleteRunningSibling(t *testing.T) {
	for _, pending := range []string{"body", "cleanup", "child"} {
		t.Run(pending, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "events.json")
			args := []string{"-test.run=^TestEngineProbe$", "-test.parallel=2", "-test.timeout=10s"}
			if f := flag.Lookup("test.gocoverdir"); f != nil && f.Value.String() != "" {
				args = append(args, "-test.gocoverdir="+f.Value.String())
			}

			cmd := exec.Command(os.Args[0], args...)
			cmd.Env = append(
				os.Environ(),
				"AXIOM_ENGINE_PROBE=parallel-cleanup-panic",
				"AXIOM_ENGINE_PENDING="+pending,
				"AXIOM_ENGINE_OUTPUT="+path,
			)

			output, err := cmd.CombinedOutput()
			require.Error(t, err, "%s", output)
			require.Contains(t, string(output), "panic: cleanup panic")
			require.NotContains(t, string(output), "WARNING: DATA RACE")

			data, err := os.ReadFile(path)
			require.NoError(t, err, "%s", output)
			var snapshot engineProbeSnapshot
			require.NoError(t, json.Unmarshal(data, &snapshot))
			require.Len(t, snapshot.Results, 1, "the running sibling has no terminal result")
			require.NotNil(t, snapshot.Results[0].Outcome)
			assert.Equal(t, AttemptFailed, snapshot.Results[0].Outcome.Status)
			assert.Contains(t, snapshot.Results[0].Outcome.TestName, "/crash")
			assert.False(t, snapshot.Results[0].Outcome.CleanupAt.IsZero())
		})
	}
}

type engineProbeSnapshot struct {
	Events  []Event
	Results []Result
}

func TestEngineProbe(t *testing.T) {
	mode := os.Getenv("AXIOM_ENGINE_PROBE")
	if mode == "" {
		t.Skip("subprocess only")
	}
	var mu sync.Mutex
	var snapshot engineProbeSnapshot
	t.Cleanup(func() {
		mu.Lock()
		defer mu.Unlock()
		data, err := json.Marshal(snapshot)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(os.Getenv("AXIOM_ENGINE_OUTPUT"), data, 0600))
	})

	observer := Observer{
		OnEvent: func(e Event) {
			mu.Lock()
			snapshot.Events = append(snapshot.Events, e)
			mu.Unlock()
		},
		OnComplete: func(r Result) {
			mu.Lock()
			snapshot.Results = append(snapshot.Results, r)
			mu.Unlock()
		},
	}
	if mode == "parallel-cleanup-panic" {
		runParallelCleanupPanicProbe(t, observer)
		return
	}

	prepare := func(ctx PrepareContext) Spec {
		var native *testing.T
		spec := Spec{
			Name:     "other",
			Decision: Decision{Kind: DecisionRun},
			Bind:     func(t *testing.T) { native = t },
			Lifecycle: Lifecycle{
				Body: func() { runProbeBody(native, mode) },
			},
			Observer: observer,
		}
		if ctx.Number > 1 {
			switch mode {
			case "retry":
				spec.Decision = Decision{Kind: DecisionSkip, Reason: "disabled after failure"}
			case "retry-exclude":
				spec.Decision = Decision{Kind: DecisionExclude, Reason: "filtered after failure"}
			}
		}
		if mode == "retry-filter" && ctx.Number == 1 {
			spec.Name = "selected"
		}
		if mode == "policy-skip-fail" {
			spec.Decision = Decision{
				Kind:   DecisionSkip,
				Reason: "disabled",
			}
			spec.Lifecycle.Around = func(next func()) {
				native.Cleanup(func() { native.Error("reporting cleanup failure") })
				next()
			}
		}
		return spec
	}

	if mode == "concurrent" {
		for range 10 {
			Run(t, Plan{Parallel: true, MaxAttempts: 1, Prepare: prepare})
		}
		return
	}
	Run(t, Plan{
		Name:        "run",
		MaxAttempts: 3,
		RetryDelay:  time.Millisecond,
		Prepare:     prepare,
	})
}

func runProbeBody(native *testing.T, mode string) {
	switch mode {
	case "cleanup":
		native.Cleanup(func() { native.Error("cleanup failure") })
	case "cleanup-panic":
		native.Cleanup(func() { panic("cleanup panic") })
	case "child":
		native.Run("child", func(t *testing.T) {
			t.Parallel()
			t.Error("child failure")
		})
	case "runtime-skip":
		native.Skip("runtime reason")
	case "fail-skip":
		native.Error("failure wins")
		native.SkipNow()
	case "panic":
		panic("body panic")
	case "retry", "retry-exclude", "retry-filter":
		native.Error("first failure")
	case "suspended":
		native.Parallel()
		native.Error("failure after the scheduler returned")
	case "concurrent":
		// Observer and result reads stay safe for concurrent cases.
		native.Log("concurrent body")
	}
}

func runParallelAttempt(t *testing.T, spec Spec) {
	t.Helper()

	Run(t, Plan{
		Parallel:    true,
		MaxAttempts: 1,
		Prepare:     func(PrepareContext) Spec { return spec },
	})
}

func runParallelCleanupPanicProbe(t *testing.T, observer Observer) {
	started := make(chan struct{})
	block := func() {
		close(started)
		select {}
	}

	var runningT *testing.T
	runParallelAttempt(t, Spec{
		Name:     "still-running",
		Decision: Decision{Kind: DecisionRun},
		Bind:     func(t *testing.T) { runningT = t },
		Lifecycle: Lifecycle{
			Body: func() {
				switch os.Getenv("AXIOM_ENGINE_PENDING") {
				case "cleanup":
					runningT.Cleanup(block)
				case "child":
					runningT.Run("child", func(child *testing.T) {
						child.Parallel()
						block()
					})
				default:
					block()
				}
			},
		},
		Observer: observer,
	})

	var crashT *testing.T
	runParallelAttempt(t, Spec{
		Name:     "crash",
		Decision: Decision{Kind: DecisionRun},
		Bind:     func(t *testing.T) { crashT = t },
		Lifecycle: Lifecycle{
			Body: func() {
				<-started
				crashT.Cleanup(func() { panic("cleanup panic") })
			},
		},
		Observer: observer,
	})
}
