# 📘 JSON format — v2

Version 2 stores each attempt and a summary of the run in separate files.
See the [JSON Schema](../schema/v2.json) for field types and validation rules.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [File layout](#file-layout)
- [attempt-1.json](#attempt-1json)
- [run.json](#runjson)

---

## File layout

The examples use readable IDs. Actual process and Axiom run IDs are generated at runtime.

```text
<output-directory>/processes/process-1/runs/72756e2d31/
├── attempt-1.json
└── run.json
```

`72756e2d31` is the lowercase hex encoding of `run-1`.

---

## attempt-1.json

One file per attempt. The same path is replaced as its [state changes](LIFECYCLE.md#when-files-and-stats-change).

```json
{
  "schema_version": 2,
  "kind": "attempt",
  "process_id": "process-1",
  "run_id": "run-1",
  "number": 1,
  "revision": 3,
  "state": "finalized",
  "case_id": "C-1",
  "name": "login",
  "test_name": "TestLogin/login",
  "meta": {
    "owner": "qa",
    "tags": ["smoke"],
    "labels": {"component": ["login"], "jira": ["AUTH-42", "AUTH-43"]},
    "links": [{"url": "https://example.com/auth", "name": "Authentication API", "type": "link"}]
  },
  "status": "passed",
  "started_at": "2026-11-11T10:00:00Z",
  "finished_at": "2026-11-11T10:00:01Z",
  "duration_ns": 1000000000
}
```

| Field                       | Meaning                                                                                     |
|-----------------------------|---------------------------------------------------------------------------------------------|
| `schema_version`            | Format version. Check before reading fields.                                                |
| `process_id`                | Random namespace shared by plugin instances in a process, independent of its OS PID         |
| `run_id`                    | `Config.Attempt.RunID`, shared by retries of one `RunCase` call                             |
| `number`                    | One-based attempt number. A policy skip is attempt 1                                        |
| `revision`                  | Increases on each snapshot. Failed writes can leave gaps                                    |
| `state`                     | `running`, `finished`, or `finalized`, independent of pass/fail outcome                     |
| `status`                    | `passed`, `failed`, or `skipped`. Absent while running. Failure takes precedence over skip. |
| `meta`                      | Metadata captured at start, using the snake_case fields in the schema                       |
| `started_at`, `finished_at` | UTC RFC 3339 timestamps. Finish is absent while running                                     |
| `duration_ns`               | Integer nanoseconds, measured with the monotonic clock, zero while running                  |

Each label maps to an array of strings in both files. Arrays preserve order and duplicates.
A single value uses a one-element array. A cleared label keeps its key with an empty array.
Each entry in `links` has a `url` and optional `name` and `type`.

An attempt can also include three optional fields.

- `case_id` identifies a case when provided.
- `skip_reason` records a policy skip. Go does not expose the text from `t.Skip`.
- `error` records the first Axiom lifecycle failure. It omits `t.Error` and `t.Fatal` logs.

For a manually constructed Config with no execution ID, the exporter generates a run ID. The in-memory attempt
keeps its empty RunID. Test names and Case IDs are never used as directory names.

---

## run.json

The run file lists observed attempts and summarizes the completed ones.

```json
{
  "schema_version": 2,
  "kind": "run",
  "process_id": "process-1",
  "run_id": "run-1",
  "attempts": [
    {
      "number": 1,
      "revision": 3,
      "state": "finalized"
    }
  ],
  "summary": {
    "case_id": "C-1",
    "name": "login",
    "meta": {
      "owner": "qa",
      "tags": ["smoke"],
      "labels": {"component": ["login"], "jira": ["AUTH-42", "AUTH-43"]},
      "links": [{"url": "https://example.com/auth", "name": "Authentication API", "type": "link"}]
    },
    "status": "passed",
    "started_at": "2026-11-11T10:00:00Z",
    "finished_at": "2026-11-11T10:00:01Z",
    "duration_ns": 1000000000,
    "elapsed_ns": 1000000000
  }
}
```

| Field                             | Rule                                                                                             |
|-----------------------------------|--------------------------------------------------------------------------------------------------|
| `attempts`                        | Observed attempt numbers, revisions, and states, sorted by number                                |
| `summary`                         | `null` until at least one attempt finishes. Includes `finished` and `finalized` attempts         |
| `summary.status`                  | Same [retry classification](STATISTICS.md#a-failed-attempt-followed-by-a-pass) as `Stats.Runs()` |
| `summary.case_id`, `name`, `meta` | Taken from the last completed attempt                                                            |
| `summary.duration_ns`             | Sum of completed attempt durations                                                               |
| `summary.elapsed_ns`              | Earliest completed-attempt start to latest finish, including retry delays                        |

A running retry appears in `attempts` but adds no outcome or duration to `summary` yet. Decoded timestamp
subtraction need not exactly match the monotonic `duration_ns` measurement.

`run.json` can be stale after a crash. [Load](LOADING.md) rebuilds statistics from attempt files. See
[partial results](LIFECYCLE.md#partial-results). Neither a run summary nor a finalized attempt proves that the
whole test invocation completed.

These examples match the versioned [attempt fixture](../testdata/attempt-v2.json) and
[run fixture](../testdata/run-v2.json).
