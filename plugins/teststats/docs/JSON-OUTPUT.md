# 📘 JSON output

Enable incremental JSON output to preserve attempts across packages and load them after the test processes exit.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Enable files](#enable-files)
- [Run several packages](#run-several-packages)
- [Handle write errors](#handle-write-errors)
- [Preserve the test exit code in CI](#preserve-the-test-exit-code-in-ci)

---

## Enable files

This example reads `AXIOM_RESULTS_DIR` in application code. The plugin only receives the resolved path.
Save it as `login_test.go` and run `AXIOM_RESULTS_DIR="$PWD/axiom-results" go test -count=1 login_test.go`.

```go
package example_test

import (
	"os"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/teststats"
)

func TestLogin(t *testing.T) {

	// -------------------------------------------------------------------------
	// Output directory
	// -------------------------------------------------------------------------

	resultsDir := os.Getenv("AXIOM_RESULTS_DIR")
	if resultsDir == "" {
		t.Fatal("set AXIOM_RESULTS_DIR before running tests")
	}

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			teststats.Plugin(teststats.WithOutputDir(resultsDir)),
		),
	)

	c := axiom.NewCase(axiom.WithCaseName("login"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.T().Log("login succeeded")
	})
}
```

**Expected result**

The test passes. The output directory contains one process directory with `attempt-1.json` and `run.json`.
No `TestMain` or final flush is needed. Without `AXIOM_RESULTS_DIR` the example fails before creating the runner.

---

## Run several packages

Run the packages from your project root with a shared absolute path.

```sh
export AXIOM_RESULTS_DIR
AXIOM_RESULTS_DIR="$(mktemp -d "$PWD/axiom-results.XXXXXX")"
go test -count=1 ./...
```

| Setting                                   | Reason                                                           |
|-------------------------------------------|------------------------------------------------------------------|
| Same absolute directory for every package | Go test binaries normally run from different package directories |
| Fresh directory per invocation            | The plugin does not remove old files                             |
| `-count=1`                                | Cached tests do not execute the plugin or produce fresh files    |

A case with two attempts produces the following files.

```text
axiom-results.A1B2C3/
└── processes/
    └── <process-id>/
        └── runs/
            └── <run-key>/
                ├── attempt-1.json
                ├── attempt-2.json
                └── run.json
```

Each test binary has a separate process ID. See [the file contents](JSON-FORMAT.md).

---

## Handle write errors

The default handler logs to stderr. To route errors to a logger with `Printf`, use this registration
with the `resultsDir` from the example.

```go
teststats.Plugin(
	teststats.WithOutputDir(resultsDir),
	teststats.WithErrorHandler(func(err error) {
		logger.Printf("statistics export: %v", err)
	}),
)
```

Handlers run synchronously and can be called concurrently by different plugin instances. They must return normally
and should not call `t.Error`, `t.Fatal`, or `t.Skip`. Output failures do not otherwise fail the test.

---

## Preserve the test exit code in CI

Set `AXIOM_RESULTS_DIR` as above and save the exit code before publishing files.

```sh
test_exit_code=0
go test -count=1 ./... || test_exit_code=$?

# Upload "$AXIOM_RESULTS_DIR" here using your CI's artifact mechanism.
# An optional publisher must not stop this script before the final exit.

exit "$test_exit_code"
```

Read the saved files with [teststats.Load](LOADING.md). Publishing remains the caller's responsibility.
The loader does not send notifications or change the original test exit code.
