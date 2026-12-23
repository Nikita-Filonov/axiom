package axiom

import (
	"cmp"
	"fmt"
)

// JoinMode controls how a registry merges cached values and cleanup callbacks.
// All modes merge definitions. An empty mode inherits the enclosing setting
// or uses the registry's default.
type JoinMode string

const (
	// JoinModeInherit reuses cached values and copies their cleanup callbacks.
	JoinModeInherit JoinMode = "inherit"
	// JoinModeFresh starts with an empty cache and no inherited cleanups.
	JoinModeFresh JoinMode = "fresh"
	// JoinModeBorrow reuses cached values and leaves cleanup to their original owners.
	// Those owners must outlive the joined registry.
	JoinModeBorrow JoinMode = "borrow"
)

// JoinPolicy controls which state a registry takes from both inputs on join.
// The zero value leaves the mode unspecified.
type JoinPolicy struct {
	Mode JoinMode
}

// JoinOption configures a JoinPolicy.
type JoinOption func(*JoinPolicy)

// NewJoinPolicy returns a join policy with the supplied options.
// It panics on an unknown mode.
func NewJoinPolicy(options ...JoinOption) JoinPolicy {
	p := JoinPolicy{}
	for _, option := range options {
		option(&p)
	}
	p.validate()

	return p
}

// WithJoinMode sets how a registry handles cached values and cleanups on join.
func WithJoinMode(mode JoinMode) JoinOption {
	return func(p *JoinPolicy) {
		p.Mode = mode
	}
}

// Merge returns a join policy with an explicit mode from other taking precedence.
func (p JoinPolicy) Merge(other JoinPolicy) JoinPolicy {
	return JoinPolicy{Mode: cmp.Or(other.Mode, p.Mode)}
}

func (p JoinPolicy) validate() {
	switch p.Mode {
	case "", JoinModeInherit, JoinModeFresh, JoinModeBorrow:
	default:
		panic(fmt.Sprintf("axiom: invalid join mode %q", p.Mode))
	}
}
