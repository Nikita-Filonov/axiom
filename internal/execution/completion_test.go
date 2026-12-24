package execution

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAttemptFinalizeIgnoresActiveCallback(t *testing.T) {
	completed := false
	a := &attempt{
		t: &testing.T{},
		spec: Spec{Complete: func(Result) {
			completed = true
		}},
	}

	assert.False(t, a.finalize(true))
	assert.False(t, completed)
}

func TestAttemptFinalizeWaitsForCleanup(t *testing.T) {
	var completed []Result
	t.Run("parent", func(parent *testing.T) {
		var native *testing.T
		a := &attempt{spec: Spec{
			Name:     "attempt",
			Decision: Decision{Kind: DecisionRun},
			Bind:     func(t *testing.T) { native = t },
			Complete: func(result Result) { completed = append(completed, result) },
		}}
		a.spec.Body = func() {
			native.Cleanup(func() {
				assert.False(native, a.finalize(true), "cleanup is still running")
				assert.Empty(native, completed)
			})
		}
		assert.False(parent, a.run(parent, true))
	})

	require.Len(t, completed, 1, "deferred completion must still be delivered once")
	require.NotNil(t, completed[0].Outcome)
	assert.Equal(t, AttemptPassed, completed[0].Outcome.Status)
	assert.False(t, completed[0].Outcome.CleanupAt.IsZero())
}

func TestAttemptCompletesOnceWhenRetryObserverPanics(t *testing.T) {
	failed := &testing.T{}
	failed.Fail()
	var completed []Result
	a := &attempt{
		t: failed,
		spec: Spec{
			Decision: Decision{Kind: DecisionRun},
			Observe:  func(e Event) { panic(e.Type) },
			Complete: func(r Result) { completed = append(completed, r) },
		},
	}
	a.callbackReturned.Store(true)
	a.recordCleanupTime()

	assert.PanicsWithValue(t, AttemptRetryScheduled, func() { a.finalize(true) })
	assert.False(t, a.finalize(false))
	require.Len(t, completed, 1)
	assert.Equal(t, AttemptFailed, completed[0].Outcome.Status)
}

func TestAttemptShouldRetry(t *testing.T) {
	for _, tc := range []struct {
		name     string
		want     bool
		result   Result
		decision DecisionKind
	}{
		{
			name: "passed",
			result: Result{
				Kind:    ResultCompleted,
				Outcome: &Outcome{Status: AttemptPassed},
			},
			decision: DecisionRun,
		},
		{
			name: "failed",
			want: true,
			result: Result{
				Kind:    ResultCompleted,
				Outcome: &Outcome{Status: AttemptFailed},
			},
			decision: DecisionRun,
		},
		{
			name: "runtime skip",
			result: Result{
				Kind:    ResultCompleted,
				Outcome: &Outcome{Status: AttemptSkipped},
			},
			decision: DecisionRun,
		},
		{
			name: "policy skip with cleanup failure",
			result: Result{
				Kind:    ResultCompleted,
				Outcome: &Outcome{Status: AttemptFailed},
			},
			decision: DecisionSkip,
		},
		{
			name:     "excluded",
			result:   Result{Kind: ResultExcluded},
			decision: DecisionExclude,
		},
		{
			name:     "native deselection",
			result:   Result{Kind: ResultNotSelected},
			decision: DecisionRun,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &attempt{spec: Spec{Decision: Decision{Kind: tc.decision}}}
			assert.Equal(t, tc.want, a.shouldRetry(tc.result))
		})
	}
}
