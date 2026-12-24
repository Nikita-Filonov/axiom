# Working on Axiom

**When several solutions fit, follow the pattern Axiom already uses.** Someone who knows one feature
should be able to predict how to configure, use and test the next one.

Read [CONTRIBUTING.md](CONTRIBUTING.md) for compatibility, review and testing requirements.
Before editing, find the closest feature and follow its API, implementation, tests and guide.
If there is no precedent, choose the simplest design that solves the current problem.

## 📑 Table of Contents

- [Axiom principles](#axiom-principles)
- [Code structure](#code-structure)
- [Plugin conventions](#plugin-conventions)
- [Documentation](#documentation)
- [Examples and checks](#examples-and-checks)

## Axiom principles

- **Consistency.** Use the same naming, option patterns, file layout and guide structure for similar features.
  Keep the pattern even when a shorter special case would work. Deviate only when the behavior requires it.
- **Simplicity.** Keep `Runner`, `Case` and `Config` sufficient for an ordinary test. Make every additional
  feature opt-in. Reuse an existing option, hook or plugin when it already solves the problem.
- **Clarity.** Read the call site first. It should show what is configured, who owns it and when it runs.
  Prefer direct code. A little repetition is fine when a helper would hide those details.
- **Declarative configuration.** A `Runner` declares shared defaults. A `Case` describes one scenario.
  `RunCase` executes it with a fresh `Config` per attempt. Register work explicitly and defer setup to its
  lifecycle phase. Keep declarations free of test actions and resource acquisition.
- **Composition.** Give each policy one responsibility. Compose policies where they apply.
  For example, `FixturePolicy` and `ResourcePolicy` both use `CleanupPolicy`.
- **Predictability.** Preserve defaults and distinguish an omitted value from an explicit override.
  Make precedence, execution order, sharing and cleanup ownership clear across retries and joins.
- **Native Go.** Keep discovery, scheduling and failure reporting compatible with `go test`. Use ordinary
  Go functions and explicit registration. Avoid DSLs, hidden global state and reflection-based discovery.

## Code structure

- Match sibling APIs. For example, `WithRunnerFixturePolicy` and `WithCaseFixturePolicy` both accept
  `FixturePolicyOption`. A caller can move a setting between scopes without learning a second syntax.
- Avoid shadowing type names with local variables. Name the variable by its role, as in `current := &recorder{}`.
- Keep a concept's types, options and behavior together. Give an independent policy its own file and
  matching tests, as in [cleanup_policy.go](cleanup_policy.go) and [cleanup_policy_test.go](cleanup_policy_test.go).
  Use a small named type when several values describe one result.
- Keep execution policy in the public package and native scheduling in `internal/execution`.
  [execution.go](execution.go) adapts between them. Core production code uses only the standard library and its
  own internal packages. Integrations belong in independently versioned modules under `plugins/`.

## Plugin conventions

Follow the [plugin authoring guide](docs/plugins) and the closest implementation in
[teststats](plugins/teststats), [testjunit](plugins/testjunit) or [testtracing](plugins/testtracing).
Use only the components the plugin needs.

- **Configuration** — keep `Config`, `type ConfigOption func(*Config)`, `WithXxx` options, defaults and
  validation in `config.go`. Use `newConfig(options ...ConfigOption) Config`. Export `NewConfig` when
  callers also use the configuration independently. Apply options in order. The last value wins for a
  single setting. Repeatable options append values in call order.
  Pass required dependencies directly, as in [testexplain](plugins/testexplain).
  When a plugin also accepts third-party options, group them as in
  [testallure.WithAllureOptions](plugins/testallure/config.go).
- **Registration** — in `plugin.go`, build `settings` and shared dependencies once per
  `Plugin(options ...ConfigOption)` call. Register callbacks on each `cfg *axiom.Config`.
  Installation runs during planning and on each attempt. Start external work in the owning callback.
- **Identity** — keep local keys and duplicate registration checks in `installation.go`.
  Document and test which settings apply when a runner and case install the same plugin.
- **Recording** — use `recorder.go` when a plugin tracks a record across an attempt's lifecycle.
  Keep attempt state isolated. Let the collector own shared storage and synchronize access.
  Run user callbacks and output outside collector locks.
- **Output** — coordinate automatic output in `output.go`. Keep file operations in `file.go` and
  format-specific code in files such as `json.go` and `text.go`.
- **Tests** — pair components with matching `*_test.go` files. Use `lifecycle_test.go` for interactions
  across phases and `example_test.go` for a runnable public API example.

## Documentation

Write in English. Start from the closest guide and keep its structure. Preserve existing anchors,
terminology, examples and caveats. Keep edits local unless a wider restructuring is requested.

- Explain what a feature does, how to use it, when it runs and what users can rely on.
  Include technical details only when they affect usage, guarantees or limitations.
  A refactor that preserves behavior should leave the guide accurate.
- Start with `# 📘 Name` and a short description. On multi-section pages, add `## 📑 Table of Contents`
  with links to the main sections in order. Separate sections with `---` and use code spans for API names.
- **Overview** — use short bullets for **Default**, **Runner**, **Case** and **Config**. Adapt the labels
  to the actual scopes. Highlight the most important caveat in a blockquote.
- **Example** — introduce one scenario, show runnable Go code and follow it with **Expected result**.
- **Configuration** — use a table for options, defaults and behavior. Show how overrides combine.
- **Lifecycle** — explain ordering, ownership, cleanup and failure behavior where relevant.
  Use a diagram for execution order and a table to compare outcomes.
- Explain each contract in its owning guide. Elsewhere, summarize it and link back.
  Repeat an example when it shows a different decision or outcome.

### Axiom core

- Follow [Retry](docs/retry), [Parallel](docs/parallel) and [Skip](docs/skip) in `docs/<concept>/README.md`.
  Use `Overview` → `Example` → `Configuration` → `Lifecycle`, then add topic-specific sections as needed.
  Keep core examples independent of integrations.
- Keep the **complete flat list of core guides** in both [README.md](README.md) and
  [docs/README.md](docs/README.md). Update both together in the same order with one-line descriptions.
  Use `[./docs/runner](./docs/runner)` at the root and `[./runner](./runner)` in the docs index.
- Give each concept a short, link-free definition in the [glossary](docs/glossary). Keep API details in the guide.

### Plugins and resources

- Follow [testallure](plugins/testallure) in `plugins/<module>/README.md`, including the title format.
  Use `Overview` → `Installation` → `Example` → `Configuration` → `Lifecycle`.
- In `Installation`, pin compatible core and module versions in one `go get` command.
  Check both pins against the release tags. Put run instructions and expected output in `Example`.
  Keep release history, breaking changes and migration steps in [CHANGELOG.md](CHANGELOG.md).
- Register plugins with `WithRunnerPlugins` or `WithCasePlugins` and runner
  resources such as [testenv](plugins/testenv) and [testflags](plugins/testflags) with `WithRunnerResources`.
- Keep small modules on one page. For longer walkthroughs, use `plugins/<module>/docs/TOPIC.md`.
  Keep the basic example in the README and link to each guide under a final `Documentation` section,
  as in [teststats](plugins/teststats#documentation). Put `[Plugin overview](../README.md)` before each guide's contents.
- Keep the [module index](plugins) flat, with one link and a one-line description per module.

## Examples and checks

- Use `package example_test` and real imports for standalone Go tests. Introduce prerequisites for fragments.
  Use `cfg.T()` inside an attempt or `cfg.TB()` for decorated calls. Keep multi-file examples in [docs/usage](docs/usage).
- Group runner defaults, case overrides and execution with the comment banners shown in [Retry](docs/retry#example).
  Explain decisions and non-obvious behavior inline. Flag intentional failures before the code and show the outcome.
- Match GoDoc to the implementation. Format Go code and snippets with `gofmt`. Compile complete Markdown
  examples separately, exercise the behavior shown and check relative links and heading anchors.
- Follow [local verification](CONTRIBUTING.md#local-verification) for affected modules. Root tests do not
  include nested plugin modules. Test observable behavior, including relevant failure paths, and keep
  statement coverage at 100% per production package.
