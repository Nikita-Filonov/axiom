# 📘 Lifecycle and partial results

An attempt can finish before Go confirms its final status. Both the in-memory collector and
saved files reflect late status changes.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [When files and Stats change](#when-files-and-stats-change)
- [Partial results](#partial-results)
- [File replacement](#file-replacement)
- [What no files can mean](#what-no-files-can-mean)

---

## When files and Stats change

```text
case.start / case.skip
    │
    ├── attempt-1.json: running, revision 1
    │
    ├── test body, child tests, hooks, fixture/test cleanup
    │
    ├── attempt-1.json: finished, revision 2
    │   Stats now contains the attempt
    │
    └── parent test cleanup
        attempt-1.json: finalized, revision 3
        Stats and JSON receive any late failure correction
```

Each revision updates the attempt file first, then `run.json`. Both writes are synchronous.

| State       | Available data                                                        |
|-------------|-----------------------------------------------------------------------|
| `running`   | Start and metadata only, without an outcome or finish time            |
| `finished`  | Outcome and duration after the plugin's attempt cleanup               |
| `finalized` | Outcome confirmed during parent cleanup. No further revisions.        |

An earlier-registered cleanup can still fail after the attempt reaches `finished`.
Go can also report a cleanup panic or a data race after attempt cleanup.

### Late cleanup failure

When an earlier-registered cleanup fails, the same file can change from passed to failed.

| Snapshot of the same file   | `state`   | `status` | `revision` |
|-----------------------------|-----------|----------|------------|
| After attempt cleanup       | finished  | passed   | 2          |
| During parent cleanup       | finalized | failed   | 3          |

After a sequential `RunCase`, the attempt is already in `Stats`. Parallel cases may still be running.
The plugin finalizes both during parent cleanup. Without a separate parent test, the file stays
`finished`. Runner resource cleanup is outside every attempt and does not affect its status or duration.

---

## Partial results

When earlier writes succeed, interrupted processes leave the following snapshots.

| Interruption                                           | Files left on disk                                            |
|--------------------------------------------------------|---------------------------------------------------------------|
| Timeout or process kill during attempt 2               | Attempt 1's saved snapshot. Attempt 2 still `running`         |
| Exit before parent cleanup                             | Completed attempts can remain `finished`                      |
| Exit after writing an attempt, before updating the run | New attempt file with missing or older `run.json`             |
| Crash during a temporary-file write                    | Previous destination, if any, and possibly `.teststats-*.tmp` |

A stale run snapshot can still show a pass after the attempt failed.

```text
attempt-1.json: revision=3, status=failed
run.json:      attempts[0].revision=2, summary.status=passed
```

Use [teststats.Load](LOADING.md) for an external reader. If you build your own reader, follow the same checks.

1. Read after test processes exit. Ignore `.teststats-*.tmp` files.
2. Check schema versions and validate attempt files. Keep malformed or missing data visible as incomplete.
3. Rebuild summaries from attempt files. To reuse `run.json`, first match the complete attempt list and revisions.
4. Preserve `running` and `finished` as unconfirmed states. Do not turn them into a complete successful invocation.
5. Use the original `go test` exit code for the process result, including failures outside Axiom cases.

If an existing attempt file is malformed or incompatible, the writer reports an error and leaves `run.json`
unchanged. A newly saved attempt is retained even if the run update fails.

---

## File replacement

Each file is replaced separately. If the process stops between writes, the attempt file can
be newer than `run.json`. Check the [revisions](JSON-FORMAT.md#attempt-1json) before using a saved summary.

| Situation                      | What a reader can expect                                                       |
|--------------------------------|--------------------------------------------------------------------------------|
| Read during replacement        | A complete old or new file on filesystems with atomic rename.                  |
| Write fails before replacement | The previous file stays intact. The plugin tries to remove any temporary file. |
| Test process exits             | Completed writes survive. Power loss can still cause data loss.                |

Replacement follows the platform's `os.Rename` guarantees.

---

## What no files can mean

Cases excluded by `go test -run`, `cfg.Attempt.Exclude` (including tag filters), and planning Configs produce no records.
Policy-skipped cases do produce records.
Start timing excludes the wait for parallel scheduling.

An empty directory cannot distinguish no selected cases from a compilation error, initialization panic, write
failure, or crash before the first Axiom case. The plugin does not write `launch.json`, package manifests, or
`process.json`. It has no complete-launch signal.
