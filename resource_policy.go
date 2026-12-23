package axiom

// ResourcePolicy controls resource cleanup and how joined runners share resources.
// Resource joins default to [JoinModeInherit].
type ResourcePolicy struct {
	Join    JoinPolicy
	Cleanup CleanupPolicy
}

// ResourcePolicyOption configures a ResourcePolicy.
type ResourcePolicyOption func(*ResourcePolicy)

// NewResourcePolicy returns a resource policy with the supplied options.
// It panics on invalid cleanup settings or an unknown join mode.
func NewResourcePolicy(options ...ResourcePolicyOption) ResourcePolicy {
	p := ResourcePolicy{}
	for _, option := range options {
		option(&p)
	}
	p.validate()

	return p
}

// WithResourceJoin merges settings for [Resources.Join].
func WithResourceJoin(options ...JoinOption) ResourcePolicyOption {
	return func(p *ResourcePolicy) {
		p.Join = p.Join.Merge(NewJoinPolicy(options...))
	}
}

// WithResourceCleanup merges cleanup settings for resources owned by the Runner.
func WithResourceCleanup(options ...CleanupOption) ResourcePolicyOption {
	return func(p *ResourcePolicy) {
		p.Cleanup = p.Cleanup.Merge(NewCleanupPolicy(options...))
	}
}

// Merge returns a resource policy with explicit settings from other taking precedence.
func (p ResourcePolicy) Merge(other ResourcePolicy) ResourcePolicy {
	return ResourcePolicy{
		Join:    p.Join.Merge(other.Join),
		Cleanup: p.Cleanup.Merge(other.Cleanup),
	}
}

func (p ResourcePolicy) validate() {
	p.Join.validate()
	p.Cleanup.validate()
}
