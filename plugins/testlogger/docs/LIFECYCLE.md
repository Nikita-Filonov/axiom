# 📘 Logger Lifecycle

Each installation forwards records independently. A shared logger spans attempts, while a factory
can bind output to the current Go subtest.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Registration](#registration)
- [First use](#first-use)
- [Message delivery](#message-delivery)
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
| Concurrent first records        | Once per installation. Other callers wait for the factory.      |
| Retry                           | Once on first use in the new attempt.                           |
| Parallel attempts               | Each attempt can call the factory concurrently with the others. |
| Factory panics or returns nil   | Once. Every use in that installation repeats the panic.         |

If the factory calls `SkipNow` or `FailNow`, Go stops the calling goroutine through `runtime.Goexit`.
That installation discards records from waiting callers and subsequent calls, including cleanup.
The factory runs again on first use in a new attempt.

Handlers must support concurrent calls, including calls from the same attempt.

---

## Message delivery

For each `cfg.Log` call, Axiom sends the automatic event before it calls the log sinks.
Each installation uses its own logger and [attribute mappers](CONFIGURATION.md#log-attributes).

```text
cfg.Log → event sinks → log sink → get logger → check level → run mappers → logger.LogAttrs
```

- If the initial `logger.Enabled` check rejects the level, the plugin skips the mappers.
  `LogAttrs` checks the level again. A handler can also filter the completed record after mapping.
- Operation and artefact records bypass the mappers.
- Registered mappers may run concurrently, even within one attempt.
  Read the supplied log directly. Logging through the same plugin from a mapper would call it recursively.
- If a mapper panics, the current record is not written. The panic propagates to the caller,
  skipping later mappers and log sinks for that message.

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
Axiom emits the artefact event before calling the artefact sinks in registration order.
Filtering the record leaves the artefact unchanged. If the factory or handler panics while
logging it, the panic propagates and later sinks miss that artefact.

---

## Output cleanup

The caller owns the outputs. Flush and close shared outputs after all attempts finish.
For [parallel cases](../../../docs/parallel), use parent test cleanup because `RunCase` can return
before the subtests finish.

For an output created by the factory, register cleanup with `cfg.T().Cleanup`. Go runs cleanup
callbacks in reverse registration order. If another cleanup needs to log, register it after
the logger opens its output so it runs before the output closes.
