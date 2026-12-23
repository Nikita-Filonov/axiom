# 📘 CLI Flags Plugin (`testflags`)

`testflags` shares typed command-line flags across a runner's resources, hooks, fixtures and tests.
Register flags before parsing and read them from one snapshot.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Installation](#installation)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Documentation](#documentation)

---

## Overview

- **Default** — use `flag.CommandLine`. Each flag defaults to its type's zero value.
- **Runner** — register `testflags.Resource()` with `WithRunnerResources`.
- **Case** — all cases and retries on that runner read the same parsed values.
- **Config** — use `key.Get(cfg.Runner)` for the value or `testflags.Get(cfg.Runner)` for the snapshot.

> **Declare flags before Go parses them.** Package-level declarations work for ordinary tests.
> In `TestMain`, call `flag.Parse()` before starting the runner.

---

## Installation

Axiom and the resource are versioned independently. Run this command from your Go module.

```sh
go get github.com/Nikita-Filonov/axiom@v1.24.0 github.com/Nikita-Filonov/axiom/plugins/testflags@v0.11.0
```

---

## Example

A resource constructor and a case read the same integer. Save the example as `flags_test.go` and run
`go test -v -count=1 flags_test.go -args -axiom.custom=55`.

```go
package example_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testflags"
)

// Register the flag before go test parses its arguments.
var custom = testflags.Int(
	testflags.WithName("axiom.custom"),
	testflags.WithDefault(0),
	testflags.WithUsage("custom value"),
)

// Resource constructors can read the same typed flag as test cases.
var configuredValue = axiom.DefineResource("configured-value", func(r *axiom.Runner) (int, func(), error) {
	return custom.Get(r), nil, nil
})

func TestCustomFlag(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerResources(testflags.Resource(), configuredValue),
	)

	c := axiom.NewCase(axiom.WithCaseName("custom flag"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		// Both reads use the same snapshot.
		value := custom.Get(cfg.Runner)
		fromResource := configuredValue.Get(cfg.Runner)
		cfg.T().Logf("flag=%d resource=%d", value, fromResource)

		// Set tells whether the value was supplied explicitly, even if it is 0.
		entry, _ := testflags.Get(cfg.Runner).Lookup("axiom.custom")
		cfg.T().Logf("explicitly set: %t", entry.Set)
	})
}
```

**Expected result**

| Argument           | Values                | Presence                |
|--------------------|-----------------------|-------------------------|
| `-axiom.custom=55` | `flag=55 resource=55` | `explicitly set: true`  |
| `-axiom.custom=0`  | `flag=0 resource=0`   | `explicitly set: true`  |
| Omitted            | `flag=0 resource=0`   | `explicitly set: false` |

---

## Configuration

Use `Bool`, `Int`, `Int64`, `Uint`, `Uint64`, `Float64`, `String` or `Duration` to declare a `FlagKey[T]`.

| Option               | Where to use it | Behavior                                                      |
|----------------------|-----------------|---------------------------------------------------------------|
| `WithName(name)`     | Key             | Required name without leading dashes.                         |
| `WithDefault(value)` | Key             | Match the exact type, such as `int64(10)` or `5*time.Second`. |
| `WithUsage(text)`    | Key             | Set the help text.                                            |
| `WithFlagSet(fs)`    | Key             | Register on an unparsed set. Defaults to `flag.CommandLine`.  |
| `WithSource(fs)`     | Resource        | Read the selected set. Defaults to `flag.CommandLine`.        |

Use `testflags.NewFlagKey[T](name)` for an existing standard flag. This creates a key without
registering the flag again.

### Inspecting flags

`testflags.Get(runner)` exposes `Get`, `Lookup` and `All`. The `Set` field distinguishes an explicit
zero from an omitted flag. See [snapshot contents](docs/USAGE.md#inspecting-flags).

---

## Lifecycle

The runner can be declared at package level. It captures a snapshot on the first successful read.

### Shared setup and TestMain

`BeforeAll` and resource constructors read `key.Get(runner)`. Fixtures, plugins and tests use
`key.Get(cfg.Runner)`. [RunPackage](../../docs/package) starts `BeforeAll` before `m.Run`, so
[parse flags first](docs/USAGE.md#shared-setup-and-testmain).

### Lifetime and errors

- `key.TryGet` returns an error for missing registration, an unparsed source, a missing flag or
  a type mismatch. `key.Get` panics on error. An early read can succeed after parsing on the same runner.
- Invalid declarations, including mismatched defaults, and zero-value keys panic.
- Finish parsing and source mutation before concurrent reads. Copies and joins follow the
  [resource rules](../../docs/resource#join-semantics).

---

## Documentation

- [Usage](docs/USAGE.md) — `TestMain`, isolated flag sets, snapshot contents and multiple packages.
- [Runnable examples](example_test.go) — a custom integer and a client configured from a flag.
