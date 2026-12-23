# Working on Axiom

**When several solutions fit, follow the pattern Axiom already uses.** Someone who knows one feature
should be able to predict how to configure, use and test the next one.

Read [CONTRIBUTING.md](CONTRIBUTING.md) for compatibility, review and testing requirements.
Before editing, find the closest feature and follow its API, implementation, tests and guide.
If there is no precedent, choose the simplest design that solves the current problem.

## 📑 Table of Contents

- [Axiom principles](#axiom-principles)
- [Code structure](#code-structure)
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
- Keep a concept's types, options and behavior together. Give an independent policy its own file and
  matching tests, as in [cleanup_policy.go](cleanup_policy.go) and [cleanup_policy_test.go](cleanup_policy_test.go).
  Use a small named type when several values describe one result.
- Keep execution policy in the public package and native scheduling in `internal/execution`.
  [execution.go](execution.go) adapts between them. Core production code uses only the standard library and its
  own internal packages. Integrations belong in independently versioned modules under `plugins/`.
- Keep plugins safe to install during planning and again on each attempt. Follow the
  [plugin authoring guide](docs/plugins) for installation, registration and concurrency.

## Documentation

- Write in English. Preserve the existing navigation, terminology and examples when editing a guide.
  Keep editorial changes local unless a wider restructuring is requested.
- Keep the **complete flat list of core guides** in both [README.md](README.md) and
  [docs/README.md](docs/README.md). This duplication is intentional. Keep the same order and update both
  lists together. Follow the existing path labels and one-line descriptions.
  Use `[./docs/runner](./docs/runner)` at the root and `[./runner](./runner)` in the docs index.
- Keep core guides in `docs/<concept>/README.md`. Give each concept a short, link-free definition
  in the [glossary](docs/glossary). Keep API details in the guide.
- Follow a neighboring guide. Start with `# 📘 Name` and a short description. For multiple sections, include
  `## 📑 Table of Contents` with matching links. Preserve existing anchors and use code spans for API names.
- Explain each contract in its owning guide. Elsewhere, summarize the relevant rule and link to the details.
- State defaults, overrides and failure behavior where they affect the caller. Use tables for comparisons
  and diagrams for ordering. Omit filler, repeated summaries and comments that narrate syntax.
- Keep integration-specific installation and examples in the module README. Link from the
  [module index](plugins). Keep core examples independent of integrations.

## Examples and checks

- Teach one behavior per example. Use `package example_test` and real imports for standalone Go tests.
  Introduce any prerequisites for fragments. Use `cfg.T()` inside an attempt, or `cfg.TB()` for decorated calls.
  Show a visible result, including expected failures. Keep multi-file examples in [docs/usage](docs/usage).
- Match GoDoc to the implementation. Format Go code and snippets with `gofmt`. Compile complete Markdown
  examples separately, exercise the behavior shown and check relative links and heading anchors.
- Follow [local verification](CONTRIBUTING.md#local-verification) for affected modules. Root tests do not
  include nested plugin modules. Test observable behavior, including relevant failure paths, and keep
  statement coverage at 100% per production package.
