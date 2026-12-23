# 📘 Glossary

Start with [Runner](../runner) and [Case](../case) to see how a test is defined and run.
The [documentation index](../README.md) lists all guides and examples.

---

## Key entities

| Concept       | Description                                                                                                      |
|---------------|------------------------------------------------------------------------------------------------------------------|
| **Case**      | A test definition with a name, inputs, metadata, dependencies and execution settings.                            |
| **Runner**    | The shared environment that combines its defaults with each case and executes it.                                |
| **Suite**     | A group of explicitly registered tests sharing one parent test and runner lifecycle.                             |
| **Config**    | The merged settings, active test and runtime state for one attempt.                                              |
| **Plugin**    | A function that configures a run by changing settings or registering wrappers, filters and sinks.                |
| **Package**   | A lifecycle boundary for tests sharing a runner across the whole Go test binary.                                 |
| **Execution** | The process of selecting, scheduling, running and observing a case.                                              |
| **Attempt**   | One numbered execution or selection of a case. Retries share the same run identity.                              |
| **Decision**  | The instruction to run, skip or exclude an attempt before execution.                                             |
| **Outcome**   | The final native test status and timing after child tests and cleanup finish.                                    |
| **Fixture**   | A dependency created on first use, cached for one attempt and cleaned up after its test hooks.                   |
| **Resource**  | A dependency created on first use, shared across cases and retries, and cleaned up when its runner finishes.     |
| **Policies**  | Rules for resource setup failures, fixture and resource cleanup, and sharing resources across runners.           |
| **Cache**     | A standalone concurrent store with typed keys and coordinated creation. Its owner handles cleanup.               |
| **Meta**      | Descriptive information such as owner, tags, feature, severity and labels for grouping, filtering and reporting. |
| **Params**    | Input data declared on a case and read by its test function.                                                     |
| **Parallel**  | A setting that lets Go schedule a case alongside other parallel tests.                                           |
| **Retry**     | The maximum number of attempts, including the first, and the delay between them.                                 |
| **Skip**      | A static or conditional rule that marks a selected case as skipped.                                              |
| **Hooks**     | Callbacks that run before or after a runner, attempt or step.                                                    |
| **Operation** | A named step, setup or teardown call with optional values visible to its wrappers.                               |
| **Step**      | A named action inside a test that triggers step hooks, wrappers and events.                                      |
| **Wraps**     | Functions that surround actions or decorate the test interface for reporting and instrumentation.                |
| **Context**   | Cancellation, deadlines and lightweight data such as the environment or request ID.                              |
| **Local**     | A typed store for helpers and temporary state that belong to one attempt.                                        |
| **Toolset**   | A typed bundle of helpers prepared for the current attempt and passed to the test body.                          |
| **Runtime**   | The wrappers and sinks that connect test execution to instrumentation and reporting.                             |
| **Sink**      | A callback that receives a value such as a log message, event or terminal attempt.                               |
| **Event**     | A raw fact about a lifecycle transition, failure or emitted value.                                               |
| **Artefact**  | Named output such as text, JSON or binary data that a reporter can save or attach.                               |
| **Assert**    | A structured description of a check, including the expectation, observed value or error.                         |
| **Log**       | A message with a severity level that sinks can filter, print or forward.                                         |
