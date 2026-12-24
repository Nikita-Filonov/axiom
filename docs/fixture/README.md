# 📘 Fixture

A `Fixture` creates a dependency on first use and cleans it up at the end of the attempt.
Use fixtures for test data, per-test clients and setup that depends on other fixtures.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Preloading fixtures with `UseFixtures`](#preloading-fixtures-with-usefixtures)
- [Typed keys](#typed-keys)
- [Parameterised fixtures](#parameterised-fixtures)

---

## Overview

- **Default** — unused fixtures never run. Successful setup runs once per name and attempt.
- **Runner** — register definitions that all cases can use.
- **Case** — add a definition or replace the runner's definition under the same name.
- **Config** — `GetFixture[T](cfg, name)` and typed keys share the attempt's cache.

> **Retries start fresh.** Use a [resource](../resource) when several cases or attempts need to share an instance.

---

## Example

A hook preloads MongoDB and PostgreSQL data. The test reads the database twice, then asks for a
user whose fixture depends on that same database.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

// -----------------------------------------------------------------------------
// Fixtures
// -----------------------------------------------------------------------------

// DBFixture — created once per test attempt, cleaned up automatically.
func DBFixture(cfg *axiom.Config) (any, func(), error) {
	db := fmt.Sprintf("db-%s", cfg.Case.ID)
	cleanup := func() { fmt.Println("closing:", db) }
	return db, cleanup, nil
}

// UserFixture — depends on the DB fixture via GetFixture.
func UserFixture(cfg *axiom.Config) (any, func(), error) {
	db := axiom.GetFixture[string](cfg, "db")
	user := fmt.Sprintf("user-from-%s", db)
	return user, nil, nil
}

// Data fixtures — side-effect-only fixtures that are typically preloaded.

func MongoDataFixture(cfg *axiom.Config) (any, func(), error) {
	fmt.Println("loading mongo data")
	return struct{}{}, func() {
		fmt.Println("cleanup mongo data")
	}, nil
}

func PostgresDataFixture(cfg *axiom.Config) (any, func(), error) {
	fmt.Println("loading postgres data")
	return struct{}{}, func() {
		fmt.Println("cleanup postgres data")
	}, nil
}

// -----------------------------------------------------------------------------
// Test using fixtures
// -----------------------------------------------------------------------------

func TestFixtureExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerFixture("db", DBFixture), // global fixture

		// Data fixtures registered at Runner level.
		axiom.WithRunnerFixture("mongo-data", MongoDataFixture),
		axiom.WithRunnerFixture("postgres-data", PostgresDataFixture),

		// Preload fixtures before test execution.
		axiom.WithRunnerHooks(
			axiom.WithBeforeTest(
				axiom.UseFixtures("mongo-data", "postgres-data"),
			),
		),
	)

	// -------------------------------------------------------------------------
	// Case-level fixtures
	// -------------------------------------------------------------------------

	c := axiom.NewCase(
		axiom.WithCaseID("AUTH-001"),
		axiom.WithCaseName("fixture example"),
		axiom.WithCaseFixture("user", UserFixture), // case-local fixture
	)

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		// First access: fixture is created
		db := axiom.GetFixture[string](cfg, "db")
		fmt.Println("using:", db)

		// Cached access: no setup, no cleanup re-registration
		again := axiom.GetFixture[string](cfg, "db")
		fmt.Println("cached:", again)

		// Fixture with dependency
		user := axiom.GetFixture[string](cfg, "user")
		fmt.Println("user:", user)

		cfg.Step("validate", func() {
			fmt.Println("validating...")
		})
	})
}
```

**Expected result**

```text
loading mongo data
loading postgres data
using: db-AUTH-001
cached: db-AUTH-001
user: user-from-db-AUTH-001
validating...
closing: db-AUTH-001
cleanup postgres data
cleanup mongo data
```

The database opens once. The user fixture has no cleanup, so the database closes before the data fixtures.

---

## Configuration

| Definition                                         | Runner option             | Case option             |
|----------------------------------------------------|---------------------------|-------------------------|
| Name and constructor                               | `WithRunnerFixture`       | `WithCaseFixture`       |
| [Typed key](#typed-keys) and constructor           | `WithRunnerFixtureKey`    | `WithCaseFixtureKey`    |
| Definitions or [variants](#parameterised-fixtures) | `WithRunnerFixtures`      | `WithCaseFixtures`      |
| [Cleanup policy](../policies#fixture-overrides)    | `WithRunnerFixturePolicy` | `WithCaseFixturePolicy` |

A constructor receives `*Config` and returns a value, an optional cleanup and an error. Read another
fixture in the constructor to declare a dependency, as `UserFixture` does above.

---

## Lifecycle

A fixture can depend on other fixtures. Their setup order determines the default cleanup order.

### Lifecycle guarantees

- The first lookup runs setup and caches the result for this `Config`.
- Later lookups emit [`fixture.cache.hit`](../events#cache-lookups-and-retries) and reuse the value
  without registering another cleanup.
- Every retry gets its own cache and cleanup list.

By default, fixtures clean up in reverse setup order (LIFO). This keeps dependencies alive until their users finish.

```text
db setup
user setup
session setup
session cleanup
user cleanup
db cleanup
```

`AfterTest` hooks can still use live fixtures. Axiom starts cleanup even if an `AfterTest` hook panics.
Use `WithRunnerFixturePolicy` to set the [cleanup policy](../policies#fixture-overrides) for all attempts.
`WithCaseFixturePolicy` overrides individual settings for one case.

The test wrapper stays active throughout cleanup.

```text
TestWrap enter
  BeforeTest
  test action
  AfterTest
  fixture cleanup (LIFO by default)
TestWrap exit
```

A cleanup can call `cfg.Step`, `cfg.Log`, `cfg.Assert` and `cfg.Artefact` while the reporting plugin still
has the attempt open.

A missing fixture, a setup error or a type mismatch fails the active subtest.
If a fixture setup returns an error, its cleanup is not registered and the value is not cached. If setup succeeds and
returns a cleanup, Axiom registers that cleanup even when the caller requested the wrong type, preventing leaked setup
work.

### Reporting cleanup as teardown

A fixture schedules its returned cleanup automatically. `cfg.Teardown` runs immediately when called.
Given a `NewReport` constructor, call `cfg.Teardown` inside the returned cleanup to give that work a name.

```go
func ReportFixture(cfg *axiom.Config) (any, func(), error) {
	report := NewReport()

	return report, func() {
		cfg.Teardown("finalize flow report", func() {
			report.Finalize()
			cfg.Artefact(axiom.NewTextArtefact("flow-result.txt", report.String()))
		})
	}, nil
}
```

The cleanup still runs automatically at the end of the attempt. A runtime reporter may display the operation as a
teardown step and attach the emitted artefact to that step.

---

## Preloading fixtures with `UseFixtures`

Some fixtures load data or perform setup even when the test never reads their return values.
Register `UseFixtures` as a `BeforeTest` hook to request them before the body runs.

```go
axiom.WithRunnerHooks(
	axiom.WithBeforeTest(axiom.UseFixtures("mongo-data", "postgres-data")),
)
```

The hook requests each fixture in the given order. The usual cache, automatic cleanup and retry
isolation still apply. For a single case, use `WithCaseHooks`.

---

## Typed keys

`FixtureKey[T]` and `FixtureDef[T]` pair the registry name with a Go type. They use the same
registry, [lifecycle](#lifecycle-guarantees) and cleanup policy as string access.

For a package providing `ServiceClient` and `newClient(cfg)`, the string API typically needs three declarations.

```go
const ClientFixtureKey = "service-client"

func SetClientFixture(cfg *axiom.Config) (any, func(), error) { return newClient(cfg), nil, nil }

func GetClientFixture(cfg *axiom.Config) ServiceClient {
	return axiom.GetFixture[ServiceClient](cfg, ClientFixtureKey)
}
```

Using one key for registration and lookup keeps the types consistent and removes the getter wrapper.

### Two levels

Both examples use a `buildClient` constructor that takes `*axiom.Config` and returns
`(ServiceClient, func(), error)`.

**Level 1 — typed key.** A `FixtureKey[T]` is a typed handle for a name. Use it when the constructor lives elsewhere, is
registered separately, or is chosen dynamically.

```go
var ClientFixture = axiom.NewFixtureKey[ServiceClient]("service-client")

axiom.WithRunnerFixtureKey(ClientFixture, buildClient) // Runner option
client := ClientFixture.Get(cfg)                       // Inside an attempt
```

**Level 2 — self-describing definition.** A `FixtureDef[T]` bundles the key with its constructor, so a fixture is
declared once and both registered and read through the same value.

```go
var ClientFixture = axiom.DefineFixture("service-client", buildClient)

axiom.WithRunnerFixtures(ClientFixture) // Runner option
client := ClientFixture.Get(cfg)
```

`DefineFixture` is `NewFixtureKey` plus its constructor. `def.Key()` returns the underlying level-1 key.

### API

```go
type TypedFixture[T any] func(cfg *Config) (T, func(), error)

type FixtureKey[T any] struct {
	// unexported fields
}

func NewFixtureKey[T any](name string) FixtureKey[T]
func (k FixtureKey[T]) Name() string
func (k FixtureKey[T]) Get(cfg *Config) T // = GetFixture[T](cfg, k.Name())

type FixtureDef[T any] struct {
	// unexported fields
}

func DefineFixture[T any](name string, build TypedFixture[T]) FixtureDef[T]
func (d FixtureDef[T]) Key() FixtureKey[T]
func (d FixtureDef[T]) Name() string
func (d FixtureDef[T]) Get(cfg *Config) T
```

- `Get` is a typed shortcut for `GetFixture[T]`. Both use the same per-attempt cache and cleanup policy.
- A zero-value key panics with `fixture: key must be created with NewFixtureKey`. An empty name panics with
  `fixture: key name must not be empty`.

### Registration

```go
func WithRunnerFixtureKey[T any](key FixtureKey[T], build TypedFixture[T]) RunnerOption
func WithRunnerFixtures(defs ...RunnerFixtureRegistrar) RunnerOption

func WithCaseFixtureKey[T any](key FixtureKey[T], build TypedFixture[T]) CaseOption
func WithCaseFixtures(defs ...CaseFixtureRegistrar) CaseOption
```

`WithRunnerFixtureKey` / `WithCaseFixtureKey` register a level-1 key with an explicit constructor at runner or case
scope. `WithRunnerFixtures` / `WithCaseFixtures` register a batch of level-2 definitions. A `nil` constructor panics with
`fixture: nil constructor`. The unexported methods of `RunnerFixtureRegistrar` and `CaseFixtureRegistrar` restrict
registration to ordinary definitions and the appropriate [parameterised variants](#parameterised-fixtures).

### Interoperability

Both styles use the same registry. A package can migrate one fixture at a time. Given a case `c` and
parent test `t`, register by name and read through the key, or reverse the two.

```go
var Greeting = axiom.NewFixtureKey[string]("greeting")

runner := axiom.NewRunner(
	// string registration
	axiom.WithRunnerFixture("greeting", func(cfg *axiom.Config) (any, func(), error) {
		return "hello", nil, nil
	}),
)

runner.RunCase(t, c, func(cfg *axiom.Config) {
	// typed read of the same slot
	fmt.Println(Greeting.Get(cfg)) // "hello"
})
```

### Example — self-describing definition

`DefineFixture` keeps the name, type, and constructor in one value. `WithRunnerFixtures` registers any number of them.

```go
package example_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
)

type Client struct{ base string }

func newClient() *Client { return &Client{base: "https://api"} }

// ClientFixture is declared once, then registered and read through the same value.
var ClientFixture = axiom.DefineFixture(
	"service-client",
	func(cfg *axiom.Config) (*Client, func(), error) {
		return newClient(), nil, nil
	},
)

func TestFixtureDefExample(t *testing.T) {

	// -------------------------------------------------------------------------
	// Runner-level defaults
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerFixtures(ClientFixture),
	)

	c := axiom.NewCase(axiom.WithCaseName("fixture def"))

	// -------------------------------------------------------------------------
	// Test execution
	// -------------------------------------------------------------------------

	runner.RunCase(t, c, func(cfg *axiom.Config) {
		client := ClientFixture.Get(cfg)
		fmt.Println("client base:", client.base)
	})
}
```

The test prints `client base: https://api`.

### Configuring a fixture

A constructor can read a [Resource](../resource) or the current [Params](../params).
For several named variants, write a factory returning a `FixtureDef`. This example assumes that
`openDB(readOnly)` returns a `*DB` with a `Close` method.

```go
type dbOptions struct{ readOnly bool }
type dbOption func(*dbOptions)

func WithReadOnly() dbOption { return func(o *dbOptions) { o.readOnly = true } }

// DBFixture builds a self-describing fixture configured by options.
func DBFixture(name string, opts ...dbOption) axiom.FixtureDef[*DB] {
	options := dbOptions{}
	for _, opt := range opts {
		opt(&options)
	}

	return axiom.DefineFixture(name, func(cfg *axiom.Config) (*DB, func(), error) {
		db := openDB(options.readOnly)
		return db, func() { db.Close() }, nil
	})
}

var PrimaryDB = DBFixture("db.primary")
var ReplicaDB = DBFixture("db.replica", WithReadOnly())

// runner: axiom.WithRunnerFixtures(PrimaryDB, ReplicaDB)
```

Each variant is a distinct registry entry with its own name and typed accessor, and no framework state is involved.

### Naming

Key names are registry names. Prefer namespaced, stable names, exactly as for string registrations.

```go
var ClientFixture = axiom.DefineFixture("cardsservice.client", buildCardsClient)
var DatabaseFixture = axiom.DefineFixture("cardsservice.database", buildCardsDatabase)
```

Avoid generic names such as `"client"` or `"db"` in shared packages, since a name collision silently overrides the
earlier registration.

> [Resources](../resource#typed-keys) also support a key or a definition. For values in `Context.Data`,
> use a [ContextKey](../context#typed-keys).

---

## Parameterised fixtures

`ParamFixture[P, T]` gives several variants one typed key. Each case chooses a constructor input
with `For(params)`. A [toolset](../toolset) reads the selected variant with the same `Get` call in
every case, without switching on `Params`.

Each variant follows the same [lifecycle](#lifecycle-guarantees) and cleanup policy as an ordinary fixture.

```go
type ParamFixture[P, T any] struct {
	// unexported fields
}

func DefineParamFixture[P, T any](name string, build func(*Config, P) (T, func(), error)) ParamFixture[P, T]

func (f ParamFixture[P, T]) Name() string
func (f ParamFixture[P, T]) Key() FixtureKey[T]
func (f ParamFixture[P, T]) For(params P) CaseFixtureRegistrar
func (f ParamFixture[P, T]) Default(params P) RunnerFixtureRegistrar
func (f ParamFixture[P, T]) Get(cfg *Config) T
```

A selected variant is registered through the fixture options.

```go
func WithRunnerFixtures(fixtures ...RunnerFixtureRegistrar) RunnerOption
func WithCaseFixtures(fixtures ...CaseFixtureRegistrar) CaseOption
```

`WithRunnerFixtures` accepts both ordinary `FixtureDef` values and `pf.Default(params)` registrations in the same
call. `WithCaseFixtures` accepts ordinary definitions and `pf.For(params)`. A case's `For` overrides the runner's
default, including when the chosen parameter is its zero value. The next case without an override still uses the
runner default.

Binding parameters does not construct the fixture. Each attempt constructs its selected variant on first `Get`,
reuses it for subsequent reads, and runs its cleanup after the test. Defaults bound from the same `ParamFixture`
can be registered on different runners independently. As with ordinary fixtures, the last registration under a
given name wins within a runner.

### Example

The ATM tests use a `GRPCFactoryFixture` whose `CreateWithStatus` method accepts an `atmdata.Status`
and returns `(StatefulATM, error)`. Both cases read the resulting ATM through `ByStatus`.

```go
// Bind the status when the case selects a variant.
var ByStatus = axiom.DefineParamFixture(
	"atm-by-status",
	func(cfg *axiom.Config, status atmdata.Status) (StatefulATM, func(), error) {
		prepared, err := GRPCFactoryFixture.Get(cfg).CreateWithStatus(status)
		return prepared, nil, err
	},
)

// Register a fallback alongside the fixture's ordinary dependencies.
runner := axiom.NewRunner(
	axiom.WithRunnerFixtures(
		GRPCFactoryFixture,
		ByStatus.Default(atmdata.StatusEnabled),
	),
)

// Each case selects its own variant, declaratively, next to the other options.
enabled := axiom.NewCase(
	axiom.WithCaseID("107401"),
	axiom.WithCaseName("atm status is enabled"),
	axiom.WithCaseFixtures(ByStatus.For(atmdata.StatusEnabled)),
)

blocked := axiom.NewCase(
	axiom.WithCaseID("107414"),
	axiom.WithCaseName("atm status is blocked"),
	axiom.WithCaseFixtures(ByStatus.For(atmdata.StatusBlocked)),
)

// The toolset reads the selected variant with a single accessor:
//   func (t *tools) PreparedATM() StatefulATM { return ByStatus.Get(t.cfg) }
```

### Param fixture vs factory

Both parameterise a fixture. They differ in how many registry entries exist and when the variant is chosen.

|                  | `ParamFixture`                     | Factory returning `FixtureDef`                       |
|------------------|------------------------------------|------------------------------------------------------|
| Registry entries | one shared name                    | one distinct name per variant                        |
| Variant chosen   | per case, via `For`                | at declaration                                       |
| Best when        | each case uses exactly one variant | variants are known up front and may be used together |

Use a param fixture to replace a `switch` on a case parameter. Use a [factory](#configuring-a-fixture) when you need
several named variants live at once (`PrimaryDB`, `ReplicaDB`).
