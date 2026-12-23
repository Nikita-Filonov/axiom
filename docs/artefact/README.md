# 📘 Artefacts

An `Artefact` carries named test output, such as a response body, screenshot or database dump.
Use a sink to save the bytes or attach them to a report.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)

---

## Overview

- **Default** — Axiom keeps no files or attachments on disk.
- **Runner** — register `WithRuntimeArtefactSink` in `WithRunnerRuntime` for all cases.
- **Case** — add sinks in `WithCaseRuntime` for one scenario.
- **Config** — `cfg.Artefact(a)` sends the output to the current attempt's sinks.

---

## Example

The test emits a JSON payload inside a step and a text note after it. The sink prints each name,
type and size in bytes.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

func TestArtefactExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerRuntime(
			axiom.WithRuntimeArtefactSink(func(a axiom.Artefact) {
				fmt.Println("artefact:", a.Name, "type:", a.Type, "size:", len(a.Data))
			}),
		),
	)

	c := axiom.NewCase(
		axiom.WithCaseName("artefact demo"),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Step("generate data", func() {
			payload := map[string]any{
				"id":   1,
				"name": "demo",
			}

			a, err := axiom.NewJSONArtefact("payload", payload)
			if err != nil {
				cfg.T().Fatal(err)
			}

			cfg.Artefact(a)
		})

		cfg.Artefact(
			axiom.NewTextArtefact("note", "test finished successfully"),
		)
	})
}
```

**Expected result**

```text
artefact: payload type: json size: 31
artefact: note type: text size: 26
```

---

## Configuration

| Constructor                    | Type    | Data                                                      |
|--------------------------------|---------|-----------------------------------------------------------|
| `NewTextArtefact(name, text)`  | `text`  | The bytes of the string.                                  |
| `NewJSONArtefact(name, value)` | `json`  | Indented JSON. Handle the encoding error before emitting. |
| `NewBytesArtefact(name, data)` | `bytes` | The supplied byte slice.                                  |

For a custom type, use `NewArtefact` with `WithArtefactName`, `WithArtefactType` and `WithArtefactData`.

---

## Lifecycle

1. `cfg.Artefact` emits an [`EventTypeArtefact` event](../events) with the artefact type as `Name` and its name as `Message`.
2. [Runtime](../runtime) passes the full `Artefact` to the registered artefact sinks in order,
   runner sinks first, then case sinks.

Event sinks still receive the event when no artefact sink is registered.

`NewBytesArtefact` keeps the supplied slice. Copy it first if the producer will reuse the buffer
and a sink will retain the bytes.
