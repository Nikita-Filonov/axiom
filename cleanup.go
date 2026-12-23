package axiom

import (
	"cmp"
	"slices"
)

type cleanup[T any] struct {
	run      func(T)
	name     string
	priority int
}

// A cleanupRunner sorts the registry's callbacks in place for a single teardown.
type cleanupRunner[T any] struct {
	policy     CleanupPolicy
	callbacks  []cleanup[T]
	firstPanic any
}

func (r *cleanupRunner[T]) run(scope T) {
	r.invoke(r.sort)

	for _, callback := range r.callbacks {
		r.invoke(func() { callback.run(scope) })
	}

	if r.firstPanic != nil {
		panic(r.firstPanic)
	}
}

func (r *cleanupRunner[T]) invoke(fn func()) {
	if r.policy.Panic == CleanupPanicContinue {
		defer r.recoverPanic()
	}

	fn()
}

func (r *cleanupRunner[T]) recoverPanic() {
	if value := recover(); value != nil && r.firstPanic == nil {
		r.firstPanic = value
	}
}

func (r *cleanupRunner[T]) sort() {
	order := cmp.Or(r.policy.Order, CleanupOrderLIFO)
	if order == CleanupOrderLIFO {
		slices.Reverse(r.callbacks)
	}

	if r.policy.Priority == nil {
		return
	}

	// Rank before sorting so a panic leaves the FIFO or LIFO order intact.
	for i := range r.callbacks {
		r.callbacks[i].priority = r.policy.Priority(r.callbacks[i].name)
	}

	slices.SortStableFunc(r.callbacks, func(a, b cleanup[T]) int {
		return cmp.Compare(a.priority, b.priority)
	})
}
