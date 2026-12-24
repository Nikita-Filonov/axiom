# 📘 Quarantine Plugin (`testquarantine`)

`testquarantine` skips known-flaky cases before execution and keeps the reason in test reports.
Enable them in a separate job when you want to check whether they still fail.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Installation](#installation)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)

---

## Overview

- **Default** — skip cases tagged `quarantine` with the reason `quarantined: flaky`.
- **Runner** — install `testquarantine.Plugin(...)` with `WithRunnerPlugins` to apply one rule to all cases.
- **Case** — set the quarantine tag in `WithCaseMeta` or install a rule on one case with `WithCasePlugins`.
- **Config** — the plugin checks the merged metadata or calls your predicate, then updates `cfg.Skip`.

> **Running a quarantined case restores normal failure behavior.** Use a non-gating job if those
> failures should have no effect on the main build.

---

## Installation

Axiom and the plugin are versioned independently. Run this command from your Go module.

```sh
go get github.com/Nikita-Filonov/axiom@v1.25.0 github.com/Nikita-Filonov/axiom/plugins/testquarantine@v0.19.0
```

---

## Example

The runner records the issue number in the skip reason and lets the job decide whether to execute
the login flow. Save the example as `quarantine_test.go` and run `go test -v -count=1 quarantine_test.go`.
The [runnable example](example_test.go) shows the skipped attempt that reporters receive.

```go
package example_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testquarantine"
)

func TestQuarantineExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			testquarantine.Plugin(
				testquarantine.WithReason("JIRA-123 flaky"),
				testquarantine.ConfigFromEnv(),
			),
		),
	)

	// -------------------------------------------------------------------------
	// Case metadata
	// -------------------------------------------------------------------------

	c := axiom.NewCase(
		axiom.WithCaseName("flaky login flow"),

		axiom.WithCaseMeta(
			axiom.WithMetaTag("quarantine"),
		),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Step("run", func() {
			cfg.T().Log("running login flow")
		})
	})
}
```

**Expected result**

| `AXIOM_TEST_QUARANTINE_RUN` | Result                                             |
|-----------------------------|----------------------------------------------------|
| Unset                       | The case skips with `quarantined: JIRA-123 flaky`. |
| `1`                         | The body runs and logs `running login flow`.       |

---

## Configuration

`Plugin` applies options in order and panics on a `nil` option.
The last value supplied for each setting wins.

| Option               | Default      | Behavior                                                                |
|----------------------|--------------|-------------------------------------------------------------------------|
| `WithTag(tag)`       | `quarantine` | Match a trimmed, case-insensitive tag. An empty tag matches nothing.    |
| `WithReason(reason)` | `flaky`      | Set the reason for tag-based selection.                                 |
| `WithRun(run)`       | `false`      | When enabled, leave the current skip decision unchanged.                |
| `WithPredicate(fn)`  | nil          | Replace tag matching with a function returning `(reason, quarantined)`. |
| `ConfigFromEnv()`    | Opt-in       | Read the run toggle from the environment.                               |

A predicate runs during installation, including planning. To quarantine a case by ID, pass this
option to `testquarantine.Plugin`.

```go
testquarantine.WithPredicate(func(cfg *axiom.Config) (string, bool) {
	return "JIRA-123 flaky", cfg.Case.ID == "AUTH-001"
})
```

An empty reason for a quarantined case falls back to `flaky`, including when a predicate returns it.

### Environment variables

Place `ConfigFromEnv()` after `WithRun` to let the environment override the code setting.

| `AXIOM_TEST_QUARANTINE_RUN` | Effect                                                  |
|-----------------------------|---------------------------------------------------------|
| `1`, `true`, `yes`, `on`    | Run quarantined cases subject to other selection rules. |
| `0`, `false`, `no`, `off`   | Skip quarantined cases.                                 |
| Empty or unrecognized       | Keep the current setting.                               |

```sh
export AXIOM_TEST_QUARANTINE_RUN=1
```

---

## Lifecycle

Quarantine applies before test hooks and the body run.

### What the plugin does

The tag or predicate selects cases for quarantine. Reports show the skip reason with the
`quarantined:` prefix. The default is `quarantined: flaky`.

| Selection                                        | Result                                   |
|--------------------------------------------------|------------------------------------------|
| Outside quarantine or `WithRun(true)`            | Existing skip rules still apply.         |
| Both runner and case quarantine the test         | The case supplies the final skip reason. |
| Runner quarantines it, case uses `WithRun(true)` | The runner's skip stays in place.        |
| A [tag filter](../testtags) excludes the case    | The case is absent from reports.         |

### Semantics (why pre-emptive skip)

Go propagates failures from `t.Fail` and `t.FailNow` to the parent test. A later skip or a passing
[retry](../../docs/retry) cannot undo that failure. Quarantine skips the case before hooks and the body
run. `WithRun(true)` disables only this plugin's skip and leaves other [skip rules](../../docs/skip) in place.
