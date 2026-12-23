# 📘 Config

A `Config` holds the merged settings and runtime state for a single test attempt.
Plugins, hooks, fixtures and the test body all work with that attempt's `Config`.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Native and decorated tests](#native-and-decorated-tests)
- [Named operations vs lifecycle](#named-operations-vs-lifecycle)
- [Local state](#local-state)

---

## Overview

- **Runner** — supplies shared infrastructure, defaults and resources.
- **Case** — supplies the test definition, parameters and overrides.
- **Config** — exposes the effective settings, active Go test, named operations and typed state.
- **Retry** — each attempt gets a fresh config, fixture cache and local state.

### Why `Config` exists

The test body reads one set of effective settings. A plugin can wrap test and step execution, a fixture
can use the same context as the test, and hooks can prepare typed helpers for this attempt.

---

## Example

The runner defines a tag, a database fixture and a retry policy. The case supplies the ID used
by the fixture and a request ID for the test.

```go
package example_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
)

func TestConfigExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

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

	// -------------------------------------------------------------------------
	// Case-level overrides
	// -------------------------------------------------------------------------

	c := axiom.NewCase(
		axiom.WithCaseID("AUTH-001"),
		axiom.WithCaseName("config demo"),
		axiom.WithCaseContext(
			axiom.WithContextData("request_id", "abc-123"),
		),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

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

**Expected result**

```text
Meta tags: [example]
RequestID: abc-123
DB: db-AUTH-001
→ doing work
cleanup: db-AUTH-001
```

---

## Configuration

`Runner.RunCase` combines the settings below. Each field follows its own merge rules.

### How `Config` is built (merging model)

```text
Runner.Meta     + Case.Meta     → Config.Meta
Runner.Context  + Case.Context  → Config.Context
Runner.Skip     + Case.Skip     → Config.Skip
Runner.Runtime  + Case.Runtime  → Config.Runtime
Runner.Retry    + Case.Retry    → Config.Retry
Runner.Hooks    + Case.Hooks    → Config.Hooks
Runner.Fixtures + Case.Fixtures → Config.Fixtures
Runner.Parallel + Case.Parallel → Config.Parallel
```

`Config.Fixtures` inherits the merged [fixture policy](../policies#fixture-overrides).
The fixture cache, cleanup list, and `Config.Local` start empty on every attempt.

Axiom normalizes metadata, retry settings, contexts and fixtures before applying [plugins](../plugins).

```text
Merged Config → runner plugins → case plugins → prepared Config
```

The planning config and each attempt start from the declared case. Plugin changes to an earlier config
do not become defaults for the next attempt.

---

## Lifecycle

Use `cfg.Attempt.Number` to distinguish planning from a real attempt.

### Attempt lifecycle

| Phase                  | `cfg.Attempt`                                                                                     |
|------------------------|---------------------------------------------------------------------------------------------------|
| Outside `RunCase`      | Zero value.                                                                                       |
| Planning               | Number `0`. Axiom resolves the name and retry and parallel settings.                              |
| Run, skip or exclusion | One-based number. The decision is fixed before submission.                                        |
| Completion             | `cfg.Attempt.Outcome` stays nil. [Attempt sinks](../execution) receive a separate terminal value. |

Group retries by `cfg.Attempt.RunID`. It identifies one `RunCase` invocation even if the case has no ID or
Go disambiguates duplicate names.

A selected run enters the runtime wrappers in this order.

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
`Skip` without running hooks, the body, or fixture teardown.

Fixture cleanup is therefore able to use `cfg.Log`, `cfg.Step`, `cfg.Teardown`, `cfg.Assert`, and `cfg.Artefact` while
attempt-scoped plugins are still active. `cfg.Setup` and `cfg.Teardown` execute their functions immediately. Automatic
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
`Parallel`, or `Deadline`. Use `cfg.T()` for these methods. See [TB decorators](../runtime#decorating-testingtb)
for plugin examples, ordering, and concurrency rules.

---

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
when that work should also appear as a named operation in reports. The hook or fixture determines **when** it runs.
The `Config` method supplies the name, events, and wrappers.

---

## Local state

`Config` also owns `Local`: a small per-attempt typed store for runtime helpers and temporary state prepared during test
execution.

Use [`Local`](../local) for low-level typed values. Use [`Toolset`](../toolset) when a group of helpers should be built
in `BeforeTest` and consumed through `ConfigWithTools.Tools` inside the test body.
