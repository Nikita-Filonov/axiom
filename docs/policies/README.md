# 📘 Fixture and Resource Policies

`FixturePolicy` controls [fixture](../fixture) cleanup after `AfterTest` on each attempt.
`ResourcePolicy` controls [resource](../resource) cleanup after `AfterAll` and sharing between runners.

## 📑 Table of Contents

- [Fixture overrides](#fixture-overrides)
- [Cleanup order and priority](#cleanup-order-and-priority)
- [Cleanup panics](#cleanup-panics)
- [Resource joins](#resource-joins)

---

## Fixture overrides

A case inherits the runner's fixture policy. Here it overrides only the cleanup order for two independent
[data fixtures](../fixture#example).

```go
runner := axiom.NewRunner(
    axiom.WithRunnerFixture("mongo-data", MongoDataFixture),
    axiom.WithRunnerFixture("postgres-data", PostgresDataFixture),
    axiom.WithRunnerFixturePolicy(
        axiom.WithFixtureCleanup(axiom.WithCleanupPanic(axiom.CleanupPanicContinue)),
    ),
)

c := axiom.NewCase(
    axiom.WithCaseName("import records"),
    axiom.WithCaseFixturePolicy(
        axiom.WithFixtureCleanup(axiom.WithCleanupOrder(axiom.CleanupOrderFIFO)),
    ),
)

runner.RunCase(t, c, axiom.UseFixtures("mongo-data", "postgres-data"))
```

`mongo-data` cleans up before `postgres-data`. The case inherits `CleanupPanicContinue` from the runner.

## Cleanup order and priority

Fixtures and resources use the same `CleanupPolicy` options. Axiom registers callbacks as setup succeeds.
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

## Cleanup panics

- `CleanupPanicFailFast` (default) propagates a panic in the priority function or a cleanup immediately.
- `CleanupPanicContinue` runs the remaining cleanups, then rethrows the first panic. If the priority function
  panics, Axiom discards partial rankings and runs all cleanups in the configured LIFO or FIFO order.

## Resource joins

`base.Join(other)` always merges resource definitions. `JoinPolicy` determines what happens to resources
already initialized in either runner.

| Mode                        | Cached values        | Registered cleanups                        |
|-----------------------------|----------------------|--------------------------------------------|
| `JoinModeInherit` (default) | Shared               | Copied and may run in both runners         |
| `JoinModeFresh`             | Rebuilt on first use | None copied                                |
| `JoinModeBorrow`            | Shared               | Stay with the original owners              |

Use `JoinModeBorrow` to share an open connection pool while `base` remains responsible for closing it.

```go
borrow := axiom.WithRunnerResourcePolicy(
    axiom.WithResourceJoin(axiom.WithJoinMode(axiom.JoinModeBorrow)),
)
joined := base.Join(axiom.NewRunner(borrow))
```

Owners must outlive borrowers. The joined runner cleans up resources it creates itself.
See [join semantics](../resource#join-semantics) for name collisions and `Copy`.
