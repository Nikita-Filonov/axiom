# 📘 Log

`Log` carries a message (`Text`) and its level (`Level`). Emit it with `cfg.Log(...)` to send it to runtime sinks.

## 📑 Table of Contents

- [Writing logs](#writing-logs)
- [Log levels](#log-levels)
- [Log options](#log-options)
- [Output and filtering](#output-and-filtering)
- [Example](#example)

## Writing logs

Use a plain-text constructor for literal messages and an `f` constructor for `fmt.Sprintf` formatting:

```go
cfg.Log(axiom.NewInfoLog("progress: 100%"))
cfg.Log(axiom.NewInfoLogf("user: %s", "user-123"))
cfg.Log(axiom.NewDebugLogf("processed %d of %d items", 3, 10))
```

Plain-text constructors preserve `%` as written. In format strings, use `%%` for a literal percent sign:

```go
cfg.Log(axiom.NewInfoLogf("progress: %d%%", 100))
```

## Log levels

| Level             | Plain text            | Formatted text                    |
|-------------------|-----------------------|-----------------------------------|
| `LogLevelDebug`   | `NewDebugLog(text)`   | `NewDebugLogf(format, args...)`   |
| `LogLevelInfo`    | `NewInfoLog(text)`    | `NewInfoLogf(format, args...)`    |
| `LogLevelWarning` | `NewWarningLog(text)` | `NewWarningLogf(format, args...)` |
| `LogLevelError`   | `NewErrorLog(text)`   | `NewErrorLogf(format, args...)`   |
| `LogLevelFatal`   | `NewFatalLog(text)`   | `NewFatalLogf(format, args...)`   |

The level classifies the message. Logging alone does not fail, skip, or stop a test, including at `Fatal` level.

## Log options

Use `NewLog` with options when composing a message or choosing the level dynamically:

```go
level := axiom.LogLevelInfo

cfg.Log(axiom.NewLog(
	axiom.WithLogLevel(level),
	axiom.WithLogTextf("user: %s", "user-123"),
))
```

`WithLogText(text)` sets literal text; `WithLogTextf(format, args...)` formats it with `fmt.Sprintf`.
Options apply in order: the last text option wins. `NewLog()` without options returns empty text and an empty level.

## Output and filtering

`cfg.Log(log)` first emits an `EventTypeLog` event, then calls log sinks in registration order.
The event's `Name` is the level string and its `Message` is the log text. Events are emitted even without log sinks.

Axiom does not filter logs by level or print them automatically. Register a sink with `WithRuntimeLogSink`, or use
[the testlogger plugin](../../plugins/testlogger) to forward messages to `log/slog`. Each sink controls its own
output and filtering. See [Runtime](../runtime) for registering sinks on runners, cases, and plugins.

## Example

This test sends logs to a console sink:

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

func TestLogExample(t *testing.T) {
	runner := axiom.NewRunner(
		axiom.WithRunnerRuntime(
			axiom.WithRuntimeLogSink(func(log axiom.Log) {
				fmt.Printf("[%s] %s\n", log.Level, log.Text)
			}),
		),
	)
	c := axiom.NewCase(axiom.WithCaseName("logging demo"))

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Log(axiom.NewInfoLog("starting test"))

		cfg.Step("process batch", func() {
			cfg.Log(axiom.NewDebugLogf("processing batch %d", 1))
		})

		cfg.Log(axiom.NewInfoLog("test finished"))
	})
}
```

Log output:

```text
[info] starting test
[debug] processing batch 1
[info] test finished
```
