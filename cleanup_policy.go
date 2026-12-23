package axiom

import (
	"cmp"
	"fmt"
)

// CleanupOrder determines how Axiom visits registered cleanup callbacks.
type CleanupOrder string

const (
	// CleanupOrderLIFO runs the last registered cleanup first. This is the default.
	CleanupOrderLIFO CleanupOrder = "lifo"
	// CleanupOrderFIFO runs the first registered cleanup first.
	CleanupOrderFIFO CleanupOrder = "fifo"
)

// CleanupPriority ranks each callback once by fixture or resource name.
// Lower values run first. It must return consistent results and be safe
// for use by parallel cases.
type CleanupPriority func(name string) int

// CleanupPanic controls panics during priority evaluation and cleanup.
type CleanupPanic string

const (
	// CleanupPanicFailFast propagates the first panic immediately. This is the default.
	CleanupPanicFailFast CleanupPanic = "fail-fast"
	// CleanupPanicContinue runs the remaining callbacks before rethrowing the first panic.
	// If Priority panics, all callbacks run in the configured FIFO or LIFO order.
	CleanupPanicContinue CleanupPanic = "continue"
)

// CleanupPolicy applies to all callbacks in one fixture or resource registry.
// Order breaks ties and defaults to LIFO. A nil Priority gives all callbacks
// equal priority. A panic stops cleanup by default. Unset fields inherit
// their values from the enclosing policy.
type CleanupPolicy struct {
	Order    CleanupOrder
	Panic    CleanupPanic
	Priority CleanupPriority
}

// CleanupOption configures a CleanupPolicy.
type CleanupOption func(*CleanupPolicy)

// NewCleanupPolicy returns a cleanup policy with the supplied options.
// It panics on an unknown order or panic policy.
func NewCleanupPolicy(options ...CleanupOption) CleanupPolicy {
	p := CleanupPolicy{}
	for _, option := range options {
		option(&p)
	}
	p.validate()

	return p
}

// WithCleanupOrder sets the order of cleanup callbacks within a registry.
func WithCleanupOrder(order CleanupOrder) CleanupOption {
	return func(p *CleanupPolicy) {
		p.Order = order
	}
}

// WithCleanupPanic sets how Axiom handles panics during priority evaluation and cleanup.
func WithCleanupPanic(mode CleanupPanic) CleanupOption {
	return func(p *CleanupPolicy) {
		p.Panic = mode
	}
}

// WithCleanupPriority ranks callbacks by name before cleanup starts.
// A nil function leaves the inherited priority unchanged.
func WithCleanupPriority(priority CleanupPriority) CleanupOption {
	return func(p *CleanupPolicy) {
		p.Priority = priority
	}
}

// Merge returns a cleanup policy with explicit settings from other taking precedence.
func (p CleanupPolicy) Merge(other CleanupPolicy) CleanupPolicy {
	priority := p.Priority
	if other.Priority != nil {
		priority = other.Priority
	}

	return CleanupPolicy{
		Order:    cmp.Or(other.Order, p.Order),
		Panic:    cmp.Or(other.Panic, p.Panic),
		Priority: priority,
	}
}

func (p CleanupPolicy) validate() {
	switch p.Order {
	case "", CleanupOrderLIFO, CleanupOrderFIFO:
	default:
		panic(fmt.Sprintf("axiom: invalid cleanup order %q", p.Order))
	}

	switch p.Panic {
	case "", CleanupPanicFailFast, CleanupPanicContinue:
	default:
		panic(fmt.Sprintf("axiom: invalid cleanup panic mode %q", p.Panic))
	}
}
