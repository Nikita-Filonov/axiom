# 📘 OpenTelemetry Lifecycle

A recording tracer provider receives one `axiom.test` span for each selected attempt.
The plugin exports traces only.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Execution model](#execution-model)
- [Span attributes](#span-attributes)
- [Span events](#span-events)
- [Final status](#final-status)

---

## Execution model

The plugin listens for `case.start` or `case.skip` and registers a native cleanup when it starts
the span. Cleanups registered later by the hooks or body run first.

```text
case.start
├── BeforeTest
├── test body and steps
├── AfterTest
├── fixture cleanup
└── native cleanups registered by the hooks and body
Read status and end axiom.test
```

A policy skip emits `case.skip` on a fresh, one-based attempt even with parallel retries configured.
A filter exclusion starts no span.

---

## Span attributes

| Attribute                          | Value                                           |
|------------------------------------|-------------------------------------------------|
| `axiom.test.name`                  | Go test name from `t.Name()`.                   |
| `axiom.case.name`, `axiom.case.id` | Case name and optional case ID.                 |
| `axiom.execution.id`               | Run ID shared by all attempts in one `RunCase`. |
| `axiom.execution.attempt`          | Attempt number starting at one.                 |
| `axiom.test.status`                | `passed`, `failed` or `skipped`.                |

The plugin uses `axiom.*` names to keep its output independent of the OpenTelemetry
[test attributes](https://opentelemetry.io/docs/specs/semconv/registry/attributes/test/) under development.

---

## Span events

Step, setup, teardown and fixture transitions appear as events on the test span. The event type
becomes the span event name. When a name is present, `axiom.event.name` identifies the step or fixture.

- Keep secrets out of case IDs and names, Go test names, step names and fixture names.
- Event messages, logs, assertion text, artefact content and skip reasons are omitted.
- Runner-wide `BeforeAll`, `AfterAll` and resource operations fall outside the attempt's config.

---

## Final status

A failure event or `t.Failed()` sets `axiom.test.status` to `failed` and the OpenTelemetry status
to `Error`. Failure takes precedence over a skip. Other attempts end as `skipped` or `passed`.

The final cleanup reads the status once. Some cleanup panics and race-detector failures surface
after the span ends. Go's test result remains authoritative.

Retries have separate results. Use [teststats](../../teststats) for run-level flaky classification and counts.
