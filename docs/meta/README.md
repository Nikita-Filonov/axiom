# 📘 Meta

`Meta` describes a test for reporting, filtering and grouping. Plugins can use the same metadata to
select a subset of cases in CI or group the results by feature.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)

---

## Overview

- **Default** — severity is `SeverityNormal`. Tags, issues, test cases and labels are empty.
- **Runner** — `WithRunnerMeta` sets shared values such as the team, epic and platform.
- **Case** — `WithCaseMeta` overrides individual fields and adds tags, links and labels.
- **Config** — `cfg.Meta` contains the merged metadata for this attempt.

> **Metadata alone does not change execution.** A [plugin](../plugins) decides how to interpret it.

---

## Example

The runner describes the authentication tests. The login case changes the owner and severity,
adds a smoke tag and keeps the runner's team label.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

func TestMetaExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerMeta(
			axiom.WithMetaEpic("authentication"),
			axiom.WithMetaOwner("backend-team"),
			axiom.WithMetaFeature("login"),
			axiom.WithMetaPlatform("backend"),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
			axiom.WithMetaTag("regression"),
			axiom.WithMetaLabel("team", "backend"),
		),
	)

	// -------------------------------------------------------------------------
	// Case-level overrides
	// -------------------------------------------------------------------------

	c := axiom.NewCase(
		axiom.WithCaseName("user can authenticate"),
		axiom.WithCaseMeta(
			axiom.WithMetaOwner("auth-team"), // overrides Runner owner
			axiom.WithMetaStory("valid login flow"),
			axiom.WithMetaTag("smoke"),
			axiom.WithMetaLayer("api"),
			axiom.WithMetaLabel("component", "auth-service"),
			axiom.WithMetaSeverity(axiom.SeverityBlocker), // overrides Runner severity
		),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		meta := cfg.Meta

		fmt.Println("Epic:", meta.Epic)
		fmt.Println("Owner:", meta.Owner)
		fmt.Println("Feature:", meta.Feature)
		fmt.Println("Platform:", meta.Platform)
		fmt.Println("Story:", meta.Story)
		fmt.Println("Layer:", meta.Layer)
		fmt.Println("Severity:", meta.Severity)
		fmt.Println("Tags:", meta.Tags)
		fmt.Println("Labels:", meta.Labels)

		cfg.Step("validate", func() {
			fmt.Println("validating...")
		})
	})
}
```

**Expected result**

| Field                   | Value in `cfg.Meta`                      |
|-------------------------|------------------------------------------|
| Epic, feature, platform | `authentication`, `login`, `backend`     |
| Owner, severity         | `auth-team`, `blocker`                   |
| Story, layer            | `valid login flow`, `api`                |
| Tags                    | `[regression smoke]`                     |
| Labels                  | `team=backend`, `component=auth-service` |

---

## Configuration

Both `WithRunnerMeta` and `WithCaseMeta` accept the same options.

| Options                                                    | Purpose                                                                                               |
|------------------------------------------------------------|-------------------------------------------------------------------------------------------------------|
| `WithMetaEpic`, `WithMetaFeature`, `WithMetaStory`         | Group related behavior.                                                                               |
| `WithMetaParentSuite`, `WithMetaSuite`, `WithMetaSubSuite` | Group tests in a report.                                                                              |
| `WithMetaOwner`, `WithMetaPlatform`, `WithMetaLayer`       | Identify the team, platform and test layer.                                                           |
| `WithMetaSeverity`                                         | Choose `SeverityBlocker`, `SeverityCritical`, `SeverityNormal`, `SeverityMinor` or `SeverityTrivial`. |
| `WithMetaTag`, `WithMetaTags`                              | Attach one or more tags.                                                                              |
| `WithMetaLabel`, `WithMetaLabels`                          | Attach key/value pairs.                                                                               |
| `WithMetaIssue`, `WithMetaIssues`                          | Reference tracked issues.                                                                             |
| `WithMetaTestCase`, `WithMetaTestCases`                    | Reference external test cases.                                                                        |

### Merge semantics

- **Single values** — a non-empty case value replaces the runner value.
- **Tags, issues and test cases** — append case entries after runner entries, keeping duplicates.
- **Labels** — merge by key. The case wins when both set the same key.

---

## Lifecycle

1. Axiom calls `Meta.Join` when it builds the [Config](../config) for an attempt.
2. Normalization fills in absent collections and severity before plugins run.
3. Plugins, hooks and the test body read the same `cfg.Meta`. A retry starts with a fresh merge.
