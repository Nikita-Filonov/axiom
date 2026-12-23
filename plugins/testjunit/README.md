# 📘 JUnit XML Plugin (`testjunit`)

`testjunit` exports Axiom attempts as JUnit XML for CI. Its production dependencies are
Axiom core and the Go standard library.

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

- **Default** — each `Plugin()` call creates an in-memory reporter with suite name `axiom`.
- **Runner** — use `WithRunnerPlugins` to report all cases on the runner.
- **Case** — use `WithCasePlugins` to report one case.
- **Config** — each executed or policy-skipped attempt becomes one `<testcase>`.

> **Give each test binary its own file.** Share a reporter to combine suites in one process.
> Independent reporters writing the same path can overwrite each other's results.

---

## Installation

Axiom and the plugin are versioned independently. Run this command from your Go module.

```sh
go get github.com/Nikita-Filonov/axiom@v1.24.0 github.com/Nikita-Filonov/axiom/plugins/testjunit@v0.8.0
```

---

## Example

The login case writes a report after the attempt finishes. Save the example as `junit_test.go`
and run `go test -count=1 junit_test.go`.

```go
package example_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testjunit"
)

func TestLogin(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			testjunit.Plugin(
				testjunit.WithSuiteName("employee/http/auth"),
				testjunit.WithOutputFile("junit-results/http-auth.xml"),
			),
		),
	)

	c := axiom.NewCase(axiom.WithCaseName("succeeds"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.T().Log("request succeeded")
	})
}
```

**Expected result**

The test passes. Open `junit-results/http-auth.xml` to see the suite and its single testcase.

```text
employee/http/auth  [tests=1, failures=0, skipped=0]
└── TestLogin/succeeds  [passed]
```

---

## Configuration

| Option                   | Behavior                                                                         |
|--------------------------|----------------------------------------------------------------------------------|
| `WithSuiteName(name)`    | Set the suite name and testcase `classname`.                                     |
| `WithOutputFile(path)`   | Publish the full report after each completed attempt and subsequent corrections. |
| `WithReporter(reporter)` | Share results or export them explicitly with `Write` or `WriteFile`.             |
| `WithErrorHandler(fn)`   | Handle automatic write errors. The default logs them to stderr.                  |

Automatic export needs no final flush. To fail CI on export errors, use an
[explicit reporter](docs/USAGE.md#explicit-reporter) after `m.Run()`.

---

## Lifecycle

- Each retry adds a testcase. A successful retry leaves the earlier failure visible.
- A policy skip produces a skipped testcase. A filter exclusion produces no record.
- Cleanup publishes a provisional result. Final confirmation can update the same testcase's
  status and duration, including for parallel attempts.

Keep the original `go test` exit code. An interrupted run can leave a valid partial report.

---

## Documentation

- [Usage and migration](docs/USAGE.md) — options, automatic output, manual export and CI.
- [Lifecycle and concurrency](docs/LIFECYCLE.md) — publication, shared reporters, and output ownership.
- [XML format](docs/FORMAT.md) — fields, retry semantics, and limitations.
- [Runnable example](example_test.go) — explicit reporter export.
