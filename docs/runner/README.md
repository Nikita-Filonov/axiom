# 📘 Runner

A `Runner` defines shared settings and executes cases. Put the defaults for a group of tests here,
then override individual settings on each [Case](../case).

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)

---

## Overview

- **Default** — `NewRunner()` runs cases sequentially, once each, with no plugins or hooks.
- **Runner** — declare shared metadata, scheduling, context, dependencies and reporting.
- **Case** — describe one scenario and supply its overrides.
- **Config** — `RunCase` merges both layers into a fresh [Config](../config) for each attempt.

> **Choose the parent test that owns the runner.** Pass the same parent to `RunCase` for sibling cases.
> Use [RunPackage](../package) for a runner shared across top-level tests.

---

## Example

The authentication runner registers a database fixture, hooks, wrappers and a timing plugin.
It uses the same panic policy for fixture and resource cleanup. The login case adds a smoke tag.

```go
package example_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
)

// -----------------------------------------------------------------------------
// Example fixtures
// -----------------------------------------------------------------------------

func DBFixture(cfg *axiom.Config) (any, func(), error) {
	db := fmt.Sprintf("db-%s", cfg.Case.ID)
	cleanup := func() { fmt.Println("closing:", db) }
	return db, cleanup, nil
}

// -----------------------------------------------------------------------------
// Example plugin
// -----------------------------------------------------------------------------

func LoggingPlugin() axiom.Plugin {
	return func(cfg *axiom.Config) {
		cfg.Runtime.EmitTestWrap(func(next axiom.TestAction) axiom.TestAction {
			return func(c *axiom.Config) {
				start := time.Now()
				next(c)
				fmt.Println("duration:", time.Since(start))
			}
		})
	}
}

// -----------------------------------------------------------------------------
// Example hooks
// -----------------------------------------------------------------------------

func beforeTest(c *axiom.Config)           { fmt.Println("→ before test") }
func afterTest(c *axiom.Config)            { fmt.Println("→ after test") }
func beforeStep(c *axiom.Config, _ string) { fmt.Println("→ before step") }
func afterStep(c *axiom.Config, _ string)  { fmt.Println("→ after step") }

// -----------------------------------------------------------------------------
// Runner-level defaults
// -----------------------------------------------------------------------------

var continueOnPanic = axiom.WithCleanupPanic(axiom.CleanupPanicContinue)

var runner = axiom.NewRunner(

	// Global metadata applied to all tests
	axiom.WithRunnerMeta(
		axiom.WithMetaEpic("authentication"),
		axiom.WithMetaFeature("login"),
		axiom.WithMetaTag("regression"),
	),

	// Global skip rules
	// axiom.WithRunnerSkip(axiom.SkipBecause("maintenance")),

	// Global retry policy (used unless Case overrides)
	axiom.WithRunnerRetry(
		axiom.WithRetryTimes(3),
		axiom.WithRetryDelay(50*time.Millisecond),
	),

	// Global hooks
	axiom.WithRunnerHooks(
		axiom.WithBeforeTest(beforeTest),
		axiom.WithAfterTest(afterTest),
		axiom.WithBeforeStep(beforeStep),
		axiom.WithAfterStep(afterStep),
	),

	// Global context values
	axiom.WithRunnerContext(
		axiom.WithContextData("env", "staging"),
	),

	// Global plugins (applied before Case-specific plugins)
	axiom.WithRunnerPlugins(
		LoggingPlugin(),
	),

	// Enable parallel execution by default
	axiom.WithRunnerParallel(axiom.WithParallelEnabled()),

	// Fixture definitions shared across tests. Values are per attempt
	axiom.WithRunnerFixture("db", DBFixture),

	axiom.WithRunnerFixturePolicy(axiom.WithFixtureCleanup(continueOnPanic)),
	axiom.WithRunnerResourcePolicy(axiom.WithResourceCleanup(continueOnPanic)),

	// Global runtime behavior
	axiom.WithRunnerRuntime(

		// Wrap every test
		axiom.WithRuntimeTestWrap(func(next axiom.TestAction) axiom.TestAction {
			return func(c *axiom.Config) {
				fmt.Println("[runner] before test")
				next(c)
				fmt.Println("[runner] after test")
			}
		}),

		// Wrap every step
		axiom.WithRuntimeStepWrap(func(operation axiom.Operation, next axiom.StepAction) axiom.StepAction {
			return func() {
				fmt.Println("[runner] step:", operation.Name())
				next()
			}
		}),
	),
)

// -----------------------------------------------------------------------------
// Example test run
// -----------------------------------------------------------------------------

func TestRunnerExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Case-level overrides
	// -------------------------------------------------------------------------

	c := axiom.NewCase(
		axiom.WithCaseID("AUTH-001"),
		axiom.WithCaseName("user can log in"),
		axiom.WithCaseMeta(axiom.WithMetaTag("smoke")),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		db := axiom.GetFixture[string](cfg, "db")
		fmt.Println("using fixture:", db)

		cfg.Step("login", func() {
			fmt.Println("perform login")
		})

		cfg.Step("validate", func() {
			fmt.Println("validate result")
		})
	})
}
```

**Expected result**

- The case has both `regression` and `smoke` tags. It passes on the first attempt, so there is no delay.
- The test uses `db-AUTH-001`. Each step runs its before and after hooks.
- Fixture cleanup prints `closing: db-AUTH-001` before the plugin reports the duration.

---

## Configuration

| Runner option                                                        | What it configures                                                         |
|----------------------------------------------------------------------|----------------------------------------------------------------------------|
| `WithRunnerMeta`, `WithRunnerContext`                                | [Metadata](../meta), [contexts and data](../context).                      |
| `WithRunnerSkip`, `WithRunnerRetry`, `WithRunnerParallel`            | [Skip rules](../skip), [attempts](../retry) and [scheduling](../parallel). |
| `WithRunnerHooks`                                                    | [Hooks](../hooks) for the runner, attempts and steps.                      |
| `WithRunnerPlugins`, `WithRunnerRuntime`                             | [Plugins](../plugins), [wrappers and sinks](../runtime).                   |
| `WithRunnerFixture`, `WithRunnerFixtureKey`, `WithRunnerFixtures`    | [Fixture definitions](../fixture) available to every case.                 |
| `WithRunnerResource`, `WithRunnerResourceKey`, `WithRunnerResources` | [Resources](../resource) shared by the runner.                             |
| `WithRunnerFixturePolicy`, `WithRunnerResourcePolicy`                | [Cleanup and resource join policies](../policies).                         |

The [Config merging model](../config#how-config-is-built-merging-model) shows how runner defaults and
case settings combine.

---

## Lifecycle

```text
Runner starts → BeforeAll
├── case A → attempt 1 → fixture cleanup
│          → attempt 2 → fixture cleanup (if retried)
└── case B → attempt 1 → fixture cleanup
Runner finishes → AfterAll → resource cleanup
```

- `BeforeAll` and `AfterAll` run at most once per runner. By default, `RunCase` registers cleanup
  on its parent `*testing.T`. [RunPackage](../package) moves that boundary to `TestMain`.
- Each attempt owns its fixture values. All attempts and cases on the runner share its resources.
  Configure [cleanup policies](../policies) separately for each.

### Joining and copying runners

- `base.Join(overlay)` returns a separate runner. By default it reuses initialized resources and
  copies their cleanup callbacks. See [resource join semantics](../resource#join-semantics).
- `Parent` and `Overlay` are snapshots of both runners at join time. Together they record the composition
  tree even if the originals change later. Individual settings keep no join history.
- `Runner.Copy` copies the tree with fresh lifecycle guards. Functions, context data and cached values
  retain the sharing rules of their fields' `Copy` methods. Executing the copy can run copied resource
  cleanups again.
- Treat `Parent` and `Overlay` as read-only. Assigning them manually can create cycles.
