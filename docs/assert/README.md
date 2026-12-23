# 📘 Assert

An `Assert` describes a check for reporters, statistics collectors and external systems.
Use it to give different assertion libraries a common reporting format.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)

---

## Overview

- **Default** — recording an assertion leaves the test result unchanged.
- **Runner** — register `WithRuntimeAssertSink` in `WithRunnerRuntime` for all cases.
- **Case** — add sinks in `WithCaseRuntime` for one scenario.
- **Config** — `cfg.Assert(a)` reports the expected value, actual value or error to the sinks.

> **`cfg.Assert` does not evaluate a condition.** The test or an assertion helper must report a failure
> to Go for it to affect the test result and retries.

---

## Example

A sink prints three assertions about an HTTP response. Only the status check has both an expected
and an actual value.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

func TestAssertExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerRuntime(
			axiom.WithRuntimeAssertSink(func(a axiom.Assert) {
				fmt.Println(
					"assert:",
					"type:", a.Type,
					"message:", a.Message,
					"expected:", a.Expected,
					"actual:", a.Actual,
					"error:", a.Error,
				)
			}),
		),
	)

	c := axiom.NewCase(
		axiom.WithCaseName("assert demo"),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Step("validate response", func() {
			// Record the comparison and the two conditions separately.
			cfg.Assert(axiom.NewEqualAssert(200, 200, "status code"))
			cfg.Assert(axiom.NewNoErrorAssert(nil, "request execution"))
			cfg.Assert(axiom.NewNotNilAssert("payload", "response payload"))
		})
	})
}
```

**Expected result**

| Type       | Message             | Data received by the sink     |
|------------|---------------------|-------------------------------|
| `equal`    | `status code`       | Expected `200`, actual `200`. |
| `no-error` | `request execution` | Error is `nil`.               |
| `not-nil`  | `response payload`  | Actual value is `"payload"`.  |

The test passes. Changing the actual status to `500` would change the output but still leave the test passing.

---

## Configuration

| Constructor                                                 | What it records                                       |
|-------------------------------------------------------------|-------------------------------------------------------|
| `NewEqualAssert(expected, actual, msg)`                     | Both sides of a comparison.                           |
| `NewTrueAssert(actual, msg)`, `NewFalseAssert(actual, msg)` | A boolean expectation.                                |
| `NewErrorAssert(err, msg)`, `NewNoErrorAssert(err, msg)`    | Whether an error was expected and the error received. |
| `NewNilAssert(actual, msg)`, `NewNotNilAssert(actual, msg)` | Whether a value was expected to be nil.               |

For a custom assertion, use `NewAssert` with `WithAssertType`, `WithAssertMessage`,
`WithAssertExpected`, `WithAssertActual` and `WithAssertError`.

### Key principles

- `Assert` holds data and has no dependency on `testing.T`.
- Helpers, plugins and sinks decide how to interpret that data.
- Reporting an assertion alone cannot trigger a [retry](../retry).

---

## Lifecycle

1. `cfg.Assert` emits an [`EventTypeAssert` event](../events) with the assertion type as `Name` and its description as `Message`.
2. [Runtime](../runtime) passes the full `Assert` to the registered assert sinks in order,
   runner sinks first, then case sinks.

Event sinks still receive the event when no assert sink is registered.
