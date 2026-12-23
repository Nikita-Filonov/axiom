# 📘 Case

A `Case` describes one test scenario. Declare its identity, inputs and overrides separately from the
function that runs the test.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)

---

## Overview

- **Default** — a case inherits the runner's settings for every option it leaves unset.
- **Runner** — provides shared defaults and owns shared resources.
- **Case** — `NewCase` records the scenario's name, parameters, fixture definitions and execution settings.
- **Config** — the test reads the case through `cfg.Case` and the merged settings through fields such as `cfg.Retry`.

---

## Example

The login case supplies its own credentials, fixture and step wrapper. It allows up to three
attempts with a 25 ms delay and enables parallel execution.

```go
package example_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
)

type LoginParams struct {
	Username string
	Password string
}

// Only this case registers the user fixture.
func UserFixture(cfg *axiom.Config) (any, func(), error) {
	return "demo-user", nil, nil
}

func TestCaseExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Case definition
	// -------------------------------------------------------------------------

	c := axiom.NewCase(

		// Identification
		axiom.WithCaseID("AUTH-001"),
		axiom.WithCaseName("user can log in"),
		axiom.WithCaseDescription("Verify that a user can log in with valid credentials."),

		// Metadata
		axiom.WithCaseMeta(
			axiom.WithMetaTag("smoke"),
			axiom.WithMetaFeature("authentication"),
			axiom.WithMetaStory("valid login flow"),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
			axiom.WithMetaLabel("component", "auth-service"),
		),

		// Skip rules (merged with Runner skip)
		// axiom.WithCaseSkip(axiom.SkipBecause("temporarily disabled")),

		// Retry behavior (overrides Runner retry policy)
		axiom.WithCaseRetry(
			axiom.WithRetryTimes(3),
			axiom.WithRetryDelay(25*time.Millisecond),
		),

		// Lifecycle hooks scoped to this case (merged over Runner hooks)
		axiom.WithCaseHooks(
			axiom.WithBeforeTest(func(cfg *axiom.Config) { fmt.Println("attempt:", cfg.Attempt.Number) }),
			axiom.WithAfterStep(func(cfg *axiom.Config, name string) { fmt.Println("finished:", name) }),
		),

		// Arbitrary parameters passed into the test body
		axiom.WithCaseParams(LoginParams{
			Username: "john",
			Password: "secret",
		}),

		// Context for this test only
		axiom.WithCaseContext(
			axiom.WithContextData("env", "dev"),
			axiom.WithContextData("request_id", "abc-123"),
		),

		// Case-specific plugins
		// axiom.WithCasePlugins(myPlugin),

		// Parallel or sequential execution
		axiom.WithCaseParallel(axiom.WithParallelEnabled()),
		// axiom.WithCaseParallel(axiom.WithParallelDisabled()),

		// Case-local fixtures
		axiom.WithCaseFixture("user", UserFixture),

		// Case-specific runtime behavior
		axiom.WithCaseRuntime(

			// Wrap test execution
			axiom.WithRuntimeTestWrap(func(next axiom.TestAction) axiom.TestAction {
				return func(c *axiom.Config) {
					fmt.Println("before test")
					next(c)
					fmt.Println("after test")
				}
			}),

			// Wrap steps
			axiom.WithRuntimeStepWrap(func(operation axiom.Operation, next axiom.StepAction) axiom.StepAction {
				return func() {
					fmt.Println(">> step:", operation.Name())
					next()
				}
			}),
		),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner()

	runner.RunCase(t, c, func(cfg *axiom.Config) {

		// Parameters
		params := axiom.GetParams[LoginParams](cfg)
		fmt.Println("Username:", params.Username)

		// Fixtures
		user := axiom.GetFixture[string](cfg, "user")
		fmt.Println("Using fixture:", user)

		// Steps
		cfg.Step("login", func() {
			fmt.Println("Performing login...")
		})

		cfg.Step("validate session", func() {
			fmt.Println("Validating session...")
		})
	})
}
```

**Expected result**

- The first attempt reads `john` from `LoginParams` and `demo-user` from the fixture.
- The step wrapper prints `login` and `validate session` before each action. The hook prints each name after it.
- Both steps pass, so the case completes after one attempt.

---

## Configuration

| Case option                                                 | Effect                                                                                                            |
|-------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------|
| `WithCaseID`, `WithCaseName`, `WithCaseDescription`         | Identify the scenario. Go uses the name for the subtest.                                                          |
| `WithCaseParams`                                            | Supply [parameters](../params) for the test body.                                                                 |
| `WithCaseMeta`, `WithCaseContext`                           | Merge [metadata](../meta) and [context](../context) with runner defaults.                                         |
| `WithCaseSkip`, `WithCaseRetry`, `WithCaseParallel`         | Override [skip rules](../skip), [retry settings](../retry) and [parallelism](../parallel).                        |
| `WithCaseHooks`, `WithCasePlugins`, `WithCaseRuntime`       | Add [hooks](../hooks), [plugins](../plugins), [wrappers and sinks](../runtime).                                   |
| `WithCaseFixture`, `WithCaseFixtureKey`, `WithCaseFixtures` | Register fixtures by name, [typed key](../fixture#typed-keys) or [definition](../fixture#parameterised-fixtures). |
| `WithCaseFixturePolicy`                                     | [Override fixture cleanup settings](../policies#fixture-overrides) for this case.                                 |

Shared [resources](../resource) and their policies belong to the runner.

---

## Lifecycle

1. `NewCase` records the definition. Fixture setup waits until the fixture is requested.
2. `RunCase` builds a planning [Config](../config) to resolve the name and scheduling.
3. Each attempt starts with a fresh copy of the declared case. Axiom reapplies plugins and resolves
   the [execution decision](../execution) for that attempt.
4. A retry gets fresh fixtures and local state. Reference values inside `Params` can still be shared.
