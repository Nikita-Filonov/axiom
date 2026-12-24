# 📘 Tracing Plugin (`testtracing`)

`testtracing` collects [runtime events](../../docs/events) and builds an execution tree for each attempt.
Inspect the raw events, print a tree in the terminal or save it as JSON.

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

- **Default** — tracing is off. Choose a collector, terminal output, JSON files or any combination.
- **Runner** — install the plugin with `WithRunnerPlugins` to trace every case on the runner.
- **Case** — use `WithCasePlugins` to trace one case.
- **Config** — each attempt keeps its own events. Use `WithTrace` to retain them after completion.

> **Parallel cases have independent trees.** Run steps synchronously inside each attempt.
> Overlapping steps on the same config can look like nested calls.

---

## Installation

Axiom and the plugin are versioned independently. Run this command from your Go module.

```sh
go get github.com/Nikita-Filonov/axiom@v1.26.0 github.com/Nikita-Filonov/axiom/plugins/testtracing@v0.26.0
```

---

## Example

Save this test as `tracing_test.go` and run `go test -v -count=1 tracing_test.go`.
The plugin prints the tree and writes a JSON file under `test-trees/`.

```go
package example_test

import (
	"os"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testtracing"
)

func TestRegistration(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			testtracing.Plugin(
				testtracing.WithPrettyPrint(os.Stdout),
				testtracing.WithOutputDir("test-trees"),
			),
		),
	)

	c := axiom.NewCase(
		axiom.WithCaseID("AUTH-1"),
		axiom.WithCaseName("User registration"),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Step("Create user", func() {
			cfg.Step("Send request", func() {
				cfg.Log(axiom.NewInfoLog("POST /users"))
			})
			cfg.Artefact(axiom.NewTextArtefact("Response", "201 Created"))
		})
	})
}
```

**Expected result**

Durations vary by run. Each operation appears once, with its facts and nested steps below it.

```text
PASSED  AUTH-1  User registration  ·  attempt #1  ·  123µs
└── step Create user  (88µs)
    ├── step Send request  (24µs)
    │   └── log info — POST /users
    └── artefact text — Response
```

---

## Configuration

| Option                 | Behavior                                                      |
|------------------------|---------------------------------------------------------------|
| `WithTrace(trace)`     | Keep the full history for queries and manual export.          |
| `WithPrettyPrint(w)`   | Print each completed attempt to the supplied writer.          |
| `WithOutputDir(dir)`   | Save a separate JSON file for each completed attempt.         |
| `WithFailureOnly()`    | Limit automatic printing and files to failed attempts.        |
| `WithErrorHandler(fn)` | Handle automatic output errors. The default uses `log.Print`. |

A nil option, config, trace, writer or handler panics. Empty and whitespace-only paths also panic.
The last option for a setting wins. Tracing stays off until you select a collector or output.

### Repeated installation

The first installation for the same trace on a config wins, including its output settings.
With automatic output alone, reuse the same plugin to [avoid duplicate output](docs/LIFECYCLE.md#registration-and-cleanup).

---

## Lifecycle

- When Axiom schedules a retry, the failed attempt's tree ends with `case.retry`. The next attempt gets
  a new tree with the same `RunID` and a new attempt number.
- Automatic output runs when Axiom delivers the outcome, after native cleanup and the retry decision.
- Use [teststats](../teststats) for aggregate outcomes and retry statistics.

---

## Documentation

- [Usage](docs/USAGE.md) — choose destinations, query snapshots and combine options.
- [Execution trees](docs/TREES.md) — nesting, repeated names, panics and incomplete steps.
- [Output](docs/OUTPUT.md) — pretty printing, JSON, manual exports and write errors.
- [Lifecycle](docs/LIFECYCLE.md) — registration, cleanup, retries and parallel cases.
- [Runnable example](example_test.go) — export and decode trees in Go.
