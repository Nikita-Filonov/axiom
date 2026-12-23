# 📘 JUnit Usage

Choose automatic publication for incremental results or export the reporter yourself to handle
write errors in the test process.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Automatic output](#automatic-output)
- [Options](#options)
- [Explicit reporter](#explicit-reporter)
- [CI configuration](#ci-configuration)
- [Migration to v0.4.0](#migration-to-v040)

---

## Automatic output

After [installation](../README.md#installation), register one plugin on the package runner.
The following declaration uses `axiom` and `testjunit` from the [example](../README.md#example).

```go
var runner = axiom.NewRunner(
	axiom.WithRunnerPlugins(
		testjunit.Plugin(
			testjunit.WithSuiteName("employee/http/auth"),
			testjunit.WithOutputFile("junit-results/http-auth.xml"),
		),
	),
)
```

Each completed attempt updates the XML file. Late status or timing corrections update it again.
No JUnit-specific `TestMain` or final `WriteFile` call is required. Creating `Plugin(...)` prepares
settings. Axiom registers the output when it installs the plugin on a config.

---

## Options

| Option                 | Default                             | Behavior                                                                                        |
|------------------------|-------------------------------------|-------------------------------------------------------------------------------------------------|
| `WithReporter(r)`      | New reporter per `Plugin(...)` call | Share a collector or export it manually. `nil` panics.                                          |
| `WithSuiteName(name)`  | `axiom`                             | Set suite name and testcase classname. Empty names panic.                                       |
| `WithOutputFile(path)` | Disabled                            | Enable incremental XML. Empty/blank paths panic. Relative paths resolve at plugin construction. |
| `WithErrorHandler(fn)` | `log.Print`                         | Handle automatic output errors. `nil` is rejected at plugin construction.                       |

With a package logger that implements `Printf`, pass an error handler to the plugin.

```go
testjunit.Plugin(
	testjunit.WithOutputFile("junit-results/auth.xml"),
	testjunit.WithErrorHandler(func(err error) {
		logger.Printf("JUnit output: %v", err)
	}),
)
```

Handlers run without internal locks and can run concurrently. Avoid failing or skipping tests inside a handler.
An automatic write failure leaves the test exit code unchanged. A later publication retries the full snapshot.

---

## Explicit reporter

Save this example as `reporter_test.go` and run `go test -count=1 reporter_test.go`.
The package owns the reporter and calls `WriteFile` after all tests, including parallel cases, finish.

```go
package example_test

import (
	"log"
	"os"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testjunit"
)

var reporter = testjunit.NewReporter()

func TestMain(m *testing.M) {
	code := m.Run()

	// Preserve a test failure even when export also fails.
	if err := reporter.WriteFile("junit-results/auth.xml"); err != nil {
		log.Print(err)
		if code == 0 {
			code = 1
		}
	}

	os.Exit(code)
}

func TestLogin(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			testjunit.Plugin(
				testjunit.WithReporter(reporter),
				testjunit.WithSuiteName("employee/http/auth"),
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

`junit-results/auth.xml` contains one passing testcase. If export fails after a successful run,
the process exits with code `1`.

- `reporter.Write(io.Writer)` exports to a caller-owned writer. Both export methods return errors directly.
- `WithErrorHandler` applies only to automatic output. Add `WithOutputFile` to combine both modes.
- Keep any existing [package resource lifecycle](../../../docs/package) in `TestMain`.

---

## CI configuration

Use a fresh output directory per launch and a distinct filename per Go test package.

```text
junit-results/
├── http-auth.xml
├── http-users.xml
└── grpc-catalogservice.xml
```

The plugin leaves environment handling to your application. This helper uses `os` and `path/filepath`
to enable automatic output when `JUNIT_RESULTS_DIR` is set.

```go
func JUnitPlugin(suiteName, filename string) axiom.Plugin {
	options := []testjunit.Option{testjunit.WithSuiteName(suiteName)}
	if directory := os.Getenv("JUNIT_RESULTS_DIR"); directory != "" {
		options = append(options, testjunit.WithOutputFile(filepath.Join(directory, filename)))
	}
	return testjunit.Plugin(options...)
}
```

In GitLab CI, collect the XML files even when the job fails.

```yaml
artifacts:
  when: always
  reports:
    junit: junit-results/*.xml
```

---

## Migration to v0.4.0

Version `v0.4.0` moved the reporter argument into an option. Given an existing `reporter`,
choose the registration that matches your export policy.

```go
// Before
testjunit.Plugin(reporter, testjunit.WithSuiteName("auth"))

// Keep explicit reporter access
testjunit.Plugin(testjunit.WithReporter(reporter), testjunit.WithSuiteName("auth"))

// Use automatic output only
testjunit.Plugin(
	testjunit.WithSuiteName("auth"),
	testjunit.WithOutputFile("junit-results/auth.xml"),
)
```

Remove manual final export only when stderr logging is the desired output-error policy.
Attempt outcomes, retry representation, and XML fields are unchanged.
