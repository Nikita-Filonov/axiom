# 📘 CLI Flags Usage

Read parsed flags during runner setup, inspect which values were supplied and isolate flag sets in tests.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Shared setup and TestMain](#shared-setup-and-testmain)
- [Isolated flag sets](#isolated-flag-sets)
- [Inspecting flags](#inspecting-flags)
- [Multiple packages](#multiple-packages)

---

## Shared setup and TestMain

Go parses flags before ordinary tests. In `TestMain`, parse them yourself before calling
[`RunPackage`](../../../docs/package). The runner starts its `BeforeAll` hooks before `m.Run`.

Add the following function to a package with a shared `runner`, importing `flag`, `os` and `testing`.

```go
func TestMain(m *testing.M) {
	flag.Parse()
	os.Exit(axiom.RunPackage(m, runner))
}
```

Resource constructors and `BeforeAll` can call `custom.Get(runner)` directly. The flags resource
loads on demand. A separate loading hook is unnecessary.

---

## Isolated flag sets

Declare flags on the same `*flag.FlagSet` that the runner reads. This test parses its own
arguments and leaves `flag.CommandLine` unchanged. Save it as `isolated_test.go` and run
`go test -v -count=1 isolated_test.go`.

```go
package example_test

import (
	"flag"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testflags"
)

func TestIsolatedFlags(t *testing.T) {

	// -------------------------------------------------------------------------
	// Flag declaration
	// -------------------------------------------------------------------------

	fs := flag.NewFlagSet("example", flag.ContinueOnError)
	custom := testflags.Int(
		testflags.WithName("axiom.custom"),
		testflags.WithFlagSet(fs),
	)

	// -------------------------------------------------------------------------
	// Runner configuration
	// -------------------------------------------------------------------------

	runner := axiom.NewRunner(
		axiom.WithRunnerResources(
			testflags.Resource(testflags.WithSource(fs)),
		),
	)

	// -------------------------------------------------------------------------
	// Parse before the first read
	// -------------------------------------------------------------------------

	if err := fs.Parse([]string{"-axiom.custom=55"}); err != nil {
		t.Fatal(err)
	}

	entry, _ := testflags.Get(runner).Lookup(custom.Name())
	t.Logf("value=%d default=%s set=%t", custom.Get(runner), entry.Default, entry.Set)
}
```

**Expected result**

```text
value=55 default=0 set=true
```

For an existing `fs.Int("axiom.custom", 0, "custom value")` declaration, use
`testflags.NewFlagKey[int]("axiom.custom")` in place of the `testflags.Int` call.

---

## Inspecting flags

`testflags.Get(runner)` returns a read-only snapshot of every flag on the source. On
`flag.CommandLine` this includes Go's `test.*` flags.

| Method         | Result                                 |
|----------------|----------------------------------------|
| `Get(name)`    | The untyped value and a presence flag. |
| `Lookup(name)` | An entry and a presence flag.          |
| `All()`        | A new slice of entries sorted by name. |

An entry contains `Name`, `Usage`, the original textual `Default`, the parsed `Value` and `Set`.
Passing `0`, `false` or `""` explicitly sets `Set` to true. Calls to `flag.Set` count too.

### Lifetime and errors

- Concurrent reads share one snapshot. Finish parsing and source mutation before the first read.
- Custom `flag.Getter` values keep their dynamic type. Other custom flags expose their `String()` value.
  Getter values are shallow copies, so keep referenced objects immutable.
- Reading before parsing returns an error from `TryGet`. A later read can succeed after parsing.
  A panic during capture from a custom flag value is repeated on later reads.
- A copied or joined runner can share cached state. An uncached definition creates fresh state.
  See [resource joins](../../../docs/resource#join-semantics).

---

## Multiple packages

```sh
go test -v ./... -args -axiom.custom=55
```

`-args` forwards the arguments to each selected test binary. Every package with tests must register
`axiom.custom` or its binary will reject the unknown flag. A shared test configuration package can
declare the flag once for all importing packages.
