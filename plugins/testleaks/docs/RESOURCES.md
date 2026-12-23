# 📘 Resource Tracking

Go has no per-test inventory of files, connections or timers. Register each resource that
the attempt must release.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Response bodies](#response-bodies)
- [Manual tracking](#manual-tracking)
- [Missing cleanup](#missing-cleanup)

---

## Response bodies

Inside a case with `testleaks.Plugin()`, wrap an `io.ReadCloser` when you acquire it.
This fragment uses `io` and `strings` from the [example](../README.md#example).

```go
body := testleaks.TrackReadCloser(cfg, "response body", io.NopCloser(strings.NewReader("ok")))
cfg.T().Cleanup(func() {
	if err := body.Close(); err != nil {
		cfg.T().Error(err)
	}
})
```

The wrapper calls the underlying `Close` and releases the handle even if `Close` returns an error.
Check that error separately.

---

## Manual tracking

For a subscription represented by a cancellation function, release the handle after calling
`cancel`. This fragment uses the standard `context` package inside the same case.

```go
ctx, cancel := context.WithCancel(cfg.Context.Raw)
subscription := testleaks.Track(cfg, "temporary subscription")

cfg.T().Cleanup(func() {
	cancel()
	subscription.Release()
})

cfg.T().Log("subscription active:", ctx.Err() == nil)
```

`Release` is safe to call repeatedly or concurrently. Use a non-empty name and a config with
the plugin installed. Reserve runner-owned resources for [runner cleanup](../../../docs/resource).

---

## Missing cleanup

Remove `subscription.Release()` from the previous example to see the failure. The report includes
the name and registration site of every outstanding handle.

```text
testleaks: 1 tracked resource(s) not released
- temporary subscription (registered at .../leaks_test.go:24)
```

The location points to `Track`. Check that every exit path cleans up the resource and releases
the handle.
