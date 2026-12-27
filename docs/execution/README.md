# 📘 Execution

`RunCase` resolves the case settings and delegates scheduling to Go's native testing framework.
Use the decision to tell why a case ran or was omitted and the terminal outcome to see how it finished.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Events and terminal attempts](#events-and-terminal-attempts)
- [Retries and parallel tests](#retries-and-parallel-tests)
- [Plugin patterns](#plugin-patterns)
- [Engine boundary](#engine-boundary)
- [Migration checklist](#migration-checklist)
- [Related documentation](#related-documentation)

---

## Overview

- **Runner** — starts a run with a unique `RunID` and builds the planning config.
- **Case** — contributes the name, scheduling settings and selection rules.
- **Config** — holds the prepared `Attempt`. Its `Outcome` stays nil throughout execution.
- **Attempt sink** — receives a separate terminal value after completion or selection.

> **A returned test body does not establish success.** Native child tests and cleanup callbacks
> can still fail. Read the final status from [an attempt sink](#observe-final-attempts).

---

## Example

One sequential case registers a native cleanup. The body reads the prepared attempt.
The runner's sink receives the final outcome after the cleanup runs.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

func TestExecutionExample(t *testing.T) {

	// Only this sequential case writes the result.
	var result axiom.Attempt

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerRuntime(
			axiom.WithRuntimeAttemptSink(func(attempt axiom.Attempt) {
				result = attempt
			}),
		),
	)

	c := axiom.NewCase(axiom.WithCaseName("create user"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		fmt.Println("attempt:", cfg.Attempt.Number)
		fmt.Println("outcome available:", cfg.Attempt.Outcome != nil)

		cfg.T().Cleanup(func() {
			fmt.Println("native cleanup")
		})
	})

	// Go may deselect the subtest with -run.
	if result.Outcome != nil {
		fmt.Println("final status:", result.Outcome.Status)
	}
}
```

**Expected result**

```text
attempt: 1
outcome available: false
native cleanup
final status: passed
```

With [parallel execution](#retries-and-parallel-tests), delivery can happen after `RunCase` returns.
Use a concurrency-safe collector for shared results.

---

## Configuration

A [filter](#filtering-plugin) controls selection. [Skip](../skip) applies to cases that remain selected.

### Why there are three decisions

Suppose a run selects only cases from the `smoke` suite.

| Case                                                  | Decision          | Report result                      |
|-------------------------------------------------------|-------------------|------------------------------------|
| case assigned to another suite                        | `DecisionExclude` | absent                             |
| selected case explicitly disabled with `WithCaseSkip` | `DecisionSkip`    | skipped                            |
| selected runnable case                                | `DecisionRun`     | passed, failed, or runtime-skipped |

Use `Decision.Kind` in integrations. Reasons such as `dependency unavailable` and `suite does not match`
are diagnostic messages for people.

### Run, skip, and exclude

A `Decision` is an instruction resolved before submission to the engine. It is not the test result.

| Decision          | TestWrap | Hooks and body | Terminal `Outcome`         | Typical use                                  |
|-------------------|----------|----------------|----------------------------|----------------------------------------------|
| `DecisionRun`     | Yes      | Yes            | passed, failed, or skipped | ordinary selected test                       |
| `DecisionSkip`    | Yes      | No             | normally skipped           | selected test with unavailable functionality |
| `DecisionExclude` | No       | No             | nil                        | tag, environment, or inventory filter        |

#### Declarative skip

Use `Skip` when the case was selected and should appear in reports as skipped.

```go
testCase := axiom.NewCase(
	axiom.WithCaseName("temporarily unavailable"),
	axiom.WithCaseSkip(
		axiom.SkipBecause("dependency unavailable"),
	),
)
```

Runner-level skip is inherited. A Case can replace it or explicitly disable it with `WithSkipDisabled()`.

#### Filter exclusion

A filtering plugin can check for a matching label value with the standard library's `slices.Contains`.

```go
func SuiteFilter(suite string) axiom.Plugin {
	return func(cfg *axiom.Config) {
		if !slices.Contains(cfg.Meta.Labels["suite"], suite) {
			cfg.Attempt.Exclude("suite does not match")
		}
	}
}
```

The first exclusion wins, including an empty reason. Exclusion takes precedence over merged Skip, so
`WithSkipDisabled()` cannot undo a filter decision.

Reasons are diagnostic text. Consumers distinguish decisions through `Decision.Kind`, never by comparing reason
strings.

#### Runtime skip

Given a runner, case and `serviceUnavailable` check, the body can skip an attempt already in progress.

```go
runner.RunCase(t, testCase, func(cfg *axiom.Config) {
	if serviceUnavailable() {
		cfg.T().Skip("service unavailable")
	}
})
```

Execution has already entered `DecisionRun`. Deferred `AfterTest`, fixture teardown, wrapper defers, and native cleanup
still unwind. The terminal outcome is skipped unless the native test also failed. Failure takes precedence.

---

## Lifecycle

One `RunCase` invocation has one identity and may prepare several `Config` values.

### The model at a glance

```text
RunCase
├── planning Config     Attempt.Number = 0
│   └── resolves name, retry, and parallel scheduling
│
└── attempt Config      Attempt.Number = 1, 2, ...
    ├── plugins resolve Decision
    ├── execution engine runs or omits callbacks
    ├── scheduler emits case.retry if it will retry this attempt
    └── terminal Attempt is delivered to attempt sinks
```

`RunID` is shared by the planning Config and every retry. Each actual attempt has a fresh Config, Local state,
fixture cache, plugin installation, and one-based `Number`.

| Value                  | Available to                          | Outcome                                                               |
|------------------------|---------------------------------------|-----------------------------------------------------------------------|
| Prepared `cfg.Attempt` | Plugins, wrappers, hooks and the body | Always nil.                                                           |
| Terminal `Attempt`     | Attempt sinks                         | Set for a completed native test. Nil for an exclusion or deselection. |

`cfg.Attempt` is not rewritten at completion. This matters for wrappers such as `testtimeout`, whose body goroutine
may continue reading its Config after the native test has already finished.

### What executes

#### Ordinary run

```text
case.start
TestWrap enter
  BeforeTest
  body
  AfterTest
  fixture cleanup (LIFO by default)
TestWrap exit
case.finish
native child tests and testing.T.Cleanup finish
terminal Attempt → AttemptSink
```

`case.finish` closes Axiom's executable callback scope. It is not proof that child tests or native cleanup have
finished, and it does not contain the final status.

A normal callback return also does not imply success. The callback may have called `t.Error` or a child may fail later.

#### Declarative skip

```text
case.skip
TestWrap enter
  continuation calls t.Skip(reason)
TestWrap deferred work
native cleanup registered by wrappers
terminal Attempt { DecisionSkip, Outcome: skipped }
```

`BeforeTest`, the body, `AfterTest`, and fixture teardown never start. Reporting wrappers may create their result and
register their own cleanup. Execution-only wrappers should forward directly to `next` without starting workers,
timers, fixture setup, or leak detection.

#### Exclusion

```text
native Go subtest is created
└── t.Skip(reason) keeps it visible in go test output

no TestWrap
no hooks or body
case.excluded
terminal Attempt { DecisionExclude, Outcome: nil }
```

`case.excluded` is emitted after the native subtest ends. Its `*testing.T` is already finished, so observers must not register
cleanup on it.

A native `go test -run` deselection also produces no outcome. It retains the submitted decision
because Go omitted the callback.

#### Panic and cleanup rules

- Panics in `BeforeTest`, the body, or a TestWrap are converted into a native test failure.
- Panics in `AfterTest` or fixture teardown propagate. The [cleanup policy](../policies#cleanup-panics)
  determines whether the remaining fixture cleanups run after a cleanup panic.
- Once execution enters the body gate, deferred `AfterTest` and fixture teardown run on panic, `FailNow`, and runtime
  `SkipNow`.
- Final status is observed only after native children and cleanup can contribute failures.
- A sibling cleanup panic may start parent cleanup while another parallel attempt still has an active body,
  child subtest, or native cleanup. That unfinished attempt receives no terminal result.

---

## Events and terminal attempts

Raw events and attempt sinks answer different questions.

| API                      | Answers                                      | Final status?       |
|--------------------------|----------------------------------------------|---------------------|
| `WithRuntimeEventSink`   | What lifecycle fact happened?                | No                  |
| `WithRuntimeAttemptSink` | How did this attempt finish or get selected? | Yes, when delivered |

The main case events are listed below.

| Event           | Meaning                                              |
|-----------------|------------------------------------------------------|
| `case.start`    | selected Run attempt entered execution               |
| `case.finish`   | executable callbacks unwound. Native work may remain |
| `case.retry`    | scheduler chose to retry the failed attempt          |
| `case.panic`    | engine recovered a callback panic                    |
| `case.skip`     | selected declarative skip, emitted before TestWrap   |
| `case.excluded` | filter exclusion completed without a test outcome    |

### Observe final attempts

A reporter can ignore exclusions and native deselections before recording a result.

```go
func AttemptReporter(report func(axiom.Attempt)) axiom.Plugin {
	return func(cfg *axiom.Config) {
		cfg.Runtime.EmitAttemptSink(func(attempt axiom.Attempt) {
			switch attempt.Decision.Kind {
			case axiom.DecisionExclude:
				// Filtered: intentionally absent from test-result totals.
				return
			}

			if attempt.Outcome == nil {
				// Native deselection has no Go outcome.
				return
			}

			report(attempt)
		})
	}
}
```

The terminal value uses the same `Attempt` type as `cfg.Attempt`.

```go
type Attempt struct {
	RunID    string
	Number   int
	Outcome  *AttemptOutcome
	Decision Decision
}
```

`AttemptOutcome` contains the native status, Go test name, start time, and cleanup time. `CleanupAt` excludes any later
wait for a safe parent delivery boundary.

### Delivery rules

- Each attempt sink receives at most one terminal value per attempt.
- This is the engine's last notification for that attempt. Reporters can publish the complete event stream here.
- Normal completion delivers one value. Fatal process termination may deliver none.
- A sequential attempt normally delivers after its own `t.Run` completes.
- A parallel attempt may deliver later from a safe parent boundary, after `RunCase` has returned.
- There is no global ordering between parallel attempts.
- Sinks run in registration order for one result and must be concurrency-safe.
- Sinks are observational. Do not call test actions, `FailNow`, `SkipNow`, or register cleanup.
- Treat the Attempt and its Outcome as read-only.
- A timeout wrapper may leave its body goroutine running after terminal delivery. That goroutine keeps the immutable
  prepared `cfg.Attempt` and never observes the terminal Outcome through Config.

Incremental reporters should not postpone all persistence until the terminal sink. A process crash can prevent late
delivery. JUnit and teststats therefore keep provisional cleanup-time records and reconcile them from the terminal
Attempt when it arrives.

---

## Retries and parallel tests

A retry starts only when all four conditions hold.

```text
Decision == Run
Result.Kind == Completed
Outcome.Status == Failed
attempt number < MaxAttempts
```

Skips, exclusions, native deselections, passed attempts, and pending parallel attempts do not retry. A failed attempt
still makes the overall Go test fail even if a later retry passes.

The scheduler checks the native outcome after child tests and cleanup finish. When it schedules a retry,
it emits [`case.retry`](../events#cache-lookups-and-retries) for the failed attempt, delivers that
attempt's outcome to sinks and waits for the retry delay before preparing the next attempt.

### Parallel retry layout

Parallel retries use one native parallel container and sequential attempts inside it.

```text
parallel case container
├── attempt 1
├── attempt 2
└── attempt 3
```

Different Cases may still overlap. A first-attempt Skip or Exclude bypasses the parallel container and does not call
`t.Parallel`.

Use Axiom's Parallel options together with Retry. Calling `cfg.T().Parallel()` manually can suspend an attempt before
the engine reaches its retry decision. The engine later observes that attempt but does not wait while holding its
parent open and does not start another retry.

A native `-run` filter may omit the entire parallel container. In that case no attempt is submitted and no attempt
sink fires.

---

## Plugin patterns

Plugins can filter cases during installation or wrap the selected attempts during execution.

### Filtering plugin

Use `Exclude` for selection. This plugin uses `slices.Contains` from the standard library.

```go
func RequiredTag(tag string) axiom.Plugin {
	return func(cfg *axiom.Config) {
		if !slices.Contains(cfg.Meta.Tags, tag) {
			cfg.Attempt.Exclude("required tag is absent")
		}
	}
}
```

This keeps filtered cases out of Allure, JUnit, and teststats without parsing reason text.

### Reporting wrapper

A reporting wrapper may surround both `DecisionRun` and `DecisionSkip`.

```go
func LogReportingScope() axiom.Plugin {
	return func(cfg *axiom.Config) {
		cfg.Runtime.EmitTestWrap(func(next axiom.TestAction) axiom.TestAction {
			return func(current *axiom.Config) {
				current.T().Log("report: start")
				defer current.T().Log("report: finish")

				next(current)
			}
		})
	}
}
```

For `DecisionSkip`, `next` calls native `t.Skip`. Defers and wrapper-owned native cleanup still execute.

### Execution-only wrapper

Instrumentation that starts work must bypass skip and exclusion decisions.

```go
func WorkerScope() axiom.Plugin {
	return func(cfg *axiom.Config) {
		cfg.Runtime.EmitTestWrap(func(next axiom.TestAction) axiom.TestAction {
			return func(current *axiom.Config) {
				if current.Attempt.Decision.Kind != axiom.DecisionRun {
					next(current)
					return
				}

				current.T().Log("worker: start")
				defer current.T().Log("worker: stop")

				next(current)
			}
		})
	}
}
```

`testtimeout` and `testleaks` follow this pattern. Excluded attempts never enter either wrapper.

### Plugin installation rules

- Plugins run once on the planning Config and again on every prepared attempt Config.
- Planning has `Attempt.Number == 0` and emits no attempt lifecycle events.
- Axiom reads `Parallel` and `Retry` once after planning. Changing them on an attempt Config
  leaves the schedule, attempt limit and retry delay unchanged.
- Every Run, Skip, and Exclude decision uses a fresh one-based attempt Config.
- Runner plugins run before Case plugins.
- `Attempt.Exclude` is the only supported decision mutation during installation.
- After installation, `cfg.Attempt` is the immutable prepared snapshot.
- A plugin that directly replaces policies such as `cfg.Retry` must preserve their documented invariants. Axiom does
  not silently normalize plugin mutations afterward.

---

## Engine boundary

The private `internal/execution` engine owns native subtests, retries, parallel scheduling, skip gates
and terminal observation. It imports only the standard library. The root package adapts `Runner`, `Case`,
`Config`, fixtures and plugins through one entry point.

```go
execution.Run(parent, plan)
```

`Plan` sets the parallel mode, attempt limit and retry delay for the entire run.
The scheduler calls `Prepare(PrepareContext)` only when it needs a fresh attempt.

```go
type Spec struct {
	Name     string
	Decision Decision

	Bind func(*testing.T)

	Lifecycle Lifecycle
	Observer  Observer
}

type Lifecycle struct {
	Around func(func())

	Before  func()
	Body    func()
	After   func()
	Release func()
}

type Observer struct {
	OnEvent    func(Event)
	OnComplete func(Result)
}
```

- **Bind** attaches the native `*testing.T` when Go enters the subtest.
- **Lifecycle** runs the callbacks admitted by the attempt's decision. A policy skip enters only
  `Around`. An exclusion bypasses all lifecycle callbacks.
- **Observer** receives execution events through `OnEvent`. If the scheduler chooses to retry,
  `AttemptRetryScheduled` is the last event. `OnComplete` then delivers the terminal result.

| File                                                                         | Responsibility                                    |
|------------------------------------------------------------------------------|---------------------------------------------------|
| [`execution.go`](../../execution.go)                                         | adapt Axiom Configs, events, and terminal results |
| [`internal/execution/plan.go`](../../internal/execution/plan.go)             | scheduling and lazy preparation contract          |
| [`internal/execution/spec.go`](../../internal/execution/spec.go)             | definition of one prepared attempt                |
| [`internal/execution/lifecycle.go`](../../internal/execution/lifecycle.go)   | wrappers, hooks, body and release                 |
| [`internal/execution/observer.go`](../../internal/execution/observer.go)     | event and terminal result callbacks               |
| [`internal/execution/decision.go`](../../internal/execution/decision.go)     | Run, Skip, and Exclude instructions               |
| [`internal/execution/run.go`](../../internal/execution/run.go)               | parallel scheduling and retry decisions           |
| [`internal/execution/attempt.go`](../../internal/execution/attempt.go)       | native subtest, callback gate, and unwinding      |
| [`internal/execution/completion.go`](../../internal/execution/completion.go) | capture and deliver each result once              |
| [`internal/execution/event.go`](../../internal/execution/event.go)           | execution and scheduling facts                    |
| [`internal/execution/result.go`](../../internal/execution/result.go)         | terminal selection/result contract                |
| [`internal/execution/outcome.go`](../../internal/execution/outcome.go)       | native status and timing                          |

The engine does not replace `testing.T`, intercept its methods, recover arbitrary goroutine panics, or cancel
wrapper-owned goroutines.

---

## Migration checklist

Check these points when updating a plugin written against the previous lifecycle.

- Replace filtering assignments to `cfg.Skip` with `cfg.Attempt.Exclude(reason)`.
- Keep explicit feature disabling on `Skip`.
- Remove comparisons against skip reason strings.
- Use `Attempt.Decision.Kind` or `case.excluded` to identify filtering.
- Expect TestWrap to run for declarative Skip.
- Bypass execution-only instrumentation when `Decision.Kind != DecisionRun`.
- Remove separate `case.skip` result-creation workarounds that now duplicate reporting wrappers.
- Read final status from the Attempt passed to an attempt sink. `cfg.Attempt.Outcome` stays nil.
- Do not register cleanup from `case.excluded` or an attempt sink.
- Do not assume Skip uses the planning Config or attempt number zero.
- Keep provisional persistence when a process crash must not erase earlier completed work.

Core and affected plugin modules should be released together because these are intentional lifecycle changes.

---

## Related documentation

- [Skip](../skip) — inheritance, override semantics, and runtime skip.
- [Retry](../retry) and [Parallel](../parallel) — public scheduling options.
- [Runtime](../runtime) — wrappers and sinks.
- [Events](../events) — raw lifecycle facts.
- [Plugins](../plugins) — plugin installation and state ownership.
