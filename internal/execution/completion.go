package execution

import "time"

// completion pairs a native result with the scheduler's retry decision.
type completion struct {
	result Result
	retry  bool
}

func (a *attempt) recordCleanupTime() {
	a.mu.Lock()
	a.cleanupAt = time.Now()
	a.mu.Unlock()
}

// completePending delivers a late result after the retry loop has returned.
func (a *attempt) completePending() {
	if result, ready := a.claimResult(); ready {
		a.publish(completion{result: result})
	}
}

// claimResult claims delivery once, after t.Run or during parent cleanup.
// Native cleanup alone is too early to observe the final status.
func (a *attempt) claimResult() (Result, bool) {
	// A sibling cleanup panic can run parent cleanup while this callback is
	// still active. That is process teardown, not native completion of this T.
	if a.t != nil && !a.callbackReturned.Load() {
		return Result{}, false
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if a.resultClaimed {
		return Result{}, false
	}

	// Callback return can precede parallel children and native cleanup. A
	// sibling panic must not finalize this attempt while either is pending.
	if a.t != nil && a.cleanupAt.IsZero() {
		return Result{}, false
	}

	a.resultClaimed = true
	return a.nativeResult(), true
}

// nativeResult reads native status only after completion, while mu is held.
func (a *attempt) nativeResult() Result {
	switch {
	case a.t == nil:
		return Result{Kind: ResultNotSelected}

	case a.spec.Decision.Kind == DecisionExclude:
		return Result{Kind: ResultExcluded}

	default:
		status := AttemptPassed
		if a.t.Failed() {
			status = AttemptFailed
		} else if a.t.Skipped() {
			status = AttemptSkipped
		}

		return Result{
			Kind: ResultCompleted,
			Outcome: &Outcome{
				Status:    status,
				TestName:  a.t.Name(),
				StartedAt: a.startedAt,
				CleanupAt: a.cleanupAt,
			},
		}
	}
}

func (a *attempt) publish(final completion) {
	if complete := a.spec.Observer.OnComplete; complete != nil {
		// Deliver the terminal result even if the retry observer panics.
		defer complete(final.result)
	}

	if final.retry {
		a.dispatch(Event{Type: AttemptRetryScheduled})
	}
}
