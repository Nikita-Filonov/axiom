# 📘 Glossary

Core concepts used throughout Axiom. Each term is intentionally defined briefly. Detailed explanations live in dedicated
documents ([/docs/case](./../../docs/case), [/docs/runner](./../../docs/runner), etc.).

---

## Key Entities

| Concept      | Description                                                                                                                                                                         |
|--------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **Case**     | Declarative definition of a single test: name, metadata, fixtures, retry policy, parameters, plugins, and execution behavior.                                                       |
| **Runner**   | Global test environment. Merges its configuration with a Case and executes it. Applies plugins, hooks, fixtures, retry logic, and parallelization settings.                         |
| **Suite**    | Optional grouping layer for related test cases. Provides a shared execution boundary for suite-level lifecycle, including correct `BeforeAll` and `AfterAll` semantics.             |
| **Config**   | Runtime object produced per test attempt. Represents merged Runner + Case configuration and provides access to fixtures, metadata, steps, hooks, plugins, context, and local state. |
| **Plugin**   | Function that configures test execution by registering behavior in `Config` and its `Runtime` (wraps, hooks, sinks, filters, instrumentation).                                      |
| **Package**  | `TestMain`-level lifecycle boundary. `axiom.RunPackage` binds one shared `Runner` to the whole test binary so `BeforeAll`, `AfterAll`, and resource cleanups fire once per package. |
| **Fixture**  | Dependency created on first access and cached for one attempt. Each retry starts with a fresh fixture cache.                                                                        |
| **Resource** | Lazily evaluated runner-scoped dependency. Created on first request, shared across all test cases and retries, and cleaned up automatically.                                        |
| **Policies** | Rules that govern how Axiom cleans up fixtures and resources and what runners share when joined.                                                                                    |
| **Cache**    | Standalone concurrent typed store with coordinated lazy creation. Shared by pointer, independent of test lifecycle, and does not own value cleanup.                                 |
| **Meta**     | Test metadata: owner, tags, epic, feature, severity, labels, stories, layers. Used for filtering, reporting, organization, and CI integration.                                      |
| **Retry**    | Configuration controlling how many times a test may re-run and the delay between attempts.                                                                                          |
| **Skip**     | Declarative mechanism to mark tests as skipped (static or dynamic).                                                                                                                 |
| **Hooks**    | Lifecycle callbacks: before/after test, subtest, or step. Used for logging, reporting, tracing, metrics, and instrumentation.                                                       |
| **Step**     | A named operation inside a test. Steps participate in reporting and trigger step-level hooks and wrappers.                                                                          |
| **Wraps**    | Middleware registered in `Runtime` that wraps test or step execution (`TestWrap` / `StepWrap`). Used by plugins for reporting, timing, retries, and instrumentation.                |
| **Context**  | Structured contextual values scoped to Runner or Case. Useful for passing environment data, request IDs, or framework-level information.                                            |
| **Local**    | Typed per-attempt store attached to `Config`. Used for runtime helpers and temporary state prepared by hooks and consumed by the test body.                                         |
| **Toolset**  | Typed helper bundle built into `Local` and consumed through `Use` or `Action`. Useful for assertions, clients, trace helpers, and other case-attempt runtime tools.                 |
| **Runtime**  | Execution runtime attached to `Config`. Acts as a behavior bus for test execution: wraps tests and steps, dispatches logs and artefacts, and connects plugins to execution flow.    |
| **Event**    | Raw fact emitted by Axiom for lifecycle moments such as start, finish, failed setup, or panic. Consumers interpret and aggregate events themselves.                                 |
| **Artefact** | Structured execution artifact (text, JSON, or bytes) emitted during a test. Consumed by runtime sinks for reporting, debugging, or persistence (e.g., Allure attachments).          |
| **Log**      | Structured log event emitted during test execution with a severity level. Dispatched via runtime log sinks to external logging or reporting systems.                                |
