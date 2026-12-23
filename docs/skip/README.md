# 📘 Skip

`Skip` disables a case while keeping it visible in test reports. Use it when a selected test cannot run,
for example during a maintenance window.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Skip versus exclusion](#skip-versus-exclusion)

---

## Overview

- **Default** — skipping is disabled and the reason is empty.
- **Runner** — `WithRunnerSkip` sets a skip rule for all cases.
- **Case** — `WithCaseSkip` overrides the rule or its reason for one case.
- **Config** — `cfg.Skip.Enabled` and `cfg.Skip.Reason` hold the merged settings.

> **`WithSkipReason` alone does not enable skipping.** Use `SkipBecause` to enable the rule and set a reason
> in one call.

---

## Example

The runner skips cases during maintenance. The write operation inherits the skip, while a health check
explicitly opts back in.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

func TestSkipExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerSkip(axiom.SkipBecause("maintenance window")),
	)

	// -------------------------------------------------------------------------
	// Case-level overrides
	// -------------------------------------------------------------------------

	write := axiom.NewCase(
		axiom.WithCaseName("create user"),
	)

	health := axiom.NewCase(
		axiom.WithCaseName("health check"),

		// Keep the health check active during maintenance.
		axiom.WithCaseSkip(axiom.WithSkipDisabled()),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	// Go reports the skip reason without entering this action.
	runner.RunCase(t, write, func(cfg *axiom.Config) {
		cfg.T().Fatal("the skipped action ran")
	})

	runner.RunCase(t, health, func(cfg *axiom.Config) {
		fmt.Printf("%s: skip=%t\n", cfg.Case.Name, cfg.Skip.Enabled)
	})
}
```

**Expected result**

| Case           | Result  | What happens                                            |
|----------------|---------|---------------------------------------------------------|
| `create user`  | Skipped | Go reports `maintenance window`. The action never runs. |
| `health check` | Passed  | The action prints `health check: skip=false`.           |

---

## Configuration

Both `WithRunnerSkip` and `WithCaseSkip` accept the same options.
The fields below show a new case's settings before merging with the runner.

| Option                            | `Enabled` | `EnabledSet` | Reason    |
|-----------------------------------|-----------|--------------|-----------|
| No option                         | `false`   | `false`      | `""`      |
| `SkipBecause("offline")`          | `true`    | `true`       | `offline` |
| `WithSkipEnabled(true)`           | `true`    | `true`       | `""`      |
| `WithSkipEnabled(false)`          | `false`   | `true`       | `""`      |
| `WithSkipDisabled()`              | `false`   | `true`       | `""`      |
| `WithSkipReason("offline")` alone | `false`   | `false`      | `offline` |

### Merge semantics

`Skip.Join` uses `EnabledSet` to distinguish an omitted setting from an explicit `false`.
The reason merges independently.

- Omit `WithCaseSkip` to inherit the runner's rule and reason.
- Use `WithSkipDisabled()` to turn off an inherited skip. The reason can still be present.
- Supply a nonempty reason to replace inherited text. An empty reason leaves it unchanged.

For a conditional skip, import `os` and pass the condition to `WithSkipEnabled`. The case reads
`MAINTENANCE` when it is created. Any value other than `"true"` disables the inherited skip.

```go
c := axiom.NewCase(
	axiom.WithCaseName("create user"),
	axiom.WithCaseSkip(
		axiom.WithSkipEnabled(os.Getenv("MAINTENANCE") == "true"),
		axiom.WithSkipReason("maintenance window"),
	),
)
```

---

## Lifecycle

A declaratively skipped case gets its own attempt config. Axiom installs plugins and runs reporting
wrappers so they can record the skip.

```text
case.skip
  TestWrap enters
    t.Skip(reason)
  TestWrap defers run
native cleanup
```

- `BeforeTest`, the test action, `AfterTest` and fixture cleanup never start.
- Wrappers can release their own state through `defer` or native cleanup. Avoid acquiring fixtures on this path.
- A declarative skip on the first attempt bypasses [parallel scheduling](../parallel) and stops [retries](../retry).

---

## Skip versus exclusion

| Scenario                                                       | Decision          | Native Go result | Axiom reports |
|----------------------------------------------------------------|-------------------|------------------|---------------|
| `SkipBecause("offline")`                                       | `DecisionSkip`    | Skipped          | Skipped       |
| `cfg.T().Skip("offline")` inside the action                    | `DecisionRun`     | Skipped          | Skipped       |
| `cfg.Attempt.Exclude("tag filter")` during plugin installation | `DecisionExclude` | Skipped          | Omitted       |

A runtime skip happens after execution has started. Deferred `AfterTest` and fixture cleanup still run.
A failure already recorded by Go takes precedence over a skip.

A filter exclusion wins over any skip rule, including `WithSkipDisabled()`. Excluded cases run no test wrappers
or hooks and produce no Allure, JUnit or teststats result. Plugins can inspect `cfg.Attempt.Decision.Kind`
after installation. See [execution decisions](../execution#run-skip-and-exclude) for the full lifecycle.
