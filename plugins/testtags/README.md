# 📘 Tags Plugin (`testtags`)

`testtags` selects cases by [metadata tags](../../docs/meta). Combine include and exclude lists
in code or supply additional tags through the environment.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Installation](#installation)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)

---

## Overview

- **Default** — empty filters leave every case selected.
- **Runner** — register `testtags.Plugin(...)` with `WithRunnerPlugins` to filter all cases.
- **Case** — set tags with `WithCaseMeta` or add a case filter with `WithCasePlugins`.
- **Config** — the plugin checks the merged `cfg.Meta.Tags` during installation.

> **Exclusion takes precedence.** A case matching both lists is excluded. An explicit [skip](../../docs/skip)
> on a selected case remains visible in reports.

---

## Installation

Axiom and the plugin are versioned independently. Run this command from your Go module.

```sh
go get github.com/Nikita-Filonov/axiom@v1.26.0 github.com/Nikita-Filonov/axiom/plugins/testtags@v0.41.0
```

---

## Example

The runner selects smoke tests and reads additional rules from the environment. The case has
both `smoke` and `auth` tags. Save the example as `tags_test.go` and run `go test -v -count=1 tags_test.go`.
The [runnable example](example_test.go) combines two include rules with an exclusion.

```go
package example_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testtags"
)

func TestTagsExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			testtags.Plugin(
				testtags.WithConfigInclude("smoke"),
				testtags.ConfigFromEnv(),
			),
		),
	)

	// -------------------------------------------------------------------------
	// Case metadata
	// -------------------------------------------------------------------------

	c := axiom.NewCase(
		axiom.WithCaseName("tagged test"),

		axiom.WithCaseMeta(
			axiom.WithMetaTag("smoke"),
			axiom.WithMetaTag("auth"),
		),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Step("run", func() {
			cfg.T().Log("running smoke test")
		})
	})
}
```

**Expected result**

Each row starts with both tag variables unset.

| Environment                        | Result                                                                     |
|------------------------------------|----------------------------------------------------------------------------|
| No additional rules                | The case logs `running smoke test`.                                        |
| `AXIOM_TEST_TAGS_INCLUDE=critical` | The case still runs. The include list now contains `smoke` and `critical`. |
| `AXIOM_TEST_TAGS_EXCLUDE=auth`     | Go shows a skip. The body never runs and the case is absent from reports.  |

---

## Configuration

`Plugin` applies options in order and panics on a `nil` option.
Repeated options append to the corresponding list.
If the runner and case each install a filter, the case must pass both. The first exclusion reason wins.

| Option                       | Behavior                                                      |
|------------------------------|---------------------------------------------------------------|
| `WithConfigInclude(tags...)` | Require at least one matching tag when the list is non-empty. |
| `WithConfigExclude(tags...)` | Exclude a case matching any listed tag.                       |
| `ConfigFromEnv()`            | Append comma-separated environment values to both lists.      |

### Include / exclude rules

The plugin trims whitespace and compares tags in lowercase. It checks exclusions first.

```text
Any excluded tag matches?   → exclude
Include list empty?         → keep
Any included tag matches?   → keep
Otherwise                   → exclude
```

### Environment variables

`ConfigFromEnv()` reads the following two variables and ignores empty entries.

```sh
export AXIOM_TEST_TAGS_INCLUDE=smoke,critical
export AXIOM_TEST_TAGS_EXCLUDE=slow
```

With these rules, a case tagged `smoke` and `slow` is excluded.

---

## Lifecycle

The filter runs during planning and again on each fresh attempt.

### What the plugin does

Go shows both an excluded case and a selected case with `WithCaseSkip` as skipped.
The difference is visible in reports.

| Case                                      | Allure, JUnit and `teststats` |
|-------------------------------------------|-------------------------------|
| Excluded by a tag filter                  | No result                     |
| Passes the filter and uses `WithCaseSkip` | Skipped result                |

Later plugins cannot undo an exclusion. To identify one, check `Attempt.Decision.Kind == DecisionExclude`
or observe `EventTypeCaseExcluded`. Messages such as `excluded by tag filter` are for diagnostics.
See [execution](../../docs/execution).
