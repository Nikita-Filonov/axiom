# 📘 OpenTelemetry Plugin (`testotel`)

`testotel` records Axiom attempts as OpenTelemetry spans using your tracer provider.
Use [testtracing](../testtracing) to inspect raw Axiom events in memory.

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

- **Default** — the plugin uses the global OpenTelemetry tracer provider.
- **Runner** — register `Plugin()` with `WithRunnerPlugins` to trace every selected attempt.
- **Case** — use `WithCasePlugins` to trace one case.
- **Config** — pass `testotel.Context(cfg)` to instrumented clients to create child spans.

> **Your application owns the provider.** Configure a recording provider before creating the plugin.
> The default global provider may produce no exported spans.

---

## Installation

Axiom and the plugin are versioned independently. Run this command from your Go module.

```sh
go get github.com/Nikita-Filonov/axiom@v1.26.0 github.com/Nikita-Filonov/axiom/plugins/testotel@v0.10.0
```

---

## Example

The example also imports the OpenTelemetry SDK and its in-memory span recorder.

```sh
go get go.opentelemetry.io/otel/sdk/trace/tracetest@v1.44.0
```

The test records spans in memory without a collector. Save it as `otel_test.go` and run
`go test -v -count=1 otel_test.go`. See also the [runnable example](example_test.go).

```go
package example_test

import (
	"context"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testotel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestTracedCase(t *testing.T) {

	// -------------------------------------------------------------------------
	// Local tracer provider
	// -------------------------------------------------------------------------

	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))

	// The test owns the provider and shuts it down after all subtests finish.
	t.Cleanup(func() {
		if err := provider.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			testotel.Plugin(testotel.WithTracerProvider(provider)),
		),
	)

	c := axiom.NewCase(axiom.WithCaseName("request works"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		// Pass the attempt context to instrumented clients. This child span
		// stands in for a span created by an HTTP or database client.
		ctx := testotel.Context(cfg)
		_, child := provider.Tracer("application").Start(ctx, "request")
		child.End()

		// Axiom step transitions appear as events on the attempt span.
		cfg.Step("check response", func() {})
	})

	// -------------------------------------------------------------------------
	// Completed spans
	// -------------------------------------------------------------------------

	// This sequential case has already run its cleanups.
	spans := recorder.Ended()
	if len(spans) != 2 {
		t.Fatalf("got %d completed spans, want 2", len(spans))
	}

	for _, span := range spans {
		t.Log(span.Name())
	}
}
```

**Expected result**

The test logs `request` first and `axiom.test` second. The recorder shows the child span
and the two step events on the test span.

```text
axiom.test  [passed]
├── request  (child span)
├── step.start   check response
└── step.finish  check response
```

---

## Configuration

The plugin is a separate Go module. Axiom core has no OpenTelemetry dependency.

### Configuration and lifetime

| Registration                                             | Tracer provider                                     |
|----------------------------------------------------------|-----------------------------------------------------|
| `testotel.Plugin()`                                      | The global provider configured by your application. |
| `testotel.Plugin(testotel.WithTracerProvider(provider))` | The provider passed to this plugin.                 |

A nil option or provider panics. The first installation on a config selects the tracer.
Later installations create no extra span.

For an external collector, replace the in-memory recorder with a processor and an OTLP exporter.
Your application configures the SDK, exporter and destination. Flush and shut down the provider
after all tests finish, usually in `TestMain`.

### Trace context

Pass `testotel.Context(cfg)` explicitly to the client. The plugin leaves `cfg.Context.Raw`,
`DB`, `MQ` and `RPC` unchanged.

---

## Lifecycle

The plugin starts one `axiom.test` span per attempt and ends it during native cleanup.
Retries share an execution ID. Each span has its own attempt number and result.

### What the plugin exports

- Case identity, Go test name and attempt status as span attributes.
- Step, setup, teardown and fixture lifecycle events with their names.
- A `skipped` span for a policy skip. Filter exclusions produce no span.

Keep secrets out of exported names and IDs. Messages, logs, assertion text, artefact content
and skip reasons stay out of the trace.

Use [teststats](../teststats) to classify a run across retries. The trace records each attempt separately.

---

## Documentation

- [Trace context](docs/TRACE-CONTEXT.md) — child spans, context fallback and propagation across services.
- [Lifecycle](docs/LIFECYCLE.md) — attempt identity, span events, exported attributes and final status.
