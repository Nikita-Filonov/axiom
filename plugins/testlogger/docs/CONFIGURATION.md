# 📘 Logger Configuration

Choose where test logs go and which operations and artefacts to include.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Logger selection](#logger-selection)
- [Shared logger](#shared-logger)
- [Per-attempt logger](#per-attempt-logger)
- [Log attributes](#log-attributes)
- [Steps and artefacts](#steps-and-artefacts)
- [Log levels and context](#log-levels-and-context)

---

## Logger selection

`testlogger.Plugin()` uses a text handler on standard output at Debug and above.
Pass `testlogger.WithLogger(slog.Default())` to use Go's default logger instead.

The last of `WithLogger` and `WithLoggerFactory` wins within one `Plugin` call.
If a custom option sets both fields, `LoggerFactory` takes precedence.
A nil option or a final configuration with neither a logger nor a factory makes `Plugin` panic.

If the runner already has `testlogger`, adding it to a case [installs both](LIFECYCLE.md#registration).

---

## Shared logger

Use `WithLogger` when all cases write to the same destination. To write JSON to standard error,
import `log/slog` and `os` and replace the runner in the [basic example](../README.md#example).

```go
output := slog.NewJSONHandler(os.Stderr, nil)
logger := slog.New(output).With("service", "payments")
plugin := testlogger.Plugin(testlogger.WithLogger(logger))
runner := axiom.NewRunner(axiom.WithRunnerPlugins(plugin))
```

**Expected result**

The JSON handler defaults to Info. It filters out `preparing request` and writes one record to standard
error. The timestamp varies.

```json
{"time":"2026-01-01T12:00:00Z","level":"INFO","msg":"starting test","service":"payments"}
```

---

## Per-attempt logger

Use `WithLoggerFactory` to send logs to the current Go subtest and attach its attempt number.
Save this example as `output_test.go` and run `go test -v -count=1 output_test.go`.

```go
package example_test

import (
	"log/slog"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testlogger"
)

func attemptLogger(cfg *axiom.Config) *slog.Logger {
	output := slog.NewTextHandler(cfg.T().Output(), nil)
	return slog.New(output).With("attempt", cfg.Attempt.Number)
}

func TestOutput(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	plugin := testlogger.Plugin(testlogger.WithLoggerFactory(attemptLogger))
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(plugin))

	c := axiom.NewCase(axiom.WithCaseName("create user"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Log(axiom.NewInfoLog("user created"))
	})
}
```

**Expected result**

The subtest prints a timestamp followed by `level=INFO msg="user created" attempt=1`.
On a retry, [first use](LIFECYCLE.md#first-use) creates a logger for the new subtest.

> **Do not log through the same plugin inside its factory.** The nested call would wait for the
> factory to return.

---

## Log attributes

Pass `WithLogAttributes` to `axiom.NewLog` or a plain-text constructor such as `axiom.NewInfoLog`.
The `*Logf` constructors accept formatting arguments only.
Use `WithLogAttributeMapper` on the plugin when a library supplies an [Axiom log key](../../../docs/log#typed-values).
The library can publish its value without importing `testlogger` or `log/slog`.

This example adds the HTTP status directly and maps a request ID only when present.
Save it as `attributes_test.go` and run `go test -v -count=1 attributes_test.go`.

```go
package example_test

import (
	"log/slog"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testlogger"
)

var requestID = axiom.NewLogKey[string]("example/http.request_id")

func requestAttributes(entry axiom.Log) []slog.Attr {
	id, ok := requestID.TryGet(entry)
	if !ok {
		return nil
	}
	return []slog.Attr{slog.String("request_id", id)}
}

func TestLogAttributes(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	plugin := testlogger.Plugin(testlogger.WithLogAttributeMapper(requestAttributes))
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(plugin))
	c := axiom.NewCase(axiom.WithCaseName("create user"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Log(axiom.NewInfoLog("starting"))
		cfg.Log(axiom.NewInfoLog(
			"response",
			requestID.Value("abc-123"),
			testlogger.WithLogAttributes(slog.Int("status", 201)),
		))
	})
}
```

**Expected result**

The default logger writes two lines. Timestamps are omitted below.

```text
level=INFO msg=starting
level=INFO msg=response status=201 request_id=abc-123
```

- **Order** — each `WithLogAttributes` call appends fields in call order. Mapper results follow in
  registration order. The plugin preserves duplicate names and leaves formatting to the handler.
- **Scope** — every `testlogger` installation receives the message's direct fields. Each installation
  runs only its own mappers. The automatic log event has no attributes.
- **Empty values** — an empty attribute list or a mapper returning `nil` adds nothing.
  `Plugin` rejects `WithLogAttributeMapper(nil)` with a panic.
- **Ownership** — `WithLogAttributes` copies the attribute slice when called. Values inside attributes
  can still share maps, slices and pointers. `Plugin` copies the configured mapper list once.
  Keep shared data safe for concurrent reads.

See [message delivery](LIFECYCLE.md#message-delivery) for filtering, concurrent calls and panics.

---

## Steps and artefacts

In the [basic example](../README.md#example), replace the runner and the test body with the
fragments below.

```go
plugin := testlogger.Plugin(
	testlogger.WithStepLogs(),
	testlogger.WithArtefactLogs(),
)
runner := axiom.NewRunner(axiom.WithRunnerPlugins(plugin))
```

Inside `RunCase`, record a status as a text artefact.

```go
cfg.Step("Read status", func() {
	cfg.Artefact(axiom.NewTextArtefact("status", "ready"))
})
```

**Expected result**

The default logger writes two lines. Timestamps are omitted below.

```text
level=INFO msg="Read status" operation=step
level=DEBUG msg=ready artefact=status type=text bytes=5
```

Use `WithSetupLogs()` and `WithTeardownLogs()` independently to include setup and teardown names.
See [operation order](LIFECYCLE.md#operation-order) for when these records appear.

Each artefact record includes `artefact` (name), `type` and `bytes` (original size).
The message contains the full text or JSON payload and stays empty for binary and unknown types.
The handler must accept Debug to see these records.

> Redact sensitive data before calling `cfg.Artefact`. Filtering the log leaves the original
> [artefact](../../../docs/artefact) available to other plugins.

---

## Log levels and context

Use `testlogger.MapLevel` to apply the same mapping in your own code.

| Axiom level      | `slog` level |
|------------------|--------------|
| Debug            | Debug        |
| Info             | Info         |
| Warning          | Warn         |
| Error, Fatal     | Error        |
| Empty or unknown | Info         |

A `Fatal` log maps to `slog.LevelError`. Logging it neither stops nor fails the test.

Each record uses the current `cfg.Context.Raw`, including during cleanup after cancellation.
Ordinary `cfg.Log` messages have no automatic test or step attributes.
