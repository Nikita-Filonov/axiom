# 📘 Loading results

Use `teststats.Load` after writers exit. It reconstructs runs from attempt files and reports incomplete data.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Read from another process](#read-from-another-process)
- [Result and errors](#result-and-errors)
- [Use in a notifier](#use-in-a-notifier)
- [Which files are loaded](#which-files-are-loaded)

---

## Read from another process

Save this as `read.go` in a module that depends on `teststats`. Point it at the directory from
the [JSON output example](JSON-OUTPUT.md#enable-files).

```go
package main

import (
	"fmt"
	"os"

	"github.com/Nikita-Filonov/axiom/plugins/teststats"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run read.go <results-directory>")
		os.Exit(2)
	}

	result, err := teststats.Load(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	counts := result.Stats.Summary().Runs
	fmt.Printf("runs=%d passed=%d failed=%d skipped=%d flaky=%d incomplete=%t\n",
		counts.Total,
		counts.Passed,
		counts.Failed,
		counts.Skipped,
		counts.Flaky,
		result.Incomplete(),
	)

	// Keep partial results visible even when every completed attempt passed.
	for _, unfinished := range result.Unfinished {
		fmt.Fprintf(os.Stderr, "%s: %s\n", unfinished.Path, unfinished.State)
	}
	for _, issue := range result.Issues {
		fmt.Fprintln(os.Stderr, issue)
	}
}
```

```sh
go run read.go ./axiom-results
```

**Expected result**

The [example files](JSON-FORMAT.md) contain one finalized passing attempt.

```text
runs=1 passed=1 failed=0 skipped=0 flaky=0 incomplete=false
```

---

## Result and errors

`Load(dir)` returns `(*LoadResult, error)`. When `err == nil`, `result.Stats` is always available.

| Result         | Contents                                                                                    |
|----------------|---------------------------------------------------------------------------------------------|
| `Stats`        | Completed `finished` and `finalized` attempts, queryable via the `Stats` API                |
| `Unfinished`   | Valid `running` and `finished` snapshots, with relative path, `AttemptState`, and `Attempt` |
| `Issues`       | Per-file/directory errors and missing attempt ranges. Each has `Path` and `Err`             |
| `Incomplete()` | True when there are issues, unfinalized attempts, or no usable attempts                     |

| Files on disk                                          | Stats                       | Other result                            |
|--------------------------------------------------------|-----------------------------|-----------------------------------------|
| Attempt 1 finalized/failed, attempt 2 finalized/passed | One flaky run, two attempts | `Incomplete() == false`                 |
| Attempt 1 finished/passed                              | One passed run              | One `Unfinished` entry, incomplete      |
| Attempt 1 running                                      | No completed attempts       | One `Unfinished` entry, incomplete      |
| Attempt 1 malformed, attempt 2 finalized/passed        | Only attempt 2              | Issue for attempt 1, incomplete         |
| Attempts 1 and 3 present                               | Both valid outcomes         | Issue for missing attempt 2, incomplete |
| Existing empty directory                               | Empty Stats                 | No issues, incomplete                   |
| Missing/unreadable root or unreadable process index    | No result                   | Non-nil `err`                           |

`LoadIssue` implements `error` and `Unwrap`, so `errors.Is(issue, fs.ErrPermission)` works.
Issues do not stop the rest of the directory from loading. No files are written or repaired.

---

## Use in a notifier

Use `result.Stats.Summary().Runs` to count cases, or `.Attempts` to count every retry.

| Notification field        | Source                                                               |
|---------------------------|----------------------------------------------------------------------|
| Passed                    | `counts.Passed`                                                      |
| Failed                    | `counts.Failed`                                                      |
| Skipped                   | `counts.Skipped`                                                     |
| Flaky                     | `counts.Flaky` — separate from Passed and Failed                     |
| Partial data              | `result.Incomplete()`. Show even when all observed counts are passed |
| Test-process outcome      | Original `go test` exit code from CI                                 |
| Elapsed test time         | `result.Stats.Elapsed()`                                             |
| Environment, report links | CI/application configuration                                         |

For a notifier that currently reads `TEST_PASSED`, `TEST_FAILED`, `TEST_SKIPPED`, and `TEST_BROKEN`, replace those
count inputs with one results directory. Axiom has no `broken` status. Lifecycle failures count as failed attempts.
Add Flaky and Partial fields to the message. Report file-reading issues separately as diagnostics.

If `Load` returns an error, report statistics as unavailable. A zero test exit code plus `Incomplete() == true`
still means the saved statistics are incomplete. A nonzero test exit code remains a failure even if all saved
attempts passed. Keep the [original test exit code](JSON-OUTPUT.md#preserve-the-test-exit-code-in-ci) when the notifier exits.

### Test time

Use the loaded collector to replace `RUN_TIME` and shell timing calculations.

```go
elapsed := result.Stats.Elapsed()
```

Test time spans the earliest start to the latest end of completed attempts, including gaps and
counting overlaps once. It excludes compilation and startup before the first attempt. With no completed attempts
it returns `0`. With partial results it covers only the retained completed attempts. If `Load` fails, show time as
unavailable. See [elapsed test time](STATISTICS.md#elapsed-test-time).

Keep external timing only if the notification must measure the entire command or CI job.

---

## Which files are loaded

```text
<results>/processes/<process-id>/runs/<hex-run-id>/attempt-<number>.json
```

`Load` accepts only [version 2](JSON-FORMAT.md) attempt files. It skips older files and lists them in
`LoadResult.Issues`. Valid attempts from the same directory remain available.

The loader checks required fields, states, outcomes and identity against the path. Malformed JSON, duplicate
keys, unknown fields and null values are reported as issues. Temporary files and unrelated files are ignored.
Symbolic links below the supplied root are not followed.

`run.json` is ignored, including missing, stale, or malformed snapshots. Runs and counts are rebuilt from attempts.
Gaps before the highest observed attempt number are reported without discarding the remaining attempts.

`Attempt.ProcessID` and `Run.ProcessID` preserve the source namespace. Grouping uses `(ProcessID, RunID)`, so identical
run IDs in different processes do not merge. Original run IDs are unchanged. Empty metadata collections omitted
from JSON load as nil collections.

Read after all writers exit. `Incomplete() == false` means the observed files are valid and finalized. It cannot
detect an entirely missing process, a missing last attempt, or tests that never started. There is no launch manifest
yet, so this check cannot establish that the whole CI invocation completed.
