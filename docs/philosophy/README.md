# 📘 Philosophy

Axiom adds a shared execution model to Go tests. Teams can define how tests run, acquire
dependencies and report results while keeping ordinary `TestXxx` functions.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Core idea](#core-idea)
- [Where Axiom fits](#where-axiom-fits)
- [Axiom and other testing tools](#axiom-and-other-testing-tools)
- [What Axiom is _not_](#what-axiom-is-not)
- [Design principles](#design-principles)
- [Summary](#summary)

---

## Overview

- **Go** discovers tests, schedules subtests and reports failures through `go test`.
- **Axiom** combines settings, runs hooks and manages dependencies for each test attempt.
- **Your tests** describe the scenario and choose the assertion and mocking libraries.

---

## Example

The runner sets platform defaults. The login case uses a named step and Testify assertions on the native Go subtest.

```go
package example_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// -----------------------------------------------------------------------------
// Runner-level defaults
// -----------------------------------------------------------------------------

var runner = axiom.NewRunner(
	axiom.WithRunnerMeta(
		axiom.WithMetaEpic("platform"),
		axiom.WithMetaLayer("e2e"),
		axiom.WithMetaSeverity(axiom.SeverityNormal),
	),

	axiom.WithRunnerContext(
		axiom.WithContextData("env", "staging"),
	),

	axiom.WithRunnerRetry(
		axiom.WithRetryTimes(2),
	),

	axiom.WithRunnerParallel(axiom.WithParallelEnabled()),
)

type LoginResponse struct {
	OK     bool
	Status int
}

func login() LoginResponse {
	// Simulated login call
	return LoginResponse{
		OK:     true,
		Status: 200,
	}
}

func TestUserLogin(t *testing.T) {

	// -------------------------------------------------------------------------
	// Case definition
	// -------------------------------------------------------------------------

	c := axiom.NewCase(
		axiom.WithCaseName("user can login"),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Step("validate response", func() {
			resp := login()

			// Assertions are handled by testify
			require.True(cfg.T(), resp.OK)
			assert.Equal(cfg.T(), 200, resp.Status)
		})
	})
}
```

**Expected result**

The simulated login returns `OK: true` and status `200`. Both checks pass on the first attempt.
The runner allows two attempts, so a failed check would make the case eligible for one [retry](../retry).

---

## Core idea

Separate settings that many tests share from the work a specific scenario performs.

- A [Runner](../runner) sets defaults for metadata, hooks, plugins and scheduling.
- A [Case](../case) names the scenario, supplies parameters and overrides selected defaults.
- A [Config](../config) makes the merged settings available to one attempt.
- [Fixtures](../fixture) isolate setup and cleanup per attempt. [Resources](../resource) share
  infrastructure across the runner's cases and retries.

The [usage example](../usage) shows how a team can compose platform and service runners from these pieces.

---

## Where Axiom fits

Axiom operates at the **execution layer** of a test stack.

```text
┌──────────────────────────────┐
│ Assertions & Mocks           │  ← testify, require, gomock
├──────────────────────────────┤
│ Test Logic & Steps           │  ← your test code
├──────────────────────────────┤
│ Execution Model              │  ← Axiom
│  - fixtures                  │
│  - retries                   │
│  - hooks                     │
│  - metadata                  │
│  - plugins                   │
├──────────────────────────────┤
│ Go testing package           │  ← testing.T
└──────────────────────────────┘
```

The test still receives a native `*testing.T`. Use `cfg.T()` in the test body for helpers that require it.

---

## Axiom and other testing tools

| Task                        | Tool                                                                                 |
|-----------------------------|--------------------------------------------------------------------------------------|
| Assertions                  | `testify/assert` and `testify/require`, as in the [example](#example)                |
| Mocks                       | `gomock` or `testify/mock`                                                           |
| Subtests and native cleanup | `testing.T` and standard Go helpers                                                  |
| Structured reporting        | Axiom [events](../events), [assertion facts](../assert) and [artefacts](../artefact) |

---

## What Axiom is _not_

- **A separate test runner for Go** — discovery and the final test result stay with `go test`.
- **A testing DSL** — use functions and explicit registration. There is no `describe`, `it` or `expect` syntax.
- **An assertion or mocking framework** — your libraries perform checks and create mocks. Axiom can
  report their results without changing Go's testing runtime.

---

## Design principles

- **Simplicity** — an ordinary test needs a runner, a case and a test function. Add a suite only when
  several cases need a shared boundary.
- **Explicit registration** — callers can see which hooks, plugins and suite methods will run.
  Execution never depends on reflection-based discovery.
- **Declarative configuration** — declare dependencies with the case. Acquire them when the test uses them.
- **Composition** — combine runner defaults and case overrides without an inheritance hierarchy.
- **Predictable execution** — make setup order, retry isolation and cleanup ownership visible.
- **Native Go** — keep tests compatible with `go test` and existing helpers.

---

## Summary

When building a test platform, put shared lifecycle decisions in the runner. Leave scenario-specific
actions, assertions and mocks in the test. A reader can then follow a case from its declaration to its
steps using the same Go tools they use for the rest of the codebase.
