package execution

import "time"

func (a *attempt) recordCleanupTime() {
	a.mu.Lock()
	a.cleanupAt = time.Now()
	a.mu.Unlock()
}

// finalize makes the retry decision before publishing the terminal result.
// Only the caller that observed completion can schedule the next attempt.
func (a *attempt) finalize(canRetry bool) bool {
	result, ready := a.captureResult()
	if !ready {
		return false
	}

	retry := canRetry && a.shouldRetry(result)
	if a.spec.Complete != nil {
		// Deliver the captured outcome even if the retry observer panics.
		defer a.spec.Complete(result)
	}

	if retry {
		a.dispatch(Event{Type: AttemptRetryScheduled, Decision: a.spec.Decision})
	}

	return retry
}

// captureResult claims delivery once, after t.Run or during parent cleanup.
// Native cleanup alone is too early to observe the final status.
func (a *attempt) captureResult() (Result, bool) {
	// A sibling cleanup panic can run parent cleanup while this callback is
	// still active. That is process teardown, not native completion of this T.
	if a.t != nil && !a.callbackReturned.Load() {
		return Result{}, false
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if a.finalized {
		return Result{}, false
	}

	// Callback return can precede parallel children and native cleanup. A
	// sibling panic must not finalize this attempt while either is pending.
	if a.t != nil && a.cleanupAt.IsZero() {
		return Result{}, false
	}

	a.finalized = true
	return a.observeResult(), true
}

// observeResult reads native status only after completion, while mu is held.
func (a *attempt) observeResult() Result {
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

// A policy skip must not retry even when its reporting cleanup fails.
func (a *attempt) shouldRetry(result Result) bool {
	return a.spec.Decision.Kind == DecisionRun &&
		result.Kind == ResultCompleted &&
		result.Outcome.Status == AttemptFailed
}
