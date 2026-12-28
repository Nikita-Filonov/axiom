# 📘 Logger Plugin (`testlogger`)

`testlogger` forwards [Axiom logs](../../docs/log) to Go's `log/slog`.
Optionally log step, setup and teardown names or include artefacts.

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

- **Default** — write only `cfg.Log` messages to standard output in text format, including debug messages.
- **Runner** — register `testlogger.Plugin()` with `WithRunnerPlugins` for all cases.
- **Case** — use `WithCasePlugins` to enable logging for a single case.
- **Config** — `cfg.Log` sends each message to the logger with the current `cfg.Context.Raw`.

> **Each installation writes independently.** Installing the same plugin on both the runner and
> the case sends each message to the logger twice.

---

## Installation

Axiom and the plugin are versioned independently. Run this command from your Go module.

```sh
go get github.com/Nikita-Filonov/axiom@v1.28.0 github.com/Nikita-Filonov/axiom/plugins/testlogger@v0.43.0
```

---

## Example

The case logs two messages while preparing a request. Save the example as `logger_test.go` and run
`go test -v -count=1 logger_test.go` to see both levels.

```go
package example_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testlogger"
)

func TestLoggerExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(testlogger.Plugin()),
	)

	c := axiom.NewCase(axiom.WithCaseName("create user"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Log(axiom.NewInfoLog("starting test"))
		cfg.Log(axiom.NewDebugLog("preparing request"))
	})
}
```

**Expected result**

The default handler prefixes each line with a timestamp. The message fields look like this.

```text
level=INFO msg="starting test"
level=DEBUG msg="preparing request"
```

---

## Configuration

### Usage

`Plugin` applies options once, in order. Repeating an option in the same call never duplicates a record.

| Option                       | Default        | Behavior                                                     |
|------------------------------|----------------|--------------------------------------------------------------|
| `WithLogger(logger)`         | Text on stdout | Share a logger across attempts.                              |
| `WithLoggerFactory(fn)`      | Off            | Create a logger on first use in each attempt.                |
| `WithLogAttributeMapper(fn)` | None           | Append attributes derived from an enabled `cfg.Log` message. |
| `WithStepLogs()`             | Off            | Log step names at Info with `operation=step`.                |
| `WithSetupLogs()`            | Off            | Log setup names at Info with `operation=setup`.              |
| `WithTeardownLogs()`         | Off            | Log teardown names at Info with `operation=teardown`.        |
| `WithArtefactLogs()`         | Off            | Log artefact metadata and full text or JSON at Debug.        |

> **Redact sensitive data before calling `cfg.Artefact`.** [Artefact logs](docs/CONFIGURATION.md#steps-and-artefacts)
> include the entire text or JSON payload when the logger accepts Debug.

### Custom logger

Use a [shared logger](docs/CONFIGURATION.md#shared-logger) for one destination or a
[per-attempt logger](docs/CONFIGURATION.md#per-attempt-logger) to write to each Go subtest.
The last of `WithLogger` and `WithLoggerFactory` wins.

### Log attributes

Pass `testlogger.WithLogAttributes(attrs...)` to `axiom.NewInfoLog` or another constructor that
accepts `axiom.LogOption` to add fields to one message. Register `WithLogAttributeMapper` on the
plugin to turn selected [typed log values](../../docs/log#typed-values) into fields across messages.
See [log attributes](docs/CONFIGURATION.md#log-attributes) for a combined example.

---

## Lifecycle

- The factory runs on [first use](docs/LIFECYCLE.md#first-use), before level filtering. Silent attempts skip it.
- If the factory calls `SkipNow` or `FailNow`, that installation discards later records, including cleanup logs.
- Each retry starts fresh. Parallel attempts can call the factory concurrently.
- The caller owns [output cleanup](docs/LIFECYCLE.md#output-cleanup).

### Log levels and context

Each `cfg.Log` call uses the [level returned by `testlogger.MapLevel`](docs/CONFIGURATION.md#log-levels-and-context).
The logger receives the current [`cfg.Context.Raw`](../../docs/config) with every record.

---

## Documentation

- [Configuration](docs/CONFIGURATION.md) — choose a logger, add attributes, select records and map log levels.
- [Lifecycle](docs/LIFECYCLE.md) — registration, first use, operation order, failures and cleanup.
- [Runnable examples](example_test.go) — JSON output, attempt numbers, attributes and a step with a text artefact.
