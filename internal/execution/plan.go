package execution

import "time"

// Plan describes a logical run. MaxAttempts must be at least one and
// RetryDelay non-negative. Prepare supplies fresh callbacks for each attempt.
// Parallel applies to the whole run. When retries are enabled, the container
// runs in parallel and its attempts run sequentially.
type Plan struct {
	Name        string
	Parallel    bool
	MaxAttempts int
	RetryDelay  time.Duration

	Prepare func(PrepareContext) Spec
}

// PrepareContext describes the attempt the engine asks the caller to prepare.
// It is passed by value and contains no mutable execution state.
type PrepareContext struct {
	// Number is the one-based attempt number.
	Number int
}
