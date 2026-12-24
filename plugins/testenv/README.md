# 📘 Environment Variables Plugin (`testenv`)

`testenv` gives a runner's resources, hooks, fixtures, plugins and tests a typed snapshot of the
environment. The code that reads the values decides how they affect execution.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Installation](#installation)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)

---

## Overview

- **Default** — read `os.Environ` once, on first access. Keys are required unless they have a default.
- **Runner** — register `testenv.Resource()` with `WithRunnerResources`.
- **Case** — cases and retries on the same runner share one snapshot.
- **Config** — call `key.Get(cfg.Runner)` inside a test or fixture.

> **An empty value is set.** Defaults apply only to missing variables. An empty string is valid
> for `String` but fails to parse as `Int` or `Duration`.

---

## Installation

Axiom and the resource are versioned independently. Run this command from your Go module.

```sh
go get github.com/Nikita-Filonov/axiom@v1.26.0 github.com/Nikita-Filonov/axiom/plugins/testenv@v0.11.0
```

---

## Example

The key selects a target environment. Save the example as `env_test.go` and run
`TEST_ENV=stable go test -v -count=1 env_test.go`.

```go
package example_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testenv"
)

var target = testenv.String(
	testenv.WithName("TEST_ENV"),
	testenv.WithDefault("local"),
)

func TestEnvironment(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerResources(testenv.Resource()),
	)

	c := axiom.NewCase(axiom.WithCaseName("configured environment"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		// String returns the exact environment value, or "local" when unset.
		cfg.T().Logf("target environment: %s", target.Get(cfg.Runner))
	})
}
```

**Expected result**

| Environment       | Log output                                |
|-------------------|-------------------------------------------|
| `TEST_ENV=stable` | `target environment: stable`              |
| `TEST_ENV` unset  | `target environment: local`               |
| `TEST_ENV=`       | `target environment:` with an empty value |

---

## Configuration

Use `String`, `Bool`, `Int`, `Int64`, `Uint`, `Uint64`, `Float64` or `Duration` to declare an `EnvKey[T]`.
For durations, pass Go duration strings such as `250ms` or `2m` in the environment.

| Option               | Where to use it | Behavior                                                                         |
|----------------------|-----------------|----------------------------------------------------------------------------------|
| `WithName(name)`     | Key             | Required, case-sensitive variable name.                                          |
| `WithDefault(value)` | Key             | Use when unset. A nil or mismatched default panics at declaration time.          |
| `WithSource(source)` | Resource        | Replace `os.Environ` with a function returning `[]string` in `KEY=value` format. |

### What the plugin does

- `key.TryGet(runner)` returns a typed value or an error for a missing resource, missing required
  variable or malformed value. `key.Get(runner)` panics on error.
- `testenv.Get(runner).Lookup(name)` returns the raw string and a presence flag.
- Parse errors omit the raw value. The resource never logs values. Check for secrets before logging
  anything returned by a key or `Lookup`.

---

## Lifecycle

Declare the keys and runner before use. Runner construction leaves the environment untouched.

### Snapshot and lifetime

1. The first key lookup or `testenv.Get(runner)` calls the source. Set variables before that read.
2. Resource constructors and `BeforeAll` can use `key.Get(runner)`. Plugins, fixtures and cases use
   `key.Get(cfg.Runner)`. A plugin can trigger the first read during planning.
3. Later environment changes leave the snapshot unchanged. Concurrent readers share it.

A copy made before the first read takes its own snapshot. A copy made later shares the cached one.
Joins follow the [resource rules](../../docs/resource#join-semantics).

### Custom source

For an isolated test, replace the resource in the example with a fixed source.

```go
source := func() []string {
	return []string{"TEST_ENV=stable"}
}

runner := axiom.NewRunner(
	axiom.WithRunnerResources(testenv.Resource(testenv.WithSource(source))),
)
```

The key returns `"stable"` regardless of the process environment. See the [runnable example](example_test.go).
