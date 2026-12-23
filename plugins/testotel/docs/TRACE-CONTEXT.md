# 📘 OpenTelemetry Trace Context

Use `testotel.Context(cfg)` in a hook, fixture or test body to connect application work to the attempt span.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Child spans](#child-spans)
- [Context fallback](#context-fallback)
- [Outgoing requests](#outgoing-requests)

---

## Child spans

The [example](../README.md#example) uses a local provider. Inside the case, start a child with
the context returned by the plugin.

```go
ctx := testotel.Context(cfg)
_, child := provider.Tracer("application").Start(ctx, "request")
defer child.End()
```

The recorder returns spans in the order they ended. Replace the final loop in the example
with this check after verifying that two spans ended.

```go
request, attempt := spans[0], spans[1]
if request.Parent().SpanID() != attempt.SpanContext().SpanID() {
	t.Fatal("request span has the wrong parent")
}
```

---

## Context fallback

| State                                        | Result of `testotel.Context(cfg)`                             |
|----------------------------------------------|---------------------------------------------------------------|
| The plugin has started the attempt span      | The context containing that span.                             |
| Before the span starts or without the plugin | `cfg.Context.Raw` when set, otherwise `context.Background()`. |
| Nil config                                   | Panic.                                                        |

The plugin starts the attempt span with `cfg.Context.Raw` as its parent when available.
It leaves the raw, DB, MQ and RPC contexts unchanged.

---

## Outgoing requests

For HTTP, pass the attempt context when building the request. This fragment uses `net/http`
and an instrumented `client` inside a case.

```go
req, err := http.NewRequestWithContext(testotel.Context(cfg), http.MethodGet, "https://example.com/health", nil)
if err != nil {
	cfg.T().Fatal(err)
}

resp, err := client.Do(req)
if err != nil {
	cfg.T().Fatal(err)
}
defer resp.Body.Close()

cfg.T().Log("health check:", resp.Status)
```

The client instrumentation creates the request span. Cross-process correlation also requires
propagation on the client and extraction on the receiving service. Use the same attempt context
for instrumented database calls.
