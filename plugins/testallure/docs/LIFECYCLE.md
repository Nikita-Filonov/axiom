# 📘 Allure Lifecycle

Each selected attempt opens an Allure result. The active context determines which test or step
receives an attachment and when reporting ends.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Execution model](#execution-model)
- [Fixture cleanup](#fixture-cleanup)
- [Retries and parallel cases](#retries-and-parallel-cases)
- [Skips and exclusions](#skips-and-exclusions)
- [Failures and panics](#failures-and-panics)

---

## Execution model

Installing `testallure.Plugin()` registers wrappers and sinks. Axiom can install the plugin during
planning without writing a report. The test wrapper calls `allure.Wrap` when the attempt starts.

```text
allure.Wrap
├── BeforeTest
├── test body
│   ├── setup
│   ├── steps and nested steps
│   └── teardown
├── AfterTest
└── fixture cleanup
Write Allure result
Native cleanup on the attempt's *testing.T
```

`cfg.Setup`, `cfg.Step` and `cfg.Teardown` run immediately. By default, each opens a regular
Allure step. When a nested step ends, the parent becomes active again. The `commons/gotest`
integration has no separate before/after fixture entries.

With [`WithoutSetupSteps()` or `WithoutTeardownSteps()`](CONFIGURATION.md#plugin-options),
the action still runs in the enclosing step or test. Nested `cfg.Step` calls and attachments
appear directly under that parent.

---

## Fixture cleanup

Return a cleanup function from a [fixture](../../../docs/fixture) to run it after `AfterTest`.
Call `cfg.Teardown` inside that function to give the work a name and attach its output to the step.

The login test stores users in a map. The fixture adds a user on first access and removes it
after the attempt's test hooks finish.

```go
package example_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testallure"
)

func usersFixture(cfg *axiom.Config) (any, func(), error) {
	users := make(map[string]bool)

	cfg.Setup("prepare test data", func() {
		users["demo"] = true
	})

	// The fixture schedules cleanup. Teardown names the step in the report.
	cleanup := func() {
		cfg.Teardown("cleanup test data", func() {
			delete(users, "demo")
			cfg.Artefact(axiom.NewTextArtefact("cleanup.txt", "removed demo"))
		})
	}

	return users, cleanup, nil
}

func TestLoginWithCleanup(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(testallure.Plugin()),
		axiom.WithRunnerFixture("users", usersFixture),
	)

	c := axiom.NewCase(axiom.WithCaseName("user can log in"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		users := axiom.GetFixture[map[string]bool](cfg, "users")
		var username string

		cfg.Step("log in", func() {
			cfg.Step("prepare request", func() {
				username = "demo"
			})

			cfg.Step("send request", func() {
				if !users[username] {
					testallure.T(cfg).Errorf("unknown user %q", username)
				}
			})
		})
	})
}
```

**Expected result**

```text
user can log in
├── prepare test data
├── log in
│   ├── prepare request
│   └── send request
└── cleanup test data
    └── cleanup.txt
```

The file belongs to the teardown step. A callback registered with `cfg.T().Cleanup` runs after
the wrapper closes. It can still fail the Go test, but it cannot add to the closed Allure result.

---

## Retries and parallel cases

- **Retries** — every attempt writes a separate result with its own UUID. Set a stable `Case.ID`
  to keep the same `testCaseId` across attempts. With the same history parameters, Allure generates
  the same `historyId` and can group the attempts as retries.
- **Parallel cases** — each attempt has its own context. Steps from different cases can overlap.
- **Concurrent steps** — one result has one step stack. Run steps synchronously within the attempt.
  Join background goroutines before returning from the test body.

A later passing attempt leaves earlier failures in the report and in the [Go test result](../../../docs/retry).

---

## Skips and exclusions

| Scenario                                                    | What runs                                                            | Allure result |
|-------------------------------------------------------------|----------------------------------------------------------------------|---------------|
| Declarative skip with `WithCaseSkip`                        | Test wrappers run. Hooks, body and fixture teardown are bypassed.    | `skipped`     |
| `cfg.T().Skip` inside a step                                | The active step stops. Deferred hooks and fixture cleanup still run. | `skipped`     |
| `cfg.Attempt.Exclude`, including [testtags](../../testtags) | The attempt bypasses the Allure wrapper.                             | No result     |

A declarative skip already enters the wrapper. Remove any separate result creation on `case.skip`
to avoid duplicate entries. See the [execution contract](../../../docs/execution#what-executes).

---

## Failures and panics

| Failure                                                                      | What Allure records                                                        |
|------------------------------------------------------------------------------|----------------------------------------------------------------------------|
| Fixture setup fails                                                          | The fixture name and error in the active result.                           |
| [Assertion failure](ASSERTIONS.md) through `testallure.T(cfg)`               | A `failed` result with the failure message and optional stack.             |
| Panic inside `cfg.Step`                                                      | A `broken` step with a trace. Axiom recovers the panic and fails the test. |
| Panic escapes the body, a test hook or fixture cleanup through `allure.Wrap` | A `broken` result with the panic details. The panic propagates.            |

Attachments emitted before a panic remain in the result, including attachments from fixture cleanup.
