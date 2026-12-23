# 📘 Toolset

A `Toolset` groups helpers prepared for one attempt. Bind them once in a hook and access them
through `cfg.Tools` in the test body.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Why `Toolset` exists](#why-toolset-exists)
- [`Use` vs `Action`](#use-vs-action)
- [Generic service toolsets](#generic-service-toolsets)

---

## Overview

- **Definition** — `NewToolset` combines a typed [Local](../local) key with a builder.
- **Runner** — register `Tools.Bind` in `WithBeforeTest` to build the bundle for every case.
- **Case** — register the same hook on a single case to limit where it runs.
- **Config** — `Tools.Use` supplies `ConfigWithTools[T]`. `Tools.Action` passes `*Config` and `T` separately.

> **Bind before use.** Both adapters read the value from the current attempt. Neither calls the builder.

---

## Example

The builder creates an assertion helper and a service client. The test calls the client with
`cfg.Context.RPC` and checks the response.

```go
package example_test

import (
	"context"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/require"
)

type ServiceClient interface {
	Get(ctx context.Context) (string, error)
}

type Assertions struct {
	t *testing.T
}

func NewAssertions(t *testing.T) *Assertions {
	return &Assertions{t: t}
}

func (a *Assertions) NoError(err error) {
	require.NoError(a.t, err)
}

func NewServiceClient() ServiceClient {
	return fakeClient{}
}

type fakeClient struct{}

func (fakeClient) Get(context.Context) (string, error) {
	return "ok", nil
}

type ServiceTools struct {
	Assertions *Assertions
	Client     ServiceClient
}

var Tools = axiom.NewToolset("example.service.tools", func(cfg *axiom.Config) *ServiceTools {
	return &ServiceTools{
		Assertions: NewAssertions(cfg.T()),
		Client:     NewServiceClient(),
	}
})

func TestToolsetExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerHooks(
			axiom.WithBeforeTest(Tools.Bind),
		),
	)

	c := axiom.NewCase(
		axiom.WithCaseName("toolset example"),
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, Tools.Use(func(cfg *axiom.ConfigWithTools[*ServiceTools]) {
		resp, err := cfg.Tools.Client.Get(cfg.Context.RPC)

		cfg.Tools.Assertions.NoError(err)
		require.Equal(cfg.T(), "ok", resp)
	}))
}
```

**Expected result**

The fake client returns `"ok"` and a nil error. Both assertions run against the current subtest and pass.

---

## Configuration

Pass a key name and a builder to `NewToolset`. The builder receives the `Config` for the current attempt.

### API

```go
type ConfigWithTools[T any] struct {
	*Config
	Tools T
}

type Toolset[T any] struct {
	// unexported fields
}

func NewToolset[T any](name string, build func(*Config) T) Toolset[T]

func (t Toolset[T]) Bind(cfg *Config)
func (t Toolset[T]) Use(action func(*ConfigWithTools[T])) TestAction
func (t Toolset[T]) Action(action func(*Config, T)) TestAction
func (t Toolset[T]) Get(cfg *Config) (T, bool)
func (t Toolset[T]) Must(cfg *Config) T
```

- `Bind` stores the built value in `cfg.Local`.
- `Use` reads that value and passes a typed `ConfigWithTools[T]` to the action.
- `Action` is an alternative adapter. It reads the same value and passes the original `*Config` and typed tools as
  separate arguments.
- `Get` and `Must` read the bound value directly. A missing binding returns `false` from `Get` and causes `Must` to panic.

### Naming

Toolset names become local key names. Together with the toolset type, they define the local slot used for lookup and
error messages.

Use a namespaced key in each service package. These declarations live in separate packages.

```go
var Tools = axiom.NewToolset("cardsservice.tools", buildCardsTools)
```

```go
var Tools = axiom.NewToolset("cashbackservice.tools", buildCashbackTools)
```

Avoid overly generic reusable names such as `"tools"` in shared packages.

---

## Lifecycle

1. `BeforeTest` calls `Tools.Bind` inside the subtest, where the builder can use `cfg.T()`.
2. `Bind` stores the result in `cfg.Local`. `Use` and `Action` read that same value.
3. Every retry and every other case gets a separate store. The builder runs again on the next bind.

Use a [resource](../resource) for shared infrastructure and a [fixture](../fixture) for lazy setup
with cleanup. A toolset can combine both with helpers bound to the current test.

### Missing bind

If `Use` or `Action` runs before `Bind`, the lookup panics because the local value is missing.
Axiom reports that panic as a test failure.

Register the hook when configuring the runner.

```go
runner := axiom.NewRunner(
	axiom.WithRunnerHooks(
		axiom.WithBeforeTest(Tools.Bind),
	),
)
```

### Concurrency

`Toolset` uses `Local`, so it follows the same concurrency model.

- bind before the test body
- read in the test body
- avoid concurrent mutation unless the stored value owns its synchronization

`Toolset` does not make the tools inside it thread-safe.

---

## Why `Toolset` exists

In a service package with its own client and assertions, every test body may end up repeating setup code.

```go
runner.RunCase(t, c, func(cfg *axiom.Config) {
	assertions := NewAssertions(cfg.T())
	client := getServiceClient(cfg.Runner)
	trace := getTraceClient(cfg.Runner)

	_ = assertions
	_ = client
	_ = trace
})
```

A package might also define its own case context wrapper.

```go
type CardsCaseCtx struct {
	*axiom.Config
	Assertions *Assertions
	Client     CardsClient
	Trace      *TraceClient
}
```

`Toolset` keeps the core `Config` non-generic. Using `Tools` from the example, the test can check
an error `err` through the typed view.

```go
Tools.Use(func(cfg *axiom.ConfigWithTools[*ServiceTools]) {
	cfg.Tools.Assertions.NoError(err)
})
```

---

## `Use` vs `Action`

Given the `ServiceTools` and `Tools` from the example and an error `err`, `Use` exposes helpers on `cfg.Tools`.

```go
Tools.Use(func(cfg *axiom.ConfigWithTools[*ServiceTools]) {
	cfg.Tools.Assertions.NoError(err)
})
```

`Action` keeps the original `*Config` and passes the same tools as a second argument.

```go
Tools.Action(func(cfg *axiom.Config, tools *ServiceTools) {
	tools.Assertions.NoError(err)
})
```

---

## Generic service toolsets

When many packages follow the same pattern, keep the bundle generic and only provide the service-specific client
resolver. This version assumes the shared package also provides `TraceClient` and `GetTraceClient`.

```go
type ServiceTools[C any] struct {
	Assertions *Assertions
	Client     C
	Trace      *TraceClient
}

func NewServiceToolset[C any](
	name string,
	client func(*axiom.Runner) C,
) axiom.Toolset[*ServiceTools[C]] {
	return axiom.NewToolset(name, func(cfg *axiom.Config) *ServiceTools[C] {
		return &ServiceTools[C]{
			Assertions: NewAssertions(cfg.T()),
			Client:     client(cfg.Runner),
			Trace:      GetTraceClient(cfg.Runner),
		}
	})
}
```

A service package supplies the resolver for its own resource.

```go
var Tools = NewServiceToolset(
	"cardsservice.tools",
	getCardsServiceClientResource,
)
```
