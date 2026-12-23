# 📘 Goroutine Checks

The checker uses Go's standard goroutine profile to identify workers started by one attempt.
It needs no `GOEXPERIMENT` setting.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Attempt labels](#attempt-labels)
- [Worker shutdown](#worker-shutdown)
- [Ignoring a worker](#ignoring-a-worker)
- [Reading a report](#reading-a-report)

---

## Attempt labels

The test wrapper applies a pprof label while hooks, the body and fixtures run. New goroutines
inherit the label, so parallel cases and retries can run independent checks.

The checker cannot attribute work to an attempt when it runs in an existing worker pool,
starts in a callback after the wrapper returns or replaces the pprof labels.

---

## Worker shutdown

Inside the [example case](../README.md#example), signal the worker and wait for it before cleanup returns.

```go
stop := make(chan struct{})
stopped := make(chan struct{})

go func() {
	defer close(stopped)
	<-stop
}()

cfg.T().Cleanup(func() {
	close(stop)
	<-stopped
})
```

The check starts after this cleanup. The grace period allows remaining workers time to exit.
The check finishes early when both the goroutine and resource lists are empty.

---

## Ignoring a worker

For a deliberately long-lived goroutine, copy the fully qualified function name from its stack.
Pass the option to the runner's plugin registration.

```go
testleaks.Plugin(
	testleaks.WithIgnoreFunction("example.com/project/metrics.run"),
	testleaks.WithIgnoreFunction("example.com/project/metrics.flush"),
)
```

A single exact frame match excludes the whole stack group. To disable all goroutine checks
and keep [resource tracking](RESOURCES.md), use `testleaks.WithoutGoroutines()`.

---

## Reading a report

A failure shows the remaining goroutine count and up to eight stack groups with up to sixteen
frames each. Start at the frame where the worker is waiting and check who signals it to stop.

A worker still running at the deadline can exit later. The report describes what was alive
at the last check.
