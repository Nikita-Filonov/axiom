# 📘 Events

An `Event` records a single fact during execution. Use events to observe lifecycle transitions,
logs, assertions and artefacts from one sink.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Classifying events](#classifying-events)
- [Emitting events](#emitting-events)
- [Typed attributes](#typed-attributes)

---

## Overview

- **Default** — each event records one fact. Events from a test attempt include its identity in `Event.Context`.
- **Runner** — `WithRunnerRuntime` registers sinks for runner events and the cases it executes.
- **Case** — `WithCaseRuntime` adds sinks for one case.
- **Config** — `cfg.Event` attaches the current case and attempt to a copy of the event.

> **`case.finish` can precede child completion and native cleanup.** Use `WithRuntimeAttemptSink`
> for [decisions and terminal outcomes](../execution).

---

## Example

One runner sink prints the case name and attempt number alongside each step. The test only calls `cfg.Step`.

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
				if e.Type.IsStep() {
					fmt.Printf("%s #%d %s %s\n", e.Context.CaseName, e.Context.Attempt, e.Type, e.Name)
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
registration #1 step.start create user
created user
registration #1 step.finish create user
```

---

## Configuration

Use `NewEvent` or a keyed literal such as `Event{Type: EventTypeLog}` to create an event.
Attach the sink with `WithRuntimeEventSink`.

### Event shape

```go
type Event struct {
	// Time is filled by NewEvent unless the caller provides WithEventTime.
	Time string

	// Name is optional scoped context: step name, fixture name, resource name, etc.
	Name string

	// Type identifies the fact. Use Type.Group() to group related events.
	Type EventType

	// Message is optional payload for failures, panics, logs, asserts, and artefacts.
	Message string

	// Context identifies the case and attempt that emitted the event.
	Context EventContext

	// Attributes carries typed values for Go sinks. JSON omits this field.
	Attributes EventAttributes
}
```

`NewEvent` defaults `Time` to the current RFC3339Nano timestamp. Override it with `WithEventTime`.
Use `WithEventName` and `WithEventMessage` to set the optional fields.

### Event context

`cfg.Event` fills `e.Context` automatically, including for custom events. If you reuse an event, each
call replaces the context on the copy sent to sinks. The original value stays unchanged.

| Field      | JSON        | Meaning                                                  |
|------------|-------------|----------------------------------------------------------|
| `RunID`    | `run_id`    | Unique to one `RunCase` call, shared by all its retries. |
| `CaseID`   | `case_id`   | Optional identifier from `cfg.Case.ID`.                  |
| `Attempt`  | `attempt`   | Attempt number starting at 1. Planning uses 0.           |
| `CaseName` | `case_name` | Name from `cfg.Case.Name` at the time of emission.       |

`NewEvent` alone leaves the context empty. Runner and resource events also have an empty context,
even when a test triggers resource setup. JSON omits empty fields and an empty `context` object.

---

## Lifecycle

- Identify the fact by `Type`. There is no generic status field. Failures and panics have their own event types.
- Group events by `e.Context.RunID`. Parallel runs can share the same `CaseID` and `CaseName`.
- Match `e.Context.RunID` and `e.Context.Attempt` to `attempt.RunID` and `attempt.Number` in the terminal sink.
- A consumer chooses which events to retain, filter or aggregate.

### Event types

#### Lifecycle events

The event type names the subject and the phase or outcome.

- `case.start`, `case.finish`, `case.retry`, `case.panic`, `case.skip`, `case.excluded`
- `step.start`, `step.finish`, `step.panic`
- `setup.start`, `setup.finish`, `setup.panic`
- `teardown.start`, `teardown.finish`, `teardown.panic`
- `fixture.cache.hit`, `fixture.setup.start`, `fixture.setup.finish`, `fixture.setup.failed`
- `fixture.cleanup.start`, `fixture.cleanup.finish`, `fixture.cleanup.panic`
- `resource.cache.hit`, `resource.setup.wait`, `resource.setup.retry`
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

#### Cache lookups and retries

| Event                  | When it fires                                                                 |
|------------------------|-------------------------------------------------------------------------------|
| `fixture.cache.hit`    | A lookup finds a value in the current attempt's fixture cache.                |
| `resource.cache.hit`   | A lookup finds a value in the runner's resource cache.                        |
| `resource.setup.wait`  | One caller joins an unfinished setup and waits for its result.                |
| `resource.setup.retry` | A lookup starts a new setup after a failed or interrupted constructor.        |
| `case.retry`           | The scheduler confirms a failed attempt will be retried.                      |

Cache hits carry the fixture or resource name in `Name`, even if the requested Go type is wrong.
Reading a cached error emits neither a cache hit nor a wait. Subscribe on the runner to observe
[shared resources](../resource#concurrency-model).

With [`SetupFailureModeRetry`](../policies#resource-setup), a resource emits `resource.setup.retry`
only when another lookup actually starts setup.

```text
First lookup  → resource.setup.start → resource.setup.failed
Next lookup   → resource.setup.retry → resource.setup.start → resource.setup.finish
Later lookup  → resource.cache.hit
```

`case.retry` carries the failed attempt's `Context`. It arrives after native cleanup and before
[attempt sinks](../execution#observe-final-attempts) receive the outcome. The native test has
finished. Do not use its `testing.T` in the callback.

#### Fact events

Fact events are single data points that can fire from the test body, hooks, fixture factories, steps, or
setup/teardown blocks. They are not bound to a phase, so they stay flat without a subject prefix.

- `log`
- `assert`
- `artefact`

---

## Classifying events

Each built-in event type belongs to one `EventGroup`. Pass `reportFailure` to `WithRuntimeEventSink`
to print only fixture and resource failures.

```go
func reportFailure(e axiom.Event) {
	if !e.Type.IsFailure() {
		return
	}

	switch e.Type.Group() {
	case axiom.EventGroupFixture, axiom.EventGroupResource:
		fmt.Println(e.Type, e.Name, e.Message)
	}
}
```

| Group                | Predicate        | Subject                              |
|----------------------|------------------|--------------------------------------|
| `EventGroupRunner`   | `IsRunner()`     | BeforeAll and AfterAll               |
| `EventGroupCase`     | `IsCase()`       | Case execution, skip or exclusion    |
| `EventGroupStep`     | `IsStep()`       | A named step                         |
| `EventGroupSetup`    | `IsSetup()`      | A call to `cfg.Setup`                |
| `EventGroupTeardown` | `IsTeardown()`   | A call to `cfg.Teardown`             |
| `EventGroupFixture`  | `IsFixture()`    | Fixture lookups, setup and cleanup   |
| `EventGroupResource` | `IsResource()`   | Resource lookups, setup and cleanup  |
| `EventGroupLog`      | `IsLog()`        | A log entry                          |
| `EventGroupAssert`   | `IsAssert()`     | An assertion                         |
| `EventGroupArtefact` | `IsArtefact()`   | An artefact                          |

- **Lifecycle** — `IsLifecycle()` includes cache hits, waits, retries, skips and exclusions.
  It returns `false` for logs, assertions and artefacts.
- **Boundaries** — `IsStart()` and `IsFinish()` match explicit start and finish events. A finish can follow a panic.
- **Failures** — `IsFailure()` includes every `IsPanic()` event plus `fixture.setup.failed` and `resource.setup.failed`.
  Use `AttemptOutcome` for the final test status.
- **Custom types** — only exact built-in names match. For `step.custom.panic` or the empty type,
  `Group()` returns `""` and all predicates return `false`.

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
	// Only print events associated with a RunCase call.
	if e.Context.RunID == "" {
		return
	}

	fmt.Println(e.Context.RunID, e.Context.Attempt, e.Type, e.Name)
})
```

---

## Typed attributes

Define an `EventAttributeKey[T]` for each value the publisher and its Go sinks share.
Group the values with `WithEventAttributes` and read them from `e.Attributes`.

```go
package example_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
)

const httpResponse axiom.EventType = "http.response"

var (
	method     = axiom.NewEventAttributeKey[string]("http.method")
	duration   = axiom.NewEventAttributeKey[time.Duration]("http.duration")
	statusCode = axiom.NewEventAttributeKey[int]("http.status_code")
)

func printResponse(e axiom.Event) {
	if e.Type != httpResponse {
		return
	}

	// The publisher supplies all three attributes on every HTTP response.
	fmt.Println(
		e.Context.CaseName,
		method.Get(e.Attributes),
		e.Name,
		statusCode.Get(e.Attributes),
		duration.Get(e.Attributes),
	)
}

func TestEventAttributesExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerRuntime(axiom.WithRuntimeEventSink(printResponse)),
	)

	c := axiom.NewCase(axiom.WithCaseName("registration"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Event(
			axiom.NewEvent(
				httpResponse,
				axiom.WithEventName("/users"),
				axiom.WithEventAttributes(
					method.Value("POST"),
					statusCode.Value(201),
					duration.Value(150*time.Millisecond),
				),
			),
		)
	})
}
```

**Expected result**

```text
registration POST /users 201 150ms
```

Use `TryGet` for optional attributes and `Get` for required ones.

| Key method                 | Free function                                | Result                           |
|----------------------------|----------------------------------------------|----------------------------------|
| `key.Value(value)`         | `WithEventAttributeValue(key, value)`        | Option for `WithEventAttributes` |
| `key.TryGet(e.Attributes)` | `GetEventAttributeValue(e.Attributes, key)`  | Value and presence flag          |
| `key.Get(e.Attributes)`    | `MustEventAttributeValue(e.Attributes, key)` | Value, or panic when absent      |

- **Identity** — keys match by name and Go type. `NewEventAttributeKey` panics on an empty name.
- **Precedence** — repeated `WithEventAttributes` groups merge in order. The last value for a key wins,
  including within one group. An empty group leaves existing values intact.
- **Presence** — `TryGet` returns `true` for a stored zero value or `nil`. Reading or writing with a zero-value key panics.
- **Scope** — attributes belong to one event. [Operation values](../runtime#operation-values) stay with their wrappers.
  Automatic events for [logs](../log#typed-values), [assertions](../assert#typed-values) and
  [artefacts](../artefact#typed-values) leave `Attributes` empty. Their typed values go to the corresponding sinks.
- **Ownership** — `WithEventAttributes` copies the option list when called. Adding a group to a copy of
  an event leaves the original attributes intact. Maps, slices and pointers stored as values still share
  their underlying data.
- **Comparison** — compare individual fields such as `Type` and `Context`. An `Event` contains a map,
  so it cannot be compared with `==` or used as a map key.
- **JSON** — `json.Marshal(event)` omits `Attributes`. To export a value, read it in the sink and add it to your report.
