# 📘 Timeout Plugin (`testtimeout`)

`testtimeout` fails a slow attempt when it exceeds its wall-clock budget.
The global `go test -timeout` still applies to the whole test binary.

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

- **Default** — the time limit is off until you set a positive timeout.
- **Runner** — set a budget for every attempt with `WithRunnerPlugins`.
- **Case** — use `WithCasePlugins` to limit a single case.
- **Config** — enable `WithContextDeadline()` to pass the deadline to `Raw`, `DB`, `MQ` and `RPC`.

> **A timeout fails the attempt.** Its goroutine can keep running. Pass the attempt contexts
> to operations that support cancellation.

---

## Installation

Axiom and the plugin are versioned independently. Run this command from your Go module.

```sh
go get github.com/Nikita-Filonov/axiom@v1.26.0 github.com/Nikita-Filonov/axiom/plugins/testtimeout@v0.21.0
```

---

## Example

The runner allows five seconds per attempt. Save the example as `timeout_test.go` and run
`go test -v -count=1 timeout_test.go` with `AXIOM_TEST_TIMEOUT` unset.
The [runnable example](example_test.go) checks the deadline on the RPC context.

```go
package example_test

import (
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testtimeout"
)

func TestTimeoutExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			testtimeout.Plugin(
				testtimeout.WithTimeout(5*time.Second),
				testtimeout.WithContextDeadline(),
				testtimeout.ConfigFromEnv(), // A valid environment value wins.
			),
		),
	)

	c := axiom.NewCase(axiom.WithCaseName("slow operation"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Step("call service", func() {
			_, ok := cfg.Context.RPC.Deadline()
			cfg.T().Log("RPC deadline set:", ok)
		})
	})
}
```

**Expected result**

The case passes and logs `RPC deadline set: true`. Remove `WithContextDeadline()` and the
same case logs `RPC deadline set: false`. The five-second timer still applies.

---

## Configuration

`Plugin` applies options in order and panics on a `nil` option.
The last value supplied for each setting wins.

| Option                   | Behavior                                                                    |
|--------------------------|-----------------------------------------------------------------------------|
| `WithTimeout(d)`         | Set the budget per attempt. Zero or a negative duration disables it.        |
| `WithContextDeadline()`  | Give the attempt contexts a common deadline. Off by default.                |
| `WithMessage(msg)`       | Replace the default failure message, `testtimeout: case exceeded <budget>`. |
| `WithoutGoroutineDump()` | Omit the goroutine dump attached by default on timeout.                     |
| `ConfigFromEnv()`        | Read `AXIOM_TEST_TIMEOUT` at this point in the option list.                 |

### Case timeout

To limit only one case, move the plugin from the runner to that case.
Replace both declarations in the example and keep the same test body.

```go
runner := axiom.NewRunner()

c := axiom.NewCase(
	axiom.WithCaseName("slow operation"),
	axiom.WithCasePlugins(
		testtimeout.Plugin(
			testtimeout.WithTimeout(5*time.Second),
			testtimeout.WithContextDeadline(),
		),
	),
)
```

If you set timeouts on both the runner and the case, both limits apply.
A longer case timeout cannot extend the runner's deadline.

### Environment variables

In the [runner example](#example), `ConfigFromEnv()` parses a Go duration with `time.ParseDuration`.
An empty or invalid value leaves the current timeout unchanged.

```sh
AXIOM_TEST_TIMEOUT=10s go test -v -count=1 timeout_test.go
```

---

## Lifecycle

Each retry receives a fresh budget after any [parallel pause](../../docs/parallel).

### What the plugin does

- Hooks, the test body and fixture cleanup run in a worker goroutine and share one time budget.
- A panic before the deadline reaches the test goroutine for Axiom's normal panic handling.
- A timeout fails the attempt and, by default, produces the `testtimeout-goroutines.txt` artefact.

### Semantics and caveats

A declarative skip runs on the test goroutine without a worker, timer or derived deadline.
Excluded cases have no timer. A worker that outlives its budget retains its original
`cfg.Attempt`. Attempt sinks receive the final status separately.

---

## Documentation

- [Lifecycle](docs/LIFECYCLE.md) — timer boundaries, context cancellation, panics and a timeout example.
