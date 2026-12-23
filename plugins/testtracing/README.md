# 📘 Tracing Plugin (`testtracing`)

`testtracing` collects raw [runtime events](../../docs/events) in memory and groups them by attempt.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Installation](#installation)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)

---

## Overview

- **Default** — `NewTrace()` starts with no records.
- **Runner** — install `Plugin(trace)` with `WithRunnerPlugins` to collect events across cases.
- **Case** — use `WithCasePlugins` to trace one case.
- **Config** — the first event on a config opens a `TraceRecord` with its own case and metadata.

> Events stay in emission order. Use [teststats](../teststats) for calculated outcomes and retry statistics.

---

## Installation

Axiom and the plugin are versioned independently. Run this command from your Go module.

```sh
go get github.com/Nikita-Filonov/axiom@v1.24.0 github.com/Nikita-Filonov/axiom/plugins/testtracing@v0.24.0
```

---

## Example

The case runs one step and logs a message. Save the example as `tracing_test.go`
and run `go test -v -count=1 tracing_test.go`.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testtracing"
)

func TestTracingExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	trace := testtracing.NewTrace()
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(testtracing.Plugin(trace)),
	)

	c := axiom.NewCase(
		axiom.WithCaseName("tracing example"),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Step("do work", func() {})
		cfg.Log(axiom.NewInfoLog("done"))
	})

	// -------------------------------------------------------------------------
	// Recorded events
	// -------------------------------------------------------------------------

	for _, record := range trace.Snapshot() {
		// Case and metadata belong to the record, shared by all its events.
		fmt.Println(record.Case.Name)
		for _, event := range record.Events {
			fmt.Println(event.Type)
		}
	}
}
```

**Expected result**

The log follows the completed step in the same record.

```text
tracing example
case.start
step.start
step.finish
log
case.finish
```

---

## Configuration

Create the trace before execution. A nil `*Trace` or `*axiom.Config` panics.
A shared trace supports concurrent collection and snapshots.

### Repeated installation

| Registration                                | Result                                            |
|---------------------------------------------|---------------------------------------------------|
| Same trace on the runner and the case       | One event sink and one test wrapper per config.   |
| Two traces on one config                    | Both collectors receive the events independently. |
| Same trace on different configs             | Separate records for parallel cases and retries.  |
| Same trace reinstalled on a finished config | The closed sink stays closed.                     |

Earlier versions could record the same stream twice. Use separate traces when you need two copies.

---

## Lifecycle

The plugin subscribes to the config's runtime event sink. The test wrapper registers
`sink.Close` with `testing.T.Cleanup`. The sink ignores events after it closes.

### What the plugin does

- Copy `Case` and `Meta` into the record on its first event.
- Append each event as emitted, including repeated events from the test.
- Return copies from `trace.Snapshot()`. Use `Type`, `Name` and `Message` to filter, aggregate or export events.

The trace stores raw events without inferring a final status or counting attempts.
