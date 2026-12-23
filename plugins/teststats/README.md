# 📘 Stats Plugin (`teststats`)

`teststats` collects results in memory, saves them as JSON and loads saved attempts in another process.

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

- **Default** — `Plugin()` creates a collector in memory. File output is off.
- **Runner** — use `WithRunnerPlugins` to collect results across cases.
- **Case** — use `WithCasePlugins` to collect results for one case.
- **Config** — each executed or policy-skipped attempt contributes one result.

> **A run groups the attempts of one `RunCase` call.** A failed attempt followed by a pass counts
> as one flaky run. Go still reports a failure.

---

## Installation

Axiom and the plugin are versioned independently. Run this command from your Go module.

### Install

```sh
go get github.com/Nikita-Filonov/axiom@v1.25.0 github.com/Nikita-Filonov/axiom/plugins/teststats@v0.41.0
```

### Local checkout

See [local development](docs/CONFIGURATION.md#local-development) to run the module from this repository.

---

## Example

### Connect the plugin

The login case writes JSON and reads the same result from memory. Save the example as
`stats_test.go` and run `go test -v -count=1 stats_test.go`.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/teststats"
)

func TestStatsExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	stats := teststats.NewStats()
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			teststats.Plugin(
				teststats.WithStats(stats),
				teststats.WithOutputDir("./axiom-results"),
			),
		),
	)

	c := axiom.NewCase(
		axiom.WithCaseID("C-1"),
		axiom.WithCaseName("login"),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.T().Log("login succeeded")
	})

	// -------------------------------------------------------------------------
	// Run and attempt counts
	// -------------------------------------------------------------------------

	// This case runs sequentially. Parallel cases can still be in progress here.
	summary := stats.Summary()
	fmt.Println("runs:", summary.Runs.Total, "attempts:", summary.Attempts.Total)
}
```

**Expected result**

The case passes on its first attempt. The plugin writes `attempt-1.json` and `run.json`
under `axiom-results/`.

```text
runs: 1 attempts: 1
```

---

## Configuration

| Option                      | Behavior                                                                    |
|-----------------------------|-----------------------------------------------------------------------------|
| `WithStats(stats)`          | Supply your own collector to query attempts, runs, counts and elapsed time. |
| `WithOutputDir(dir)`        | Save incremental JSON snapshots. Use a fresh directory for each launch.     |
| `WithErrorHandler(handler)` | Handle output errors. The default logs them to stderr.                      |

All three options are independent. For a migration from the positional API, replace
`teststats.Plugin(stats)` with `teststats.Plugin(teststats.WithStats(stats))`.

---

## Lifecycle

- At the start of an attempt, JSON records `running`. Filter exclusions produce no result.
- During cleanup, the collector receives an outcome and JSON records `finished`.
- Axiom's terminal result confirms the outcome or corrects a late failure. JSON records `finalized`.

Read parallel results [during parent cleanup](docs/STATISTICS.md#complete-example).
Use `teststats.Load` after all writers exit and check `result.Incomplete()`.

---

## Documentation

### Guides

| Task                                                            | Guide                                      |
|-----------------------------------------------------------------|--------------------------------------------|
| Choose options and defaults                                     | [Configuration](docs/CONFIGURATION.md)     |
| Read attempts, runs, counts, elapsed time, and filtered results | [Statistics in memory](docs/STATISTICS.md) |
| Save JSON from one or several test packages                     | [JSON output](docs/JSON-OUTPUT.md)         |
| Load files in a notifier or another process                     | [Loading results](docs/LOADING.md)         |
| Inspect `attempt-1.json` and `run.json`                         | [JSON format](docs/JSON-FORMAT.md)         |
| Understand cleanup failures, timeouts, and partial results      | [Lifecycle](docs/LIFECYCLE.md)             |

The plugin saves observed cases. CI owns the process exit code, launch metadata and notifications.
