# 📘 Config

`Config` is the **runtime execution model** for a single test attempt (including retries).

Where:

- `Runner` defines global infrastructure,
- `Case` describes the logical test scenario,

`Config` starts as the **fully merged, normalized snapshot** of everything needed to execute the test: metadata,
context, policies, hooks, fixtures, and middleware. Plugins can then configure that snapshot before execution.

Every retry attempt receives a **fresh** `Config`, ensuring deterministic test behavior and clean fixture lifecycle.

`Config` is the primary object passed to the test body and to all plugins, steps, hooks, and wrap functions.

---

## 📑 Table of Contents

- [Why Config exists](#why-config-exists)
- [Attempt lifecycle](#attempt-lifecycle)
- [Native and decorated tests](#native-and-decorated-tests)
- [Named operations vs lifecycle](#named-operations-vs-lifecycle)
- [Example](#example)
- [Local State](#local-state)
- [How Config Is Built (Merging Model)](#how-config-is-built-merging-model)

---

## Why `Config` exists

Axiom separates _declarative configuration_ from _runtime behavior_:

| Layer      | Purpose                                             |
|------------|-----------------------------------------------------|
| **Runner** | global, reusable infrastructure                     |
| **Case**   | per-test declarative configuration                  |
| **Config** | final merged runtime for a single execution attempt |

`Config` solves key problems:

- unified access to metadata, context, fixtures, retry policies, and hooks
- deterministic retry (clean state for each attempt)
- middleware-based extension model (test wraps, step wraps)
- structured step execution
- safe and typed resource access

Everything that happens **during** a test run flows through `Config`.

## Attempt lifecycle

`RunCase` builds every Config with an `Attempt`: a `RunID` shared by all Configs of that invocation and a one-based
`Number`. The planning Config, which resolves the case name and retry/parallel scheduling, has number zero. Every actual
skip, run, or exclusion uses a fresh one-based attempt Config. `Decision` is fixed before the attempt is submitted. The
Config keeps this prepared snapshot immutable, so its `Outcome` remains nil; terminal attempt sinks receive a separate
value with the native outcome. Plugins use `cfg.Attempt` to correlate retries without relying on optional Case IDs or
subtest names. A Config constructed outside `RunCase` has the zero `Attempt`.

Each attempt runs inside runtime test middleware:

```text
case.start
Build TB decorators
TestWrap enter
  BeforeTest
  action
  AfterTest
  fixture cleanup (LIFO by default)
TestWrap exit
case.finish
child subtests and testing.T.Cleanup callbacks
```

A policy skip emits `case.skip`, builds TB decorators, and enters test wrappers. Their continuation calls native
Skip without running hooks, the body, or fixture teardown.

Fixture cleanup is therefore able to use `cfg.Log`, `cfg.Step`, `cfg.Teardown`, `cfg.Assert`, and `cfg.Artefact` while
attempt-scoped plugins are still active. `cfg.Setup` and `cfg.Teardown` execute their functions immediately; automatic
end-of-attempt scheduling comes from the cleanup returned by a fixture.

---

## Native and decorated tests

| Accessor   | Type         | Purpose                                                       |
|------------|--------------|---------------------------------------------------------------|
| `cfg.T()`  | `*testing.T` | Native Go test, including APIs that require the concrete type |
| `cfg.TB()` | `testing.TB` | The same test through decorators registered with `EmitTBWrap` |

The decorator chain is built once per selected attempt, before test wrappers and hooks, and remains available during
cleanup. Before construction, `TB()` returns the native test without applying decorators. With no native test it
returns nil. Reading `TB()` does not trigger initialization.

`RootT`, `SubT`, and `T()` retain their native types and bypass decorators. `testing.TB` does not include `Run`,
`Parallel`, or `Deadline`; use `cfg.T()` for these methods. See [TB decorators](../runtime#decorating-testingtb)
for plugin examples, ordering, and concurrency rules.

## Named operations vs lifecycle

`cfg.Setup(name, fn)` and `cfg.Teardown(name, fn)` run `fn` at the point where they are called, just like `cfg.Step`.
All three accept optional `OperationOption` arguments for invocation-local values read by runtime wrappers.
See [operation values](../runtime#operation-values) for typed keys and their scope.
They emit setup/teardown events and pass the action through the corresponding runtime wrappers, so reporters can show
named setup and teardown operations. Calling `cfg.Teardown` in the test body runs its callback **before** the rest of
that body, not after it.

| Need                                                                           | Use                                             |
|--------------------------------------------------------------------------------|-------------------------------------------------|
| Name an operation at the current point for events or reporting                 | `cfg.Setup` or `cfg.Teardown`                   |
| Run code before or after each test attempt                                     | [`WithBeforeTest` or `WithAfterTest`](../hooks) |
| Run code once around a runner lifecycle                                        | [`WithBeforeAll` or `WithAfterAll`](../hooks)   |
| Automatically clean up a per-attempt dependency after the body and `AfterTest` | [Fixture cleanup](../fixture)                   |

You can call `cfg.Setup` inside a `BeforeTest` hook or `cfg.Teardown` inside an `AfterTest` hook or fixture cleanup
when that work should also appear as a named operation in reports. The hook or fixture determines **when** it runs;
the `Config` method supplies the name, events, and wrappers.

---

## Example

```go
package example_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
)

func TestConfigExample(t *testing.T) {

	// ---------------------------------------------------------
	// Global (Runner-level) configuration
	// ---------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerMeta(
			axiom.WithMetaTag("example"),
		),
		axiom.WithRunnerFixture("db", func(cfg *axiom.Config) (any, func(), error) {
			db := "db-" + cfg.Case.ID
			return db, func() { fmt.Println("cleanup:", db) }, nil
		}),
		axiom.WithRunnerRetry(
			axiom.WithRetryTimes(2),
			axiom.WithRetryDelay(100*time.Millisecond),
		),
	)

	// ---------------------------------------------------------
	// Case configuration
	// ---------------------------------------------------------

	c := axiom.NewCase(
		axiom.WithCaseName("config demo"),
		axiom.WithCaseContext(
			axiom.WithContextData("request_id", "abc-123"),
		),
	)

	// ---------------------------------------------------------
	// Test execution
	// ---------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {

		fmt.Println("Meta tags:", cfg.Meta.Tags)

		// Context values
		reqID := axiom.MustContextValue[string](&cfg.Context, "request_id")
		fmt.Println("RequestID:", reqID)

		// Fixture access
		db := axiom.GetFixture[string](cfg, "db")
		fmt.Println("DB:", db)

		// Step execution
		cfg.Step("perform operation", func() {
			fmt.Println("→ doing work")
		})
	})
}

```

---

## Local State

`Config` also owns `Local`: a small per-attempt typed store for runtime helpers and temporary state prepared during test
execution.

Use [`Local`](../local) for low-level typed values. Use [`Toolset`](../toolset) when a group of helpers should be built
in `BeforeTest` and consumed through `ConfigWithTools.Tools` inside the test body.

---

## How `Config` Is Built (Merging Model)

`Config` is constructed inside `Runner.RunCase`:

```text
Runner.Meta     + Case.Meta     → Config.Meta
Runner.Context  + Case.Context  → Config.Context
Runner.Retry    + Case.Retry    → Config.Retry
Runner.Hooks    + Case.Hooks    → Config.Hooks
Runner.Fixtures + Case.Fixtures → Config.Fixtures
Runner.Parallel + Case.Parallel → Config.Parallel
```

`Config.Fixtures` inherits the merged [fixture policy](../policies#fixture-overrides).
The fixture cache, cleanup list, and `Config.Local` start empty on every attempt.

For execution, Axiom first builds a Config used to resolve the Case name and execution policy:

```text
Config → Plugin1 → Plugin2 → ...
```

Each concrete attempt then starts from a fresh copy of the declared Case, builds its own `Config`, and applies the same
plugin pipeline before running. Plugin mutations from the policy Config or an earlier attempt are never reused as input
for the next attempt.
