# 📘 Trace Lifecycle

Each config records its own ordered stream of [Axiom events](../../../docs/events).

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Registration and cleanup](#registration-and-cleanup)
- [Tree construction](#tree-construction)
- [Attempts and concurrency](#attempts-and-concurrency)

---

## Registration and cleanup

Selecting a destination registers an event sink, a test wrapper and a terminal attempt sink.
Planning alone creates no record and writes no files.

```text
First event       Copy Case, Meta and the prepared Attempt
Subsequent events Append in emission order, preserving repeats
case.finish       Test execution ends
Native cleanup    Capture remaining events until the wrapper's cleanup closes the sink
Terminal attempt  Attach the outcome, publish outputs and release the attempt unless WithTrace retains it
```

| Registration                                 | Result                                                         |
|----------------------------------------------|----------------------------------------------------------------|
| Same trace on the runner and the case        | One set of callbacks. The first installation sets the outputs. |
| Two traces on one config                     | Both collectors receive the events independently.              |
| Same trace on different configs              | Separate records for parallel cases and retries.               |
| Same trace reinstalled after cleanup         | The closed recorder stays closed.                              |
| Same plugin without a trace, installed twice | One copy of each selected output.                              |
| Different plugins without a trace            | Each plugin publishes its own output.                          |

A manually constructed config without a native test can collect events. Its tree stays pending
until an attempt outcome arrives. An interrupted process can leave an attempt without automatic output.

---

## Tree construction

`trace.Trees()` builds [one tree per attempt](TREES.md) from the raw events. Automatic output builds
a tree only for eligible attempts. Events emitted by native cleanup after `case.finish` start at the root.
Runner and shared resource events go through the runner runtime, outside the config's event stream.

---

## Attempts and concurrency

| Scenario                     | Result                                                                  |
|------------------------------|-------------------------------------------------------------------------|
| Policy skip                  | A skipped tree with a `case.skip` fact and the reason.                  |
| Native skip                  | The final outcome supplies the skipped status.                          |
| Filter exclusion             | `case.excluded` stays in the raw snapshot. No tree or automatic output. |
| Retry                        | One tree per attempt. Use `RunID` and `Attempt` to correlate them.      |
| Parallel cases               | Independent trees. Each is published on terminal delivery.              |
| Concurrent steps on one case | Raw events remain available. Parent relationships can be ambiguous.     |

The final status and duration come from [AttemptOutcome](../../../docs/execution).
A finish event alone cannot account for a failure in a child test or a native cleanup.
Use the parent test boundary or wait for `m.Run()` to return before exporting parallel cases.

A single plugin serializes its writes to the pretty printer. If multiple plugins or manual exports
share a writer, synchronize the writer yourself. Error handlers run outside internal locks and
can be called concurrently.
