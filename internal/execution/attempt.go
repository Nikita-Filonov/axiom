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
// always called outside it.
type attempt struct {
	t        *testing.T
	spec     Spec
	parallel bool

	callbackReturned atomic.Bool

	mu            sync.Mutex
	startedAt     time.Time
	cleanupAt     time.Time
	resultClaimed bool
}

// attemptTeardownPanic distinguishes callback failures: body/before panics
// become test failures, whereas after/release panics propagate.
type attemptTeardownPanic struct{ value any }

// run returns a result only when the native subtest has completed or Go
// filtered it out. A suspended attempt completes during parent cleanup.
func (a *attempt) run(parent *testing.T) (Result, bool) {
	parent.Cleanup(a.completePending)
	parent.Run(a.spec.Name, a.runSubtest)

	return a.claimResult()
}

func (a *attempt) runSubtest(t *testing.T) {
	a.t = t
	defer a.callbackReturned.Store(true)

	if a.spec.Bind != nil {
		a.spec.Bind(t)
	}

	t.Cleanup(a.recordCleanupTime)

	if a.spec.Decision.Kind == DecisionExclude {
		t.Skip(a.spec.Decision.Reason)
	}

	if a.parallel && a.spec.Decision.Kind == DecisionRun {
		t.Parallel()
	}

	a.execute(t)
}

func (a *attempt) execute(t *testing.T) {
	a.start()
	defer a.finish(t)

	var called atomic.Bool
	next := func() {
		if !called.CompareAndSwap(false, true) {
			panic("execution: test continuation called more than once")
		}

		a.runBody(t)
	}

	if a.spec.Lifecycle.Around == nil {
		next()
		return
	}

	a.spec.Lifecycle.Around(next)
}

func (a *attempt) start() {
	a.mu.Lock()
	a.startedAt = time.Now()
	a.mu.Unlock()

	a.emit(Event{Type: AttemptStarted})
}

func (a *attempt) runBody(t *testing.T) {
	if a.spec.Decision.Kind == DecisionSkip {
		t.Skip(a.spec.Decision.Reason)
	}

	defer a.teardown()

	lifecycle := a.spec.Lifecycle
	if lifecycle.Before != nil {
		lifecycle.Before()
	}

	if lifecycle.Body != nil {
		lifecycle.Body()
	}
}

func (a *attempt) teardown() {
	defer func() {
		if value := recover(); value != nil {
			panic(attemptTeardownPanic{value})
		}
	}()

	lifecycle := a.spec.Lifecycle
	if lifecycle.Release != nil {
		defer lifecycle.Release()
	}

	if lifecycle.After != nil {
		lifecycle.After()
	}
}

func (a *attempt) finish(t *testing.T) {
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
}

// Once the result is claimed, only publish may send the retry event.
func (a *attempt) emit(event Event) {
	a.mu.Lock()
	claimed := a.resultClaimed
	a.mu.Unlock()

	if !claimed {
		a.dispatch(event)
	}
}

func (a *attempt) dispatch(event Event) {
	if observe := a.spec.Observer.OnEvent; observe != nil {
		event.Decision = a.spec.Decision
		observe(event)
	}
}
