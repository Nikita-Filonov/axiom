# 📘 Allure Assertions

Pass `testallure.T(cfg)` to Testify or Gomega to include the failure message and stack
in the Allure report. The same failure also fails the Go test.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Overview](#overview)
- [Testify](#testify)
- [Gomega](#gomega)
- [Stack traces](#stack-traces)

---

## Overview

- **Native test** — an assertion against `cfg.T()` can fail the test and step without giving Allure
  the assertion message or stack.
- **Allure adapter** — `testallure.T(cfg)` forwards failures to the active Allure context.
  Constructing the adapter without `testallure.Plugin()` installed panics.
- **Default output** — the failure message includes the stack. The active step or test also receives
  a plain-text attachment named `Stacktrace`.

---

## Testify

The adapter implements the `TestingT` interfaces used by `testify/require` and `testify/assert`.
This example deliberately fails so you can inspect the report.

```go
package example_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testallure"
	"github.com/stretchr/testify/require"
)

func TestLoginFailure(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(testallure.Plugin()),
	)

	c := axiom.NewCase(axiom.WithCaseName("user can log in"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		// The adapter resolves the active step when the assertion fails.
		req := require.New(testallure.T(cfg))

		cfg.Step("validate response", func() {
			const expected, actual = 200, 401
			req.Equal(expected, actual, "login status must match")
		})
	})
}
```

**Expected result**

`go test` fails. Both the test and the step show `login status must match` with the expected
and actual values. The stack attachment belongs to the step.

```text
user can log in  [failed]
└── validate response  [failed]
    └── Stacktrace  (text/plain)
```

`require` stops the current test goroutine on failure. To continue checking the response,
switch the import to `github.com/stretchr/testify/assert`, remove the `req` declaration and
replace `req.Equal` with the following call.

```go
assert.Equal(testallure.T(cfg), expected, actual, "login status must match")
```

---

## Gomega

The adapter also implements `types.GomegaTestingT`. With `github.com/onsi/gomega` imported and
a `fetch func() bool` that checks whether a record exists, use the adapter inside the active step.

```go
g := gomega.NewWithT(testallure.T(cfg))
g.Eventually(fetch, "60s", "1s").Should(gomega.BeTrue(), "record must appear")
g.Consistently(fetch, "2s", "100ms").Should(gomega.BeTrue(), "record must stay visible")
```

The first check waits for the record to appear. The second checks that it stays visible.
Keep both checks inside the step so a failure reaches the correct Allure context.

---

## Stack traces

Pass stack options to `testallure.T`. They apply to that adapter only.
The plugin's [`WithoutAttachments()`](CONFIGURATION.md#attachments) setting applies only to Axiom artefacts.

| Option                          | Default      | Effect                                                        |
|---------------------------------|--------------|---------------------------------------------------------------|
| `WithInlineStack(enabled)`      | `true`       | Append the stack to the failure message.                      |
| `WithStackAttachment(enabled)`  | `true`       | Attach the stack as plain text.                               |
| `WithStackAttachmentName(name)` | `Stacktrace` | Set the attachment name. An empty string leaves it unchanged. |

To keep the message short and save the stack separately, replace the adapter in the Testify example.

```go
req := require.New(testallure.T(cfg,
	testallure.WithInlineStack(false),
	testallure.WithStackAttachmentName("login-stack.txt"),
))
```

**Expected result**

The result stays `failed`. The message contains the assertion details and the step contains
`login-stack.txt`. Set `WithStackAttachment(false)` as well to omit the adapter's stack trace.

`commons/gotest` fills the native `Trace` field on panic, which marks the affected test or step
`broken`. The adapter leaves `Trace` empty for assertion failures. See [failures and panics](LIFECYCLE.md#failures-and-panics).
