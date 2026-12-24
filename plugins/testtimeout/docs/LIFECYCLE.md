# 📘 Timeout Lifecycle

Each attempt has one time budget. Its hooks, body and fixture cleanup share the remaining time.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Execution model](#execution-model)
- [Context deadlines](#context-deadlines)
- [Failures and panics](#failures-and-panics)
- [Timeout example](#timeout-example)

---

## Execution model

```text
Parallel pause ends
Start the attempt timer
├── BeforeTest
├── test body
├── AfterTest
└── fixture cleanup
Stop the attempt timer
Native cleanup on the attempt's *testing.T
```

The diagram shows an attempt that finishes on time. At the deadline the test stops waiting,
even if the worker is still running. Each retry gets a fresh budget.

---

## Context deadlines

`WithContextDeadline()` derives `cfg.Context.Raw`, `DB`, `MQ` and `RPC` from their existing parents.
An earlier parent deadline still applies. The plugin cancels the derived contexts at the end
of the timed work, on panic or on timeout. Native cleanup runs outside the budget.

For a five-second budget, a DB call that finishes after three seconds leaves at most two seconds
for an RPC. Pass `cfg.Context.RPC` to the client so it can stop when that time runs out.

---

## Failures and panics

| Worker outcome                   | What the test sees                                                      |
|----------------------------------|-------------------------------------------------------------------------|
| Returns before the deadline      | Normal completion, even if the test observes the return later.          |
| Panics before the deadline       | The test goroutine re-raises the panic.                                 |
| Returns at or after the deadline | A timeout, including when the body returns because its context expired. |
| Still running at the deadline    | A timeout. The worker may continue until its operations return.         |

By default a timeout produces a stack dump of all goroutines. The dump is limited to 1 MiB,
so large dumps can be truncated. An [artefact sink](../../../docs/artefact) can save it.
Use `WithoutGoroutineDump()` to omit it.

---

## Timeout example

This test **fails intentionally**. Save it as `deadline_test.go` and run `go test -count=1 deadline_test.go`.

```go
package example_test

import (
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testtimeout"
)

func TestDeadline(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			testtimeout.Plugin(
				testtimeout.WithTimeout(50*time.Millisecond),
				testtimeout.WithContextDeadline(),
			),
		),
	)

	c := axiom.NewCase(axiom.WithCaseName("wait for deadline"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		// Simulate an RPC that waits until its context expires.
		<-cfg.Context.RPC.Done()
	})
}
```

**Expected result**

The attempt fails with `testtimeout: case exceeded 50ms`. Waiting for cancellation lets the worker exit
but still consumes the full budget.
