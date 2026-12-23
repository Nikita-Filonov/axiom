# 📘 Leak Checks Plugin (`testleaks`)

`testleaks` checks for goroutines still running and tracked resources still open after an attempt's cleanups.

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

- **Default** — check both kinds of leaks with a grace period of 200 ms.
- **Runner** — install `Plugin()` with `WithRunnerPlugins` to check every running attempt.
- **Case** — use `WithCasePlugins` to check one case.
- **Config** — register attempt-owned resources with `Track` or `TrackReadCloser`.

> **The test owns cleanup.** The plugin reports unreleased resources. It never closes them for you.

---

## Installation

Axiom and the plugin are versioned independently. Run this command from your Go module.

```sh
go get github.com/Nikita-Filonov/axiom@v1.25.0 github.com/Nikita-Filonov/axiom/plugins/testleaks@v0.7.0
```

For local development, include both modules in your Go workspace.

---

## Example

The case starts a worker, reads a response and registers a cleanup for each.
Save the example as `leaks_test.go` and run `go test -count=1 leaks_test.go`.
The [runnable test](example_test.go) also tracks a subscription.

```go
package example_test

import (
	"io"
	"strings"
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testleaks"
)

func TestLeakChecksExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			testleaks.Plugin(
				testleaks.WithGracePeriod(300 * time.Millisecond),
			),
		),
	)

	c := axiom.NewCase(axiom.WithCaseName("read response"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		// Workers started inside the attempt inherit its pprof label.
		stop := make(chan struct{})
		stopped := make(chan struct{})

		go func() {
			defer close(stopped)
			<-stop
		}()

		cfg.T().Cleanup(func() {
			close(stop)
			<-stopped
		})

		// Closing a tracked ReadCloser releases its resource handle.
		body := testleaks.TrackReadCloser(cfg, "response body", io.NopCloser(strings.NewReader("ok")))
		cfg.T().Cleanup(func() {
			if err := body.Close(); err != nil {
				cfg.T().Error(err)
			}
		})

		payload, err := io.ReadAll(body)
		if err != nil {
			cfg.T().Fatal(err)
		}

		if string(payload) != "ok" {
			cfg.T().Errorf("unexpected response: %s", payload)
		}
	})
}
```

**Expected result**

The test passes. Go closes the response body first, then stops the worker and waits for it to exit.
Remove the body cleanup to see `1 tracked resource(s) not released` and the registration site of `response body`.

---

## Configuration

Pass these options to `testleaks.Plugin(...)`. Installing the plugin twice on one config registers one checker.

### Configuration and limits

| Option                     | Behavior                                                                             |
|----------------------------|--------------------------------------------------------------------------------------|
| `WithGracePeriod(d)`       | Wait up to `d` for both checks. Zero checks immediately. Negative values panic.      |
| `WithIgnoreFunction(name)` | Ignore a stack group containing this exact function name. Repeat for multiple names. |
| `WithoutGoroutines()`      | Check only explicitly tracked resources.                                             |

### Goroutine checks

Workers started in the wrapped action inherit an attempt-specific pprof label.
An existing worker pool can run work without that label.

### Resource tracking

Use `TrackReadCloser` for response bodies and `Track` for other resources. Track only what
the attempt owns. Shared runner resources can outlive the check.

---

## Lifecycle

The plugin registers its check before calling the wrapped action. Go runs native cleanups
in reverse registration order.

```text
Register leak check
Run hooks, body and fixture cleanup
Run native cleanups registered by the action
Check goroutines and tracked resources
Run native cleanups registered before the check
```

- Each retry has its own check. Declarative skips pass through without instrumentation.
  Filter exclusions bypass the wrapper.
- A leak fails the attempt via `t.Errorf` during `testing.T.Cleanup`. Go reports the failure.
  A reporter such as [testallure](../testallure) may already have finalized its result.

---

## Documentation

- [Goroutine checks](docs/GOROUTINES.md) — labels, worker shutdown, ignored functions and stack reports.
- [Resource tracking](docs/RESOURCES.md) — response bodies, manual release and missing cleanup.
