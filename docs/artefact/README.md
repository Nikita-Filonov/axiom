# 📘 Artefacts

An `Artefact` carries named test output, such as a response body, screenshot or database dump.
Use a sink to save the bytes or attach them to a report.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Typed values](#typed-values)

---

## Overview

- **Default** — Axiom keeps no files or attachments on disk.
- **Runner** — register `WithRuntimeArtefactSink` in `WithRunnerRuntime` for all cases.
- **Case** — add sinks in `WithCaseRuntime` for one scenario.
- **Config** — `cfg.Artefact(a)` sends the output to the current attempt's sinks.

> **`NewBytesArtefact` keeps the supplied slice.** Copy the bytes first if you plan to reuse the buffer
> and a sink may retain the artefact.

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

| Constructor                                | Type    | Data                                                      |
|--------------------------------------------|---------|-----------------------------------------------------------|
| `NewTextArtefact(name, text, options...)`  | `text`  | The bytes of the string.                                  |
| `NewJSONArtefact(name, value, options...)` | `json`  | Indented JSON. Handle the encoding error before emitting. |
| `NewBytesArtefact(name, data, options...)` | `bytes` | The supplied byte slice.                                  |

These constructors apply options first, then set their name, type and data.
For example, `NewTextArtefact("note", "hello", WithArtefactType(ArtefactTypeJSON))` still produces
a text artefact. Typed values are preserved.

`NewJSONArtefact` encodes the payload before applying options. If encoding fails, it returns the
zero `Artefact` and the error without running any options. A `nil` input encodes as `null`.

For a custom type, use `NewArtefact`. It applies options in order. The last setting for each field or key wins.
A `nil` option panics when applied.

| Option                          | Default | Behavior                                               |
|---------------------------------|---------|--------------------------------------------------------|
| `WithArtefactName(name)`        | `""`    | Set the name shown in reports.                         |
| `WithArtefactType(kind)`        | `""`    | Identify the data format.                              |
| `WithArtefactData(data)`        | `nil`   | Keep the supplied byte slice without copying it.       |
| `WithArtefactValue(key, value)` | Absent  | Set a [typed value](#typed-values) for artefact sinks. |

---

## Lifecycle

```text
cfg.Artefact(a) → event sinks → artefact sinks
```

| Receiver                 | What it receives                                                                               |
|--------------------------|------------------------------------------------------------------------------------------------|
| [Event sinks](../events) | `EventTypeArtefact` with `Name` from `a.Type`, `Message` from `a.Name` and empty `Attributes`. |
| Artefact sinks           | A copy of the full `Artefact`, including the data and typed values.                            |

[Runtime](../runtime) calls each group in registration order, runner sinks before case sinks.
Event sinks run even when no artefact sink is registered. If a sink panics, the panic propagates
to the caller and the remaining sinks for this artefact are skipped.

---

## Typed values

Use an `ArtefactKey[T]` to pass information about one attachment to its sinks. This sink reads the
media type without inspecting the file name or data.

```go
package example_test

import (
	"fmt"

	"github.com/Nikita-Filonov/axiom"
)

func Example_artefactContentType() {
	contentType := axiom.NewArtefactKey[string]("example/reports.content_type")
	cfg := &axiom.Config{}
	cfg.Runtime.EmitArtefactSink(func(a axiom.Artefact) {
		if value, ok := contentType.TryGet(a); ok {
			fmt.Println(a.Name, value)
		}
	})

	cfg.Artefact(axiom.NewBytesArtefact("report", []byte("id\n1"), contentType.Value("text/csv")))
	// Output: report text/csv
}
```

| Key method         | Free function                   | Result                      |
|--------------------|---------------------------------|-----------------------------|
| `key.Value(value)` | `WithArtefactValue(key, value)` | Option for one artefact     |
| `key.TryGet(a)`    | `GetArtefactValue(a, key)`      | Value and presence flag     |
| `key.Get(a)`       | `MustArtefactValue(a, key)`     | Value, or panic when absent |

- **Identity** — keys match by name and Go type. Use a package-qualified name to avoid collisions.
  `NewArtefactKey` panics on an empty name. Reading or writing with a zero-value key panics.
- **Presence** — `TryGet` returns the zero value and `false` for a missing key.
  For a stored zero value or `nil`, it returns the stored value and `true`.
- **Ownership** — sinks can retain an artefact. Setting a key on one copy leaves the other copies unchanged.
  Maps, slices and pointers still share their underlying data. Synchronize access across goroutines.
- **JSON** — `json.Marshal(a)` omits typed values. A sink can explicitly export selected values.
