# 📘 Local

`Local` stores typed values on a [Config](../config). Use it for helpers and temporary state that
hooks prepare for the current attempt.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Local vs other state](#local-vs-other-state)
- [When to use `Local`](#when-to-use-local)

---

## Overview

- **Default** — every attempt starts with an empty `cfg.Local`.
- **Runner** — register a `BeforeTest` hook to prepare a helper for every case.
- **Case** — use a case hook to prepare a value only for that scenario.
- **Config** — `SetLocal`, `GetLocal` and `MustLocal` access values by typed key.

> **Each retry starts with an empty `Local`.** Initialize attempt-specific values again in `BeforeTest`.

### Why `Local` exists

Keep values created during the attempt close to the code that uses them.

- assertion helpers bound to the current `cfg.T()`
- a typed wrapper around a shared resource
- a generated ID used by the current case
- a helper object prepared by `BeforeTest`
- temporary state shared between hooks and the test body

`Local` gives those values an explicit home without global state, `context.WithValue`, or suite-level mutable fields.

---

## Example

A hook binds the assertion helper to the current subtest. The test body looks it up by key.

```go
package example_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/require"
)

type Assertions struct {
	t *testing.T
}

func NewAssertions(t *testing.T) *Assertions {
	return &Assertions{t: t}
}

func (a *Assertions) NoError(err error) {
	require.NoError(a.t, err)
}

var AssertionsKey = axiom.NewLocalKey[*Assertions]("example.assertions")

func TestLocalExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerHooks(
			axiom.WithBeforeTest(func(cfg *axiom.Config) {
				axiom.SetLocal(cfg, AssertionsKey, NewAssertions(cfg.T()))
			}),
		),
	)

	c := axiom.NewCase(
		axiom.WithCaseName("local example"),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		assertions := axiom.MustLocal(cfg, AssertionsKey)

		var err error
		assertions.NoError(err)
	})
}
```

**Expected result**

`MustLocal` returns the helper created in `BeforeTest`. The assertion passes because `err` is nil.
A retry would bind a new helper to its own `cfg.T()`.

---

## Configuration

The name and the Go type together identify a local slot.

### API

```go
type LocalKey[T any] struct {
	// unexported fields
}

func NewLocalKey[T any](name string) LocalKey[T]

func SetLocal[T any](cfg *Config, key LocalKey[T], value T)
func GetLocal[T any](cfg *Config, key LocalKey[T]) (T, bool)
func MustLocal[T any](cfg *Config, key LocalKey[T]) T
```

Two keys with the same name and type read the same entry. Changing the type selects a different entry.

```go
first := axiom.NewLocalKey[string]("request-id")
second := axiom.NewLocalKey[string]("request-id")

// first and second address the same Local value.
```

Key names are part of the public contract. Prefer namespaced names in reusable packages.

```go
var AssertionsKey = axiom.NewLocalKey[*Assertions]("testassertions.assertions")
```

- `SetLocal` writes or replaces the entry.
- `GetLocal` returns the zero value and `false` for a missing entry. A stored zero value or `nil` counts as present.
- `MustLocal` returns the stored value, including `nil`, and panics for a missing entry.

`NewLocalKey` panics on an empty name. `SetLocal`, `GetLocal` and `MustLocal` panic if `cfg` is `nil`
or the key is the zero value.

---

## Lifecycle

`BeforeTest` runs inside the case subtest, so it can bind helpers to `cfg.T()`.

```text
Runner.RunCase
  attempt #1
    Config
      Local

  attempt #2
    Config
      Local
```

Each attempt has its own `Local`. Even retries of the same case start without earlier entries.

### Concurrency

`Local` does not synchronize concurrent writes.

1. Bind values before the test body, usually in `BeforeTest`.
2. Read those values in the test body.
3. Avoid concurrent mutation.

If a test starts goroutines and mutates values stored in `Local`, the test owns the synchronization for those values.

Protecting the `Local` map alone would not make the values inside it safe. For example, a toolset may contain a map,
client, matcher, or assertion helper with its own concurrency rules.

---

## Local vs other state

| Concept       | Lifetime             | Intended usage                                                 |
|---------------|----------------------|----------------------------------------------------------------|
| `Local`       | One Config / attempt | Runtime helpers and temporary state prepared for the test body |
| `Context`     | Runner + Case merge  | Execution contexts, cancellation boundaries, lightweight data  |
| `Fixture`     | One test attempt     | Lazy setup with cleanup, created on first access               |
| `Resource`    | Runner               | Shared infrastructure reused across tests and retries          |
| `Suite` field | Suite instance       | State shared by the suite's cases                              |

---

## When to use `Local`

**Use `Local` when**

- a value is prepared by a hook and consumed by the test body
- a helper must be bound to the current case-level `*testing.T`
- the value should be fresh for each retry
- global state or suite fields would make ownership unclear

**Choose another owner for**

- long-lived clients shared across tests — use [Resource](../resource)
- lazy setup with cleanup — use [Fixture](../fixture)
- request contexts and cancellation — use [Context](../context)
- values that must be safe for concurrent mutation without additional locking
