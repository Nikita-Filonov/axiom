# 📘 Logger Plugin (`testlogger`)

`testlogger` forwards [Axiom logs](../../docs/log) to Go's `log/slog`.
Use the default text handler or supply the logger your application already uses.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Installation](#installation)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)

---

## Overview

- **Default** — log to standard output in text format, including debug messages.
- **Runner** — register `testlogger.Plugin()` with `WithRunnerPlugins` for all cases.
- **Case** — use `WithCasePlugins` to enable logging for a single case.
- **Config** — `cfg.Log` sends each message to the logger with the current `cfg.Context.Raw`.

> **Register the plugin once per case.** Installing the same plugin on both the runner and the case
> sends each message to the logger twice.

---

## Installation

Axiom and the plugin are versioned independently. Run this command from your Go module.

```sh
go get github.com/Nikita-Filonov/axiom@v1.25.0 github.com/Nikita-Filonov/axiom/plugins/testlogger@v0.39.0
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

`Plugin` takes a `WithLogger` option. The handler controls the destination, format, filtering and attributes.

### Usage

- Call `testlogger.Plugin()` for the default text logger.
- Pass `testlogger.WithLogger(slog.Default())` to use the process default logger.
- Options run once, in order, when `Plugin` is called. The last logger wins.
- A nil option or a nil final logger causes a panic.

### Custom logger

With `log/slog` and `os` imported, write JSON to standard error and keep only messages at Info level or above.

```go
logger := slog.New(
	slog.NewJSONHandler(
		os.Stderr,
		&slog.HandlerOptions{Level: slog.LevelInfo},
	),
).With("service", "payments")

runner := axiom.NewRunner(
	axiom.WithRunnerPlugins(
		testlogger.Plugin(testlogger.WithLogger(logger)),
	),
)
```

For the example above, only `starting test` reaches this handler. Its JSON record includes `"service":"payments"`.

---

## Lifecycle

1. Each `cfg.Log` call forwards the message with the current [`cfg.Context.Raw`](../../docs/config)
   and the corresponding `slog` level.
2. Attempts share the logger. Its handler must support concurrent calls from parallel cases.
3. The caller owns the output. Flush custom handlers and close files after all attempts finish.

### Log levels and context

Use `testlogger.MapLevel` to apply the same mapping in your own code.

| Axiom level      | `slog` level |
|------------------|--------------|
| Debug            | Debug        |
| Info             | Info         |
| Warning          | Warn         |
| Error, Fatal     | Error        |
| Empty or unknown | Info         |

A `Fatal` log maps to `slog.LevelError`. Logging it neither stops nor fails the test.

Each record uses the current `cfg.Context.Raw`. Custom handlers can read its values, including during cleanup after
cancellation. Test and step attributes are not added automatically.

See the [runnable example](example_test.go) for a custom logger.
