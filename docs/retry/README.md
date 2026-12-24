# 📘 Retry

`Retry` controls how many attempts a case can make and how long Axiom waits between them.
Use it to see whether a failure repeats under the same test conditions.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Parallel cases](#parallel-cases)
- [Re-running failed tests with `gotestsum`](#re-running-failed-tests-with-gotestsum)

---

## Overview

- **Default** — one attempt with no delay. Retries are disabled.
- **Runner** — `WithRunnerRetry` sets the attempt limit and delay for all cases.
- **Case** — `WithCaseRetry` overrides either setting independently.
- **Config** — `cfg.Retry` holds the effective settings. `cfg.Attempt.Number` starts at `1` for the first attempt.

> **`go test` fails if any attempt fails.** A later pass stops retries, but Go retains the earlier failure.

---

## Example

The runner allows two attempts with a 500 ms delay. The case raises the limit to three and keeps the delay.
This test deliberately fails the first two attempts.

```go
package example_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
)

func TestRetryExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerRetry(
			axiom.WithRetryTimes(2), // Includes the first attempt.
			axiom.WithRetryDelay(500*time.Millisecond),
		),
	)

	// -------------------------------------------------------------------------
	// Case-level overrides
	// -------------------------------------------------------------------------

	c := axiom.NewCase(
		axiom.WithCaseName("user can log in"),

		// Override only the limit. The delay stays at 500 ms.
		axiom.WithCaseRetry(axiom.WithRetryTimes(3)),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		attempt := cfg.Attempt.Number
		fmt.Printf("Attempt %d of %d, delay %s\n", attempt, cfg.Retry.Times, cfg.Retry.Delay)

		cfg.Step("log in", func() {
			// Simulate a service that becomes available on the third attempt.
			if attempt < 3 {
				cfg.T().Error("login service unavailable")
			}
		})
	})
}
```

**Expected result**

| Attempt | Result | What happens next                         |
|---------|--------|-------------------------------------------|
| `1`     | Failed | Wait 500 ms, then start attempt 2.        |
| `2`     | Failed | Wait 500 ms, then start attempt 3.        |
| `3`     | Passed | Stop retrying. The overall Go test fails. |

---

## Configuration

Both `WithRunnerRetry` and `WithCaseRetry` accept the same options.

| Option              | Default | Behavior                                                                      |
|---------------------|---------|-------------------------------------------------------------------------------|
| `WithRetryTimes(n)` | `1`     | Maximum number of attempts, including the first. Values below one become one. |
| `WithRetryDelay(d)` | `0`     | Delay between attempts as a `time.Duration`. Negative values become zero.     |

### Semantics

`Retry.Join` uses `TimesSet` and `DelaySet` to distinguish omitted fields from explicit values.

- Omit a field to inherit the runner's value.
- Set `WithRetryTimes(1)` to disable inherited retries.
- Set `WithRetryDelay(0)` to retry immediately, even when the runner specifies a delay.

Axiom normalizes runner and case settings before installing plugins. A plugin that replaces `cfg.Retry`
directly must supply valid settings. The execution loop still stops after one attempt if the limit is below one.

---

## Lifecycle

After each attempt, Axiom checks the Go subtest result, including failures from child tests and native cleanup.

```text
attempt finishes
├── passed or skipped   → stop
└── failed
    ├── limit reached   → stop
    └── attempts left   → case.retry → deliver outcome → wait for Delay → prepare a fresh Config
```

- A [declarative skip](../skip), a filter exclusion or a native `-run` deselection stops retries.
- [`case.retry`](../events#cache-lookups-and-retries) identifies the failed attempt that triggered the retry.
- Each retry gets a fresh [Config](../config), local state and [fixture cache](../fixture).
  Plugins install again, hooks run again and the attempt cleans up its own fixtures.
- The run keeps the same `cfg.Attempt.RunID` and shares [runner resources](../resource) across attempts.

---

## Parallel cases

With [Parallel](../parallel#parallel-with-retry) enabled and more than one attempt allowed, Axiom calls
`t.Parallel()` once on the case container. Its attempts run sequentially, so each decision uses a completed result.

```text
parallel case
├── attempt 1 → failed
├── attempt 2 → failed
└── attempt 3 → passed
```

A declarative skip or exclusion on the first attempt bypasses the container. Calling `cfg.T().Parallel()`
manually can suspend an attempt before the retry decision. Axiom observes its eventual result without
starting another retry.
See [execution and scheduling](../execution#retries-and-parallel-tests).

---

## Re-running failed tests with `gotestsum`

If a successful rerun should determine the command result, use a tool that starts a fresh `go test` invocation.
Run the following command from your Go module directory.

```sh
gotestsum --rerun-fails
```

Axiom's `Retry` applies within each invocation. See the
[gotestsum rerun documentation](https://github.com/gotestyourself/gotestsum#re-running-failed-tests)
for options and argument handling.
