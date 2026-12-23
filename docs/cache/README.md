# 📘 Cache

`Cache` is a standalone, concurrent store with typed keys. Use it when several callers need the
same value and only one should build it.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Using `Cache` with Axiom](#using-cache-with-axiom)
- [Coordination guarantees](#coordination-guarantees)

---

## Overview

- **Default** — an empty cache. Use `NewCache()` or the zero value.
- **Scope** — callers sharing a `*Cache` share entries. The owner decides how long the cache lives.
- **Key** — the name and Go type together identify an entry.
- **Creation** — `GetOrCreate` coordinates concurrent loads for the same key.

> **Pass a pointer.** Never copy a cache after first use.

---

## Example

Two lookups share a cache and a typed key. A counter records how often the settings are loaded.

```go
package example_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/require"
)

func TestCacheExample(t *testing.T) {
	type Settings struct {
		Environment string
	}

	// -------------------------------------------------------------------------
	// Cache and key
	// -------------------------------------------------------------------------

	cache := axiom.NewCache()
	settingsKey := axiom.NewCacheKey[Settings]("service.settings")

	// -------------------------------------------------------------------------
	// Settings loader
	// -------------------------------------------------------------------------

	loads := 0
	loadSettings := func() (Settings, error) {
		loads++
		return Settings{Environment: "staging"}, nil
	}

	// -------------------------------------------------------------------------
	// Two lookups
	// -------------------------------------------------------------------------

	first, err := settingsKey.GetOrCreate(t.Context(), cache, loadSettings)
	require.NoError(t, err)

	second, err := settingsKey.GetOrCreate(t.Context(), cache, loadSettings)
	require.NoError(t, err)

	// Both calls observe the value produced by the first call.
	require.Equal(t, first, second)
	require.Equal(t, 1, loads)
}
```

**Expected result**

Both calls return `Settings{Environment: "staging"}`. The test verifies that `loads` is `1`.

---

## Configuration

Create the cache where the intended sharing scope begins. Pass the same pointer to each caller.

### API

```go
func NewCache() *Cache
func NewCacheKey[T any](name string) CacheKey[T]

func (key CacheKey[T]) Name() string
func (key CacheKey[T]) Get(cache *Cache) (T, bool)
func (key CacheKey[T]) Set(cache *Cache, value T)
func (key CacheKey[T]) Delete(cache *Cache)
func (key CacheKey[T]) GetOrCreate(
	waitCtx context.Context,
	cache *Cache,
	create func() (T, error),
) (T, error)
```

A key is identified by its name and value type. Keys created with the same name and type address the same entry.
The same name with another type addresses a different entry.

Cached values may be any type, including maps, slices, and nil values.

---

## Lifecycle

An entry stays in memory until it is replaced, deleted or the cache itself becomes unreachable.
There is no automatic cleanup, expiration, eviction, persistence or reporting.

### Ownership and lifecycle

| Owner              | Effective scope                                                                       |
|--------------------|---------------------------------------------------------------------------------------|
| Resource           | The runner holding the resource instance. Joined runners can inherit the same pointer |
| Context value      | Every Config or joined runner inheriting the same pointer                             |
| Local value        | One execution attempt                                                                 |
| Application object | Every consumer receiving that pointer                                                 |

`Cache` synchronizes access to entries. Shared mutable values need their own
synchronization. If a cached value needs cleanup, the component that owns the cache must also own that cleanup.
If a resource holds a `*Cache`, the [join mode](../policies#resource-joins) determines whether a joined runner
shares that pointer and who runs the resource's cleanup.

---

## Using `Cache` with Axiom

Let a [resource](../resource) own the cache to share it across a runner.

```go
var SharedCache = axiom.DefineResource(
	"shared-cache",
	func(_ *axiom.Runner) (*axiom.Cache, func(), error) {
		return axiom.NewCache(), nil, nil
	},
)
```

Given a `Schema` type and a `SchemaLoaderFixture` whose loader returns `(Schema, error)`, a [fixture](../fixture)
can load the value with the current attempt's `Config`.

```go
var schemaKey = axiom.NewCacheKey[Schema]("schema.current")

var SchemaFixture = axiom.DefineFixture("schema", func(cfg *axiom.Config) (Schema, func(), error) {
	cache := SharedCache.Get(cfg.Runner)

	schema, err := schemaKey.GetOrCreate(cfg.Context.Raw, cache, func() (Schema, error) {
		loader := SchemaLoaderFixture.Get(cfg)
		return loader.Load()
	})

	return schema, nil, err
})
```

Resolve creation-only dependencies inside `GetOrCreate`, so a cache hit does not initialize them.
Register both definitions on the runner.

```go
runner := axiom.NewRunner(
	axiom.WithRunnerResources(SharedCache),
	axiom.WithRunnerFixtures(SchemaLoaderFixture, SchemaFixture),
)
```

---

## Coordination guarantees

- `Get` returns only completed values. An absent or pending entry is a miss.
- `GetOrCreate` coordinates construction for one key while operations on other keys proceed independently. Callers
  waiting on the same construction share its result. Successful values are cached. An error leaves the key available
  for a later attempt.
- `waitCtx` is checked before lookup, so an already canceled caller returns promptly even when the key has a value.
  Canceling a waiter affects only that caller. Construction and other waiters continue. Canceling the constructor's
  context after it starts does not interrupt its synchronous work or discard a successful result.
- `Set` and `Delete` establish the state seen by subsequent lookups. Existing waiters still receive the result of the
  construction they joined. That older work cannot overwrite a newer value or restore a deleted entry.
- Inputs are validated before lookup, including on a hit. A nil context or constructor panics. If a constructor panics
  or exits through `runtime.Goexit`, its caller keeps that control flow and waiters receive a diagnostic error.
- Recursive loading of the same key and dependency cycles are unsupported.

Use `GetOrCreate` instead of a separate `Get -> create -> Set` sequence when creation must be coordinated.
