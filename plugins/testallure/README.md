# 📘 Allure Plugin (`testallure`)

`testallure` writes one Allure result per selected Axiom attempt using the official
[allure-go](https://github.com/allure-framework/allure-go) `commons/gotest` integration.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Installation](#installation)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Documentation](#documentation)

---

## Overview

- **Default** — results and attachments go to `./allure-results`.
- **Runner** — use `WithRunnerPlugins` to report all cases on a runner.
- **Case** — use `WithCasePlugins` to report one case.
- **Config** — use `cfg.Step`, `cfg.Setup`, `cfg.Teardown` and `cfg.Artefact` to build the report.

> **Register the plugin once per case.** Installing it on both the runner and the case calls
> `allure.Wrap` twice on the same Go subtest, which fails the test.

---

## Installation

Axiom and the plugin are versioned independently. Run this command from your Go module.

```sh
go get github.com/Nikita-Filonov/axiom@v1.25.0 github.com/Nikita-Filonov/axiom/plugins/testallure@v0.49.0
```

---

## Example

The login case attaches a simulated response to the step that checks it.
Save the example as `login_test.go` and run `go test -count=1 login_test.go`.
The [runnable example](example_test.go) hides setup steps and inspects a step attachment in memory.

```go
package example_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testallure"
)

func TestAllureExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(testallure.Plugin()),
	)

	// -------------------------------------------------------------------------
	// Case metadata
	// -------------------------------------------------------------------------

	c := axiom.NewCase(
		axiom.WithCaseID("AUTH-001"),
		axiom.WithCaseName("user can log in"),
		axiom.WithCaseMeta(
			axiom.WithMetaFeature("login"),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
			axiom.WithMetaTag("smoke"),
		),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		response := map[string]string{"status": "ok", "user": "demo"}

		cfg.Step("validate response", func() {
			// Keep the response in the report even if the status check fails.
			attachment, err := axiom.NewJSONArtefact("response.json", response)
			if err != nil {
				testallure.T(cfg).Fatalf("encode response: %v", err)
			}
			cfg.Artefact(attachment)

			if response["status"] != "ok" {
				testallure.T(cfg).Errorf("unexpected login status: %s", response["status"])
			}
		})
	})
}
```

**Expected result**

The test passes. The result file in `allure-results/` links to a JSON attachment containing the response.

```text
user can log in  [passed]
├── feature: login, severity: critical, tag: smoke
└── validate response  [passed]
    └── response.json
```

---

## Configuration

Set `ALLURE_RESULTS_DIR` to change the output directory. Pass [reporting options](docs/CONFIGURATION.md#plugin-options)
to `testallure.Plugin(...)` and describe individual cases with [metadata](../../docs/meta).

| Option                       | Behavior                                                  |
|------------------------------|-----------------------------------------------------------|
| `WithAllureOptions(opts...)` | Append native Allure options after the automatic mapping. |
| `WithoutSetupSteps()`        | Run setup actions without opening Allure steps.           |
| `WithoutTeardownSteps()`     | Run teardown actions without opening Allure steps.        |
| `WithoutAttachments()`       | Stop forwarding `cfg.Artefact` to Allure.                 |
| `WithoutMetadata()`          | Skip automatic mapping of `Case` and `Meta` fields.       |

### What the plugin does

By default, `testallure.Plugin()` reports all of the following.

| Axiom input                     | Allure output                               |
|---------------------------------|---------------------------------------------|
| Case ID, name and description   | Test identity and display text              |
| Metadata                        | Labels, tags, severity, issue and TMS links |
| Steps, setup and teardown       | Named steps, including nested steps         |
| JSON, text and binary artefacts | Attachments on the active step or test      |

### Reporting assertion failures

Pass `testallure.T(cfg)` to Testify or Gomega to include the failure message and stack in the report.
See [assertion examples](docs/ASSERTIONS.md).

---

## Lifecycle

Each attempt has its own Allure context, including retries and parallel cases.

### Execution model

The result stays open through `BeforeTest`, the body, `AfterTest` and fixture cleanup.
A [skip](../../docs/skip) produces a `skipped` result. A [filter exclusion](../../docs/execution#filter-exclusion)
produces no result.

### Current limitations

Run steps synchronously within an attempt. Finish background work before the test body returns.
Use [fixture cleanup](docs/LIFECYCLE.md#fixture-cleanup) for final attachments.

---

## Documentation

- [Configuration](docs/CONFIGURATION.md) — output paths, plugin options, metadata, links and attachments.
- [Lifecycle](docs/LIFECYCLE.md) — setup, cleanup, retries, parallel cases, skips and exclusions.
- [Assertions](docs/ASSERTIONS.md) — Testify, Gomega, failure messages and stack traces.
