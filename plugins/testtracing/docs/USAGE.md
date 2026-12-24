# 📘 Tracing Usage

Choose whether to keep events for inspection, print trees as attempts finish or do both.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Choosing a destination](#choosing-a-destination)
- [In-memory queries](#in-memory-queries)
- [Combining options](#combining-options)

---

## Choosing a destination

| Options                              | Retained after completion | Automatic output           |
|--------------------------------------|---------------------------|----------------------------|
| `WithTrace(trace)`                   | Full history              | None                       |
| `WithPrettyPrint(w)`                 | None                      | One text block per attempt |
| `WithOutputDir(dir)`                 | None                      | One JSON file per attempt  |
| `WithTrace(trace)` and either output | Full history              | Selected formats           |

`Plugin()` installs no callbacks until you select a destination. `WithFailureOnly()` and
`WithErrorHandler(fn)` customize automatic output. They do not enable it by themselves.

---

## In-memory queries

Create a collector before running the case. Use this runner in the [registration example](../README.md#example).

```go
trace := testtracing.NewTrace()
runner := axiom.NewRunner(
	axiom.WithRunnerPlugins(
		testtracing.Plugin(testtracing.WithTrace(trace)),
	),
)
```

After `RunCase` returns for a sequential test, read the raw events or inspect the tree.

```go
// Raw events include both step.start and step.finish.
for _, record := range trace.Snapshot() {
	for _, event := range record.Events {
		fmt.Println(event.Type)
	}
}

// One tree represents one attempt, including all nested steps.
for _, tree := range trace.Trees() {
	fmt.Println(tree.Name, tree.Attempt, tree.Status)
}
```

**Expected result**

```text
case.start
step.start
step.start
log
step.finish
artefact
step.finish
case.finish
User registration 1 passed
```

Both queries preserve first-event order. Snapshots copy the case, metadata, outcome and event slice.
Mutable payloads inside event attributes remain shared. Trees are independent and built on demand.
For parallel tests, [wait for the parent to finish](LIFECYCLE.md#attempts-and-concurrency).

---

## Combining options

Keep every attempt in memory and print only failures. Pass `plugin` to `axiom.WithRunnerPlugins`.

```go
trace := testtracing.NewTrace()
plugin := testtracing.Plugin(
	testtracing.WithTrace(trace),
	testtracing.WithPrettyPrint(os.Stdout),
	testtracing.WithFailureOnly(),
)
```

If the first attempt fails and the retry passes, the terminal shows the failed attempt.
`trace.Trees()` and [manual exports](OUTPUT.md#manual-export) include both attempts.
