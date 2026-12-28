# 📘 Assert

An `Assert` describes a check for reporters, statistics collectors and external systems.
Use it to give different assertion libraries a common reporting format.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Typed values](#typed-values)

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

| Constructor                                         | What it records                  |
|-----------------------------------------------------|----------------------------------|
| `NewEqualAssert(expected, actual, msg, options...)` | Both sides of a comparison.      |
| `NewTrueAssert(actual, msg, options...)`            | A boolean expected to be true.   |
| `NewFalseAssert(actual, msg, options...)`           | A boolean expected to be false.  |
| `NewErrorAssert(err, msg, options...)`              | An error expected to be non-nil. |
| `NewNoErrorAssert(err, msg, options...)`            | An error expected to be nil.     |
| `NewNilAssert(actual, msg, options...)`             | A value expected to be nil.      |
| `NewNotNilAssert(actual, msg, options...)`          | A value expected to be non-nil.  |

These constructors apply options first, then set the type, message and operands.
Unused fields are cleared to `nil`. For example, `NewEqualAssert(200, 500, "status", WithAssertActual(200))`
still records `500` as the actual value. Typed values are preserved.

For a custom assertion, use `NewAssert`. It applies options in order. The last setting for each field or key wins.
A `nil` option panics when applied.

| Option                        | Default | Behavior                                             |
|-------------------------------|---------|------------------------------------------------------|
| `WithAssertType(kind)`        | `""`    | Set the assertion type.                              |
| `WithAssertMessage(msg)`      | `""`    | Describe the check.                                  |
| `WithAssertExpected(value)`   | `nil`   | Record the expected value.                           |
| `WithAssertActual(value)`     | `nil`   | Record the observed value.                           |
| `WithAssertError(err)`        | `nil`   | Record the error.                                    |
| `WithAssertValue(key, value)` | Absent  | Set a [typed value](#typed-values) for assert sinks. |

### Key principles

- `Assert` holds data and has no dependency on `testing.T`.
- Helpers, plugins and sinks decide how to interpret that data.
- Reporting an assertion alone cannot trigger a [retry](../retry).

---

## Lifecycle

```text
cfg.Assert(a) → event sinks → assert sinks
```

| Receiver                 | What it receives                                                                                |
|--------------------------|-------------------------------------------------------------------------------------------------|
| [Event sinks](../events) | `EventTypeAssert` with `Name` from `a.Type`, `Message` from `a.Message` and empty `Attributes`. |
| Assert sinks             | A copy of the full `Assert`, including the operands, error and typed values.                    |

[Runtime](../runtime) calls each group in registration order, runner sinks before case sinks.
Event sinks run even when no assert sink is registered. If a sink panics, the panic propagates
to the caller and the remaining sinks for this assertion are skipped.

---

## Typed values

Use an `AssertKey[T]` to pass information about one check to its sinks. This sink prints the severity
when the caller supplies it.

```go
package example_test

import (
	"fmt"

	"github.com/Nikita-Filonov/axiom"
)

func Example_assertSeverity() {
	severity := axiom.NewAssertKey[string]("example/checks.severity")
	cfg := &axiom.Config{}
	cfg.Runtime.EmitAssertSink(func(a axiom.Assert) {
		if level, ok := severity.TryGet(a); ok {
			fmt.Println(a.Message, level)
		}
	})

	cfg.Assert(axiom.NewEqualAssert(200, 200, "status", severity.Value("critical")))
	// Output: status critical
}
```

| Key method         | Free function                 | Result                      |
|--------------------|-------------------------------|-----------------------------|
| `key.Value(value)` | `WithAssertValue(key, value)` | Option for one assertion    |
| `key.TryGet(a)`    | `GetAssertValue(a, key)`      | Value and presence flag     |
| `key.Get(a)`       | `MustAssertValue(a, key)`     | Value, or panic when absent |

- **Identity** — keys match by name and Go type. Use a package-qualified name to avoid collisions.
  `NewAssertKey` panics on an empty name. Reading or writing with a zero-value key panics.
- **Presence** — `TryGet` returns the zero value and `false` for a missing key.
  For a stored zero value or `nil`, it returns the stored value and `true`.
- **Ownership** — sinks can retain an assertion. Setting a key on one copy leaves the other copies unchanged.
  Maps, slices and pointers still share their underlying data. Synchronize access across goroutines.
- **Comparison** — `Assert` contains a map, so it cannot be compared with `==` or used as a map key.
  Compare individual fields and read typed values by key.
- **JSON** — `json.Marshal(a)` omits typed values. A sink can explicitly export selected values.
