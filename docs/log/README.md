# 📘 Log

A `Log` carries a message (`Text`), its level (`Level`) and optional typed values.
Use a sink to print, filter or forward messages.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Typed values](#typed-values)
- [Output and filtering](#output-and-filtering)

---

## Overview

- **Default** — Axiom neither prints messages nor filters them by level.
- **Runner** — register `WithRuntimeLogSink` in `WithRunnerRuntime` for all cases.
- **Case** — add sinks in `WithCaseRuntime` for one scenario.
- **Config** — `cfg.Log(entry)` sends the message to the current attempt's sinks.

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

Inside a test attempt, use `cfg.Log` with a plain-text constructor for literal messages or an `f` constructor
for `fmt.Sprintf` formatting.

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

| Level             | Plain text                        | Formatted text                    |
|-------------------|-----------------------------------|-----------------------------------|
| `LogLevelDebug`   | `NewDebugLog(text, options...)`   | `NewDebugLogf(format, args...)`   |
| `LogLevelInfo`    | `NewInfoLog(text, options...)`    | `NewInfoLogf(format, args...)`    |
| `LogLevelWarning` | `NewWarningLog(text, options...)` | `NewWarningLogf(format, args...)` |
| `LogLevelError`   | `NewErrorLog(text, options...)`   | `NewErrorLogf(format, args...)`   |
| `LogLevelFatal`   | `NewFatalLog(text, options...)`   | `NewFatalLogf(format, args...)`   |

The level classifies the message. Logging alone does not fail, skip, or stop a test, including at `Fatal` level.

### Log options

`NewLog` applies options in order. The last setting for each field or key wins. A `nil` option panics when applied.

| Option                          | Default | Behavior                                          |
|---------------------------------|---------|---------------------------------------------------|
| `WithLogLevel(level)`           | `""`    | Set the level.                                    |
| `WithLogText(text)`             | `""`    | Set literal text.                                 |
| `WithLogTextf(format, args...)` | `""`    | Format the text with `fmt.Sprintf`.               |
| `WithLogValue(key, value)`      | Absent  | Set a [typed value](#typed-values) for log sinks. |

Plain-text constructors apply the same options first, then set their level and literal text.
For example, `NewWarningLog("timeout", WithLogLevel(LogLevelError))` still produces a warning.
Use `NewLog` when options should determine the level or text.

The `*Logf` constructors treat every argument after the format string as a formatting argument.
To combine formatting and options, use `NewLog` with `WithLogTextf` or pass the result of
`fmt.Sprintf` to a plain-text constructor.

```go
level := axiom.LogLevelInfo
requestID := axiom.NewLogKey[string]("example/http.request_id")

cfg.Log(axiom.NewLog(
	axiom.WithLogLevel(level),
	axiom.WithLogTextf("user: %s", "user-123"),
	requestID.Value("abc-123"),
))
```

---

## Lifecycle

```text
cfg.Log(entry) → event sinks → log sinks
```

| Receiver                 | What it receives                                                                                   |
|--------------------------|----------------------------------------------------------------------------------------------------|
| [Event sinks](../events) | `EventTypeLog` with `Name` from `entry.Level`, `Message` from `entry.Text` and empty `Attributes`. |
| Log sinks                | A copy of the full `Log`, including the text, level and typed values.                              |

[Runtime](../runtime) calls each group in registration order, runner sinks before case sinks.
Event sinks run even when no log sink is registered. If a sink panics, the panic propagates
to the caller and the remaining sinks for this message are skipped.

---

## Typed values

Use a `LogKey[T]` to pass a value to a sink without formatting it into the message.
This sink prints the request ID and elapsed time only when the publisher supplies both.

```go
package example_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
)

var (
	duration  = axiom.NewLogKey[time.Duration]("example/http.duration")
	requestID = axiom.NewLogKey[string]("example/http.request_id")
)

func printResponse(entry axiom.Log) {
	id, hasID := requestID.TryGet(entry)
	elapsed, hasDuration := duration.TryGet(entry)
	if hasID && hasDuration {
		fmt.Println(entry.Text, id, elapsed)
	}
}

func TestLogValues(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerRuntime(axiom.WithRuntimeLogSink(printResponse)),
	)

	c := axiom.NewCase(axiom.WithCaseName("create user"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Log(axiom.NewInfoLog(
			"Response",
			requestID.Value("abc-123"),
			duration.Value(150*time.Millisecond),
		))
	})
}
```

**Expected result**

```text
Response abc-123 150ms
```

| Key method          | Free function              | Result                      |
|---------------------|----------------------------|-----------------------------|
| `key.Value(value)`  | `WithLogValue(key, value)` | Option for one message      |
| `key.TryGet(entry)` | `GetLogValue(entry, key)`  | Value and presence flag     |
| `key.Get(entry)`    | `MustLogValue(entry, key)` | Value, or panic when absent |

- **Identity** — keys match by name and Go type. Use a package-qualified name to avoid collisions.
  `NewLogKey` panics on an empty name. Reading or writing with a zero-value key panics.
- **Presence** — `TryGet` returns the zero value and `false` for a missing key.
  For a stored zero value or `nil`, it returns the stored value and `true`.
- **Ownership** — sinks can retain a message. Setting a key on one copy leaves the other copies unchanged.
  Maps, slices and pointers still share their underlying data. Synchronize access across goroutines.
- **Comparison** — `Log` contains a map, so it cannot be compared with `==` or used as a map key.
  Compare individual fields and read typed values by key.
- **JSON** — `json.Marshal(entry)` includes only `Text` and `Level`. A sink can explicitly export selected values.

---

## Output and filtering

Each sink controls its own output and filtering. Register one with `WithRuntimeLogSink` or use
[the testlogger plugin](../../plugins/testlogger) to forward messages to `log/slog`. See [Runtime](../runtime)
for registering sinks on runners, cases and plugins.
