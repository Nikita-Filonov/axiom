# 📘 Execution Trees

Each `Tree` represents one attempt. Its `Children` contain operations and individual facts in event order.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Nested operations](#nested-operations)
- [Repeated names](#repeated-names)
- [Panics and failures](#panics-and-failures)
- [Incomplete operations](#incomplete-operations)

---

## Nested operations

Run these snippets inside the [example case](../README.md#example) with `WithPrettyPrint(os.Stdout)`.
The excerpts show the children of the attempt. Durations vary by run.

```go
cfg.Step("Create user", func() {
	cfg.Setup("Prepare request", func() {
		cfg.Log(axiom.NewInfoLog("Payload ready"))
	})
	cfg.Step("Send request", func() {
		cfg.Event(axiom.NewEvent("http.response", axiom.WithEventMessage("201 Created")))
	})
	cfg.Artefact(axiom.NewTextArtefact("Response", "Created"))
})
```

**Expected result**

```text
└── step Create user  (88µs)
    ├── setup Prepare request  (12µs)
    │   └── log info — Payload ready
    ├── step Send request  (24µs)
    │   └── http.response — 201 Created
    └── artefact text — Response
```

- **Operations** — steps, setup, teardown, fixture setup and fixture cleanup open nodes.
  Matching start and finish events produce one `Node` with a duration.
- **Facts** — logs, assertions, artefacts and custom events belong to the current operation.
  `Node.Kind` preserves the event type, even for custom types ending in `.start` or `.finish`.

---

## Repeated names

A finish closes the nearest open operation with the same kind and name.

```go
cfg.Step("Retry", func() {
	cfg.Step("Retry", func() {})
	cfg.Log(axiom.NewInfoLog("Back in the outer step"))
})
```

**Expected result**

```text
└── step Retry  (15µs)
    ├── step Retry  (3µs)
    └── log info — Back in the outer step
```

> **Run nested operations synchronously.** Steps that overlap on the same config can look
> like nested calls. [Parallel cases](LIFECYCLE.md#attempts-and-concurrency) have independent trees.

---

## Panics and failures

This example intentionally fails. Axiom records a step panic before the step finishes.

```go
cfg.Step("Send request", func() {
	panic("connection reset")
})
```

**Expected result**

```text
└── step Send request  (42µs)
    └── step.panic Send request — connection reset
```

| Event                                  | Position in the tree                                     |
|----------------------------------------|----------------------------------------------------------|
| Step, setup or teardown panic          | Inside the operation until its finish.                   |
| Case panic                             | At the root of the attempt.                              |
| Fixture setup failure or cleanup panic | Inside the matching operation, which closes immediately. |
| Fixture lookup failure without a start | A standalone fact under the current parent.              |

---

## Incomplete operations

Use a [shared trace](USAGE.md#in-memory-queries) and a single case. Inspect it while a step is open.

```go
cfg.Step("Send request", func() {
	node := trace.Trees()[0].Children[0]
	fmt.Println(node.Kind, node.Incomplete)
})
```

**Expected result**

```text
step true
```

The first snapshot stays unchanged. A later call to `trace.Trees()` sees the finish and returns
`Incomplete == false`. If the finish never arrives, the printed node keeps its `(incomplete)` marker.
An unmatched finish remains visible as a fact.
