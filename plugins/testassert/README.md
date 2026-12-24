# 📘 Assert Plugin (`testassert`)

`testassert` evaluates [structured assertions](../../docs/assert) with `testify/assert`.
Tests can describe checks through `cfg.Assert` and choose the assertion backend on the runner.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Installation](#installation)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)

---

## Overview

- **Default** — Axiom emits assertion data. Installing `testassert` makes a failed check fail the active Go subtest.
- **Runner** — register `testassert.Plugin()` with `WithRunnerPlugins` to check every case.
- **Case** — use `WithCasePlugins` to enable checks for one case.
- **Config** — pass the assertion type, values or error and an optional message through `cfg.Assert`.

> **A failed check lets the body continue.** Testify records the failure on the native test. The
> attempt can still run later checks, hooks and cleanup.

---

## Installation

Axiom and the plugin are versioned independently. Run this command from your Go module.

```sh
go get github.com/Nikita-Filonov/axiom@v1.26.0 github.com/Nikita-Filonov/axiom/plugins/testassert@v0.38.0
```

---

## Example

The case checks equality, booleans, errors and nil values in three steps. Each step uses only
Axiom constructors. Save the example as `assert_test.go` and run `go test -count=1 assert_test.go`.
See the [runnable example](example_test.go) for a check on a parsed value.

```go
package example_test

import (
	"errors"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testassert"
)

func TestAssertExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(testassert.Plugin()),
	)

	c := axiom.NewCase(axiom.WithCaseName("assert example"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Step("validate values", func() {
			cfg.Assert(axiom.NewEqualAssert(42, 42, "values must match"))
			cfg.Assert(axiom.NewTrueAssert(true, "condition must be true"))
			cfg.Assert(axiom.NewFalseAssert(false, "condition must be false"))
		})

		cfg.Step("validate errors", func() {
			// Check both outcomes of an operation that returns an error.
			err := errors.New("boom")
			cfg.Assert(axiom.NewErrorAssert(err, "error must be present"))
			cfg.Assert(axiom.NewNoErrorAssert(nil, "no error expected"))
		})

		cfg.Step("validate nils", func() {
			var v any
			obj := struct{}{}

			cfg.Assert(axiom.NewNilAssert(v, "value must be nil"))
			cfg.Assert(axiom.NewNotNilAssert(obj, "object must not be nil"))
		})
	})
}
```

**Expected result**

All seven checks pass. Change the second `42` to `41` to see Testify report `values must match`
with the expected and actual values. The remaining steps still run.

---

## Configuration

`testassert.Plugin()` takes no options. Select the check with the assertion constructor.

### Supported assertions

| Assertion type  | Constructor        | Fields checked          |
|-----------------|--------------------|-------------------------|
| `AssertEqual`   | `NewEqualAssert`   | `Expected` and `Actual` |
| `AssertTrue`    | `NewTrueAssert`    | `Actual` is `true`      |
| `AssertFalse`   | `NewFalseAssert`   | `Actual` is `false`     |
| `AssertError`   | `NewErrorAssert`   | `Error` is present      |
| `AssertNoError` | `NewNoErrorAssert` | `Error` is nil          |
| `AssertNil`     | `NewNilAssert`     | `Actual` is nil         |
| `AssertNotNil`  | `NewNotNilAssert`  | `Actual` is non-nil     |

`NewTrueAssert` and `NewFalseAssert` take a `bool`. For a custom `axiom.Assert` with a nil or
non-boolean `Actual`, the plugin fails the check with a type diagnostic without panicking.

---

## Lifecycle

1. `cfg.Assert` emits the assertion event before the [runtime](../../docs/runtime) delivers
   the check to each assertion plugin in registration order.
2. Testify evaluates the check on the active Go subtest. The plugin ignores unknown assertion
   types and assertions made without an active subtest.
3. A failed check marks the subtest as failed and lets the body continue. The usual
   [retry policy](../../docs/retry) applies.

Install the plugin once per case. Registering it on both the runner and the case checks each assertion twice.
