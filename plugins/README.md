# Axiom Plugins and Resources

Each module extends Axiom without adding dependencies to the core. Modules have independent versions,
installation instructions and runnable examples.

---

## 📑 Table of Contents

- [Modules](#modules)
- [Installation](#installation)
- [Writing a plugin](#writing-a-plugin)

---

## Modules

- **🟣 [testallure](./testallure)** — write Allure results with steps, metadata and attachments.
- **📝 [testlogger](./testlogger)** — forward logs and optionally operation names and artefacts to Go's `log/slog`.
- **📊 [teststats](./teststats)** — count runs and attempts, including skips and cleanup failures, classify flaky runs and save JSON.
- **🔎 [testtracing](./testtracing)** — inspect raw events, print execution trees and export each attempt as JSON.
- **🔭 [testotel](./testotel)** — export attempt spans and lifecycle events through your OpenTelemetry tracer provider.
- **🧭 [testexplain](./testexplain)** — inspect merged runner and case settings before the test action runs.
- **🏷 [testtags](./testtags)** — select cases with include and exclude tags from code or the environment.
- **✅ [testassert](./testassert)** — send structured Axiom assertions to `stretchr/testify/assert`.
- **⏱ [testtimeout](./testtimeout)** — fail slow attempts with a timeout message and a goroutine dump.
- **🧟 [testquarantine](./testquarantine)** — skip known flaky cases with a recorded reason or run them in a separate job.
- **🚩 [testflags](./testflags)** — share typed command-line flags across runner resources, hooks, fixtures and tests.
- **🌱 [testenv](./testenv)** — share a typed environment snapshot across resources, hooks, fixtures, plugins and tests.
- **🧵 [testleaks](./testleaks)** — check for remaining goroutines and unreleased resources after attempt cleanup.
- **📄 [testjunit](./testjunit)** — export completed attempts as JUnit XML for CI.

---

## Installation

Install the core and the module you need. Each README shows a compatible version pair.

```sh
go get github.com/Nikita-Filonov/axiom@v1.28.0 github.com/Nikita-Filonov/axiom/plugins/testtags@v0.43.0
```

| Scope                   | Registration                     | Example                                                           |
|-------------------------|----------------------------------|-------------------------------------------------------------------|
| All cases on a runner   | `axiom.WithRunnerPlugins(...)`   | [Filter by tag](./testtags#example)                               |
| One case                | `axiom.WithCasePlugins(...)`     | [Limit one case](./testtimeout#case-timeout)                      |
| Shared runner resources | `axiom.WithRunnerResources(...)` | [Environment](./testenv#example) and [flags](./testflags#example) |

---

## Writing a plugin

See the [authoring guide](../docs/plugins) for the plugin contract, a runnable example, lifecycle rules, and tests.
