package axiom

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"sync"
)

// Resource constructs a runner scoped value on first access through
// [GetResource]. Successful values are shared across cases and retry attempts.
// An optional cleanup runs after the runner's AfterAll hooks.
type Resource func(r *Runner) (any, func(), error)

type resourceOptions struct {
	setup SetupPolicy
}

// ResourceOption configures one resource definition.
type ResourceOption func(*resourceOptions)

func newResourceOptions(options ...ResourceOption) resourceOptions {
	o := resourceOptions{}
	for _, option := range options {
		option(&o)
	}

	return o
}

// WithResourceSetup configures how one resource handles setup failures.
// Repeated calls merge explicit settings in registration order.
func WithResourceSetup(options ...SetupOption) ResourceOption {
	return func(o *resourceOptions) {
		o.setup = o.setup.Merge(NewSetupPolicy(options...))
	}
}

// Resources stores definitions and values shared by a Runner. Concurrent
// [GetResource] calls for the same name coordinate a single construction.
type Resources struct {
	Policy   ResourcePolicy
	Registry map[string]Resource

	mu       *sync.Mutex
	cache    map[string]any
	setups   map[string]*resourceSetup
	options  map[string]resourceOptions
	cleanups []cleanup[*Runner]
}

// ResourcesOption configures a Resources registry.
type ResourcesOption func(*Resources)

// NewResources creates a resource registry with the supplied options.
func NewResources(options ...ResourcesOption) Resources {
	r := Resources{}
	for _, option := range options {
		option(&r)
	}

	return r
}

// WithResource registers a named resource definition in Resources.
func WithResource(name string, resource Resource, options ...ResourceOption) ResourcesOption {
	settings := newResourceOptions(options...)
	return func(r *Resources) {
		r.register(name, resource, settings)
	}
}

// WithResourcesMap copies named definitions into Resources, replacing matching
// names and resetting their setup policies without taking ownership of the map.
// Cached values and errors are preserved.
func WithResourcesMap(resources map[string]Resource) ResourcesOption {
	return func(r *Resources) {
		r.initRegistry()
		for name, resource := range resources {
			r.register(name, resource, resourceOptions{})
		}
	}
}

func (r *Resources) initRegistry() {
	if r.Registry == nil {
		r.Registry = map[string]Resource{}
	}
}

func (r *Resources) register(name string, resource Resource, options resourceOptions) {
	r.initRegistry()
	r.Registry[name] = resource

	if options == (resourceOptions{}) {
		delete(r.options, name)
		return
	}

	if r.options == nil {
		r.options = map[string]resourceOptions{}
	}
	r.options[name] = options
}

// Copy returns Resources with independent maps and cleanup list. Cached values
// and cleanup functions remain shared. The join policy applies only to [Resources.Join].
func (r *Resources) Copy() Resources {
	return Resources{
		Policy:   r.Policy,
		Registry: maps.Clone(r.Registry),
		mu:       &sync.Mutex{},
		cache:    maps.Clone(r.cache),
		setups:   make(map[string]*resourceSetup),
		options:  maps.Clone(r.options),
		cleanups: slices.Clone(r.cleanups),
	}
}

// Join merges definitions and policies, with explicit settings in other taking
// precedence. The resulting [JoinMode] applies to both inputs. By default
// cached values are shared and each Runner executes its own copy of the cleanups.
// Join only while both registries are idle.
func (r *Resources) Join(other Resources) Resources {
	result := Resources{
		Policy:   r.Policy.Merge(other.Policy),
		Registry: maps.Clone(r.Registry),
		options:  maps.Clone(r.options),
	}
	result.Normalize()

	for name, resource := range other.Registry {
		result.register(name, resource, other.options[name])
	}

	mode := cmp.Or(result.Policy.Join.Mode, JoinModeInherit)
	if mode == JoinModeFresh {
		return result
	}

	maps.Copy(result.cache, r.cache)
	maps.Copy(result.cache, other.cache)

	if mode == JoinModeInherit {
		result.cleanups = slices.Concat(r.cleanups, other.cleanups)
	}

	return result
}

// Normalize validates lifecycle settings and initializes synchronization and maps.
func (r *Resources) Normalize() {
	r.Policy.validate()
	r.initRegistry()

	if r.mu == nil {
		r.mu = &sync.Mutex{}
	}
	if r.cache == nil {
		r.cache = map[string]any{}
	}
	if r.setups == nil {
		r.setups = map[string]*resourceSetup{}
	}
}

func (r *Resources) teardown(runner *Runner) {
	defer func() { r.cleanups = nil }()

	cleanups := cleanupRunner[*Runner]{
		policy:    r.Policy.Cleanup,
		callbacks: r.cleanups,
	}

	cleanups.run(runner)
}

// GetResource returns the named resource, constructing it on first use.
// Callers waiting on the same setup share its result. A successful value is
// cached for the runner. A constructor panic or Goexit propagates to its
// caller and gives waiters a setup error. Setup errors are cached unless
// the resource uses [SetupFailureModeRetry]. A retry can start after failure
// notification ends. Missing names and type mismatches return errors.
func GetResource[T any](runner *Runner, name string) (T, error) {
	var zero T

	value, err := resolveResource(runner, name)
	if err != nil {
		return zero, err
	}

	out, ok := value.(T)
	if !ok {
		return zero, fmt.Errorf("resource %q has unexpected type", name)
	}
	return out, nil
}

// MustResource returns the named resource or panics if [GetResource] fails.
func MustResource[T any](runner *Runner, name string) T {
	v, err := GetResource[T](runner, name)
	if err != nil {
		panic(err)
	}
	return v
}

// UseResources returns a callback that initializes named runner resources.
func UseResources(names ...string) func(r *Runner) {
	return func(r *Runner) {
		for _, name := range names {
			MustResource[any](r, name)
		}
	}
}

func newResourceCleanup(name string, fn func()) cleanup[*Runner] {
	run := func(r *Runner) {
		r.Runtime.event(NewEvent(EventTypeResourceCleanupStart, WithEventName(name)))
		defer func() {
			if v := recover(); v != nil {
				r.Runtime.event(
					NewEvent(
						EventTypeResourceCleanupPanic,
						WithEventName(name),
						WithEventMessage(v),
					),
				)
				panic(v)
			}

			r.Runtime.event(NewEvent(EventTypeResourceCleanupFinish, WithEventName(name)))
		}()

		fn()
	}

	return cleanup[*Runner]{name: name, run: run}
}
