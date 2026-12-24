# 📘 Trace Output

Print a completed attempt, write one JSON file per attempt or export all recorded trees together.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [In-memory queries](#in-memory-queries)
- [Manual export](#manual-export)
- [Automatic output](#automatic-output)
- [JSON format](#json-format)

---

## In-memory queries

Register [`WithTrace(trace)`](USAGE.md#in-memory-queries) to keep the events available for manual export.
`trace.Snapshot()` returns raw records. `trace.Trees()` builds their [execution trees](TREES.md).

---

## Manual export

Pass an `io.Writer` and check the returned error. The caller owns the writer.
After the run, export both formats and decode the JSON array.

```go
var text, data bytes.Buffer
if err := trace.WriteText(&text); err != nil {
	t.Fatal(err)
}
if err := trace.WriteJSON(&data); err != nil {
	t.Fatal(err)
}

var trees []testtracing.Tree
if err := json.Unmarshal(data.Bytes(), &trees); err != nil {
	t.Fatal(err)
}
```

An empty trace writes no text and the JSON array `[]`. An unfinished attempt prints as `PENDING`.
The [runnable example](../example_test.go) shows the complete test.

---

## Automatic output

Pass this plugin to `axiom.WithRunnerPlugins` to print and save only failed attempts.

```go
plugin := testtracing.Plugin(
	testtracing.WithPrettyPrint(os.Stdout),
	testtracing.WithOutputDir("test-trees"),
	testtracing.WithFailureOnly(),
)
```

**Expected result**

A failed attempt prints one block and creates a matching JSON file. For example, a failed step
in the [registration case](../README.md#example) can look like this.

```text
FAILED  AUTH-1  User registration  ·  attempt #1  ·  210µs
└── step Send request  (42µs)
    └── step.panic Send request — connection reset
```

- **Files** — paths resolve when `Plugin` is called. The first eligible attempt creates the directory.
  Each file contains one tree and uses `run-<escaped-run-id>-attempt-<number>.json`.
- **Terminal** — one block per completed attempt. Line breaks in names and messages are escaped.
  Use `go test -v` to see output from passing tests.
- **Filtering** — `WithFailureOnly()` uses the terminal attempt status. A failure followed by a successful
  retry prints the failed attempt. Add `WithTrace` to keep both attempts.
- **Errors** — write errors go to `WithErrorHandler` or the standard logger. A failed print still
  allows the JSON file to be written. Use manual export if a write error should fail CI.

---

## JSON format

`WriteJSON` emits an array. Each automatic file contains a single object like this one.

```json
{
  "run_id": "r1",
  "case_id": "AUTH-1",
  "name": "User registration",
  "attempt": 1,
  "test_name": "TestRegistration/User_registration",
  "status": "passed",
  "duration_ns": 123000,
  "children": [
    {
      "kind": "step",
      "name": "Send request",
      "duration_ns": 24000,
      "children": [
        {"kind": "log", "name": "info", "message": "POST /users"}
      ]
    }
  ]
}
```

- `kind` identifies an operation or the original type of a single fact. Child order follows the event stream.
- `duration_ns` uses nanoseconds. Operation durations use paired event timestamps. Missing, invalid or
  reversed timestamps leave the duration at zero. Zero durations are omitted.
- `incomplete: true` marks a missing end event. Pending trees omit the final status and native test name.
- A tree includes event names and messages. Raw Go attributes and artefact contents stay outside the export.
