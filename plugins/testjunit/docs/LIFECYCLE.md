# 📘 JUnit Lifecycle

The reporter publishes during attempt cleanup. Axiom can still correct the result after Go
finishes the attempt.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Publication](#publication)
- [Shared reporters](#shared-reporters)
- [Files and concurrency](#files-and-concurrency)
- [Partial runs](#partial-runs)

---

## Publication

```text
Plugin(options...)        → prepare settings and writer
Plugin installation       → register output and recorder
case.start / case.skip    → register attempt cleanup
Attempt cleanup           → record outcome and publish XML
Terminal Attempt          → update the record and publish changes
```

Construction leaves the reporter untouched. Neither construction nor installation writes files.

### Provisional results

The attempt cleanup runs after the body, hooks, fixture cleanup, child subtests and later-registered
cleanups. Earlier-registered callbacks can still fail, so this first result is provisional.

The recorder subscribes to `EmitAttemptSink` for terminal status and timing. It needs no parent cleanup
and never reads a completed `testing.T` again. Confirmation updates the same record, preserving skip
reasons and lifecycle error messages. A lifecycle error takes precedence over a passed status.

### Final duration

`AttemptOutcome.StartedAt` and `CleanupAt` define the duration. It includes native cleanup and the first
publication. It excludes the wait for the parent to deliver the final result and runner resource cleanup.
A timing change also rewrites XML. Exclusions and native deselections have no record.

### Parallel attempts

Final delivery can wait until the parent boundary. Early publication keeps completed attempts on disk
if another case crashes or the process times out. In that situation the provisional status and duration
can remain. Configs driven manually through raw events also retain only the early snapshot.

Writes are synchronous. Each publication rewrites the full report, so total output work grows roughly
quadratically with the number of attempts. For a large suite, consider one
[explicit export](USAGE.md#explicit-reporter).

---

## Shared reporters

Use the same reporter for runners that contribute to one file. Install `first` and `second` on
their respective runners with `axiom.WithRunnerPlugins`.

```go
reporter := testjunit.NewReporter()
first := testjunit.Plugin(
	testjunit.WithReporter(reporter),
	testjunit.WithSuiteName("first"),
	testjunit.WithOutputFile("junit-results/combined.xml"),
)
second := testjunit.Plugin(
	testjunit.WithReporter(reporter),
	testjunit.WithSuiteName("second"),
)
```

Once `first` is installed, both plugins update `combined.xml`. Output registration belongs to the reporter and lasts
for its lifetime. Constructing a plugin alone does not register its output.
Multiple output paths are supported. Every publication updates all registered paths.
Installation does not publish existing results. The next completed attempt or status correction includes them.

- One default reporter is created per `Plugin(...)` call.
- Reusing the same plugin shares its reporter.
- Installing the same reporter twice on one Axiom Config records the attempt once. The first suite name wins.
- A repeated installation can add another output path without adding another recorder.
- Repeated registration of the same absolute cleaned output path uses the first installed error handler.
- Separate reporters writing the same path are unsupported. Symlink aliases are not deduplicated.
- A reporter's zero value works. Do not copy it after first use.

---

## Files and concurrency

`Reporter.WriteFile` serializes automatic and manual exports on that reporter. It acquires the export lock
before taking the result snapshot, preventing an older concurrent export from replacing a newer snapshot.
The collection lock is released before encoding and file I/O. Error handlers run after export locks are released.

```text
lock export → snapshot → encode into sibling temporary file → close → rename → unlock
```

An unsuccessful write before rename leaves the previous report intact. Replacement uses `os.Rename` and inherits
the platform's filesystem guarantees. Temporary files are removed. Power loss can still affect durability.

`Reporter.Write` requires separate writers or caller-provided synchronization. Different processes must use different
output paths. Process-local locks do not merge reports from separate Go test binaries.

---

## Partial runs

| Situation                                | Automatic output                         |
|------------------------------------------|------------------------------------------|
| No attempt completes                     | No new file                              |
| Compilation/startup failure before Axiom | No new file                              |
| Process stops after some publications    | Last successfully published snapshot     |
| Late failure reconciled normally         | Updated failed testcase                  |
| Process stops before reconciliation      | Earlier status may remain                |
| Output write fails                       | Handler runs. A later write can recover. |

A valid XML file does not prove that the entire test run completed. In-flight attempts and unobserved failures are
absent. Keep the original `go test` exit code alongside JUnit results and avoid reusing stale output directories.
