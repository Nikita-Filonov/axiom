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
    └── terminal Attempt
        attempt-1.json: finalized, revision 3
        Stats and JSON receive any late failure correction
```

After each attempt write, the plugin rebuilds `run.json` from the saved attempts. Writes are synchronous.

| State       | Available data                                                        |
|-------------|-----------------------------------------------------------------------|
| `running`   | Start and metadata only, without an outcome or finish time            |
| `finished`  | Outcome and duration after the plugin's attempt cleanup               |
| `finalized` | Outcome confirmed by the terminal attempt sink. No further revisions. |

The attempt cleanup runs after cleanups registered later. A cleanup registered earlier by another plugin runs
after it. Go can also mark cleanup panics and data races failed after attempt cleanups have run.

### Late cleanup failure

When an earlier-registered cleanup fails, the same file can change from passed to failed.

| Snapshot of the same file   | `state`   | `status` | `revision` |
|-----------------------------|-----------|----------|------------|
| After attempt cleanup       | finished  | passed   | 2          |
| After terminal confirmation | finalized | failed   | 3          |

Sequential execution delivers the terminal Attempt after the attempt's `t.Run` completes. A parallel result may wait
for a safe parent boundary. For a bare Config driven manually through raw events, there is no terminal engine result.
The file remains `finished`. Runner resource cleanup is outside every attempt and does not affect its status or duration.

---

## Partial results

When earlier writes succeed, interrupted processes leave the following snapshots.

| Interruption                                           | Files left on disk                                            |
|--------------------------------------------------------|---------------------------------------------------------------|
| Timeout or process kill during attempt 2               | Attempt 1's saved snapshot. Attempt 2 still `running`         |
| Exit before terminal confirmation                      | Completed attempts can remain `finished`                      |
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

```text
serialize JSON → create temporary file in target directory → write → sync → close → rename
```

| Guarantee                                               | Scope                                                                                    |
|---------------------------------------------------------|------------------------------------------------------------------------------------------|
| Old or new whole file                                   | Local Unix filesystems with atomic rename. Other platforms follow `os.Rename` guarantees |
| Failed replacement preserves the previous destination   | Until rename succeeds. Temporary files are removed on ordinary errors                    |
| Completed writes survive later test-process termination | No guarantee against machine power loss. The directory is not synced                     |
| Attempt and run updated together                        | Each file is replaced separately                                                         |

---

## What no files can mean

Cases excluded by `go test -run`, `cfg.Attempt.Exclude` (including tag filters), and planning Configs produce no records.
Policy-skipped cases do produce records.
Start timing excludes the wait for parallel scheduling.

An empty directory cannot distinguish no selected cases from a compilation error, initialization panic, write
failure, or crash before the first Axiom case. The plugin does not write `launch.json`, package manifests, or
`process.json`. It has no complete-launch signal.
