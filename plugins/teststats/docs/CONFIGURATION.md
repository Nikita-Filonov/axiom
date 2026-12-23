# 📘 Configuration

Choose an in-memory collector, JSON files or both. Each `Plugin()` call owns its default collector.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Options](#options)
- [In-memory results](#in-memory-results)
- [JSON output](#json-output)
- [Repeated installation](#repeated-installation)
- [Local development](#local-development)

---

## Options

| Option                      | Default                               | Invalid argument                     |
|-----------------------------|---------------------------------------|--------------------------------------|
| `WithStats(stats)`          | One new collector per `Plugin()` call | `nil` panics                         |
| `WithOutputDir(dir)`        | File output disabled                  | Empty or whitespace-only path panics |
| `WithErrorHandler(handler)` | Log output errors to stderr           | `nil` panics                         |

Passing a nil option to `Plugin` also panics. Creating or installing the plugin does not write files.

---

## In-memory results

Create the collector alongside your runner to keep a reference for later queries.

```go
stats := teststats.NewStats()
plugin := teststats.Plugin(teststats.WithStats(stats))
```

Pass `plugin` to `axiom.WithRunnerPlugins`. Read results through `stats.Attempts()`, `stats.Runs()`, or
`stats.Summary()`. See the [complete test](STATISTICS.md#complete-example).

---

## JSON output

To save files only, use this registration with `axiom.WithRunnerPlugins`.

```go
plugin := teststats.Plugin(teststats.WithOutputDir("./axiom-results"))
```

The plugin creates its own collector. You do not need a `Stats` variable to write files.
Combine `WithStats` and `WithOutputDir` when you also need in-memory queries.

Relative paths are resolved when `Plugin` is created. For multiple test packages, use the
[shared absolute directory example](JSON-OUTPUT.md#run-several-packages).

---

## Repeated installation

| On the same Config                       | Result                                          |
|------------------------------------------|-------------------------------------------------|
| Same `Stats` on Runner and Case          | One stored attempt in that collector            |
| Different collectors                     | Each receives its own copy                      |
| Same output directory on Runner and Case | One set of files. The first error handler wins. |
| Different output directories             | Each receives the snapshots                     |

Directories are compared as absolute, cleaned paths. Symlink aliases are not resolved.

---

## Local development

To test against the local core, create a Go workspace from the repository root.
If you already have a workspace there, use `go work use . ./plugins/teststats` in place of `go work init`.

```sh
go work init . ./plugins/teststats
go test -count=1 ./plugins/teststats/...
```

For a separate project, use the [installation command](../README.md#installation).
