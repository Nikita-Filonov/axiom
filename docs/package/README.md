# 📘 Package

`RunPackage` binds a shared [Runner](../runner) to the package's Go test binary through `TestMain`.
Use it when independent top-level tests share a database, client pool or service stub.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [How it works under the hood](#how-it-works-under-the-hood)
- [Comparison with the other lifecycle boundaries](#comparison-with-the-other-lifecycle-boundaries)

---

## Overview

- **Default** — `RunCase` registers runner shutdown on its parent `*testing.T`.
- **Package** — `RunPackage(m, runner)` starts the runner before `m.Run` and finishes it afterwards.
- **Runner** — `BeforeAll`, `AfterAll` and resource cleanup run once across the package.
- **Case** — each attempt still owns its own [Config](../config) and [fixtures](../fixture).

> **An ordinary package variable does not extend the runner's lifetime.** The first parent test to
> finish can close resources while another test still needs them.

---

## Example

Two sequential top-level tests use the same in-memory database. Each creates its own user, so either
can run alone. The `AfterAll` hook reads the database before cleanup closes it.

```go
package example_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

// -----------------------------------------------------------------------------
// Shared database
// -----------------------------------------------------------------------------

// Use an in-memory table for this example. Each test owns its own row.
type Users map[string]string

func DBResource(_ *axiom.Runner) (any, func(), error) {
	fmt.Println("open db")
	return Users{}, func() { fmt.Println("close db") }, nil
}

// -----------------------------------------------------------------------------
// Package lifecycle
// -----------------------------------------------------------------------------

var runner = axiom.NewRunner(
	axiom.WithRunnerResource("db", DBResource),
	axiom.WithRunnerHooks(
		// Open the database before the first top-level test.
		axiom.WithBeforeAll(axiom.UseResources("db")),
		axiom.WithAfterAll(func(r *axiom.Runner) {
			db := axiom.MustResource[Users](r, "db")
			fmt.Println("users before cleanup:", len(db))
		}),
	),
)

func TestMain(m *testing.M) {
	os.Exit(axiom.RunPackage(m, runner))
}

// -----------------------------------------------------------------------------
// Independent top-level tests
// -----------------------------------------------------------------------------

func TestCreateUser(t *testing.T) {
	c := axiom.NewCase(axiom.WithCaseName("create user"))

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		db := axiom.MustResource[Users](cfg.Runner, "db")

		cfg.Step("create", func() {
			db["alice"] = "active"
			fmt.Println("alice:", db["alice"])
		})
	})
}

func TestBlockUser(t *testing.T) {
	c := axiom.NewCase(axiom.WithCaseName("block user"))

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		db := axiom.MustResource[Users](cfg.Runner, "db")

		// This case can also run on its own.
		db["bob"] = "active"

		cfg.Step("block", func() {
			db["bob"] = "blocked"
			fmt.Println("bob:", db["bob"])
		})
	})
}
```

**Expected result**

With both tests selected in declaration order, the output is

```text
open db
alice: active
bob: blocked
users before cleanup: 2
close db
```

With only `TestBlockUser` selected, the count is `1`. The database still opens and closes once.

---

## Configuration

Use `RunPackage` in a standard `TestMain`. For a custom entry point, pass a function to `RunPackageWith`.

### API

```go
func RunPackage(m *testing.M, r *Runner) int
func RunPackageWith(r *Runner, entry func() int) int
```

- `RunPackage(m, r)` — the standard form for `TestMain`. Calls `RunPackageWith(r, m.Run)`.
- `RunPackageWith(r, entry)` — building block for custom test harnesses (signal handling, coverage post-processing,
  benchmarking). Accepts any `func() int` and applies the same lifecycle around it.

#### Guarantees

- `BeforeAll` hooks run once before `entry` starts. The following guarantees assume startup succeeds.
- `AfterAll` hooks fire **exactly once**, after `entry` returns or panics
- resource teardown runs once after `AfterAll` and follows the runner's [cleanup policy](../policies)
- a panic from `entry` propagates unchanged if shutdown completes normally
- the exit code returned by `entry` is returned verbatim

#### Panics

`RunPackage` panics with a clear message in three input-validation cases.

| Call                      | Panic message                    |
|---------------------------|----------------------------------|
| `RunPackage(nil, r)`      | `runpackage: nil *testing.M`     |
| `RunPackageWith(nil, fn)` | `runpackage: nil *Runner`        |
| `RunPackageWith(r, nil)`  | `runpackage: nil entry function` |

---

## Lifecycle

The package boundary covers all tests selected by Go, including parallel tests.

### Why it exists

When `TestA`, `TestB` and `TestC` use one runner, a cleanup registered on `TestA` could close it
before `TestB` starts. Given three cases and a shared body, move the boundary to `TestMain`.

```go
var runner = axiom.NewRunner( /* ... */ )

func TestMain(m *testing.M) {
	os.Exit(axiom.RunPackage(m, runner))
}

func TestA(t *testing.T) { runner.RunCase(t, caseA, body) }
func TestB(t *testing.T) { runner.RunCase(t, caseB, body) }
func TestC(t *testing.T) { runner.RunCase(t, caseC, body) }
```

```text
runner BeforeAll
  TestA
  TestB
  TestC
runner AfterAll
  resource cleanups (LIFO by default)
```

### Lifecycle edge cases

| Situation                | Outcome                                                                                                     |
|--------------------------|-------------------------------------------------------------------------------------------------------------|
| `entry` returns `0`      | `AfterAll` runs, resources are torn down, exit code is `0`                                                  |
| `entry` returns non-zero | The same shutdown runs. The non-zero exit code is preserved.                                                |
| `entry` panics           | `AfterAll` and resource cleanups run (via `defer`), then the original panic propagates if shutdown succeeds |
| `AfterAll` itself panics | the panic propagates after resource cleanups                                                                |
| `BeforeAll` panics       | `entry` is **not** invoked and `AfterAll` does **not** run                                                  |

> ⚠️ The last row is intentional. `defer r.applyFinish()` is registered **after** `r.applyStart()` succeeds, so if
> `BeforeAll` panics before completing, no `AfterAll` is queued. If your `BeforeAll` allocates resources before the
> point where it can panic, clean them up inside the failing hook via its own `defer`.

---

## How it works under the hood

`RunPackageWith` marks the runner as managed. While that flag is set, `RunCase` skips registering
`t.Cleanup(r.applyFinish)` on individual tests. The flag is cleared on return. Outside a package
boundary, `RunCase` uses the usual parent cleanup. A finished runner cannot be restarted.

The relevant part of [runner.go](../../runner.go) checks the flag.

```go
func (r *Runner) RunCase(t *testing.T, c Case, action TestAction) {
	r.applyStart()
	if !r.managed.Load() {
		t.Cleanup(r.applyFinish)
	}
	r.runCase(t, c, action)
}
```

After validating the arguments, [package.go](../../package.go) installs shutdown only after startup succeeds.

```go
func RunPackageWith(r *Runner, entry func() int) int {
	r.managed.Store(true)
	defer r.managed.Store(false)

	r.applyStart()
	defer r.applyFinish()
	return entry()
}
```

---

## Comparison with the other lifecycle boundaries

| Boundary         | Use it when                                                                                    |
|------------------|------------------------------------------------------------------------------------------------|
| `RunPackage`     | Many top-level `TestXxx` share one runner across the **whole package**.                        |
| `Suite`          | Several related cases form a logical group inside one test binary. See [docs/suite](../suite). |
| Single `TestXxx` | One top-level test runs everything as subtests.                                                |

All three converge on the same guarantee — `AfterAll` fires once, after the chosen boundary completes — but each
expresses that boundary at a different scope.

### When to use `RunPackage`

Use `RunPackage` when **all** of the following hold.

- the package has more than one top-level `TestXxx` that share the same `Runner`
- that shared `Runner` owns expensive setup (resources, containers, clients)
- you want `BeforeAll`/`AfterAll` to wrap the whole package

### When **not** to use `RunPackage`

The following setups already have a parent test that owns shutdown.

- each `TestXxx` uses its own `Runner` (no shared lifecycle to manage)
- the package has exactly one `TestXxx` that drives everything via subtests
- the test entry point is already managed by `axiom.NewSuite` / `axiom.NewSuiteFactory`
