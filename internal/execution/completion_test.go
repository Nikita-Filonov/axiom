package execution

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAttemptIgnoresActiveCallback(t *testing.T) {
	a := &attempt{t: &testing.T{}}
	a.recordCleanupTime()

	_, ready := a.claimResult()
	assert.False(t, ready)
}

func TestAttemptWaitsForCleanup(t *testing.T) {
	var completed []Result
	t.Run("parent", func(parent *testing.T) {
		var native *testing.T
		a := &attempt{}
		a.spec = Spec{
			Name:     "attempt",
			Decision: Decision{Kind: DecisionRun},
			Bind:     func(t *testing.T) { native = t },
			Lifecycle: Lifecycle{
				Body: func() {
					native.Cleanup(func() {
						a.completePending()
						assert.Empty(native, completed, "cleanup is still running")
					})
				},
			},
			Observer: Observer{
				OnComplete: func(result Result) { completed = append(completed, result) },
			},
		}

		result, ready := a.run(parent)
		require.True(parent, ready)
		a.publish(completion{result: result})
	})

	require.Len(t, completed, 1, "parent cleanup must not repeat delivery")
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
			Observer: Observer{
				OnEvent:    func(e Event) { panic(e.Type) },
				OnComplete: func(r Result) { completed = append(completed, r) },
			},
		},
	}
	a.callbackReturned.Store(true)
	a.recordCleanupTime()

	result, ready := a.claimResult()
	require.True(t, ready)
	assert.PanicsWithValue(t, AttemptRetryScheduled, func() {
		a.publish(completion{result: result, retry: true})
	})

	a.completePending()
	require.Len(t, completed, 1)
	assert.Equal(t, AttemptFailed, completed[0].Outcome.Status)
}
