# Changelog

User-facing changes to Axiom since 2026-03-26, reconstructed from the repository's commits and release tags. Core
versions and plugin versions are independent. The first core release in this period was `v0.15.0` on 2026-04-16.

## Core versions

### v1.28.0 — 2026-12-28

- Added typed values for [logs](docs/log/README.md#typed-values), [assertions](docs/assert/README.md#typed-values)
  and [artefacts](docs/artefact/README.md#typed-values) with `LogKey[T]`, `AssertKey[T]` and `ArtefactKey[T]`.
  Pass `key.Value(value)` to a constructor and read it in the corresponding sink with `Get` or `TryGet`.
  Automatic event payloads and JSON output stay unchanged.
- Specialized constructors apply caller options first, then set their required fields. For example,
  `NewWarningLog` always sets `LogLevelWarning` and `NewEqualAssert` preserves both operands.
  The last value for each key wins.
- **Breaking change for constructor function types** — plain-text log constructors and specialized assertion
  and artefact constructors now accept `...LogOption`, `...AssertOption` and `...ArtefactOption`, respectively.
  Existing direct calls still work. Update callback types or wrap the constructor, for example
  `func(text string) axiom.Log { return axiom.NewInfoLog(text) }`. The `Config` methods and `*Logf` signatures
  are unchanged.
- **Breaking change for `Log`, `Assert` and `Artefact` literals** — use named fields such as
  `axiom.Log{Text: "ready", Level: axiom.LogLevelInfo}` in place of positional literals.
  `Log` and `Assert` now contain maps and cannot be compared with `==` or used as map keys.
  Compare individual fields or group records by `LogLevel` or `AssertType`.

### v1.27.0 — 2026-12-27

- **Breaking change for [metadata](docs/meta)** — `Meta.Labels` and `WithMetaLabels` now use
  `map[string][]string`. Change `"team": "qa"` to `"team": {"qa"}` in map literals and iterate over
  each key's values when reading labels. Existing `WithMetaLabel("team", "qa")` calls still work.
  The function type is now `func(string, ...string) MetaOption`.
- Set multiple values in order with `WithMetaLabel("component", "login", "sessions")`. A later setting
  replaces all values for that key. Use `WithMetaLabel("component")` to clear inherited values.
- Added `Meta.Links`, `WithMetaLink` and `WithMetaLinks` for external references. Each `Link` has a URL
  and an optional name and type. Runner links come before case links. Use named fields in `Meta` literals.

### v1.26.0 — 2026-12-24

- `Config.Event` now fills [`EventContext`](docs/events/README.md#event-context) on each event sent to sinks.
  `Event.Context` identifies the case by name and optional ID. Retries share a `RunID` and have distinct
  `Attempt` numbers. JSON omits empty contexts, including those of runner and resource events.
- Added [typed event attributes](docs/events/README.md#typed-attributes) with `EventAttributeKey[T]` and
  `WithEventAttributes`. Go sinks can read values from `Event.Attributes` with `Get` or `TryGet`. JSON omits attributes.
- Added [event classification](docs/events/README.md#classifying-events) with `EventType.Group()` and predicates
  such as `IsStep()`, `IsLifecycle()`, `IsPanic()` and `IsFailure()`. Use `AttemptOutcome` for the final test status.
- Added [cache and setup events](docs/events/README.md#cache-lookups-and-retries). `fixture.cache.hit` and
  `resource.cache.hit` report reuse. `resource.setup.wait` marks a caller waiting for setup to finish.
  `resource.setup.retry` marks the start of a new setup after a failed or interrupted attempt.
- When the scheduler decides to retry, it emits `case.retry` for the failed attempt after native cleanup.
  The engine delivers the outcome to [attempt sinks](docs/execution/README.md#delivery-rules) last,
  before waiting for the retry delay.
- Fixed a missed retry when a plugin enabled [parallel execution](docs/parallel/README.md#lifecycle) only on
  an individual attempt. Axiom now resolves `Parallel` once during planning, alongside the retry limit and delay.
- **Breaking change for `Event`** — use named fields such as `axiom.Event{Type: axiom.EventTypeLog, Message: "ready"}`
  in place of positional literals. Events can no longer be compared with `==` or used as map keys.
  Compare individual fields instead. To count events by type, use `map[axiom.EventType]int`.

### v1.25.0 — 2026-12-23

- Added [cleanup policies](docs/policies/README.md#cleanup-order-and-priority) for fixtures and resources.
  Choose LIFO (default) or FIFO, assign priorities by name, and decide whether to stop at the first panic
  (default) or run the remaining callbacks before rethrowing it. Cases can override fixture cleanup settings.
- Added [resource join modes](docs/policies/README.md#resource-joins) to `Runner.Join`. `JoinModeInherit` (default)
  shares cached values and copies cleanups. `JoinModeFresh` starts with an empty cache. `JoinModeBorrow` shares
  cached values while the original runners retain cleanup responsibility.
- Added [per-resource setup policies](docs/policies/README.md#resource-setup). `SetupFailureModeCache` (default)
  keeps constructor errors for the runner's lifetime. `SetupFailureModeRetry` lets the next lookup retry setup
  without retrying the case. Successful values remain cached in both modes.
- Callers waiting on a resource constructor now receive a `setup aborted` error if the constructor panics
  or calls `runtime.Goexit`. The panic or exit still propagates to the caller running the constructor.
- **Breaking change for explicit function types** — `DefineResource`, `WithResource`, `WithRunnerResource` and
  `WithRunnerResourceKey` now accept resource options. Existing calls still compile. If you store one of these
  functions in an explicitly typed variable, add `...axiom.ResourceOption` as the final parameter of its type.

### v1.24.0 — 2026-12-14

- Added `NewDebugLogf`, `NewInfoLogf`, `NewWarningLogf`, `NewErrorLogf`, and `NewFatalLogf` to create log
  messages formatted with `fmt.Sprintf`. Emit them through `Config.Log`; existing constructors still accept plain text.
- Added `WithLogTextf(format, args...)` to set a formatted message through log options.

### v1.23.0 — 2026-12-10

- Added `Config.TB()`, `WrapTBAction`, `Runtime.EmitTBWrap`, and `WithRuntimeTBWrap` for opt-in decoration of
  testing methods. Each selected attempt builds one chain before test wrappers and hooks; earlier registrations
  are outermost. Retries build fresh chains, and planning, exclusions, and native deselections do not invoke factories.
- `Config.T()`, `RootT`, and `SubT` remain native `*testing.T` values. Existing integrations and engine lifecycle
  behavior are unchanged. See [TB decorators](docs/runtime/README.md#decorating-testingtb) for usage and boundaries.

### v1.22.0 — 2026-11-24

- Added `Attempt.Exclude(reason)` and typed Run, Skip, and Exclude decisions. Exclusion wins over inherited or
  case-level skip settings, and the first exclusion reason wins. Reasons remain diagnostic text rather than part of
  the decision contract.
- **Breaking:** replaced `Config.Execution` and the separate `AttemptResult` model with `Config.Attempt`.
  `RunID`, `Number`, and `Decision` are available before execution. The prepared Config remains immutable at
  completion; `Runtime.EmitAttemptSink` and `WithRuntimeAttemptSink` receive a separate terminal `Attempt` whose
  `Outcome` is populated after native cleanup and child tests finish.
- **Lifecycle change:** declaratively skipped cases now enter test wrappers so reporting integrations can create a
  skipped result. Test hooks, the body, and fixture setup or teardown do not run. Each selected skip receives a fresh,
  one-based attempt Config, including with Parallel and Retry.
- Added `DecisionExclude` and `case.excluded` for filters. Excluded cases remain visible as skipped native Go subtests,
  but do not enter test wrappers or contribute test results. Consumers can distinguish filtering without inspecting
  reason strings.
- Moved native subtest scheduling, retries, skip gates, parallel coordination, and terminal observation into the
  private `internal/execution` engine behind one Axiom adapter. The public Runner, Case, and `testing.T` entry points
  remain unchanged.
- Hardened abnormal completion: an unfinished parallel sibling is no longer reported as passed when another cleanup
  panics, timeout completion no longer mutates a Config still read by the body, and an invalid retry limit supplied by
  a plugin can no longer cause an unbounded retry loop.
- Final attempt sinks are observational and may run at a safe parent boundary after `RunCase` returns. Fatal process
  termination can still prevent delivery, so incremental reporters should retain earlier provisional persistence.
  See the [execution contract](docs/execution/README.md) and [JUnit lifecycle](plugins/testjunit/docs/LIFECYCLE.md).

### v1.21.0 — 2026-11-19

- Added immutable invocation-local `Operation` values for `Step`, `Setup`, and `Teardown`, with typed `OperationKey`
  handles and optional `WithOperationValue` arguments. Nested operations do not inherit values.
- **Breaking:** step, setup, and teardown runtime wrappers now receive `Operation` instead of a name string. Use
  `operation.Name()` to read the name. Ordinary two-argument operation calls still work, but interfaces and method-value
  assignments must account for the new variadic `...OperationOption` parameter.
- Updated `testallure` to the new wrapper signatures. Hook order, event payloads, and action signatures are unchanged.

#### Wrapper migration

Replace the first `string` parameter with `axiom.Operation` in step, setup, and teardown wrappers, then use
`operation.Name()` wherever the name is needed:

```go
// Before:
func(name string, next axiom.StepAction) axiom.StepAction
// After:
func(operation axiom.Operation, next axiom.StepAction) axiom.StepAction
```

Calls such as `cfg.Step(name, action)` still compile. Update interfaces and method-value assignments that declare the
old exact method signature to include `...axiom.OperationOption`, or adapt with
`func(name string, fn func()) { cfg.Step(name, fn) }`. The same applies to `Setup` and `Teardown`.
Plugin releases using these wrappers must depend on a core release with the Operation API.

### v1.20.0 — 2026-10-31

- Clarified that a failed retry attempt keeps the Go test run failed even if a later attempt passes, and documented
  command-level reruns with `gotestsum`.
- Clarified that `Config.Setup` and `Config.Teardown` execute at the call site; use hooks or fixture cleanup to schedule
  work around a test attempt.
- Expanded the plugin authoring and installation guides, including plugin lifecycle and state handling.
- This release changes documentation only; the core API and runtime behavior are unchanged from v1.19.0.

### v1.19.0 — 2026-10-01

- **Breaking:** `Runner.BuildConfig`, `Runner.ApplyStart`, and `Runner.ApplyFinish` are no longer exported. `RunCase`,
  `Suite`, and `RunPackage` own the runner lifecycle and build every `Config`; a plugin receives its `Config` from
  them.
- **Breaking:** other execution internals are no longer exported: `Config.Test`, `Config.ApplyPlugins`, the
  `Hooks.ApplyBefore*` and `Hooks.ApplyAfter*` methods, `Fixtures.Teardown`, `Resources.Teardown`, the `Runtime`
  dispatch methods (`Test`, `Step`, `Setup`, `Teardown`, `Log`, `Event`, `Assert`, `Artefact`), `Event.Normalize`,
  `NewLogEvent`, `NewAssertEvent`, `NewArtefactEvent`, `SuiteRunner.BuildSuite`, `NewSuiteConfig`, and
  `NewSuiteTestConfig`. Use the `Config` methods to emit logs, steps, events, assertions, and artefacts. Calling
  `cfg.Test` inside a test body re-ran `BeforeTest` and `AfterTest` hooks and fixture cleanup; write that code in the
  body directly.
- **Breaking:** `TestingSuite` can be satisfied only by embedding `Suite`. `Suite.SetRootT`, `Suite.SetSubT`, and
  `Suite.SetRunner` are no longer exported; the `RootT`, `SubT`, and `Runner` fields and `Suite.T` are unchanged.
- **Breaking:** removed the unused `Copy`, `Join`, and `Normalize` interfaces. The `Copy`, `Join`, and `Normalize`
  methods on configuration types are unchanged.
- **Breaking:** the `Cache` and `Cleanups` fields of `Fixtures` and `Resources` are no longer exported, and the
  `FixtureResult`, `ResourceResult`, `FixtureCleanup`, and `ResourceCleanup` types are removed. Values are built and
  cached only by `GetFixture` and `GetResource`, so writing the resource cache can no longer bypass its lock.
  `Registry` and the `New*`/`With*` constructors are unchanged. `GetFixture` now works on a zero `Fixtures` value.
- Added `Config.Execution` (`ID` and `Attempt`) for correlating the retries of one
  `RunCase` invocation, and a `case.skip` event for policy skips.
- CI checks plugins against the checked-out core through a Go workspace.

### v1.18.0 — 2026-10-01

- Added `Meta.Owner` and `WithMetaOwner` for a test's responsible person or team. Case metadata can override a Runner
  owner.

### v1.17.0 — 2026-09-26

- `ParamFixture.Default(params)` returns a `RunnerFixtureRegistrar` for registration with
  `axiom.WithRunnerFixtures(fixture.Default(params))`. Cases can select their own parameters with
  `axiom.WithCaseFixtures(fixture.For(params))`.

### v1.16.0 — 2026-09-25

- `Runner.Join` records its parent and overlay so tools can explain where merged runner settings came from.

### v1.15.0 — 2026-09-24

- Expanded documentation for the public API and plugins. This release primarily documents existing behavior.

### v1.14.0 — 2026-09-21

- Added `Cache` and typed `CacheKey[T]` with `Get`, `Set`, `Delete`, and coordinated `GetOrCreate`. The caller controls
  cache lifetime and cleanup.

### v1.13.0 — 2026-09-17

- Added case-level lifecycle hooks through `WithCaseHooks`.

### v1.12.0 — 2026-09-15

- Added `ParamFixture[P, T]`: a case selects a fixture variant with `For(params)`, and a runner can supply a default
  with `Default(params)`.
- Added `WithCaseFixtures` for registering typed fixture definitions on a case.

### v1.11.0 — 2026-09-11

- Added typed `ContextKey[T]` for storing and reading runner and case context values.

### v1.10.0 — 2026-09-11

- Added typed fixture and resource keys and definitions: `FixtureKey[T]`, `ResourceKey[T]`, `DefineFixture`, and
  `DefineResource`.

### v1.9.0 — 2026-08-22

- Expanded regression tests for fixtures, resources, parameters, metadata, and runtime execution.

### v1.8.0 — 2026-08-21

- Kept after-test hooks and fixture cleanup inside the test runtime wrapper, so reporting plugins can observe them
  before the attempt closes.
- Added lifecycle coverage for fixture cleanup, including failures and panics.

### v1.7.0 — 2026-07-24

- Moved case execution into a dedicated attempt flow. Each retry gets a fresh `Config`; skip and parallel policies are
  applied at the appropriate subtest boundary.

### v1.6.0 — 2026-06-29

- Added `RunPackage` and `RunPackageWith` to manage a runner's hooks and resources across multiple top-level Go tests.

### v1.5.0 — 2026-06-27

- Moved fixture and resource cleanup into their own lifecycle lists with reverse-order teardown.
- Added an explicit skip override so a case can disable a runner's skip setting.

### v1.4.0 — 2026-06-21

- Hardened fixture and resource lookup, runtime events, logs, assertions, and artefact handling.
- Added the independently versioned `testexplain` and `testtracing` plugins.

### v1.3.0 — 2026-06-17

- Added parallel configuration for suites and individual suite tests.

### v1.2.0 — 2026-06-17

- Added per-test suite configuration, including runner selection.

### v1.1.0 — 2026-06-17

- Extended typed toolset construction and its documentation.

### v1.0.0 — 2026-06-17

- Added typed `Local` state and `Toolset` support for per-attempt helpers.

### v0.18.0 — 2026-06-16

- Added `Config.T()` and suite access to the active `*testing.T`.

### v0.17.0 — 2026-06-15

- Reworked suites around explicitly registered tests and suite configuration.

### v0.16.0 — 2026-06-13

- Introduced the suite execution API and runner lifecycle cleanup for suite tests.

### v0.15.0 — 2026-04-16

- Added explicit parallel settings so a case can override a runner's parallel default, including disabling it.

## Independently versioned plugins

### testallure v0.51.0 — 2026-12-28

- Updated the minimum Axiom core dependency to `v1.28.0`.

### testassert v0.40.0 — 2026-12-28

- Updated the minimum Axiom core dependency to `v1.28.0`.

### testenv v0.13.0 — 2026-12-28

- Updated the minimum Axiom core dependency to `v1.28.0`.

### testexplain v0.28.0 — 2026-12-28

- Updated the minimum Axiom core dependency to `v1.28.0`.

### testflags v0.15.0 — 2026-12-28

- Updated the minimum Axiom core dependency to `v1.28.0`.

### testjunit v0.12.0 — 2026-12-28

- Updated the minimum Axiom core dependency to `v1.28.0`.

### testleaks v0.11.0 — 2026-12-28

- Updated the minimum Axiom core dependency to `v1.28.0`.

### testlogger v0.43.0 — 2026-12-28

- Updated the minimum Axiom core dependency to `v1.28.0`.
- Added [`WithLogAttributes` and `WithLogAttributeMapper`](plugins/testlogger/docs/CONFIGURATION.md#log-attributes)
  to pass `slog` fields on one message and map selected typed log values. Direct fields come first.
  Mappers run in registration order when the initial level check passes.
- Fixed [logger initialization](plugins/testlogger/docs/LIFECYCLE.md#first-use) when a factory calls
  `SkipNow` or `FailNow`. The attempt keeps its Go test result and cleanup can log without a panic.
- **Breaking change for positional `testlogger.Config` literals** — the new `LogAttributeMappers` field
  changes the struct layout. Use named fields such as `testlogger.Config{Logger: logger}`.

### testotel v0.12.0 — 2026-12-28

- Updated the minimum Axiom core dependency to `v1.28.0`.

### testquarantine v0.22.0 — 2026-12-28

- Updated the minimum Axiom core dependency to `v1.28.0`.

### teststats v0.45.0 — 2026-12-28

- Updated the minimum Axiom core dependency to `v1.28.0`.

### testtags v0.43.0 — 2026-12-28

- Updated the minimum Axiom core dependency to `v1.28.0`.

### testtimeout v0.23.0 — 2026-12-28

- Updated the minimum Axiom core dependency to `v1.28.0`.

### testtracing v0.28.0 — 2026-12-28

- Updated the minimum Axiom core dependency to `v1.28.0`.

### testlogger v0.42.0 — 2026-12-28

- Added [`WithLoggerFactory`](plugins/testlogger/docs/CONFIGURATION.md#per-attempt-logger) to create a logger
  on first use in each attempt. Use `cfg.T().Output()` to write to the current subtest. The last of
  `WithLogger` and `WithLoggerFactory` wins.
- Added `WithStepLogs()`, `WithSetupLogs()` and `WithTeardownLogs()` to log operation names at Info.
  [`WithArtefactLogs()`](plugins/testlogger/docs/CONFIGURATION.md#steps-and-artefacts) logs metadata and the
  full text or JSON payload at Debug. All four options are independent and off by default.
- **Breaking change for `testlogger.Config`** — replace positional literals such as `testlogger.Config{logger}`
  with `testlogger.Config{Logger: logger}`. The new `LoggerFactory` field makes the struct non-comparable.
  Compare individual settings and use a separate identifier for map keys.

### testallure v0.50.0 — 2026-12-27

- Updated the minimum Axiom core dependency to `v1.27.0`.
- Allure now receives one [label](plugins/testallure/docs/CONFIGURATION.md#case-metadata) per value.
  Keys are sorted, and values keep their order and duplicates.
- Custom links from `Meta.Links` appear after issue and test case links. Links with an empty URL are skipped.

### testassert v0.39.0 — 2026-12-27

- Updated the minimum Axiom core dependency to `v1.27.0`.

### testenv v0.12.0 — 2026-12-27

- Updated the minimum Axiom core dependency to `v1.27.0`.

### testexplain v0.27.0 — 2026-12-27

- Updated the minimum Axiom core dependency to `v1.27.0`.
- **Breaking change for snapshots** — `Meta.Labels` now maps each key to a list of values.
  Update readers of explanation JSON to handle multiple values per key and the new `Links` field.

### testflags v0.14.0 — 2026-12-27

- Updated the minimum Axiom core dependency to `v1.27.0`.

### testjunit v0.11.0 — 2026-12-27

- Updated the minimum Axiom core dependency to `v1.27.0`.

### testleaks v0.10.0 — 2026-12-27

- Updated the minimum Axiom core dependency to `v1.27.0`.

### testlogger v0.41.0 — 2026-12-27

- Updated the minimum Axiom core dependency to `v1.27.0`.

### testotel v0.11.0 — 2026-12-27

- Updated the minimum Axiom core dependency to `v1.27.0`.

### testquarantine v0.21.0 — 2026-12-27

- Updated the minimum Axiom core dependency to `v1.27.0`.

### teststats v0.44.0 — 2026-12-27

- Updated the minimum Axiom core dependency to `v1.27.0`.
- **Breaking change for [JSON files](plugins/teststats/docs/JSON-FORMAT.md)** — attempts and runs now use
  schema version 2. Each label is an array of strings, including single values. Cleared labels use `[]`.
  The optional `meta.links` field stores external links.
- `Load` skips v1 attempts and reports them in `LoadResult.Issues`. To migrate saved files, wrap each
  label value in an array (for example, `"team": ["qa"]`) and set `schema_version` to `2`.

### testtags v0.42.0 — 2026-12-27

- Updated the minimum Axiom core dependency to `v1.27.0`.

### testtimeout v0.22.0 — 2026-12-27

- Updated the minimum Axiom core dependency to `v1.27.0`.

### testtracing v0.27.0 — 2026-12-27

- Updated the minimum Axiom core dependency to `v1.27.0`.
- **Breaking change for snapshots** — `TraceRecord.Meta.Labels` now maps each key to a list of values.
  Read external links from `TraceRecord.Meta.Links`. The JSON tree format is unchanged.

### testallure v0.49.0 — 2026-12-24

- Updated the minimum Axiom core dependency to `v1.26.0`.
- **Breaking** — `Plugin` now accepts `testallure.ConfigOption`. Replace `testallure.Plugin(opts...)` with
  `testallure.Plugin(testallure.WithAllureOptions(opts...))` for native Allure options. `testallure.Plugin()`
  keeps the same defaults.
- Added [reporting options](plugins/testallure/docs/CONFIGURATION.md#plugin-options) to hide setup and teardown
  steps independently (`WithoutSetupSteps`, `WithoutTeardownSteps`), omit Axiom artefacts (`WithoutAttachments`)
  or disable automatic case and metadata mapping (`WithoutMetadata`).
- Allure now leaves `cfg.Context.Data` available for user data.

### testassert v0.38.0 — 2026-12-24

- Updated the minimum Axiom core dependency to `v1.26.0`.
- Added a [runnable example](plugins/testassert/example_test.go) that uses `cfg.Assert` to verify that a page
  size parses successfully and matches the expected value.

### testenv v0.11.0 — 2026-12-24

- Updated the minimum Axiom core dependency to `v1.26.0`.

### testexplain v0.26.0 — 2026-12-24

- Updated the minimum Axiom core dependency to `v1.26.0`.
- Fixed a race when taking a runner snapshot while parallel cases initialized shared resources.
- `RuntimeExplanation` now includes `TBWraps` and `AttemptSinks` in Go and `tbWraps` and `attemptSinks` in JSON.
  Use named fields in `RuntimeExplanation` literals.

### testflags v0.13.0 — 2026-12-24

- Updated the minimum Axiom core dependency to `v1.26.0`.

### testjunit v0.10.0 — 2026-12-24

- Updated the minimum Axiom core dependency to `v1.26.0`.
- **Breaking** — renamed `testjunit.Option` to `testjunit.ConfigOption`. Update explicit option types
  such as `[]testjunit.Option` to `[]testjunit.ConfigOption`. Calls using `With...` stay the same.

### testleaks v0.9.0 — 2026-12-24

- Updated the minimum Axiom core dependency to `v1.26.0`.
- **Breaking** — renamed `testleaks.Option` to `testleaks.ConfigOption`. Update explicit option types
  such as `[]testleaks.Option` to `[]testleaks.ConfigOption`. Calls using `With...` stay the same.

### testlogger v0.40.0 — 2026-12-24

- Updated the minimum Axiom core dependency to `v1.26.0`.
- **Breaking** — renamed `testlogger.Option` to `testlogger.ConfigOption`. Update explicit option types
  such as `[]testlogger.Option` to `[]testlogger.ConfigOption`. Calls using `With...` stay the same.

### testotel v0.10.0 — 2026-12-24

- Updated the minimum Axiom core dependency to `v1.26.0`.
- **Breaking** — renamed `testotel.Option` to `testotel.ConfigOption`. Update explicit option types
  such as `[]testotel.Option` to `[]testotel.ConfigOption`. Calls using `With...` stay the same.

### testquarantine v0.20.0 — 2026-12-24

- Updated the minimum Axiom core dependency to `v1.26.0`.
- **Breaking** — removed `testquarantine.NewConfig`. Pass options directly to `testquarantine.Plugin`.
  Custom options can still use `Config` and `ConfigOption`.

### teststats v0.43.0 — 2026-12-24

- Updated the minimum Axiom core dependency to `v1.26.0`.

### testtags v0.41.0 — 2026-12-24

- Updated the minimum Axiom core dependency to `v1.26.0`.
- **Breaking** — removed `testtags.NewConfig`. Pass options directly to `testtags.Plugin`.
  Custom options can still use `Config` and `ConfigOption`.

### testtimeout v0.21.0 — 2026-12-24

- Updated the minimum Axiom core dependency to `v1.26.0`.
- **Breaking** — removed `testtimeout.NewConfig`. Pass options directly to `testtimeout.Plugin`.
  Custom options can still use `Config` and `ConfigOption`.

### testtracing v0.26.0 — 2026-12-24

- Updated the minimum Axiom core dependency to `v1.26.0`.
- **Breaking** — replace `testtracing.Plugin(trace)` with `testtracing.Plugin(testtracing.WithTrace(trace))`.
  Use `WithTrace` to keep the full event history for snapshots and manual export.
- **Breaking** — removed `Trace.AppendToRecord`. Use `cfg.Event(event)` during an attempt to notify all event
  sinks. For trace-only annotations after the run, edit a copy returned by `Trace.Snapshot()`.
- `TraceRecord` now includes `Attempt` with the final outcome once available. Use named fields in struct literals.
- Added [execution trees](plugins/testtracing/docs/TREES.md) with `Trace.Trees()`. Each attempt has its own tree.
  The failed attempt includes `case.retry` when Axiom schedules another attempt.
- Use `Trace.WriteText` and `Trace.WriteJSON` for [manual export](plugins/testtracing/docs/OUTPUT.md#manual-export).
  For automatic output, `WithPrettyPrint` prints each tree and `WithOutputDir` saves one JSON file per attempt.
  `WithFailureOnly` limits automatic output to failures. `WithErrorHandler` receives output errors.

### testallure v0.48.0 — 2026-12-23

- Updated the minimum Axiom core dependency to `v1.25.0`.

### testassert v0.37.0 — 2026-12-23

- Updated the minimum Axiom core dependency to `v1.25.0`.

### testenv v0.10.0 — 2026-12-23

- Updated the minimum Axiom core dependency to `v1.25.0`.

### testexplain v0.25.0 — 2026-12-23

- Updated the minimum Axiom core dependency to `v1.25.0`.

### testflags v0.12.0 — 2026-12-23

- Updated the minimum Axiom core dependency to `v1.25.0`.

### testjunit v0.9.0 — 2026-12-23

- Updated the minimum Axiom core dependency to `v1.25.0`.

### testleaks v0.8.0 — 2026-12-23

- Updated the minimum Axiom core dependency to `v1.25.0`.

### testlogger v0.39.0 — 2026-12-23

- Updated the minimum Axiom core dependency to `v1.25.0`.

### testotel v0.9.0 — 2026-12-23

- Updated the minimum Axiom core dependency to `v1.25.0`.

### testquarantine v0.19.0 — 2026-12-23

- Updated the minimum Axiom core dependency to `v1.25.0`.

### teststats v0.42.0 — 2026-12-23

- Updated the minimum Axiom core dependency to `v1.25.0`.

### testtags v0.40.0 — 2026-12-23

- Updated the minimum Axiom core dependency to `v1.25.0`.

### testtimeout v0.20.0 — 2026-12-23

- Updated the minimum Axiom core dependency to `v1.25.0`.

### testtracing v0.25.0 — 2026-12-23

- Updated the minimum Axiom core dependency to `v1.25.0`.

### testallure v0.47.0 — 2026-12-14

- Updated the minimum Axiom core dependency to `v1.24.0`.

### testassert v0.36.0 — 2026-12-14

- Updated the minimum Axiom core dependency to `v1.24.0`.

### testenv v0.9.0 — 2026-12-14

- Updated the minimum Axiom core dependency to `v1.24.0`.

### testexplain v0.24.0 — 2026-12-14

- Updated the minimum Axiom core dependency to `v1.24.0`.

### testflags v0.11.0 — 2026-12-14

- Updated the minimum Axiom core dependency to `v1.24.0`.

### testjunit v0.8.0 — 2026-12-14

- Updated the minimum Axiom core dependency to `v1.24.0`.

### testleaks v0.7.0 — 2026-12-14

- Updated the minimum Axiom core dependency to `v1.24.0`.

### testlogger v0.38.0 — 2026-12-14

- Updated the minimum Axiom core dependency to `v1.24.0`.

### testotel v0.8.0 — 2026-12-14

- Updated the minimum Axiom core dependency to `v1.24.0`.

### testquarantine v0.18.0 — 2026-12-14

- Updated the minimum Axiom core dependency to `v1.24.0`.

### teststats v0.41.0 — 2026-12-14

- Updated the minimum Axiom core dependency to `v1.24.0`.

### testtags v0.39.0 — 2026-12-14

- Updated the minimum Axiom core dependency to `v1.24.0`.

### testtimeout v0.19.0 — 2026-12-14

- Updated the minimum Axiom core dependency to `v1.24.0`.

### testtracing v0.24.0 — 2026-12-14

- Updated the minimum Axiom core dependency to `v1.24.0`.

### testallure v0.46.0 — 2026-12-10

- Updated the minimum Axiom core dependency to `v1.23.0`.

### testassert v0.35.0 — 2026-12-10

- Updated the minimum Axiom core dependency to `v1.23.0`.

### testenv v0.8.0 — 2026-12-10

- Updated the minimum Axiom core dependency to `v1.23.0`.

### testexplain v0.23.0 — 2026-12-10

- Updated the minimum Axiom core dependency to `v1.23.0`.

### testflags v0.10.0 — 2026-12-10

- Updated the minimum Axiom core dependency to `v1.23.0`.

### testjunit v0.7.0 — 2026-12-10

- Updated the minimum Axiom core dependency to `v1.23.0`.

### testleaks v0.6.0 — 2026-12-10

- Updated the minimum Axiom core dependency to `v1.23.0`.

### testlogger v0.37.0 — 2026-12-10

- Updated the minimum Axiom core dependency to `v1.23.0`.

### testotel v0.7.0 — 2026-12-10

- Updated the minimum Axiom core dependency to `v1.23.0`.

### testquarantine v0.17.0 — 2026-12-10

- Updated the minimum Axiom core dependency to `v1.23.0`.

### teststats v0.40.0 — 2026-12-10

- Updated the minimum Axiom core dependency to `v1.23.0`.

### testtags v0.38.0 — 2026-12-10

- Updated the minimum Axiom core dependency to `v1.23.0`.

### testtimeout v0.18.0 — 2026-12-10

- Updated the minimum Axiom core dependency to `v1.23.0`.

### testtracing v0.23.0 — 2026-12-10

- Updated the minimum Axiom core dependency to `v1.23.0`.

### testallure v0.45.0 — 2026-11-29

- Added support for `axiom.WithMetaOwner` in Allure reports. The responsible person or team is recorded as the
  standard `owner` label.

### testallure v0.44.0 — 2026-11-24

- Declarative `WithCaseSkip` now enters the existing Allure wrapper and produces a `skipped` result without running
  hooks, fixtures, or the test body. Runtime skips continue to produce `skipped` results.
- Filter exclusions never enter the Allure lifecycle and produce no result. Added end-to-end coverage for selected,
  skipped, and excluded cases and removed the need for a separate `case.skip` reporting workaround.

### testassert v0.34.0 — 2026-11-24

- Updated the minimum Axiom core dependency to `v1.22.0`. The plugin API and assertion behavior are unchanged.

### testenv v0.7.0 — 2026-11-24

- Updated the minimum Axiom core dependency to `v1.22.0`. The plugin API and environment loading behavior are
  unchanged.

### testexplain v0.22.0 — 2026-11-24

- Updated the minimum Axiom core dependency to `v1.22.0`. The plugin API and explanation model are unchanged.

### testflags v0.9.0 — 2026-11-24

- Updated the minimum Axiom core dependency to `v1.22.0`. The plugin API and flag resolution behavior are unchanged.

### testjunit v0.6.0 — 2026-11-24

- Replaced parent-cleanup status rechecks with the core terminal attempt sink. JUnit continues to publish an
  incremental cleanup-time record, then updates its status and duration in place after confirmed native completion.
- Preserved error details and skip reasons during reconciliation, including parallel attempts and failures reported by
  late native cleanup.

### testleaks v0.5.0 — 2026-11-24

- Migrated retry correlation from `Config.Execution` to `Config.Attempt`.
- Execution-only leak detection now bypasses declarative skips and exclusions instead of starting instrumentation for
  a case whose hooks and body will not run.

### testlogger v0.36.0 — 2026-11-24

- Updated the minimum Axiom core dependency to `v1.22.0`. The plugin API and log formatting behavior are unchanged.

### testotel v0.6.0 — 2026-11-24

- Migrated span correlation attributes from `Config.Execution` to the immutable `Config.Attempt` identity.
- Updated policy-skip lifecycle handling for fresh, one-based attempt Configs.

### testquarantine v0.16.0 — 2026-11-24

- Updated the minimum Axiom core dependency to `v1.22.0`. The plugin API and quarantine matching behavior are
  unchanged.

### teststats v0.39.0 — 2026-11-24

- Migrated run IDs and attempt numbers from `Config.Execution` to `Config.Attempt`.
- Updated lifecycle documentation and persisted-state descriptions for the new prepared and terminal attempt model.

### testtags v0.37.0 — 2026-11-24

- Tag mismatches now call `Attempt.Exclude` instead of assigning `Skip`. Filtered cases remain visible in native Go
  output but do not create Allure, JUnit, or teststats results.
- Consumers no longer need to recognize tag filtering by comparing skip reason strings.

### testtimeout v0.17.0 — 2026-11-24

- Timeout instrumentation now bypasses non-Run decisions. Declarative skips still reach reporting wrappers but do not
  start a timeout worker.
- Added coverage for skipped cases and timeout bodies that keep reading immutable attempt identity after completion.

### testtracing v0.22.0 — 2026-11-24

- Updated policy-skip tracing for the fresh one-based attempt lifecycle. A skipped case produces one trace record with
  one `case.skip` event and does not execute its body.

### testallure v0.43.0 — 2026-11-23

- Updated `allure-go/commons` from `v1.2.1` to `v1.3.1`. Failures reported through `testallure.T(cfg)` now mark
  the active nested step and its parent steps as failed even when the test had already failed earlier.

### testjunit v0.4.0 — 2026-11-15

- **Breaking:** `Plugin` now accepts options only. Replace `Plugin(reporter, options...)` with
  `Plugin(WithReporter(reporter), options...)`. Without `WithReporter`, each plugin creates its own collector.
- Added `WithOutputFile` for synchronous XML snapshots after completed attempts and late status corrections.
  Output registration happens on plugin installation; constructing a plugin does not modify a shared reporter.
  Shared reporters update all registered output files, including changes from plugins without an output option.
  Automatic and manual file exports share a lock; snapshots use temporary-file replacement.
- Added `WithErrorHandler`; automatic export errors default to stderr logging and do not change test results.
  Existing `Reporter.Write` and `WriteFile` remain available for explicit export and error handling.
- Documented per-process output paths, partial reports, migration, and incremental export costs. Added coverage for
  concurrent shared reporters, retries, late cleanup failures, output errors, and recovery.

### teststats v0.37.0 — 2026-11-12

- Added `Stats.Elapsed()` to measure the span from the earliest completed attempt start to the latest end.
  Overlapping tests are counted once; gaps between retries and runs are included. Empty statistics return zero.
  The method also works with loaded and filtered results. Partial results use only retained completed attempts;
  this does not measure compilation, process startup, or the full CI job. The v1 JSON format is unchanged.

### teststats v0.36.0 — 2026-11-12

- **Breaking:** `Plugin` now accepts options only. Replace `Plugin(stats)` with `Plugin(WithStats(stats))`.
  Omitting `WithStats` creates one collector per plugin instance; in-memory queries and retry classification are unchanged.
- Added `WithOutputDir` for incremental, versioned JSON attempt and run snapshots, isolated by process and run.
  Attempts are published at start, after cleanup, and after parent cleanup reconciles late failures. Publication
  uses a synced temporary file and rename; completed snapshots survive later test-process termination.
- Added `WithErrorHandler` for export failures, which default to stderr logging and do not fail tests. Documented
  the v1 JSON Schema, partial results, derived run snapshots, and filesystem guarantees. Launch/package/process
  manifests and notification adapters are outside this export; no core changes are required.
- Added `Load(dir)` to restore statistics from attempt files in another process. `LoadResult` returns usable Stats,
  unfinalized attempts, per-file diagnostics, and an `Incomplete()` check. Stale run snapshots are ignored; malformed
  attempts and numbering gaps remain visible without discarding other results.
- Added `ProcessID` to Attempt and Run so equal run IDs from different processes stay separate. The original run IDs
  and v1 JSON format are preserved. Exported `AttemptState` and its lifecycle constants for loaded snapshots.
- Reorganized the plugin documentation into a short README and task-specific guides with Go examples, JSON files,
  lifecycle tables, and CI commands that preserve the test exit code.
- Separated JSON validation, attempt validation, and file loading. Added regression tests for malformed artifacts,
  default error logging, path resolution, and file failures that must preserve existing snapshots.

### testtimeout v0.14.0 — 2026-10-05

- Added `WithContextDeadline()` to give `Raw`, `DB`, `MQ`, and `RPC` contexts the same deadline as the case timeout.
  The contexts are canceled when the attempt finishes or times out; earlier parent deadlines still apply.
- An attempt that returns after its deadline is reported as timed out, including when it returns on context cancellation.

### testtracing v0.18.0 — 2026-10-02

- Repeated installation with the same `Trace` and `Config`, including on both
  Runner and Case, now registers one collector instead of creating duplicate
  records. Different traces and retry attempts remain independent, and repeated
  events are preserved. Use separate Trace collectors for independent copies of
  the event stream. Nil Trace and Config arguments now panic during installation.

### testjunit v0.1.0 — 2026-10-02

- Added the independent `testjunit` module. It exports executed and
  policy-skipped attempts as JUnit XML, including retry outcomes, timing, and
  available lifecycle failure messages. Its own recorder reconciles late test
  failures during parent cleanup and depends only on Axiom core. Reports can be
  written to an `io.Writer` or to a file after tests finish. Register it with
  `testjunit.Plugin(reporter, options...)`; suite options belong to each plugin
  installation, and a shared reporter groups results by suite name.

### testleaks v0.1.0 — 2026-10-02

- Added the independent `testleaks` module. It checks attempt-labeled goroutines
  after the test body and its later-registered cleanups, and reports explicitly
  tracked resources that were not released. It supports a grace period, exact
  function-name exclusions, and an `io.ReadCloser` tracking wrapper.

### testotel v0.1.0 — 2026-10-02

- Added the independent `testotel` module. It emits one OpenTelemetry span per
  case attempt or policy skip, correlates retries, records selected lifecycle
  events, and provides `Context(cfg)` for child spans. The caller owns the SDK
  and exporter.

### testenv v0.2.0 — 2026-10-02

- Moved resource configuration and its builder into `config.go`, and the
  environment snapshot into `envs.go`. The public API and behavior are unchanged.

### testflags v0.4.0 — 2026-10-02

- Moved flag and resource configuration into `config.go`. The public API and
  behavior are unchanged.

### testenv v0.1.0 — 2026-10-02

- Added the independent `testenv` module for typed environment variables shared
  through a lazy runner resource. Values are captured on first access; typed
  keys support required variables and defaults.

### testflags v0.3.0 — 2026-10-02

- Clarified the plugin documentation and moved resource construction into a
  dedicated method. The public API and behavior are unchanged.

### teststats v0.31.0 — 2026-10-01

- Replaced the old `CaseResult` and public counter fields with `Attempt`, `Run`,
  and `Summary`. The plugin now records policy skips, lifecycle failures, and
  timing through cleanup; groups retries by run ID and derives flaky status.
  `Stats.Record` and `Stats.Cases` are removed; use `Stats.Attempts()`,
  `Stats.Runs()`, and `Stats.Summary()` to read results. The collector is safe
  for concurrent use.

### testflags v0.1.0 — 2026-10-01

- Added typed CLI flag declarations with functional options and `FlagKey[T]` access.
- `axiom.WithRunnerResources(testflags.Resource())` registers a lazy shared snapshot for resource constructors,
  hooks, fixtures, and cases. Snapshots expose defaults and explicitly set values.

### Plugin release index

The table shows the first plugin version since 2026-03-26 and the latest version
documented here as of 2026-12-28. Plugin versions are independent of the core version.

| Plugin           | First version in period | Latest version     |
|------------------|-------------------------|--------------------|
| `testallure`     | `v0.13.0`               | `v0.51.0`          |
| `testassert`     | `v0.10.0`               | `v0.40.0`          |
| `testenv`        | `v0.1.0`                | `v0.13.0`          |
| `testexplain`    | `v0.1.0`                | `v0.28.0`          |
| `testflags`      | `v0.1.0`                | `v0.15.0`          |
| `testjunit`      | `v0.1.0`                | `v0.12.0`          |
| `testleaks`      | `v0.1.0`                | `v0.11.0`          |
| `testlogger`     | `v0.12.0`               | `v0.43.0`          |
| `testotel`       | `v0.1.0`                | `v0.12.0`          |
| `testquarantine` | `v0.1.0`                | `v0.22.0`          |
| `teststats`      | `v0.13.0`               | `v0.45.0`          |
| `testtags`       | `v0.13.0`               | `v0.43.0`          |
| `testtimeout`    | `v0.1.0`                | `v0.23.0`          |
| `testtracing`    | `v0.1.0`                | `v0.28.0`          |

Notable plugin changes in this period:

- `testexplain` and `testtracing` first shipped on 2026-06-21. `testexplain` gained more detailed explanations of merged
  runners and case execution in `v0.12.0` (2026-09-25).
- `testallure` switched to the official `allure-framework/allure-go` integration in `v0.20.0` (2026-07-28). Later
  releases added lifecycle coverage and assertion failure reporting through `testallure.T(cfg)`.
- `testquarantine` and `testtimeout` first shipped in `v0.1.0` on 2026-09-11.

For plugin-specific configuration and limitations, see each plugin's `README.md` under `plugins/`.
