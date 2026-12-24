package execution

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// attempt owns lifecycle state. The mutex protects late native completion
// and callbacks moved to worker goroutines by wrappers. User observers are
// always called outside it. A finalized run ignores late wrapper activity.
type attempt struct {
	t    *testing.T
	spec Spec

	callbackReturned atomic.Bool

	mu        sync.Mutex
	startedAt time.Time
	cleanupAt time.Time
	finalized bool
}

// attemptTeardownPanic distinguishes callback failures: body/before panics
// become test failures, whereas after/release panics propagate.
type attemptTeardownPanic struct{ value any }

// run reports whether to start another attempt. A suspended parallel attempt
// can only publish its result later, during parent cleanup.
func (a *attempt) run(parent *testing.T, canRetry bool) bool {
	parent.Cleanup(func() { a.finalize(false) })

	parent.Run(a.spec.Name, func(t *testing.T) {
		a.t = t
		defer a.callbackReturned.Store(true)

		if a.spec.Bind != nil {
			a.spec.Bind(t)
		}

		t.Cleanup(a.recordCleanupTime)

		if a.spec.Decision.Kind == DecisionExclude {
			t.Skip(a.spec.Decision.Reason)
		}

		if a.spec.Parallel && a.spec.Decision.Kind == DecisionRun {
			t.Parallel()
		}

		a.execute(t)
	})

	return a.finalize(canRetry)
}

func (a *attempt) execute(t *testing.T) {
	a.mu.Lock()
	a.startedAt = time.Now()
	a.mu.Unlock()

	a.emit(Event{Type: AttemptStarted})
	defer func() {
		if value := recover(); value != nil {
			if p, ok := value.(attemptTeardownPanic); ok {
				panic(p.value)
			}

			a.emit(Event{
				Type:    AttemptPanicRecovered,
				Message: fmt.Sprint(value),
			})
			t.Helper()
			t.Errorf("panic in test %q: %v", a.spec.Name, value)
		}

		a.emit(Event{Type: AttemptExecutionFinished})
	}()

	var called atomic.Bool
	next := func() {
		if !called.CompareAndSwap(false, true) {
			panic("execution: test continuation called more than once")
		}

		if a.spec.Decision.Kind == DecisionSkip {
			t.Skip(a.spec.Decision.Reason)
		}

		defer a.teardown()

		if a.spec.Before != nil {
			a.spec.Before()
		}

		if a.spec.Body != nil {
			a.spec.Body()
		}
	}

	if a.spec.Around == nil {
		next()
	} else {
		a.spec.Around(next)
	}
}

func (a *attempt) teardown() {
	defer func() {
		if value := recover(); value != nil {
			panic(attemptTeardownPanic{value})
		}
	}()

	if a.spec.Release != nil {
		defer a.spec.Release()
	}

	if a.spec.After != nil {
		a.spec.After()
	}
}

func (a *attempt) emit(event Event) {
	a.mu.Lock()
	if a.finalized {
		a.mu.Unlock()
		return
	}

	event.Decision = a.spec.Decision
	a.mu.Unlock()

	a.dispatch(event)
}

func (a *attempt) dispatch(event Event) {
	if a.spec.Observe != nil {
		a.spec.Observe(event)
	}
}
