# 📘 Parallel

`Parallel` controls whether Go can schedule a case alongside other parallel tests.
Steps inside a case still run in the order the test calls them.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Parallel with Retry](#parallel-with-retry)
- [Suite-level parallelism](#suite-level-parallelism)

---

## Overview

- **Default** — cases run sequentially.
- **Runner** — `WithRunnerParallel` sets the scheduling mode for all cases.
- **Case** — `WithCaseParallel` enables or disables parallel execution for one case.
- **Config** — Axiom reads `cfg.Parallel.Enabled` from the planning Config for the whole case.

> **A parallel case can start its action after `RunCase` returns.** Use `t.Cleanup` on the parent test
> or a [runner resource](../resource) for dependencies that must stay available until all cases finish.

---

## Example

The runner enables parallel execution. The first case inherits that setting. The second case changes a
process-wide environment variable, so it runs sequentially.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

func TestParallelExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerParallel(axiom.WithParallelEnabled()),
	)

	// -------------------------------------------------------------------------
	// Case-level overrides
	// -------------------------------------------------------------------------

	read := axiom.NewCase(
		axiom.WithCaseName("read settings"),
	)

	update := axiom.NewCase(
		axiom.WithCaseName("update settings"),

		// Setenv changes the environment for the entire process.
		axiom.WithCaseParallel(axiom.WithParallelDisabled()),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	// Go pauses this subtest until the parent test function returns.
	runner.RunCase(t, read, func(cfg *axiom.Config) {
		fmt.Printf("%s: parallel=%t\n", cfg.Case.Name, cfg.Parallel.Enabled)
	})

	// This subtest runs immediately and restores REGION during cleanup.
	runner.RunCase(t, update, func(cfg *axiom.Config) {
		cfg.T().Setenv("REGION", "eu")
		fmt.Printf("%s: parallel=%t\n", cfg.Case.Name, cfg.Parallel.Enabled)
	})
}
```

**Expected result**

| Case              | Setting          | When the action runs                                            |
|-------------------|------------------|-----------------------------------------------------------------|
| `update settings` | `parallel=false` | First, while the parallel subtest is paused.                    |
| `read settings`   | `parallel=true`  | After `TestParallelExample` returns and Go resumes the subtest. |

---

## Configuration

Both `WithRunnerParallel` and `WithCaseParallel` accept the same options.
The flags below show a new case's settings before merging with the runner.

| Option                   | `Enabled` | `EnabledSet` | Behavior                                                 |
|--------------------------|-----------|--------------|----------------------------------------------------------|
| No option                | `false`   | `false`      | Inherit the runner's setting.                            |
| `WithParallelEnabled()`  | `true`    | `true`       | Allow Go to schedule the case in parallel.               |
| `WithParallelDisabled()` | `false`   | `true`       | Run the case sequentially, even under a parallel runner. |

### Merge semantics

`Parallel.Join` uses `EnabledSet` to distinguish an omitted setting from an explicit `false`.

- Omit `WithCaseParallel` to follow the runner's default.
- Enable or disable parallel execution explicitly to override that default for one case.
- Disabling parallel execution on a case leaves its parent unchanged. `Setenv` requires the test and
  all its ancestors to be sequential.

---

## Lifecycle

Axiom fixes the parallel mode after [plugins](../plugins#lifecycle-and-state) run on the planning
Config (`cfg.Attempt.Number == 0`). Changing `cfg.Parallel` on an individual attempt only changes
that Config. It cannot pause the attempt or move it out of a parallel case.

Axiom uses Go's native `t.Parallel()` scheduling. The example runs in the following order.

```text
TestParallelExample
├── read settings   → pause
├── update settings → run → cleanup
├── parent function returns
├── read settings   → resume → run → cleanup
└── parent cleanup
```

- Go controls when parallel tests resume and how many run together.
- Each attempt gets its own [Config](../config), local state and [fixtures](../fixture).
- [Hooks](../hooks) on different attempts can overlap. Shared callbacks and resources must support concurrent use.

---

## Parallel with Retry

When a parallel case allows multiple attempts, Axiom schedules the case container once.
Its attempts run sequentially, while other cases can make progress independently.

```text
parent test
├── case A → attempt 1 → retry delay → attempt 2
└── case B → attempt 1
```

Use `WithRunnerParallel` or `WithCaseParallel` when combining parallelism with [Retry](../retry#parallel-cases).
A manual `cfg.T().Parallel()` can leave a pending attempt that Axiom cannot retry.
If any attempt fails, `go test` fails even when a later attempt passes.

---

## Suite-level parallelism

Suite scheduling controls which registered methods may overlap. Case scheduling controls the calls
to `RunCase` inside those methods.

| Scope                      | Option                      | Effect                                           |
|----------------------------|-----------------------------|--------------------------------------------------|
| All registered suite tests | `WithSuiteConfigParallel()` | Run each registered test in parallel.            |
| One registered suite test  | `WithSuiteTestParallel()`   | Enable parallel execution for that registration. |

Both options require `NewSuiteFactory`. The factory creates a fresh suite instance for each registered test.
`NewSuite` reuses one instance and panics if given either parallel option.

Using `UsersSuite` from the [minimal suite example](../suite#minimal-example), replace `TestUsersSuite`
with the following function to run both methods in parallel.

```go
func TestUsersSuite(t *testing.T) {
	suite := axiom.NewSuiteFactory(
		t,
		func() *UsersSuite { return new(UsersSuite) },
		axiom.WithSuiteConfigParallel(),
	)

	suite.Test("user can log in", (*UsersSuite).UserCanLogin)
	suite.Test("admin can block user", (*UsersSuite).AdminCanBlockUser)
	suite.Run()
}
```

To run only the login method in parallel, omit `WithSuiteConfigParallel()` and replace its registration.

```go
suite.Test(
	"user can log in",
	(*UsersSuite).UserCanLogin,
	axiom.WithSuiteTestParallel(),
)
```

`BeforeAll` and `AfterAll` still run once per runner. `BeforeTest` and `AfterTest` run for each executing
case attempt. See [parallel suite tests](../suite#parallel-suite-tests) for the full lifecycle.
