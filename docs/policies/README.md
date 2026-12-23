# 📘 Fixture and Resource Policies

`FixturePolicy` controls [fixture](../fixture) cleanup after `AfterTest`.
`ResourcePolicy` controls [resource](../resource) cleanup after `AfterAll` and sharing between runners.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Resource joins](#resource-joins)

---

## Overview

- **Default** — clean up in reverse registration order and stop on the first panic.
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
