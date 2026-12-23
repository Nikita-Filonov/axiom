# 📘 Context

`Context` carries cancellation, deadlines and lightweight data into plugins, fixtures and test steps.
Use separate contexts for database work, messaging and outbound calls.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Typed keys](#typed-keys)

---

## Overview

- **Default** — `Raw` defaults to `context.Background()`. Unset channels inherit `Raw` during normalization.
- **Runner** — `WithRunnerContext` sets shared contexts and data such as the environment.
- **Case** — `WithCaseContext` replaces selected channels and adds or overrides data by key.
- **Config** — `cfg.Context` exposes `Raw`, `DB`, `MQ`, `RPC` and the merged `Data` map.

---

## Example

The runner uses the Go test's context and selects the staging environment. The case gives RPC calls
a five-second timeout and adds a request ID.

```go
package example_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
)

func TestContextExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerContext(
			axiom.WithContextRaw(t.Context()),
			axiom.WithContextData("env", "staging"),
		),
	)

	// -------------------------------------------------------------------------
	// Case-level overrides
	// -------------------------------------------------------------------------

	rpc, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)

	c := axiom.NewCase(
		axiom.WithCaseName("context example"),
		axiom.WithCaseContext(
			axiom.WithContextRPC(rpc),
			axiom.WithContextData("request_id", "abc-123"),
		),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		// Typed data lookup
		env, _ := axiom.GetContextValue[string](&cfg.Context, "env")
		req := axiom.MustContextValue[string](&cfg.Context, "request_id")

		fmt.Println("env:", env)
		fmt.Println("request:", req)

		cfg.Step("work", func() {
			// Only the RPC channel received the case deadline.
			_, ok := cfg.Context.RPC.Deadline()
			fmt.Println("RPC deadline:", ok)
		})
	})
}
```

**Expected result**

```text
env: staging
request: abc-123
RPC deadline: true
```

---

## Configuration

Both `WithRunnerContext` and `WithCaseContext` accept the same options.

| Option                        | Use                                    |
|-------------------------------|----------------------------------------|
| `WithContextRaw(ctx)`         | Base cancellation and deadlines.       |
| `WithContextDB(ctx)`          | Database connections and transactions. |
| `WithContextMQ(ctx)`          | Producers, consumers and streams.      |
| `WithContextRPC(ctx)`         | Outbound calls such as HTTP or gRPC.   |
| `WithContextData(key, value)` | IDs, flags and environment markers.    |

### Design principles

- Pass the relevant `context.Context` to the client operation that should observe its deadline.
- Create clients in [fixtures](../fixture) or [resources](../resource). Keep `Data` for lightweight values.
- Use `Data` to share metadata with fixtures and plugins without adding values to the cancellation context.

---

## Lifecycle

1. `NewRunner` normalizes its contexts, filling missing channels from `Raw`.
2. `Context.Join` applies each non-nil case context independently. The case's `Raw` alone does **not**
   replace the runner's existing `DB`, `MQ` or `RPC`. Override those channels explicitly when needed.
3. Each attempt gets a separate `Data` map. Its values and the underlying Go contexts are shared.
   A retry does not restart a deadline. The code that created a cancellable context owns its cancellation.

---

## Typed keys

`ContextKey[T]` binds a name and a type to a value in `Data`. String access and typed access under
the same name read the same entry.

```go
type ContextKey[T any] struct {
	// unexported fields
}

func NewContextKey[T any](name string) ContextKey[T]

func (k ContextKey[T]) Name() string
func (k ContextKey[T]) Value(value T) ContextOption
func (k ContextKey[T]) Get(c *Context) T
func (k ContextKey[T]) TryGet(c *Context) (T, bool)
```

| Typed key       | String access                  | Missing key or wrong type           |
|-----------------|--------------------------------|-------------------------------------|
| `key.Get(c)`    | `MustContextValue[T](c, name)` | Panics.                             |
| `key.TryGet(c)` | `GetContextValue[T](c, name)`  | Returns the zero value and `false`. |

Like [ResourceKey](../resource#typed-keys), the key lets callers read a typed value without a type
assertion. Given the case `c` and test `t`, use the same key for registration and lookup.

```go
var RequestID = axiom.NewContextKey[string]("request_id")

runner := axiom.NewRunner(
	axiom.WithRunnerContext(RequestID.Value("abc-123")),
)

runner.RunCase(t, c, func(cfg *axiom.Config) {
	id := RequestID.Get(&cfg.Context)
	fmt.Println("request:", id)
})
```

Unlike [LocalKey](../local), `ContextKey` uses just the name for storage. Namespace keys in reusable packages
to avoid collisions.

```go
var RequestID = axiom.NewContextKey[string]("httpservice.request_id")
```
