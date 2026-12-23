# 📘 Events

An `Event` records a single fact during execution. Use events to observe lifecycle transitions,
logs, assertions and artefacts from one sink.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Emitting events](#emitting-events)

---

## Overview

- **Default** — Axiom emits raw facts without calculating status, grouping retries or adding case metadata.
- **Runner** — `WithRunnerRuntime` registers sinks for runner events and the cases it executes.
- **Case** — `WithCaseRuntime` adds sinks for one case.
- **Config** — `cfg.Event` emits an event. Read `cfg.Attempt` in a plugin to correlate events across retries.

> **`case.finish` can precede child completion and native cleanup.** Use `WithRuntimeAttemptSink`
> for [decisions and terminal outcomes](../execution).

---

## Example

The runner listens for the start and finish of each step. The test only needs to call `cfg.Step`.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

func TestEventsExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerRuntime(
			axiom.WithRuntimeEventSink(func(e axiom.Event) {
				switch e.Type {
				case axiom.EventTypeStepStart, axiom.EventTypeStepFinish:
					fmt.Println(e.Type, e.Name)
				}
			}),
		),
	)

	c := axiom.NewCase(axiom.WithCaseName("registration"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Step("create user", func() {
			fmt.Println("created user")
		})
	})
}
```

**Expected result**

```text
step.start create user
created user
step.finish create user
```

---

## Configuration

Use `NewEvent` to set the event type and optional fields. Attach the sink with `WithRuntimeEventSink`.

### Event shape

```go
type Event struct {
	// Time is filled by NewEvent unless the caller provides WithEventTime.
	Time string

	// Name is optional scoped context: step name, fixture name, resource name, etc.
	Name string

	// Type is the raw fact. Consumers should switch on this value.
	Type EventType

	// Message is optional payload for failures, panics, logs, asserts, and artefacts.
	Message string
}
```

`NewEvent` defaults `Time` to the current RFC3339Nano timestamp. Override it with `WithEventTime`.
Use `WithEventName` and `WithEventMessage` to set the optional fields.

---

## Lifecycle

- Identify the fact by `Type`. There is no generic status field. Failures and panics have their own event types.
- Group events from one `RunCase` call by `cfg.Attempt.RunID` and separate retries by `cfg.Attempt.Number`.
- A consumer chooses which events to retain, filter or aggregate.

### Event types

#### Lifecycle events

The event type names the subject and the phase or outcome.

- `case.start`, `case.finish`, `case.panic`, `case.skip`, `case.excluded`
- `step.start`, `step.finish`, `step.panic`
- `setup.start`, `setup.finish`, `setup.panic`
- `teardown.start`, `teardown.finish`, `teardown.panic`
- `fixture.setup.start`, `fixture.setup.finish`, `fixture.setup.failed`
- `fixture.cleanup.start`, `fixture.cleanup.finish`, `fixture.cleanup.panic`
- `resource.setup.start`, `resource.setup.finish`, `resource.setup.failed`
- `resource.cleanup.start`, `resource.cleanup.finish`, `resource.cleanup.panic`
- `runner.before-all.start`, `runner.before-all.finish`, `runner.before-all.panic`
- `runner.after-all.start`, `runner.after-all.finish`, `runner.after-all.panic`

| Decision                        | Events and execution                                                                                                                                    |
|---------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------|
| Declarative skip                | `case.skip` carries the reason in `Message` before test wrappers. Their continuation skips before hooks and the body. No `case.start` or `case.finish`. |
| Native `t.Skip` inside the body | Normal case lifecycle. No `case.skip` or skip reason in the event stream.                                                                               |
| Filter exclusion                | `case.excluded` after the native subtest ends. No test outcome or `case.start` or `case.finish`. Do not register cleanup on the finished test.          |

Use the event type to distinguish these decisions without parsing `Message`.

#### Fact events

Fact events are single data points that can fire from the test body, hooks, fixture factories, steps, or
setup/teardown blocks. They are not bound to a phase, so they stay flat without a subject prefix.

- `log`
- `assert`
- `artefact`

In a sink receiving `e`, use `strings.HasPrefix` to match a family of events.

```go
switch {
case e.Type == axiom.EventTypeLog,
	e.Type == axiom.EventTypeAssert,
	e.Type == axiom.EventTypeArtefact:
	// fact event — happened somewhere inside the test, phase is implicit from
	// the surrounding lifecycle stream

case strings.HasPrefix(string(e.Type), "case."):
	// case lifecycle (start/finish/panic)
}
```

---

## Emitting events

A plugin can emit facts directly on `cfg`. The following reports two events without running a step or
raising a panic. A regular `cfg.Step` already emits its own lifecycle events.

```go
// Emit a raw fact: the "create user" step has started.
cfg.Event(axiom.NewEvent(axiom.EventTypeStepStart, axiom.WithEventName("create user")))

// Emit another raw fact: the same step observed a panic-like failure payload.
// Axiom does not calculate final status here. Consumers decide what this means.
cfg.Event(
	axiom.NewEvent(
		axiom.EventTypeStepPanic,
		axiom.WithEventName("create user"),
		axiom.WithEventMessage("database unavailable"),
	),
)
```

Pass this option to `WithRunnerRuntime` or `WithCaseRuntime` to subscribe.

```go
axiom.WithRuntimeEventSink(func(e axiom.Event) {
	// Runtime sinks receive events exactly as emitted.
	// Keep them, print them, export them, aggregate them, or ignore them.
})
```
