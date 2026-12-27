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

- **Default** — severity is `SeverityNormal`. Tags, links, issues, test cases and labels are empty.
- **Runner** — `WithRunnerMeta` sets shared values such as the team, epic and platform.
- **Case** — `WithCaseMeta` overrides individual fields and adds tags, links and labels.
- **Config** — `cfg.Meta` contains the merged metadata for this attempt.

> **Metadata alone does not change execution.** A [plugin](../plugins) decides how to interpret it.

---

## Example

The login case inherits the runner's team label, identifies two components and links to their API guide.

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
			axiom.WithMetaLabel("component", "login", "sessions"),
			axiom.WithMetaLink(axiom.Link{
				URL:  "https://example.com/auth",
				Name: "Authentication API",
				Type: "link",
			}),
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
		fmt.Println("API guide:", meta.Links[0].URL)

		cfg.Step("validate", func() {
			fmt.Println("validating...")
		})
	})
}
```

**Expected result**

| Field                   | Value in `cfg.Meta`                            |
|-------------------------|------------------------------------------------|
| Epic, feature, platform | `authentication`, `login`, `backend`           |
| Owner, severity         | `auth-team`, `blocker`                         |
| Story, layer            | `valid login flow`, `api`                      |
| Tags                    | `[regression smoke]`                           |
| Labels                  | `team=[backend]`, `component=[login sessions]` |
| API guide               | `https://example.com/auth`                     |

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
| `WithMetaLabel`, `WithMetaLabels`                          | Set ordered values for one key or supply a `map[string][]string`.                                     |
| `WithMetaLink`, `WithMetaLinks`                            | Add external links with a URL, display name and type.                                                 |
| `WithMetaIssue`, `WithMetaIssues`                          | Reference tracked issues.                                                                             |
| `WithMetaTestCase`, `WithMetaTestCases`                    | Reference external test cases.                                                                        |

### Merge semantics

- **Single values** — a non-empty case value replaces the runner value.
- **Tags, links, issues and test cases** — append case entries after runner entries, keeping duplicates.
- **Labels** — the last setting for each key replaces its entire list. Other keys are inherited.
  Use `WithMetaLabel("component", "login", "sessions")` to keep both values in order.
  Use `WithMetaLabel("component")` to clear the inherited values.

---

## Lifecycle

1. Axiom calls `Meta.Join` when it builds the [Config](../config) for an attempt.
2. Normalization fills in absent collections and severity before plugins run.
3. Plugins, hooks and the test body read the same `cfg.Meta`. A retry starts with a fresh merge.
