# 📘 Params

`Params` supplies the input for one case. Use the same test function with different inputs by
declaring the data alongside each case name.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)

---

## Overview

- **Default** — a case has no parameters.
- **Runner** — shared configuration stays on the runner. Only cases declare parameters.
- **Case** — `WithCaseParams` stores one value, such as a struct with the login credentials.
- **Config** — `GetParams[T](cfg)` reads that value as `T`.

> **A missing value or a type mismatch fails the active subtest.** Read the same type you supplied,
> including whether it is a pointer.

---

## Example

The case supplies a username and password. The test reads both fields in the validation step.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

type LoginParams struct {
	Username string
	Password string
}

func TestParamsExample(t *testing.T) {

	runner := axiom.NewRunner()

	// -------------------------------------------------------------------------
	// Case-level parameters
	// -------------------------------------------------------------------------

	c := axiom.NewCase(
		axiom.WithCaseName("login with parameters"),
		axiom.WithCaseParams(LoginParams{
			Username: "john",
			Password: "secret",
		}),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Step("validate", func() {
			params := axiom.GetParams[LoginParams](cfg)

			fmt.Println("username:", params.Username)
			fmt.Println("password supplied:", params.Password != "")
		})
	})
}
```

**Expected result**

```text
username: john
password supplied: true
```

---

## Configuration

| Case input                          | Read inside the attempt              |
|-------------------------------------|--------------------------------------|
| `WithCaseParams(LoginParams{...})`  | `axiom.GetParams[LoginParams](cfg)`  |
| `WithCaseParams(&LoginParams{...})` | `axiom.GetParams[*LoginParams](cfg)` |

Each call to `WithCaseParams` replaces the previous value. Group related inputs in a single struct.

---

## Lifecycle

- Axiom copies the [Case](../case) for each attempt. `Params` is a shallow copy, so pointers, maps and
  slices can still share data across attempts. Treat inputs as read-only.
- `GetParams[T]` checks the stored value at runtime. If the type assertion fails, it calls `Fatalf`
  with the expected and actual types. A nil `Config`, `Case` or `SubT` causes a panic.
- Keep mutable state that should reset on retry in [Local](../local).
