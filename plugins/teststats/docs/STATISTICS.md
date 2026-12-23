# 📘 Statistics in memory

Use `Stats` to inspect completed attempts, group retries into runs and calculate counts and elapsed time.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Complete example](#complete-example)
- [What each method returns](#what-each-method-returns)
- [Elapsed test time](#elapsed-test-time)
- [A failed attempt followed by a pass](#a-failed-attempt-followed-by-a-pass)
- [Filter results](#filter-results)

---

## Complete example

Register the summary on the parent before launching any cases.
Save the example as `login_test.go` and run `go test -v -count=1 login_test.go`.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/teststats"
)

func TestLogin(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	stats := teststats.NewStats()
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			teststats.Plugin(teststats.WithStats(stats)),
		),
	)

	// -------------------------------------------------------------------------
	// Final counts
	// -------------------------------------------------------------------------

	// Register first so Axiom's completion cleanup runs before this summary.
	t.Cleanup(func() {
		summary := stats.Summary()
		fmt.Println("runs:", summary.Runs.Total, "passed:", summary.Runs.Passed)
	})

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	login := axiom.NewCase(
		axiom.WithCaseID("C-1"),
		axiom.WithCaseName("login"),
	)

	runner.RunCase(t, login, func(cfg *axiom.Config) {
		cfg.T().Log("login succeeded")
	})
}
```

**Expected result**

```text
runs: 1 passed: 1
```

The same reporting cleanup works with parallel cases. Reading immediately after a parallel `RunCase` can return
empty or partial results. See [when results are recorded](LIFECYCLE.md#when-files-and-stats-change).

---

## What each method returns

| Method             | Result                                                                  | Order                                                 |
|--------------------|-------------------------------------------------------------------------|-------------------------------------------------------|
| `stats.Attempts()` | One [Attempt](../attempt.go) per completed execution or policy skip     | Start time, then ProcessID, RunID, and attempt number |
| `stats.Runs()`     | [Runs](../run.go) grouping retries by ProcessID and RunID               | Run start time, then attempt number within a run      |
| `stats.Summary()`  | [Counts](../summary.go) for runs and attempts                           | `Total`, `Passed`, `Failed`, `Skipped`, `Flaky`       |
| `stats.Elapsed()`  | `time.Duration` from earliest start to latest end of completed attempts | Zero for an empty collector                           |

Methods are safe for concurrent use and return copies. Two `RunCase` calls create different runs even when the
Case ID and name are the same. Metadata is captured when the attempt starts.
`ProcessID` also keeps runs from different test binaries separate when [loading saved results](LOADING.md).

---

## Elapsed test time

Since `v0.37.0`, call `Elapsed` on the collector in the reporting cleanup.

```go
elapsed := stats.Elapsed()
fmt.Println("test time:", elapsed)
```

| Attempt | Start    | End      | Duration |
|---------|----------|----------|----------|
| A       | 10:00:00 | 10:00:06 | 6s       |
| B       | 10:00:02 | 10:00:05 | 3s       |
| A retry | 10:00:08 | 10:00:10 | 2s       |

```text
stats.Elapsed():        10s = 10:00:10 - 10:00:00
Sum of attempt durations: 11s
```

Overlaps are counted once. Gaps between attempts and runs remain part of the span.
The same method works on `result.Stats` after `Load` and on the collector returned by `Filter`.

| Available data                                                     | `Elapsed()`                                                          |
|--------------------------------------------------------------------|----------------------------------------------------------------------|
| No completed attempts, including a run with only running snapshots | `0`                                                                  |
| Finished and finalized attempts                                    | Earliest start to latest end, across all processes                   |
| Partial results                                                    | Span of the retained completed attempts. Check `result.Incomplete()` |

The measurement starts with the first recorded attempt. It excludes compilation and startup. Running attempts do not extend the span to the current time. Saved files use wall-clock
timestamps. Results collected across machines require comparable clocks.

---

## A failed attempt followed by a pass

| Attempt | Status | Start    | End      | Duration |
|---------|--------|----------|----------|----------|
| 1       | failed | 10:00:00 | 10:00:02 | 2s       |
| 2       | passed | 10:00:03 | 10:00:04 | 1s       |

```text
Run:      Status=flaky  Duration=3s  Elapsed=4s
Runs:     Total=1  Flaky=1
Attempts: Total=2  Failed=1  Passed=1  Flaky=0
```

`Duration` sums attempt durations. `Elapsed` also includes the retry delay.

| Attempt outcomes | Run status |
|------------------|------------|
| passed           | passed     |
| skipped          | skipped    |
| failed → passed  | flaky      |
| failed → failed  | failed     |
| failed → skipped | failed     |

A flaky run still leaves the Go test failed. The plugin does not change the test exit code.

---

## Filter results

Inside the reporting cleanup, select the login case by its ID.

```go
loginStats := stats.Filter(func(attempt teststats.Attempt) bool {
	return attempt.CaseID == "C-1"
})
fmt.Println(loginStats.Summary().Runs.Total) // 1
```

`Filter` returns a new collector. The predicate receives a copy and can query the original collector.
Filter by case identity or metadata to preserve retry history. Filtering by `StatusPassed` alone removes the
earlier failures needed to classify a run as flaky.
