# 📘 Hooks

`Hooks` run callbacks around a runner, a test attempt or a step. Use them to prepare dependencies,
trace execution, collect metrics or report progress without changing the test body.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Runner lifecycle boundary](#runner-lifecycle-boundary)

---

## Overview

- **Default** — no hook callbacks are registered.
- **Runner** — `WithRunnerHooks` registers callbacks for the runner and all its cases.
- **Case** — `WithCaseHooks` appends test and step hooks for one case.
- **Config** — `cfg.Hooks` contains the merged callbacks. Runner hooks run first in each phase.

> **Runner lifetime depends on the parent test.** Choose one [lifecycle boundary](#runner-lifecycle-boundary)
> for every group of cases sharing a runner.

---

## Example

One case runs two steps. The hooks print where each phase starts and ends.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

// -----------------------------------------------------------------------------
// Hook implementations
// -----------------------------------------------------------------------------

func beforeAll(r *axiom.Runner)            { fmt.Println("→ before all (suite setup)") }
func afterAll(r *axiom.Runner)             { fmt.Println("→ after all (suite teardown)") }
func beforeTest(c *axiom.Config)           { fmt.Println("→ before test") }
func afterTest(c *axiom.Config)            { fmt.Println("→ after test") }
func beforeStep(c *axiom.Config, n string) { fmt.Println("→ before step:", n) }
func afterStep(c *axiom.Config, n string)  { fmt.Println("→ after step:", n) }

// -----------------------------------------------------------------------------
// Runner-level defaults
// -----------------------------------------------------------------------------

var runner = axiom.NewRunner(
	axiom.WithRunnerHooks(
		axiom.WithBeforeAll(beforeAll),
		axiom.WithAfterAll(afterAll),
		axiom.WithBeforeTest(beforeTest),
		axiom.WithAfterTest(afterTest),
		axiom.WithBeforeStep(beforeStep),
		axiom.WithAfterStep(afterStep),
	),
)

// -----------------------------------------------------------------------------
// Test case
// -----------------------------------------------------------------------------

func TestHooksExample(t *testing.T) {

	c := axiom.NewCase(
		axiom.WithCaseName("hooks example"),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Step("prepare", func() {
			fmt.Println("doing prepare...")
		})

		fmt.Println("inside test body")

		cfg.Step("finish", func() {
			fmt.Println("finishing...")
		})
	})
}
```

**Expected result**

```text
→ before all (suite setup)
→ before test
→ before step: prepare
doing prepare...
→ after step: prepare
inside test body
→ before step: finish
finishing...
→ after step: finish
→ after test
→ after all (suite teardown)
```

---

## Configuration

`WithRunnerHooks` and `WithCaseHooks` accept the same options. The phase determines which scope applies.

### ✔ Available hooks

| Scope   | Before           | After           | Registration    |
|---------|------------------|-----------------|-----------------|
| Runner  | `WithBeforeAll`  | `WithAfterAll`  | Runner only     |
| Attempt | `WithBeforeTest` | `WithAfterTest` | Runner and case |
| Step    | `WithBeforeStep` | `WithAfterStep` | Runner and case |

### Runner vs case scope

Within a phase, callbacks run in registration order. Runner callbacks precede case callbacks,
including in the after phases.

```go
func WithRunnerHooks(opts ...HooksOption) RunnerOption
func WithCaseHooks(opts ...HooksOption) CaseOption
```

Runner-level `BeforeAll` and `AfterAll` have no effect on a case. Add test or step callbacks to
extend the shared hooks for just the login scenario.

```go
login := axiom.NewCase(
	axiom.WithCaseName("flaky login"),
	axiom.WithCaseHooks(
		axiom.WithBeforeTest(func(cfg *axiom.Config) { /* seed data for this case only */ }),
		axiom.WithAfterStep(func(cfg *axiom.Config, name string) { /* extra tracing */ }),
	),
)
```

---

## Lifecycle

A runner can contain several cases. Each case can have several attempts, each with its own steps.

### Suite-level hooks

These hooks fire **once per** `Runner`, regardless of the number of executed cases.

| Hook           | When it fires                  |
|----------------|--------------------------------|
| `BeforeAll(r)` | once, when the runner starts   |
| `AfterAll(r)`  | once, when the runner finishes |

**Typical uses**

- global environment setup (DB containers, mocks, servers)
- global teardown
- test suite–level metrics
- expensive shared resources

`AfterAll` runs via `t.Cleanup` for a parent test or suite. `RunPackage` runs it after the package entry returns or panics.

### Test-level hooks

| Hook              | When it fires                                                     |
|-------------------|-------------------------------------------------------------------|
| `BeforeTest(cfg)` | after runtime test wraps enter, before executing the test body    |
| `AfterTest(cfg)`  | after the body, before fixture cleanup and runtime test-wrap exit |

The deferred test lifecycle is installed before `BeforeTest` begins. Consequently, `AfterTest` and any registered
fixture cleanups still run if a `BeforeTest` hook or the test body panics. Both hook phases execute while runtime test
wraps are active, allowing reporting and tracing plugins to observe their steps and artefacts.

### Step-level hooks

| Hook                    | When it fires                                     |
|-------------------------|---------------------------------------------------|
| `BeforeStep(cfg, name)` | before executing a step                           |
| `AfterStep(cfg, name)`  | after executing a step (always, even if panicked) |

Axiom marks the subtest as failed if `BeforeStep` or the step body panics. It still calls `AfterStep`.
A panic in `AfterStep` propagates to the caller. See [panic and cleanup rules](../execution#panic-and-cleanup-rules).

### Execution order overview

Two cases share a runner. The first has the same steps as the example.

```text
→ BEFORE ALL (suite setup)

Case 1:
  → test wraps enter
    → before test
      → before step prepare
      → after step prepare
      → inside test body
      → before step finish
      → after step finish
    → after test
    → fixture cleanup (LIFO by default)
  → test wraps exit

Case 2:
  → before test
  ...

→ AFTER ALL (suite teardown)
→ resource cleanup (LIFO by default)
```

### Cleanup boundary

Axiom schedules [fixture cleanup](../fixture#lifecycle-guarantees) after `AfterTest` and
[resource cleanup](../resource#resource-lifecycle) after `AfterAll`. Both hooks can still access
the dependencies they are about to release. A panic in either after hook still starts cleanup.

---

## Runner lifecycle boundary

The runner guards startup and shutdown with `sync.Once`. Choose a boundary that stays alive until
all cases have finished.

### Option 1 — one top-level `TestXxx` with subtests

Use a single Go test function as the boundary. `BeforeAll` fires before any subtest, `AfterAll` fires through
`testing.T.Cleanup` after all subtests finish. Given the cases `login` and `logout` and a shared
`body`, pass the same parent `t` to both calls. `RunCase` creates the subtests.

```go
func TestUsers(t *testing.T) {
	runner := axiom.NewRunner()
	runner.RunCase(t, login, body)
	runner.RunCase(t, logout, body)
}
```

### Option 2 — `Suite`

Use `axiom.NewSuite(...)` to register related cases under one shared boundary. See [Suite](../suite) for details.

### Option 3 — `RunPackage` from `TestMain`

When one runner is shared by many independent top-level `TestXxx` functions in a package, bind its lifecycle to the
test binary itself via `TestMain`. `RunPackage` wires `BeforeAll`, `AfterAll`, and runner-scoped resource cleanups
around `m.Run()`. See [Package](../package) for a complete example.
This fragment assumes the DB constructor, setup and teardown hooks, cases and body are already defined.

```go
var runner = axiom.NewRunner(
	axiom.WithRunnerResource("db", DBResource),
	axiom.WithRunnerHooks(
		axiom.WithBeforeAll(prepareDB),
		axiom.WithAfterAll(dropDB),
	),
)

func TestMain(m *testing.M) {
	os.Exit(axiom.RunPackage(m, runner))
}

func TestA(t *testing.T) { runner.RunCase(t, caseA, body) }
func TestB(t *testing.T) { runner.RunCase(t, caseB, body) }
func TestC(t *testing.T) { runner.RunCase(t, caseC, body) }
```

**Package guarantees**

- `BeforeAll` fires once before `m.Run()` starts (and thus before any `TestXxx`)
- `AfterAll` fires once after `m.Run()` returns and all top-level tests finish
- runner-scoped resource cleanups run once for the whole package, after `AfterAll`

While the package entry runs, `RunCase` skips registering runner shutdown on individual tests.
`RunPackageWith` clears that flag when it returns. See [how it works](../package#how-it-works-under-the-hood).

For custom harnesses that need to wrap the test entry point with additional behavior (signal handling, coverage
post-processing, etc.), `axiom.RunPackageWith(runner, fn)` accepts any `func() int` and applies the same lifecycle.

> ⚠️ If a `BeforeAll` hook panics, `entry` is not invoked and `AfterAll` does **not** run (the deferred runner finish
> is registered only after the runner start succeeds). The original panic propagates verbatim. If you need cleanup of
> partially-initialized state, do it inside the failing `BeforeAll` itself via `defer`.

### Anti-pattern

Without one of the three boundaries above, reusing a package-level `Runner` from multiple unrelated `TestXxx` functions
allows the first parent to finish the runner before the others are done. Passing two different child
`*testing.T` values to `RunCase` has the same problem. Later cases can see closed resources.
