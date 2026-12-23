# 📘 Runner

## 📑 Table of Contents

- [Lifecycle](#lifecycle)
- [Example](#example)

---

A `Runner` defines the global execution environment for tests. It provides metadata, retry policy, fixtures, context,
hooks, plugins, and parallelization settings that apply to all cases executed through it.

A `Runner` does **not** describe a test — it executes Cases. Before running a test, a `Runner` merges its configuration
with a specific `Case`, producing a runtime `Config` object.

This layered model enables:

- consistent global behavior across tests
- predictable overrides at `Case` level
- shared fixture definitions and context
- unified plugin and reporting pipelines

---

## Lifecycle

- `Runner` starts and finishes once: `BeforeAll` runs at start, then `AfterAll` and resource cleanups run at finish.
- By default, `RunCase` finishes the runner with its `*testing.T`. To share one runner across top-level tests, use
  [RunPackage](../package).
- Fixtures are created per attempt. Resources are shared across cases and retries within a runner.
  Configure [cleanup policies](../policies) separately for fixtures and resources.
- `Join` creates a separate runner. By default it shares initialized resources and copies their cleanup callbacks.
  See [resource join semantics](../resource#join-semantics) for other modes and ownership rules.
- The joined runner's `Parent` and `Overlay` are copies of the receiver and argument of `Join` at the time of the
  call. Together they reconstruct the composition tree without changing when an original runner is reconfigured.
  `Runner.Copy` copies that tree. Individual settings do not retain Join history. Each Runner copy has fresh lifecycle guards.
  Plugin and hook functions, context data values, and cached fixture or resource values retain the sharing behavior
  documented by their fields' `Copy` methods. Executing a copy can run copied resource cleanups again. Treat
  history fields as read-only; assigning them manually can create cycles.

---

## Example

This runner applies the same panic policy to fixture and resource cleanup.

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
// Runner definition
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
	// axiom.WithRunnerSkip(axiom.WithSkipReason("maintenance")),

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

	// Fixture definitions shared across tests; values are per attempt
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

	// Case definition (can override Runner settings)
	c := axiom.NewCase(
		axiom.WithCaseName("user can log in"),
		axiom.WithCaseMeta(axiom.WithMetaTag("smoke")),
	)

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
