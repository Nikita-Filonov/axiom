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

Tracing starts with the first event on a config. Planning alone creates no record and writes
no files. For a case that runs, the trace follows the attempt through cleanup.

```text
First event        → the trace captures the case, metadata and initial attempt
Subsequent events  → events appear in order, including repeats
case.finish        → execution ends, but the status can still change
Native cleanup     → callbacks registered by hooks and the body can still add events
Final outcome      → the tree gets its status and duration, then automatic output runs
```

Cleanups registered before tracing starts can run too late to contribute events.
Use `WithTrace` to keep the history after completion.

| Registration                                 | Result                                                         |
|----------------------------------------------|----------------------------------------------------------------|
| Same trace on the runner and the case        | One record. The first installation selects the outputs.        |
| Two traces on one config                     | Both collectors receive the events independently.              |
| Same trace on different configs              | Separate records for parallel cases and retries.               |
| Same trace reinstalled after cleanup         | Recording does not resume on that config.                      |
| Same plugin without a trace, installed twice | One copy of each selected output.                              |
| Different plugins without a trace            | Each plugin publishes its own output.                          |

A manually constructed config without a native test can collect events. Its tree stays pending
until an attempt outcome arrives. An interrupted process can leave an attempt without automatic output.

---

## Tree construction

`trace.Trees()` builds [one tree per attempt](TREES.md) from the raw events. Events from native
cleanup after `case.finish` appear at the root. Runner-wide `BeforeAll`, `AfterAll` and shared
resource operations fall outside the attempt tree.

---

## Attempts and concurrency

| Scenario                     | Result                                                                  |
|------------------------------|-------------------------------------------------------------------------|
| Policy skip                  | A skipped tree with a `case.skip` fact and the reason.                  |
| Native skip                  | The final outcome supplies the skipped status.                          |
| Filter exclusion             | `case.excluded` stays in the raw snapshot. No tree or automatic output. |
| Retry                        | One tree per attempt. Use `RunID` and `Attempt` to correlate them.      |
| Parallel cases               | Independent trees. Each is published when its final outcome arrives.    |
| Concurrent steps on one case | Raw events remain available. Parent relationships can be ambiguous.     |

The final status and duration come from [AttemptOutcome](../../../docs/execution).
A finish event alone cannot account for a failure in a child test or a native cleanup.
Use the parent test boundary or wait for `m.Run()` to return before exporting parallel cases.

Each plugin prints one tree at a time. If multiple plugins or manual exports share a writer,
synchronize access yourself. Error handlers can run concurrently.
