package axiom

import (
	"cmp"
	"fmt"
)

// SetupFailureMode controls the next lookup after a failed or interrupted setup.
type SetupFailureMode string

const (
	// SetupFailureModeCache keeps the error for the runner's lifetime. This is the default.
	SetupFailureModeCache SetupFailureMode = "cache"
	// SetupFailureModeRetry lets the next lookup call the constructor again.
	SetupFailureModeRetry SetupFailureMode = "retry"
)

// SetupPolicy controls initialization of one resource. The zero value caches errors.
type SetupPolicy struct {
	Failure SetupFailureMode
}

// SetupOption configures a SetupPolicy.
type SetupOption func(*SetupPolicy)

// NewSetupPolicy creates a setup policy. It panics on an unknown failure mode.
func NewSetupPolicy(options ...SetupOption) SetupPolicy {
	p := SetupPolicy{}
	for _, option := range options {
		option(&p)
	}
	p.validate()

	return p
}

// WithSetupFailure sets how a resource handles setup failures.
func WithSetupFailure(mode SetupFailureMode) SetupOption {
	return func(p *SetupPolicy) {
		p.Failure = mode
	}
}

// Merge returns a setup policy with explicit settings from other taking precedence.
func (p SetupPolicy) Merge(other SetupPolicy) SetupPolicy {
	return SetupPolicy{Failure: cmp.Or(other.Failure, p.Failure)}
}

func (p SetupPolicy) validate() {
	switch p.Failure {
	case "", SetupFailureModeCache, SetupFailureModeRetry:
	default:
		panic(fmt.Sprintf("axiom: invalid setup failure mode %q", p.Failure))
	}
}
