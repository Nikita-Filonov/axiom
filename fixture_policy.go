package axiom

// FixturePolicy controls the lifecycle of fixtures in one attempt.
// A Case inherits unset settings from its Runner.
type FixturePolicy struct {
	Cleanup CleanupPolicy
}

// FixturePolicyOption configures a FixturePolicy.
type FixturePolicyOption func(*FixturePolicy)

// NewFixturePolicy returns a fixture policy with the supplied options.
// It panics on invalid cleanup settings.
func NewFixturePolicy(options ...FixturePolicyOption) FixturePolicy {
	p := FixturePolicy{}
	for _, option := range options {
		option(&p)
	}
	p.validate()

	return p
}

// WithFixtureCleanup merges cleanup settings for the fixtures in each attempt.
func WithFixtureCleanup(options ...CleanupOption) FixturePolicyOption {
	return func(p *FixturePolicy) {
		p.Cleanup = p.Cleanup.Merge(NewCleanupPolicy(options...))
	}
}

// Merge returns a fixture policy with explicit settings from other taking precedence.
func (p FixturePolicy) Merge(other FixturePolicy) FixturePolicy {
	return FixturePolicy{
		Cleanup: p.Cleanup.Merge(other.Cleanup),
	}
}

func (p FixturePolicy) validate() {
	p.Cleanup.validate()
}
