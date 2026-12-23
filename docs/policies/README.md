# 📘 Fixture and Resource Policies

`SetupPolicy` controls how one [resource](../resource) handles setup failures.
`FixturePolicy` controls [fixture](../fixture) cleanup after `AfterTest`.
`ResourcePolicy` controls [resource](../resource) cleanup after `AfterAll` and sharing between runners.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Resource setup](#resource-setup)
- [Resource joins](#resource-joins)

---

## Overview

- **Default** — cache resource errors, clean up in reverse registration order and stop on the first panic.
- **Resource** — allow a new lookup to retry a failed constructor for this resource only.
- **Runner** — configure fixture and resource cleanup independently. Choose how resources are joined.
- **Case** — override individual fixture cleanup settings for this case.
- **Config** — `cfg.Fixtures.Policy` holds the effective policy for this attempt.

---

## Example

The case loads two independent [data fixtures](../fixture#example) and requests FIFO cleanup.

### Fixture overrides

The case changes only the order. It inherits `CleanupPanicContinue` from the runner.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

func MongoDataFixture(cfg *axiom.Config) (any, func(), error) {
	fmt.Println("loading mongo data")
	return struct{}{}, func() {
		fmt.Println("cleanup mongo data")
	}, nil
}

func PostgresDataFixture(cfg *axiom.Config) (any, func(), error) {
	fmt.Println("loading postgres data")
	return struct{}{}, func() {
		fmt.Println("cleanup postgres data")
	}, nil
}

func TestFixturePolicy(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerFixture("mongo-data", MongoDataFixture),
		axiom.WithRunnerFixture("postgres-data", PostgresDataFixture),
		axiom.WithRunnerFixturePolicy(
			axiom.WithFixtureCleanup(axiom.WithCleanupPanic(axiom.CleanupPanicContinue)),
		),
	)

	// -------------------------------------------------------------------------
	// Case-level overrides
	// -------------------------------------------------------------------------

	c := axiom.NewCase(
		axiom.WithCaseName("import records"),
		axiom.WithCaseFixturePolicy(
			axiom.WithFixtureCleanup(axiom.WithCleanupOrder(axiom.CleanupOrderFIFO)),
		),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	// Resolve in registration order so the cleanup order is visible.
	runner.RunCase(t, c, axiom.UseFixtures("mongo-data", "postgres-data"))
}
```

**Expected result**

```text
loading mongo data
loading postgres data
cleanup mongo data
cleanup postgres data
```

---

## Configuration

| Scope            | Option                     | Settings                                  |
|------------------|----------------------------|-------------------------------------------|
| Runner fixtures  | `WithRunnerFixturePolicy`  | `WithFixtureCleanup`                      |
| Case fixtures    | `WithCaseFixturePolicy`    | `WithFixtureCleanup`                      |
| Runner resources | `WithRunnerResourcePolicy` | `WithResourceCleanup`, `WithResourceJoin` |
| One resource     | `WithResourceSetup`        | `WithSetupFailure`                        |

Both cleanup options accept `WithCleanupOrder`, `WithCleanupPriority` and `WithCleanupPanic`.
Omitted fields inherit the enclosing settings. `WithResourceJoin` accepts `WithJoinMode`.

---

## Lifecycle

Axiom registers cleanup callbacks as setup succeeds. Both fixtures and resources use `CleanupPolicy`.

### Cleanup order and priority

`CleanupOrderLIFO` (default) runs them in reverse registration order. `CleanupOrderFIFO` preserves registration order.

Lower numbers run first. Ties follow the configured order. Among these three
[resource definitions](../resource#registration), only `consumer` gets a priority of `-1`. The others get `0`.

```go
priorities := map[string]int{"consumer": -1}
priority := func(name string) int { return priorities[name] }

consumerFirst := axiom.WithRunnerResourcePolicy(
	axiom.WithResourceCleanup(axiom.WithCleanupPriority(priority)),
)

runner := axiom.NewRunner(axiom.WithRunnerResources(db, consumer, metrics), consumerFirst)
```

If setup runs `db → consumer → metrics`, cleanup runs `consumer → metrics → db`.

Axiom calls the priority function once per registered cleanup before sorting. Keep it deterministic and safe for
parallel cases. A nil priority inherits the enclosing setting.

### Cleanup panics

| Scenario        | `CleanupPanicFailFast` (default)          | `CleanupPanicContinue`                                                            |
|-----------------|-------------------------------------------|-----------------------------------------------------------------------------------|
| Priority panics | Propagate immediately before any cleanup. | Discard partial rankings. Run all callbacks in the configured LIFO or FIFO order. |
| Cleanup panics  | Propagate immediately.                    | Run the remaining callbacks.                                                      |
| After a panic   | No further work.                          | Rethrow the first panic, including a panic from the priority function.            |

---

## Resource setup

Use `WithResourceSetup` on a resource whose constructor can safely run again after a failure.
The setting applies to that definition alone. A successful lookup always caches the value.

| Failure mode                      | Next lookup after a setup failure      |
|-----------------------------------|----------------------------------------|
| `SetupFailureModeCache` (default) | Return the cached error.               |
| `SetupFailureModeRetry`           | Run the constructor again.             |

The database in this example becomes available between two lookups in the same case.
The first `TryGet` returns the error immediately. The next call starts a new setup.

```go
package example_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

func TestResourceSetup(t *testing.T) {

	// -------------------------------------------------------------------------
	// Resource definition
	// -------------------------------------------------------------------------

	ready := false
	connect := func(*axiom.Runner) (string, func(), error) {
		if !ready {
			return "", nil, errors.New("database starting")
		}
		fmt.Println("connected")
		return "db", func() { fmt.Println("closed") }, nil
	}

	db := axiom.DefineResource(
		"database",
		connect,
		axiom.WithResourceSetup(axiom.WithSetupFailure(axiom.SetupFailureModeRetry)),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(axiom.WithRunnerResources(db))
	c := axiom.NewCase(axiom.WithCaseName("database startup"))

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		if _, err := db.TryGet(cfg.Runner); err != nil {
			fmt.Println(err)
		}

		// Simulate the database becoming available before the next lookup.
		ready = true
		fmt.Println("first read:", db.Get(cfg.Runner))
		fmt.Println("second read:", db.Get(cfg.Runner))
	})
}
```

**Expected result**

```text
resource "database" failed: database starting
connected
first read: db
second read: db
closed
```

Only the successful setup registers a cleanup. Callers waiting on the same setup
[share its result](../resource#concurrency-model). The policy adds no retry loop or delay
and leaves the case's [Retry](../retry) settings unchanged.

---

## Resource joins

`base.Join(other)` always merges resource definitions. `JoinPolicy` determines what happens to resources
already initialized in either runner.

| Mode                        | Cached values        | Registered cleanups                |
|-----------------------------|----------------------|------------------------------------|
| `JoinModeInherit` (default) | Shared               | Copied and may run in both runners |
| `JoinModeFresh`             | Rebuilt on first use | None copied                        |
| `JoinModeBorrow`            | Shared               | Stay with the original owners      |

Use `JoinModeBorrow` to share an open connection pool while `base` remains responsible for closing it.

```go
borrow := axiom.WithRunnerResourcePolicy(
	axiom.WithResourceJoin(axiom.WithJoinMode(axiom.JoinModeBorrow)),
)
joined := base.Join(axiom.NewRunner(borrow))
```

Owners must outlive borrowers. The joined runner cleans up resources it creates itself.
See [join semantics](../resource#join-semantics) for name collisions and `Copy`.
