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
case.start / case.skip  → one attempt begins
Attempt cleanup         → the provisional result appears in the report
Final outcome           → any correction updates the same testcase
```

Creating the plugin leaves a shared reporter unchanged. If you set `WithOutputFile`,
the first completed attempt writes the file. Planning alone produces no XML.

### Provisional results

The attempt cleanup runs after the body, hooks, fixture cleanup, child subtests and later-registered
cleanups. Earlier-registered callbacks can still fail, so this first result is provisional.

When Axiom confirms the final status and duration, the testcase keeps its skip reason or
lifecycle error message. A lifecycle failure takes precedence over a passing result.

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
- A second installation can add an output path without duplicating the testcase.
- Repeated registration of the same absolute cleaned output path uses the first installed error handler.
- Separate reporters writing the same path are unsupported. Symlink aliases are not deduplicated.
- A reporter's zero value works. Do not copy it after first use.

---

## Files and concurrency

- **File exports** — automatic output and `Reporter.WriteFile` on the same reporter run one at a time.
  An older snapshot cannot overwrite a newer one. The reporter can collect more results during a write.
- **Write failures** — a failure before replacement leaves the previous report intact. Replacement follows
  the platform's `os.Rename` guarantees. A successful write does not guarantee recovery after power loss.
- **Custom writers** — use separate writers for concurrent `Reporter.Write` calls or synchronize access yourself.
- **Test binaries** — give each process its own path. Separate reporters cannot merge results through a shared file.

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
