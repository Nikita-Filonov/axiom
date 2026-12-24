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

The `axiom.test` span starts at `case.start`. Its duration includes the hooks, test body,
fixture cleanup and native cleanups registered by the hooks and body.

```text
case.start
├── BeforeTest
├── test body and steps
├── AfterTest
├── fixture cleanup
└── native cleanups registered by the hooks and body
End axiom.test with the observed status
```

A policy skip produces one span with a `case.skip` event and attempt number `1`, even with
parallel retries configured. A filter exclusion produces no span.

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

The span reflects the status at the time it ends. Go can report a cleanup panic or a data race
later. Use the Go test result as the final verdict.

Retries have separate results. Use [teststats](../../teststats) for run-level flaky classification and counts.
