# 📘 Plugins

A `Plugin` configures one [Config](../config) at a time. Use it to change merged settings or
register wrappers and sinks. For installation instructions, see the [plugin and resource index](../../plugins).

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Testing and documentation](#testing-and-documentation)

---

## Overview

- **Default** — no plugins are installed.
- **Runner** — `WithRunnerPlugins` installs shared plugins first, in registration order.
- **Case** — `WithCasePlugins` adds plugins after the runner's plugins.
- **Config** — each installation receives the current `*Config` and can register callbacks on `cfg.Runtime`.

> **Installation also runs during planning.** Register the work in the plugin and start it inside
> the hook or wrapper that owns it.

---

## Example

The first plugin measures elapsed time. The second changes the name that Go displays for a case.

### Example: timing a test body

The plugin registers a test wrapper. It starts the clock on entry and uses `defer` to report elapsed
time even when the body panics.

```go
package example_test

import (
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
)

func TimingPlugin() axiom.Plugin {
	return func(cfg *axiom.Config) {
		cfg.Runtime.EmitTestWrap(func(next axiom.TestAction) axiom.TestAction {
			return func(current *axiom.Config) {
				// Installation may run during planning. Start timing only on entry.
				start := time.Now()
				defer func() {
					if t := current.T(); t != nil {
						t.Logf("test wrapper took %s", time.Since(start))
					}
				}()
				next(current)
			}
		})
	}
}

func TestTimed(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(TimingPlugin()),
	)

	c := axiom.NewCase(axiom.WithCaseName("timed"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Step("work", func() { cfg.T().Log("working") })
	})
}
```

**Expected result**

With `go test -v`, the test logs `working` followed by `test wrapper took …`.

- The interval includes hooks, the test body and fixture cleanup. It ends before later `testing.T.Cleanup` callbacks.
- A declarative skip still enters the wrapper. An exclusion bypasses it.
- The plugin uses Axiom core and the standard library. Integrations with external dependencies live in
  their own Go modules under `plugins/`.

### Example: decorating a case name

A plugin can also change the current `Config` directly. This function can be added to the example above.

```go
func PrefixName(prefix string) axiom.Plugin {
	return func(cfg *axiom.Config) {
		cfg.Case.Name = prefix + cfg.Case.Name
	}
}
```

Use it with `axiom.WithCasePlugins(PrefixName("[smoke] "))`. Each build starts from the declared
case, so every retry sees `[smoke] timed`. The original name stays `timed`.

---

## Configuration

Use `WithRunnerPlugins` for shared behavior and `WithCasePlugins` for one scenario.

### Plugin contract

An `axiom.Plugin` is a `func(*axiom.Config)`. Each invocation can change merged settings or register
[Runtime](../runtime) wrappers and sinks. Keep installation cheap and free of irreversible work.

Axiom normalizes settings before installation. A plugin that replaces a policy such as [Retry](../retry)
directly must preserve its invariants. Axiom does not normalize the replacement afterwards.

### Choosing an extension point

| Need                                             | Use                                                          |
|--------------------------------------------------|--------------------------------------------------------------|
| Change metadata or skip policy before execution  | Mutate the current `Config` during installation.             |
| Decorate testing methods used by assertions      | Register `cfg.Runtime.EmitTBWrap`. Callers use `cfg.TB()`.   |
| Surround a test, step, setup, or teardown action | Register the corresponding `cfg.Runtime.Emit*Wrap` callback. |
| Observe events, logs, assertions, or artefacts   | Register the corresponding `cfg.Runtime.Emit*Sink` callback. |
| Observe final outcomes and selection decisions   | Register `cfg.Runtime.EmitAttemptSink`.                      |
| Exclude a case by a filter                       | Call `cfg.Attempt.Exclude(reason)` during installation.      |
| Share a lazy value across a Runner's tests       | Define a [runner resource](../resource) for that value.      |

The [Runtime guide](../runtime) describes the wrapper and sink signatures. Earlier wrappers are outermost. Sinks
receive values in registration order. Calling `cfg.Step`, `cfg.Setup`, or other test actions during installation runs
them too early. Execution wrappers can use them later. Attempt sinks are observational and must not run test actions
or register cleanup. Terminal attempts can arrive after the attempt's T has finished.

For complete implementations, see [teststats' event recorder](../../plugins/teststats/plugin.go) and
[testtracing's test wrapper](../../plugins/testtracing/plugin.go).

---

## Lifecycle

```text
RunCase
├── planning Config → install runner plugins → install case plugins → resolve scheduling
└── attempt Config  → install runner plugins → install case plugins → run, skip or exclude
```

### Lifecycle and state

- **Planning versus attempts.** `cfg.Attempt.Number` is zero on the planning `Config` and one-based on attempts.
  `cfg.T()` can return the root `*testing.T` during planning, so it does not identify a running attempt. An event sink
  and test wrapper observe a policy skip on a fresh, one-based attempt Config. Planning emits no attempt events.
- **Scheduling.** Set [Parallel](../parallel#lifecycle) and [Retry](../retry) during planning.
  Changes on later Configs apply only to those Configs. The scheduler keeps the original plan.
- **Prepared versus terminal attempts.** During installation, a filter may call `cfg.Attempt.Exclude`. After
  installation, the submitted `cfg.Attempt` is an immutable prepared snapshot and its `Outcome` remains nil. Consume
  final status from the `Attempt` passed to an attempt sink. Do not wait for or poll it through `Config`.
- **Repeated installation.** Applying the same plugin at Runner and Case level can register callbacks twice on one
  `Config`. Decide and document whether that is intentional. If one registration is required, keep a typed
  `Config.Local` marker in `installation.go`, named with the full plugin import path. Scope it to the collector too
  when separate collectors should receive independent records.
  See [testtracing's installation](../../plugins/testtracing/installation.go).
- **Ownership and concurrency.** Attempt-local mutable state belongs on its `Config`. Synchronize collectors shared
  by parallel attempts. `Config.Local` is not safe for concurrent mutation. Register cleanup when the attempt runs.
  `testing.T.Cleanup` executes callbacks in reverse registration order.
- **Timing and failures.** The body may panic or call `FailNow` or `SkipNow`. Use `defer` or cleanup for state that must
  be released. A failure reported after a plugin's final cleanup cannot change a result that it already published.
  Reporting plugins should document that limit.

Execution-only wrappers must bypass instrumentation for a policy skip. Check the decision inside the returned
action, after all plugins have configured the attempt. Then forward to `next` without starting workers or acquiring
fixtures. Reporting wrappers can surround that continuation and register their own native cleanup. See the
[execution contract and migration notes](../execution) for the complete skip, exclusion, and outcome protocol.

For plugins that observe both Runner and Case scopes, test the order and option precedence explicitly. The first
installation may win for one collector, while two different collectors may both be valid.

---

## Testing and documentation

Give a new plugin its own `go.mod`, tests, and README. Document what it observes, changes, and owns, including option
precedence, duplicate installation, cleanup, and concurrency behavior. Keep runnable examples alongside the code.

Use `testify/assert` and `testify/require` in tests as required by [CONTRIBUTING.md](../../CONTRIBUTING.md). Cover
planning and attempt Configs, Runner and Case application, skips, retries, failures, cleanup, and parallel execution
where relevant. Run `go vet ./...`, `go test -race ./...`, and `go test -cover ./...` from the plugin's module
directory. Each production package must reach 100.0% statement coverage.
