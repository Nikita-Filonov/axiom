package testotel_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testotel"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func recordedProvider(t *testing.T) (*sdktrace.TracerProvider, *tracetest.SpanRecorder) {
	t.Helper()
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	t.Cleanup(func() { require.NoError(t, provider.Shutdown(context.Background())) })
	return provider, recorder
}

func attributes(span sdktrace.ReadOnlySpan) map[string]attribute.Value {
	values := make(map[string]attribute.Value)
	for _, item := range span.Attributes() {
		values[string(item.Key)] = item.Value
	}
	return values
}

func eventNames(events []sdktrace.Event) []string {
	names := make([]string, 0, len(events))
	for _, event := range events {
		names = append(names, event.Name)
	}
	return names
}

func TestPlugin_RejectsNilConfig(t *testing.T) {
	require.PanicsWithValue(t, "testotel: nil config", func() { testotel.Plugin()(nil) })
}

func TestAttemptSpanAndContext(t *testing.T) {
	provider, recorder := recordedProvider(t)
	parentContext, parent := provider.Tracer("test").Start(t.Context(), "parent")
	runner := axiom.NewRunner(
		axiom.WithRunnerContext(axiom.WithContextRaw(parentContext)),
		axiom.WithRunnerPlugins(testotel.Plugin(testotel.WithTracerProvider(provider))),
	)

	var cleanupFinished time.Time
	caseDef := axiom.NewCase(axiom.WithCaseID("case-1"), axiom.WithCaseName("works"))
	runner.RunCase(t, caseDef, func(cfg *axiom.Config) {
		attemptContext := testotel.Context(cfg)
		spanContext := trace.SpanFromContext(attemptContext).SpanContext()
		require.True(cfg.T(), spanContext.IsValid())
		require.Equal(cfg.T(), parent.SpanContext().TraceID(), spanContext.TraceID())
		require.NotEqual(cfg.T(), cfg.Context.Raw, attemptContext)

		cfg.Step("prepare", func() {
			_, child := provider.Tracer("application").Start(testotel.Context(cfg), "client request")
			child.End()
		})
		cfg.Log(axiom.NewInfoLog("secret log body"))
		cfg.Event(axiom.NewEvent(axiom.EventTypeAssert, axiom.WithEventMessage("secret assertion")))
		cfg.T().Cleanup(func() { cleanupFinished = time.Now() })
	})
	parent.End()

	spans := recorder.Ended()
	require.Len(t, spans, 3)
	var attempt, child sdktrace.ReadOnlySpan
	for _, span := range spans {
		switch span.Name() {
		case "axiom.test":
			attempt = span
		case "client request":
			child = span
		}
	}
	require.NotNil(t, attempt)
	require.NotNil(t, child)
	require.Equal(t, parent.SpanContext().SpanID(), attempt.Parent().SpanID())
	require.Equal(t, attempt.SpanContext().SpanID(), child.Parent().SpanID())
	require.False(t, attempt.EndTime().Before(cleanupFinished))
	require.Equal(t, codes.Unset, attempt.Status().Code)
	attrs := attributes(attempt)
	require.Equal(t, "passed", attrs["axiom.test.status"].AsString())
	require.Equal(t, "works", attrs["axiom.case.name"].AsString())
	require.Equal(t, "case-1", attrs["axiom.case.id"].AsString())
	require.Equal(t, int64(1), attrs["axiom.execution.attempt"].AsInt64())
	require.NotEmpty(t, attrs["axiom.execution.id"].AsString())
	require.Equal(t, "github.com/Nikita-Filonov/axiom/plugins/testotel", attempt.InstrumentationScope().Name)
	require.Equal(t, []string{"step.start", "step.finish"}, eventNames(attempt.Events()))
	encoded := fmt.Sprint(attempt.Attributes(), attempt.Events(), attempt.Status())
	require.NotContains(t, encoded, "secret log body")
	require.NotContains(t, encoded, "secret assertion")
}
