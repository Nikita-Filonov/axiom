# 📘 Explain Plugin (`testexplain`)

`testexplain` shows which runner and case settings produced an attempt's [configuration](../../docs/config).

---

## 📑 Table of Contents

- [Overview](#overview)
- [Installation](#installation)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)

---

## Overview

- **Default** — `NewExplainer()` starts with an empty in-memory collection.
- **Runner** — register `Plugin(explainer)` with `WithRunnerPlugins` to capture every selected case.
- **Case** — use `WithCasePlugins` to inspect one case.
- **Config** — compare `Runner.Retry` and `Case.Retry` with the effective `Retry` in each snapshot.

> Use `ExplainRunner(runner)` to inspect a declaration without running a test.

---

## Installation

Axiom and the plugin are versioned independently. Run this command from your Go module.

```sh
go get github.com/Nikita-Filonov/axiom@v1.25.0 github.com/Nikita-Filonov/axiom/plugins/testexplain@v0.25.0
```

---

## Example

The runner allows two attempts. The case overrides the limit with three.
Save the example as `explain_test.go` and run `go test -v -count=1 explain_test.go`.
The [runnable example](example_test.go) checks all three retry limits in the snapshot.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testexplain"
)

func TestExplainExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	explainer := testexplain.NewExplainer()
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(testexplain.Plugin(explainer)),
		axiom.WithRunnerRetry(axiom.WithRetryTimes(2)),
	)

	// -------------------------------------------------------------------------
	// Case override
	// -------------------------------------------------------------------------

	c := axiom.NewCase(
		axiom.WithCaseName("explain example"),
		axiom.WithCaseRetry(axiom.WithRetryTimes(3)),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.T().Log("passed on the first attempt")
	})

	// -------------------------------------------------------------------------
	// Recorded configuration
	// -------------------------------------------------------------------------

	for _, snapshot := range explainer.Snapshot() {
		fmt.Println(snapshot.Kind, snapshot.Case.Name)
		fmt.Println("runner:", snapshot.Runner.Retry.Times)
		fmt.Println("case:", snapshot.Case.Retry.Times)
		fmt.Println("effective:", snapshot.Retry.Times)
	}
}
```

**Expected result**

The first attempt passes, so the collector holds one snapshot. The effective limit is three.

```text
config explain example
runner: 2
case: 3
effective: 3
```

---

## Configuration

| API                     | What it shows                                                                 |
|-------------------------|-------------------------------------------------------------------------------|
| `ExplainRunner(runner)` | Runner defaults, registered plugins and both inputs to each `Join`.           |
| `ExplainConfig(cfg)`    | The runner, the case and the effective configuration at the time of the call. |
| `explainer.Snapshot()`  | Copies of all explanations recorded so far.                                   |

### Joined runners

With the imports from the example, inspect both inputs before running a case.

```go
base := axiom.NewRunner(axiom.WithRunnerRetry(axiom.WithRetryTimes(2)))
overlay := axiom.NewRunner(axiom.WithRunnerRetry(axiom.WithRetryTimes(3)))
joined := base.Join(overlay)
explanation := testexplain.ExplainRunner(joined)

fmt.Println(explanation.Runner.Parent.Retry.Times)  // 2, from base
fmt.Println(explanation.Runner.Overlay.Retry.Times) // 3, from overlay
fmt.Println(explanation.Retry.Times)                // 3, after Join
```

Each `Join` captures copies of its inputs. Changing a source runner later leaves this history intact.

---

## Lifecycle

The plugin captures the merged configuration at the start of each selected attempt, before
`BeforeTest` and the test body. Retries and policy skips each get their own snapshot.
Planning and filter exclusions produce none. Register the collector once per case to avoid duplicates.

### What the plugin does

- Compare metadata, skip, retry and parallel settings at each level.
- Inspect the counts and names of plugins, hooks, wrappers and sinks in registration order.
  `Runtime.TBWraps` lists decorators for `cfg.TB()`. `Runtime.AttemptSinks` lists callbacks
  that receive completed attempts.
- Look up fixtures and resources by their sorted names. Snapshots omit cached values and cleanups.
- Check available contexts, data keys and the case parameter type. The snapshot omits data and parameter values.

Register fixtures and resources before starting parallel cases. Cases can share an `Explainer`
while they create resources. Editing a snapshot leaves the stored explanations unchanged.
