# 📘 Axiom Documentation

This directory contains structured, minimal, and maintainable documentation for all core concepts of the Axiom testing
framework. Each subfolder provides focused reference material and examples.

---

## 📂 Documentation Index

- [./usage](./usage) — realistic end-to-end example of building a test framework with Axiom
- [./philosophy](./philosophy) — design principles and how Axiom fits into the Go testing ecosystem
- [./runner](./runner) — global execution environment, hooks, fixture definitions, retries
- [./suite](./suite) — optional execution boundary for grouped tests, shared runners, resources, and lifecycle
- [./package](./package) — `TestMain` lifecycle boundary for runners shared across many top-level `TestXxx` functions
- [./case](./case) — declarative test definitions, metadata, parameters, per-test configuration
- [./config](./config) — merged runtime state for each test attempt (steps, wraps, hooks, fixtures, metadata)
- [./local](./local) — per-attempt typed local state stored on Config
- [./cache](./cache) — standalone concurrent typed cache with coordinated creation and explicit ownership
- [./toolset](./toolset) — typed helper bundles built into Local and consumed through ConfigWithTools
- [./runtime](./runtime) — execution runtime: wraps, logs, artefacts, sinks
- [./events](./events) — raw event stream for facts that hooks and wraps cannot observe directly
- [./execution](./execution) — execution decisions, terminal outcomes, and engine boundaries
- [./fixture](./fixture) — lazy resource lifecycle, dependency model, cleanup, typed keys and definitions
- [./resource](./resource) — runner-scoped shared resources, lifecycle, concurrency, deterministic teardown, typed keys
- [./policies](./policies) — resource setup failures, cleanup order, panic handling, and resource sharing across runners
- [./meta](./meta) — tags, labels, severity, epics, features, stories, layers
- [./log](./log) — structured messages and typed values for runtime log sinks
- [./assert](./assert) — checks and typed values for runtime assert sinks
- [./artefact](./artefact) — named test outputs and typed values for runtime artefact sinks
- [./parallel](./parallel) — parallel execution flags (Runner-level & Case-level overrides)
- [./retry](./retry) — retry policies, overrides, and isolated execution attempts
- [./skip](./skip) — static and dynamic skip rules with reasons
- [./hooks](./hooks) — lifecycle hooks for tests, steps, and subtests
- [./params](./params) — typed parameter injection for tests
- [./context](./context) — structured global and per-test context values
- [./plugins](./plugins) — plugin architecture, mutation model, extension guidelines
- [./glossary](./glossary) — concise definitions of all Axiom concepts
