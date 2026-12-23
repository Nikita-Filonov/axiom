package axiom

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
)

// Runner holds configuration shared by the cases it executes. Meta, Skip,
// Retry, Hooks, Context, Runtime, Plugins, Parallel, and Fixtures provide
// settings merged with each Case; Resources belong to the runner itself.
// Its BeforeAll and AfterAll hooks, and its resource cleanups, run once for the
// runner. Use a [Suite] or [RunPackage] to give a runner an explicit group or
// package boundary. Without one, cleanup is bound to the first test that calls
// [Runner.RunCase].
// Configure a Runner before executing cases. Its lifecycle is one-shot: do not
// copy its struct value after first use or run new cases after it has finished.
type Runner struct {
	beforeOnce sync.Once
	afterOnce  sync.Once

	managed atomic.Bool

	Meta      Meta
	Skip      Skip
	Retry     Retry
	Hooks     Hooks
	Context   Context
	Runtime   Runtime
	Plugins   []Plugin
	Parallel  Parallel
	Fixtures  Fixtures
	Resources Resources

	// Parent is the receiver of the Join call that created this Runner.
	// It is nil for a Runner created with NewRunner and does not own the
	// child's lifecycle. It is a snapshot taken when Join was called.
	Parent *Runner
	// Overlay is a snapshot of the argument passed to Join. Like Parent,
	// it has its own lifecycle guards.
	Overlay *Runner
}

// RunnerOption configures a Runner during [NewRunner].
type RunnerOption func(*Runner)

// NewRunner creates a Runner with the supplied options and normalizes its
// metadata, retry policy, context, fixtures, and resources.
func NewRunner(options ...RunnerOption) *Runner {
	r := &Runner{}
	for _, option := range options {
		option(r)
	}

	r.Meta.Normalize()
	r.Retry.Normalize()
	r.Context.Normalize()
	r.Fixtures.Normalize()
	r.Resources.Normalize()

	return r
}

// WithRunnerMeta merges metadata into the Runner defaults.
func WithRunnerMeta(options ...MetaOption) RunnerOption {
	return func(r *Runner) {
		m := NewMeta(options...)
		r.Meta = r.Meta.Join(m)
	}
}

// WithRunnerSkip merges skip settings into the Runner defaults.
func WithRunnerSkip(options ...SkipOption) RunnerOption {
	return func(r *Runner) {
		s := NewSkip(options...)
		r.Skip = r.Skip.Join(s)
	}
}

// WithRunnerRetry merges retry settings into the Runner defaults.
func WithRunnerRetry(options ...RetryOption) RunnerOption {
	return func(r *Runner) {
		rr := NewRetry(options...)
		r.Retry = r.Retry.Join(rr)
	}
}

// WithRunnerHooks appends lifecycle hooks to the Runner.
func WithRunnerHooks(options ...HooksOption) RunnerOption {
	return func(r *Runner) {
		for _, option := range options {
			option(&r.Hooks)
		}
	}
}

// WithRunnerContext merges execution contexts and named data into the Runner.
func WithRunnerContext(options ...ContextOption) RunnerOption {
	return func(r *Runner) {
		c := NewContext(options...)
		r.Context = r.Context.Join(c)
	}
}

// WithRunnerRuntime appends wrappers and sinks to the Runner runtime.
func WithRunnerRuntime(options ...RuntimeOption) RunnerOption {
	return func(r *Runner) {
		c := NewRuntime(options...)
		r.Runtime = r.Runtime.Join(c)
	}
}

// WithRunnerPlugins appends plugins applied before Case plugins.
func WithRunnerPlugins(plugins ...Plugin) RunnerOption {
	return func(r *Runner) {
		r.Plugins = append(r.Plugins, plugins...)
	}
}

// WithRunnerParallel sets the default parallel policy for Cases.
func WithRunnerParallel(options ...ParallelOption) RunnerOption {
	return func(r *Runner) {
		p := NewParallel(options...)
		r.Parallel = r.Parallel.Join(p)
	}
}

// WithRunnerFixturePolicy sets the default fixture policy for Cases.
func WithRunnerFixturePolicy(options ...FixturePolicyOption) RunnerOption {
	return func(r *Runner) {
		p := NewFixturePolicy(options...)
		r.Fixtures.Policy = r.Fixtures.Policy.Merge(p)
	}
}

// WithRunnerFixture registers a named fixture definition available to Cases.
// Each attempt still constructs and cleans up its own value.
func WithRunnerFixture(name string, fx Fixture) RunnerOption {
	return func(r *Runner) {
		if r.Fixtures.Registry == nil {
			r.Fixtures.Registry = map[string]Fixture{}
		}
		r.Fixtures.Registry[name] = fx
	}
}

// WithRunnerFixtureKey registers a typed fixture definition. It panics for an
// invalid key or nil constructor.
func WithRunnerFixtureKey[T any](key FixtureKey[T], build TypedFixture[T]) RunnerOption {
	key.validate()
	if build == nil {
		panic("fixture: nil constructor")
	}

	fixture := func(cfg *Config) (any, func(), error) { return build(cfg) }
	return WithRunnerFixture(key.name, fixture)
}

// WithRunnerFixtures registers a batch of typed fixture definitions.
func WithRunnerFixtures(defs ...RunnerFixtureRegistrar) RunnerOption {
	return func(r *Runner) {
		for _, def := range defs {
			def.registerRunnerFixture(r)
		}
	}
}

// WithRunnerResourcePolicy configures resource joins and cleanup for this Runner.
func WithRunnerResourcePolicy(options ...ResourcePolicyOption) RunnerOption {
	return func(r *Runner) {
		p := NewResourcePolicy(options...)
		r.Resources.Policy = r.Resources.Policy.Merge(p)
	}
}

// WithRunnerResource registers a named resource constructed on first access
// and shared for the Runner lifecycle.
func WithRunnerResource(name string, rs Resource, options ...ResourceOption) RunnerOption {
	register := WithResource(name, rs, options...)
	return func(r *Runner) { register(&r.Resources) }
}

// WithRunnerResourceKey registers a typed resource definition. It panics for
// an invalid key or nil constructor.
func WithRunnerResourceKey[T any](key ResourceKey[T], build TypedResource[T], options ...ResourceOption) RunnerOption {
	key.validate()
	if build == nil {
		panic("resource: nil constructor")
	}

	resource := func(r *Runner) (any, func(), error) { return build(r) }
	return WithRunnerResource(key.name, resource, options...)
}

// WithRunnerResources registers a batch of typed resource definitions.
func WithRunnerResources(defs ...ResourceRegistrar) RunnerOption {
	return func(r *Runner) {
		for _, def := range defs {
			def.registerResource(r)
		}
	}
}

// Copy returns a Runner with copied configuration, provenance, and fresh
// lifecycle guards. Plugins and callbacks remain shared function values;
// context data and cached fixture or resource values follow their fields'
// Copy semantics. Executing a copy can run copied resource cleanups again.
func (r *Runner) Copy() *Runner {
	if r == nil {
		return nil
	}

	result := &Runner{
		Meta:      r.Meta.Copy(),
		Skip:      r.Skip.Copy(),
		Retry:     r.Retry.Copy(),
		Hooks:     r.Hooks.Copy(),
		Context:   r.Context.Copy(),
		Runtime:   r.Runtime.Copy(),
		Plugins:   slices.Clone(r.Plugins),
		Parallel:  r.Parallel.Copy(),
		Fixtures:  r.Fixtures.Copy(),
		Resources: r.Resources.Copy(),
	}
	result.Parent = r.Parent.Copy()
	result.Overlay = r.Overlay.Copy()
	return result
}

// Join returns a new Runner with other merged over r and fresh lifecycle guards.
// Explicit policy fields in other override r; hooks, plugins, and runtime
// handlers append in that order. Fixture definitions are merged with fresh
// attempt caches. Resource definitions always merge. [JoinMode]
// determines whether the new Runner inherits, borrows, or rebuilds values.
// By default both the source and joined Runner run copied cleanups.
// Parent and Overlay snapshot r and other respectively, preserving both
// inputs as they were when Join was called.
func (r *Runner) Join(other *Runner) *Runner {
	return &Runner{
		Meta:      r.Meta.Join(other.Meta),
		Skip:      r.Skip.Join(other.Skip),
		Retry:     r.Retry.Join(other.Retry),
		Hooks:     r.Hooks.Join(other.Hooks),
		Context:   r.Context.Join(other.Context),
		Runtime:   r.Runtime.Join(other.Runtime),
		Plugins:   append(slices.Clone(r.Plugins), other.Plugins...),
		Fixtures:  r.Fixtures.Join(other.Fixtures),
		Parallel:  r.Parallel.Join(other.Parallel),
		Resources: r.Resources.Join(other.Resources),
		Parent:    r.Copy(),
		Overlay:   other.Copy(),
	}
}

// RunCase executes c as a subtest of t, passing a fresh [Config] to action for
// each attempt. It starts the runner once and, unless an outer package boundary
// owns the runner, registers runner cleanup on t. When the same Runner is used
// with multiple top-level tests, [RunPackage] should own its lifecycle.
func (r *Runner) RunCase(t *testing.T, c Case, action TestAction) {
	r.applyStart()
	if !r.managed.Load() {
		t.Cleanup(r.applyFinish)
	}

	r.runCase(t, c, action)
}

// buildConfig merges runner and case settings into a Config for attempt a.
// It does not run plugins or the test action. It panics if t or c is nil.
func (r *Runner) buildConfig(t *testing.T, c *Case, a Attempt) *Config {
	if t == nil {
		panic("config: nil *testing.T")
	}
	if c == nil {
		panic("config: nil *Case")
	}

	meta := r.Meta.Join(c.Meta)
	skip := r.Skip.Join(c.Skip)
	retry := r.Retry.Join(c.Retry)
	hooks := r.Hooks.Join(c.Hooks)
	context := r.Context.Join(c.Context)
	runtime := r.Runtime.Join(c.Runtime)
	parallel := r.Parallel.Join(c.Parallel)
	fixtures := r.Fixtures.Join(c.Fixtures)

	cfg := &Config{
		Case:     c,
		Skip:     skip,
		Meta:     meta,
		Retry:    retry,
		Hooks:    hooks,
		RootT:    t,
		Runner:   r,
		Context:  context,
		Runtime:  runtime,
		Attempt:  a,
		Parallel: parallel,
		Fixtures: fixtures,
	}

	cfg.Meta.Normalize()
	cfg.Retry.Normalize()
	cfg.Context.Normalize()
	cfg.Fixtures.Normalize()

	return cfg
}

// applyStart invokes BeforeAll hooks at most once for this runner.
func (r *Runner) applyStart() {
	r.beforeOnce.Do(func() {
		r.Runtime.event(NewEvent(EventTypeRunnerBeforeAllStart))
		defer func() {
			if v := recover(); v != nil {
				r.Runtime.event(NewEvent(EventTypeRunnerBeforeAllPanic, WithEventMessage(v)))
				panic(v)
			}

			r.Runtime.event(NewEvent(EventTypeRunnerBeforeAllFinish))
		}()

		r.Hooks.applyBeforeAll(r)
	})
}

// applyFinish invokes AfterAll hooks and then resource cleanups at most once
// for this runner. Resource cleanups follow the Runner's resource cleanup policy.
func (r *Runner) applyFinish() {
	r.afterOnce.Do(func() {
		r.Runtime.event(NewEvent(EventTypeRunnerAfterAllStart))
		defer func() {
			if v := recover(); v != nil {
				r.Runtime.event(NewEvent(EventTypeRunnerAfterAllPanic, WithEventMessage(v)))
				panic(v)
			}

			r.Runtime.event(NewEvent(EventTypeRunnerAfterAllFinish))
		}()

		defer r.Resources.teardown(r)
		r.Hooks.applyAfterAll(r)
	})
}
