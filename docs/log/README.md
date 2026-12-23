# 📘 Log

A `Log` carries a message (`Text`) and its level (`Level`). Use a sink to print, filter or forward messages.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Output and filtering](#output-and-filtering)

---

## Overview

- **Default** — Axiom neither prints messages nor filters them by level.
- **Runner** — register `WithRuntimeLogSink` in `WithRunnerRuntime` for all cases.
- **Case** — add sinks in `WithCaseRuntime` for one scenario.
- **Config** — `cfg.Log(log)` sends a message to the current attempt's sinks.

> **Even a fatal log leaves the test running.** Use `cfg.T().Fatal` to fail and stop the current test.

---

## Example

The runner prints each message with its level. A step writes a debug message between two info messages.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

func TestLogExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerRuntime(
			axiom.WithRuntimeLogSink(func(log axiom.Log) {
				fmt.Printf("[%s] %s\n", log.Level, log.Text)
			}),
		),
	)

	c := axiom.NewCase(axiom.WithCaseName("logging demo"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Log(axiom.NewInfoLog("starting test"))

		cfg.Step("process batch", func() {
			cfg.Log(axiom.NewDebugLogf("processing batch %d", 1))
		})

		cfg.Log(axiom.NewInfoLog("test finished"))
	})
}
```

**Expected result**

```text
[info] starting test
[debug] processing batch 1
[info] test finished
```

---

## Configuration

Choose the constructor by level and by whether the message contains format verbs.

### Writing logs

Use a plain-text constructor for literal messages and an `f` constructor for `fmt.Sprintf` formatting.

```go
cfg.Log(axiom.NewInfoLog("progress: 100%"))
cfg.Log(axiom.NewInfoLogf("user: %s", "user-123"))
cfg.Log(axiom.NewDebugLogf("processed %d of %d items", 3, 10))
```

Plain-text constructors preserve `%` as written. In format strings, use `%%` for a literal percent sign.

```go
cfg.Log(axiom.NewInfoLogf("progress: %d%%", 100))
```

### Log levels

| Level             | Plain text            | Formatted text                    |
|-------------------|-----------------------|-----------------------------------|
| `LogLevelDebug`   | `NewDebugLog(text)`   | `NewDebugLogf(format, args...)`   |
| `LogLevelInfo`    | `NewInfoLog(text)`    | `NewInfoLogf(format, args...)`    |
| `LogLevelWarning` | `NewWarningLog(text)` | `NewWarningLogf(format, args...)` |
| `LogLevelError`   | `NewErrorLog(text)`   | `NewErrorLogf(format, args...)`   |
| `LogLevelFatal`   | `NewFatalLog(text)`   | `NewFatalLogf(format, args...)`   |

The level classifies the message. Logging alone does not fail, skip, or stop a test, including at `Fatal` level.

### Log options

Use `NewLog` with options when composing a message or choosing the level dynamically.

```go
level := axiom.LogLevelInfo

cfg.Log(axiom.NewLog(
	axiom.WithLogLevel(level),
	axiom.WithLogTextf("user: %s", "user-123"),
))
```

`WithLogText(text)` sets literal text. `WithLogTextf(format, args...)` formats it with `fmt.Sprintf`.
Options apply in order. The last text option wins. `NewLog()` without options returns empty text and an empty level.

---

## Lifecycle

1. `cfg.Log` emits an [`EventTypeLog` event](../events) with the level as `Name` and the text as `Message`.
2. [Runtime](../runtime) passes the full `Log` to the registered log sinks in order,
   runner sinks first, then case sinks.

Event sinks still receive the event when no log sink is registered.

---

## Output and filtering

Each sink controls its own output and filtering. Register one with `WithRuntimeLogSink` or use
[the testlogger plugin](../../plugins/testlogger) to forward messages to `log/slog`. See [Runtime](../runtime)
for registering sinks on runners, cases and plugins.
