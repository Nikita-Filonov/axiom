# 📘 Resource

A `Resource` creates a shared dependency for one runner. Use it for clients, connection pools,
servers and other infrastructure that can stay open across cases and retries.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Join semantics](#join-semantics)
- [Concurrency model](#concurrency-model)
- [Typed keys](#typed-keys)
- [Resources vs fixtures](#resources-vs-fixtures)

---

## Overview

- **Default** — resources are lazy. The first lookup initializes the value or records a constructor error.
- **Runner** — owns the registry, cache and cleanup callbacks.
- **Case** — shares the runner's resources across attempts. Cases can declare their own [fixtures](../fixture).
- **Config** — use `cfg.Runner` to read the same resource inside a test or fixture.

> **Case retries share the runner's cache.** Constructor errors are cached by default.
> Use a [setup policy](../policies#resource-setup) to retry initialization on the next lookup.

---

## Example

The test opens a client before either case starts. Both cases read it from the same runner.
The parent test owns shutdown.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

// -----------------------------------------------------------------------------
// Resources
// -----------------------------------------------------------------------------

// ClientResource — a shared infrastructure dependency.
func ClientResource(r *axiom.Runner) (any, func(), error) {
	fmt.Println("creating client")

	client := "shared-client"

	cleanup := func() {
		fmt.Println("closing client")
	}

	return client, cleanup, nil
}

// -----------------------------------------------------------------------------
// Example usage
// -----------------------------------------------------------------------------

func TestResourceLifecycle(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerResource("client", ClientResource),
	)

	// -------------------------------------------------------------------------
	// Preload the shared client
	// -------------------------------------------------------------------------

	client := axiom.MustResource[string](runner, "client")
	fmt.Println("pre-warmed:", client)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	cases := []axiom.Case{
		axiom.NewCase(axiom.WithCaseName("case A")),
		axiom.NewCase(axiom.WithCaseName("case B")),
	}

	for _, c := range cases {
		runner.RunCase(t, c, func(cfg *axiom.Config) {
			// Accessing the same resource inside test execution.
			client := axiom.MustResource[string](cfg.Runner, "client")
			fmt.Println("using in test:", client)
		})
	}
}
```

### Output

```text
creating client
pre-warmed: shared-client
using in test: shared-client
using in test: shared-client
closing client
```

**Expected result**

The client is created once. Both cases finish before the runner closes it.

---

## Configuration

Register the resource on the runner that owns its cleanup. A [fixture](../fixture) can request
the resource through `cfg.Runner`.

### Registering resources

Use the `ClientResource` constructor from the example.

```go
runner := axiom.NewRunner(
	axiom.WithRunnerResource("client", ClientResource),
)
```

Use `WithRunnerResourceKey` for a typed key and constructor or `WithRunnerResources` for several
[definitions](#typed-keys). A resource can also own a [Cache](../cache) that
[fixtures populate](../cache#using-cache-with-axiom) using the current `Config`.

### Resource API

```go
type Resource func(r *Runner) (value any, cleanup func(), err error)
```

- `value` — the resource instance
- `cleanup` — optional callback registered for teardown after `AfterAll`
- `err` — resource initialization error

| Lookup                                             | On error                             |
|----------------------------------------------------|--------------------------------------|
| `value, err := axiom.GetResource[T](runner, name)` | Returns the zero value and an error. |
| `value := axiom.MustResource[T](runner, name)`     | Panics.                              |

### Constructor errors

`DefineResource`, `WithRunnerResourceKey`, `WithRunnerResource` and `WithResource` accept
`WithResourceSetup` for a single definition. For example, if `ClientResource` can fail temporarily,
allow a new lookup to try again.

```go
runner := axiom.NewRunner(
	axiom.WithRunnerResource(
		"client",
		ClientResource,
		axiom.WithResourceSetup(axiom.WithSetupFailure(axiom.SetupFailureModeRetry)),
	),
)
```

The current caller still receives the error or panic shown above. Use `GetResource` or
`TryGet` to handle the error and continue. See the [runnable example](../policies#resource-setup).

Registering a replacement by name replaces both the constructor and its setup policy.
Assigning directly to `Resources.Registry` changes only the constructor.
Neither operation clears a cached value or error. Register replacements before the first lookup.

Existing calls without options still work. If you store a registration function in a variable
with an explicit function type, add the trailing `...axiom.ResourceOption` to that type.

---

## Lifecycle

A case can trigger the first lookup, or you can preload the resource as in the example.

### Resource lifecycle

```text
First lookup → run constructor
├── success → cache value → share across cases and retries
└── error
    ├── SetupFailureModeCache → return the same error on later lookups
    └── SetupFailureModeRetry → run the constructor on the next lookup

Runner finishes → AfterAll → resource cleanup
```

By default, resources clean up in reverse setup order (LIFO).

```text
db setup
client setup
session setup
session cleanup
client cleanup
db cleanup
```

`AfterAll` hooks can still use live resources. Axiom starts cleanup even if an `AfterAll` hook panics.
Use `WithRunnerResourcePolicy` and `WithResourceCleanup` to set the
[cleanup order, priority, and panic handling](../policies#cleanup-order-and-priority).

If a constructor returns an error, Axiom discards its value and cleanup. Release any partially
acquired resources inside the constructor before returning the error.

### Key characteristics

- **Lazy setup** — an unused definition creates no resource and registers no cleanup.
- **One instance per name** — all cases and retries see the cached value within a runner.
- **Coordinated access** — only one constructor runs at a time for a given name.
- **Runner ownership** — cleanup happens after `AfterAll`. Joining runners can change who owns cleanup.

---

## Join semantics

Call `base.Join(other)` while both runners are idle. The new runner has its own lifecycle.
`Resources.Join` merges policies field by field. Explicit settings from `other` take precedence.
The resulting [join mode](../policies#resource-joins) applies to both inputs.

- Definitions merge by name. The winning definition carries its own setup policy, including the default.
  In modes that reuse cached values, the caches merge separately. In each merge, `other` wins on a name collision.
- `JoinModeFresh` starts with definitions only. `JoinModeBorrow` shares cached values while the
  original runners retain cleanup responsibility and must outlive the borrower.
- `JoinModeInherit` copies all registered cleanups, including both callbacks when two resources share a name.
  The joined runner applies its own cleanup policy to the combined list.
- Constructor errors stay with the original runner. Both a copy and a joined runner can retry construction.

`Runner.Copy()` always copies the cache and cleanup list, regardless of the join mode. Cached values remain shared.

---

## Concurrency model

`axiom.NewRunner` prepares the resource registry for concurrent `GetResource` calls.
If you build a `Runner` manually, call `runner.Resources.Normalize()` once after registering resources
and before sharing the runner across goroutines. Keep the registry and its policies unchanged during execution.

- Callers waiting on the same constructor share its result, including an error.
- A constructor panic propagates to the caller. `runtime.Goexit` ends the calling goroutine.
  In both cases, waiters receive a `setup aborted` error. The same failure mode applies to the next lookup.
- With `SetupFailureModeCache`, the error stays cached for the runner's lifetime.
- With `SetupFailureModeRetry`, lookups during `resource.setup.failed` notification still receive
  the original error. The first lookup after notification starts a new setup.
- All successful callers share one cached instance. Axiom registers its cleanup once per runner.

Use [resource events](../events#cache-lookups-and-retries) to distinguish cache hits, callers waiting
on setup and new setup attempts.

Resource values themselves must still be safe for the way tests use them. If parallel tests share a resource and mutate
it, the resource must provide its own synchronization.

---

## Typed keys

`ResourceKey[T]` pairs the registry name and value type. `DefineResource` bundles that key with a
constructor in a `ResourceDef[T]`. Both use the same cache and [lifecycle](#resource-lifecycle)
as a resource registered by name.

### API

```go
type TypedResource[T any] func(r *Runner) (T, func(), error)

type ResourceKey[T any] struct {
	// unexported fields
}

func NewResourceKey[T any](name string) ResourceKey[T]
func (k ResourceKey[T]) Name() string
func (k ResourceKey[T]) Get(runner *Runner) T             // = MustResource[T](runner, k.Name())
func (k ResourceKey[T]) TryGet(runner *Runner) (T, error) // = GetResource[T](runner, k.Name())

type ResourceDef[T any] struct {
	// unexported fields
}

func DefineResource[T any](name string, build TypedResource[T], options ...ResourceOption) ResourceDef[T]
func (d ResourceDef[T]) Key() ResourceKey[T]
func (d ResourceDef[T]) Name() string
func (d ResourceDef[T]) Get(runner *Runner) T
func (d ResourceDef[T]) TryGet(runner *Runner) (T, error)
```

- `Get` returns the value directly and panics if the resource is missing or fails to build. `TryGet` returns the error
  instead. Both use the same runner cache and cleanup policy.
- A zero-value key panics with `resource: key must be created with NewResourceKey`.

### Registration

```go
func WithRunnerResourceKey[T any](key ResourceKey[T], build TypedResource[T], options ...ResourceOption) RunnerOption
func WithRunnerResources(defs ...ResourceRegistrar) RunnerOption
```

`WithRunnerResourceKey` registers a level-1 key with a constructor. `WithRunnerResources` registers a batch of
`DefineResource` definitions. A `nil` constructor panics with `resource: nil constructor`, and `ResourceRegistrar` is
closed to `ResourceDef` values by an intentionally unexported method.

### Example

A typed pool definition provides both `Get` and `TryGet`. The case reads the pool opened by the parent test.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

type Pool struct{ name string }

// PoolResource is a shared, runner-scoped resource behind a typed key.
var PoolResource = axiom.DefineResource(
	"pool",
	func(r *axiom.Runner) (*Pool, func(), error) {
		return &Pool{name: "shared-pool"}, func() { fmt.Println("closing pool") }, nil
	},
)

func TestResourceKeyExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerResources(PoolResource),
	)

	// Constructed once, reused everywhere the runner is available.
	pool := PoolResource.Get(runner)
	fmt.Println("pre-warmed:", pool.name)

	c := axiom.NewCase(axiom.WithCaseName("resource key"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		pool, err := PoolResource.TryGet(cfg.Runner)
		if err != nil {
			cfg.T().Fatal(err)
		}
		fmt.Println("using in test:", pool.name)
	})
}
```

The test prints `shared-pool` twice and `closing pool` once.

For the full typed-keys rationale — the boilerplate they remove, the two-level model, interoperability with the string
registry, and naming — see [Typed keys](../fixture#typed-keys) in the fixture documentation.

---

## Resources vs fixtures

| Aspect            | Fixture                 | Resource                         |
|-------------------|-------------------------|----------------------------------|
| Scope             | Test attempt            | Runner                           |
| Cache lifetime    | Per attempt             | Across all tests                 |
| Retry behavior    | Fresh on each retry     | Reused across retries            |
| Cleanup timing    | After `AfterTest` hooks | After `AfterAll` hooks           |
| Intended usage    | Test data, setup        | Infrastructure, clients, servers |
| Concurrency focus | Single test             | Cross-test, concurrent access    |

### When to use a `Resource`

Choose a shared resource when these conditions hold.

- initialization is expensive
- the dependency is safe to share
- teardown is global and destructive
- retry isolation is not required

**Examples**

- gRPC / HTTP clients
- database connection pools
- external service stubs
- embedded servers
- shared test infrastructure

### When **not** to use a `Resource`

Choose a [fixture](../fixture) in these cases.

- each test requires a clean instance
- teardown must run after each test
- the dependency is tightly coupled to test input
- retries must start from a clean state
