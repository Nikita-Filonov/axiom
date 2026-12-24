package testtimeout

import (
	"time"

	"github.com/Nikita-Filonov/axiom"
)

type attemptResult struct {
	finishedAt time.Time
	panicValue any
}

func (r attemptResult) timedOut(deadline time.Time) bool {
	// A zero finish time means the body was still running when the timer fired.
	return r.finishedAt.IsZero() || !r.finishedAt.Before(deadline)
}

func (settings Config) wrap(next axiom.TestAction) axiom.TestAction {
	return func(cfg *axiom.Config) {
		if cfg.Attempt.Decision.Kind != axiom.DecisionRun {
			next(cfg)
			return
		}

		runWithTimeout(cfg, settings, next)
	}
}

func runWithTimeout(cfg *axiom.Config, settings Config, next axiom.TestAction) {
	deadline := time.Now().Add(settings.Timeout)
	if settings.ContextDeadline {
		cancel := applyContextDeadline(cfg, deadline)
		defer cancel()
	}

	done := make(chan attemptResult, 1)
	go func() {
		defer func() {
			done <- attemptResult{panicValue: recover(), finishedAt: time.Now()}
		}()
		next(cfg)
	}()

	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()

	var outcome attemptResult
	select {
	case outcome = <-done:
	case <-timer.C:
		// Both channels may be ready; a body that finished before the deadline wins.
		select {
		case outcome = <-done:
		default:
		}
	}

	// A body returning because its context expired must still fail the attempt.
	if outcome.timedOut(deadline) {
		reportTimeout(cfg, settings)
		return
	}

	if outcome.panicValue != nil {
		panic(outcome.panicValue)
	}
}
