# 📘 Logger Lifecycle

Each installation forwards records independently. A shared logger spans attempts, while a factory
can bind output to the current Go subtest.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Registration](#registration)
- [First use](#first-use)
- [Operation order](#operation-order)
- [Output cleanup](#output-cleanup)

---

## Registration

`Plugin` applies its options once. Axiom installs runner plugins before case plugins.
Installation alone neither calls the factory nor writes a record.

| Registration                                  | Records before level filtering                        |
|-----------------------------------------------|-------------------------------------------------------|
| `WithStepLogs()` twice in one `Plugin` call   | One record per step that reaches the wrapper.         |
| The same plugin on the runner and the case    | Two records for each selected message or operation.   |
| Steps on the runner and artefacts on the case | Two per `cfg.Log`, one per step and one per artefact. |

---

## First use

With [a factory](CONFIGURATION.md#per-attempt-logger), the first `cfg.Log`, enabled operation or
enabled artefact creates the logger. This can happen in an outer test wrapper before it calls
`next(cfg)`. Level filtering happens afterwards, so even a filtered Debug record can trigger creation.

| Scenario                        | Factory calls                                                   |
|---------------------------------|-----------------------------------------------------------------|
| No selected records             | None.                                                           |
| Concurrent first records        | Once per installation. All callers use the same result.         |
| Retry                           | Once on first use in the new attempt.                           |
| Parallel attempts               | Each attempt can call the factory concurrently with the others. |
| Factory panics or returns nil   | Once. Every use in that installation repeats the panic.         |

Handlers must support concurrent calls, including calls from the same attempt.

---

## Operation order

Enabling `WithStepLogs()` places the log record in the [wrapper chain](../../../docs/runtime#execution-order).

```text
BeforeStep → outer wrappers → log the step name → inner wrappers → step action
```

Setup and teardown follow the same order without step hooks. If an outer wrapper skips the call,
the logger sees no operation.

If the factory or handler panics while logging the name, the plugin still calls the next wrapper
or action once. Axiom reports the logging panic if the action returns normally. If the action
also panics, its panic takes precedence. Calling `SkipNow` or `FailNow` while logging stops execution
before the action starts.

Operation and artefact records go directly to `slog` without extra `cfg.Log` calls.
Other plugins still receive the original events and artefacts.

---

## Output cleanup

The caller owns the outputs. Flush and close shared outputs after all attempts finish.
For [parallel cases](../../../docs/parallel), use parent test cleanup because `RunCase` can return
before the subtests finish.

For an output created by the factory, register cleanup with `cfg.T().Cleanup`. Go runs cleanup
callbacks in reverse registration order. If another cleanup needs to log, register it after
the logger opens its output so it runs before the output closes.
