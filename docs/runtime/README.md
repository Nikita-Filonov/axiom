# 📘 Runtime

`Runtime` connects test execution to wrappers and sinks. Wrappers surround an action; sinks receive logs, assertions,
artefacts, or events. Use them to add reporting, logging, or instrumentation to a test.

## 📑 Table of Contents

- [Configuring runtime](#configuring-runtime)
- [Wrappers and sinks](#wrappers-and-sinks)
- [Execution order](#execution-order)
- [Decorating testing.TB](#decorating-testingtb)
- [Operation values](#operation-values)
- [Scope and ownership](#scope-and-ownership)

## Configuring runtime

Register shared behavior on a `Runner` and case-specific behavior on a `Case`:

```go
runner := axiom.NewRunner(
	axiom.WithRunnerRuntime(
		axiom.WithRuntimeStepWrap(func(step axiom.Operation, next axiom.StepAction) axiom.StepAction {
			return func() {
				fmt.Println("step:", step.Name())
				next()
			}
		}),
		axiom.WithRuntimeLogSink(func(log axiom.Log) {
			fmt.Println(log.Level, log.Text)
		}),
	),
)

runner.RunCase(t, axiom.NewCase(axiom.WithCaseName("create user")), func(cfg *axiom.Config) {
	cfg.Step("Send request", func() {
		cfg.Log(axiom.NewInfoLog("request sent"))
	})
})
```

`WithCaseRuntime` accepts the same options. A plugin registers callbacks on the attempt's `cfg.Runtime` using methods
such as `EmitStepWrap` and `EmitLogSink`.

## Wrappers and sinks

| Registration              | Receives                           | Purpose                                           |
|---------------------------|------------------------------------|---------------------------------------------------|
| `WithRuntimeTBWrap`       | `next testing.TB`                  | Decorate the test returned by `cfg.TB()`          |
| `WithRuntimeTestWrap`     | `next TestAction`                  | Surround the attempt's executable lifecycle       |
| `WithRuntimeStepWrap`     | `Operation`, `next StepAction`     | Surround a `cfg.Step` action                      |
| `WithRuntimeSetupWrap`    | `Operation`, `next SetupAction`    | Surround a `cfg.Setup` action                     |
| `WithRuntimeTeardownWrap` | `Operation`, `next TeardownAction` | Surround a `cfg.Teardown` action                  |
| `WithRuntimeLogSink`      | `Log`                              | Receive structured messages                       |
| `WithRuntimeAssertSink`   | `Assert`                           | Receive assertion facts                           |
| `WithRuntimeArtefactSink` | `Artefact`                         | Receive attachments and other outputs             |
| `WithRuntimeEventSink`    | `Event`                            | Receive raw execution facts                       |
| `WithRuntimeAttemptSink`  | `Attempt`                          | Receive terminal attempts and selection decisions |

An action wrapper returns an action and calls `next` inside it. Use `defer` for work that must run when the action exits,
including during panic or `FailNow`:

```go
axiom.WithRuntimeTestWrap(func(next axiom.TestAction) axiom.TestAction {
	return func(cfg *axiom.Config) {
		started := time.Now()
		defer func() { fmt.Println("elapsed:", time.Since(started)) }()
		next(cfg)
	}
})
```

`Setup` and `Teardown` execute immediately at the call site. To schedule work before or after a test, use
[hooks](../hooks) or [fixture cleanup](../fixture).

## Execution order

Each attempt receives runtime callbacks merged from the Runner and Case, followed by callbacks registered by plugins.
Earlier wrappers are outermost; sinks receive values in registration order.

Test wrappers enclose test hooks and fixture cleanup:

```text
case.start event
  Build TB decorators (last registered first)
  TestWrap enter
    BeforeTest hooks
    test action
    AfterTest hooks
    fixture cleanups (LIFO by default)
  TestWrap exit
case.finish event
```

For a declarative skip, `case.skip` replaces `case.start/finish`. TB decorators and TestWrap still run, but the continuation calls
`t.Skip` before hooks, the body, or fixture teardown. Wrapper defers and registered native cleanup execute normally.
Excluded cases execute no wrappers or hooks. See [execution](../execution) for decisions and final attempt results.

`case.finish` closes the executable scope, before native children and cleanup necessarily finish. Use
`WithRuntimeAttemptSink` and `Attempt.Outcome` for final native outcomes. Attempt sinks are observational: they
must not run test actions, call FailNow/SkipNow, or register cleanup, and must be safe across parallel attempts.
The attempt passed to the sink is a separate terminal value; `cfg.Attempt` remains the immutable prepared snapshot
with a nil `Outcome`.

This keeps attempt-level instrumentation active while hooks and cleanups emit steps or artefacts. `AfterTest` and
fixture cleanup run even if the body or `BeforeTest` panics. Axiom records a recovered body or `BeforeTest` panic as a
case failure. Panics from `AfterTest` or fixture cleanup propagate to the caller. Deferred cleanup also runs on
`SkipNow` and `FailNow`.

Step wrappers surround the step action, inside its hooks:

```text
step.start event
  BeforeStep hooks
    StepWrap enter
      step action
    StepWrap exit
  AfterStep hooks
step.finish event
```

Setup and teardown have their own wrappers and lifecycle events, without step hooks.
See [events](../events) for the event stream and [hooks](../hooks) for lifecycle callbacks.

## Decorating testing.TB

`cfg.T()` remains the native `*testing.T`. `cfg.TB()` exposes the same test through optional decorators:

```go
require.NoError(cfg.TB(), err) // Assertion methods go through decorators.
allure.Wrap(cfg.T(), body)    // APIs requiring *testing.T keep working.
```

A plugin can intercept a method by embedding `testing.TB` and defining that method:

```go
func PrefixLogs(prefix string) axiom.Plugin {
	return func(cfg *axiom.Config) {
		cfg.Runtime.EmitTBWrap(func(next testing.TB) testing.TB {
			return &prefixedTB{
				TB:     next,
				prefix: prefix,
			}
		})
	}
}

type prefixedTB struct {
	testing.TB
	prefix string
}

func (t *prefixedTB) Logf(format string, args ...any) {
	t.Helper()
	t.TB.Logf("%s%s", t.prefix, fmt.Sprintf(format, args...))
}

// Register the plugin on a runner or case.
runner := axiom.NewRunner(
	axiom.WithRunnerPlugins(PrefixLogs("[api] ")),
)
runner.RunCase(t, axiom.NewCase(), func(cfg *axiom.Config) {
	cfg.TB().Logf("status=%d", 200) // [api] status=200
	cfg.T().Logf("native log")     // Bypasses decorators.
})
```

For two registrations, method calls flow through the first decorator, then the second, then the native test.
Factories run in reverse registration order to build this chain. They must return a non-nil `testing.TB`;
returning nil panics and fails the attempt. Use `next` inside a decorator, not `cfg.TB()`, which would re-enter
the outer chain.

| Moment                                                                     | `cfg.TB()`                             |
|----------------------------------------------------------------------------|----------------------------------------|
| Plugin installation, `case.start` / `case.skip`, or decorator construction | Native `cfg.T()`; no lazy construction |
| Test wrappers, hooks, body, and cleanup                                    | The same completed decorator chain     |
| Config without a native test                                               | `nil`                                  |

Each selected attempt builds its own chain, including declarative skips. Planning, excluded cases, and subtests
deselected by Go's `-run` do not invoke factories. Without decorators, `cfg.TB()` returns the native test.
Factories may register cleanup on `next`; callbacks registered later by the body run first (Go's LIFO order).
Register decorators before execution. Later registrations do not rebuild the current chain.

Allocate mutable state inside the factory for isolation between cases and retries. The chain is available for
concurrent reads once test wrappers start; synchronize mutable state inside decorators used by worker goroutines.
Do not read `cfg.TB()` concurrently with factory construction.

Embedding delegates methods you do not override. Overriding `Errorf` does **not** intercept native `Error`, `Fatalf`,
or internal calls from other methods. A failure-policy plugin must handle the related methods explicitly. Native
failures, engine decisions, and final attempt outcomes are not rewritten by TB decorators. An xfail policy also
needs reporter integration: a cleanup-time decision may happen after a reporter's provisional snapshot.

## Operation values

`Operation` describes one `Step`, `Setup`, or `Teardown` call. It contains a human-readable name and optional typed
values. A library can use these values to describe an operation's purpose independently of its display text.

Define a key in the library that owns its meaning, using a package-qualified name:

```go
var roleKey = axiom.NewOperationKey[string]("example/validation.role")

cfg.Step("Verify response", check, roleKey.Value("check"))
cfg.Setup("Prepare data", prepare, roleKey.Value("prepare"))
cfg.Teardown("Remove data", cleanup, roleKey.Value("cleanup"))
```

Values are optional: `cfg.Step(name, action)` is sufficient for an ordinary named step.
An installed plugin reads values from the operation supplied to its wrapper:

```go
func LoggingPlugin() axiom.Plugin {
	return func(cfg *axiom.Config) {
		cfg.Runtime.EmitStepWrap(func(step axiom.Operation, next axiom.StepAction) axiom.StepAction {
			return func() {
				if role, ok := roleKey.TryGet(step); ok && role == "check" {
					cfg.Log(axiom.NewInfoLog(step.Name()))
				}
				next()
			}
		})
	}
}
```

Keys with the same name and Go type identify the same value. Use `TryGet` for optional values and `Get` when a value
is required:

| Key method              | Free function                        | Result                      |
|-------------------------|--------------------------------------|-----------------------------|
| `key.Value(value)`      | `WithOperationValue(key, value)`     | Option for one operation    |
| `key.TryGet(operation)` | `GetOperationValue(operation, key)`  | Value and presence flag     |
| `key.Get(operation)`    | `MustOperationValue(operation, key)` | Value, or panic when absent |

## Scope and ownership

Operation values belong to one call. Nested operations receive their own values without inheritance. Options are
applied in order before lifecycle events and hooks; the last value for a key wins. All wrappers for that call receive
the resulting operation.

An operation's name and value entries are immutable, so wrappers can retain the operation after execution. Payloads
are stored without deep copying: shared maps, slices, and pointers remain the caller's responsibility. Concurrent calls
have independent operation storage; shared payloads and callbacks still need appropriate synchronization.

Use operation values for per-call information and `Config.Local` or `Config.Context` for attempt-level state.
A plugin can capture its installation `cfg` when it needs that state. Operation values are delivered to wrappers;
hooks, logs, and events do not automatically receive them.
