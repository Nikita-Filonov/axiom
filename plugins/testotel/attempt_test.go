package testotel_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testotel"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/codes"
)

func TestLifecycleFailureAndDuplicateInstallation(t *testing.T) {
	provider, recorder := recordedProvider(t)
	plugin := testotel.Plugin(testotel.WithTracerProvider(provider))
	t.Run("attempt", func(sub *testing.T) {
		cfg := &axiom.Config{RootT: sub, Case: &axiom.Case{Name: "manual"}}
		plugin(cfg)
		plugin(cfg)
		cfg.Event(axiom.NewEvent(axiom.EventTypeCaseStart))
		cfg.Event(
			axiom.NewEvent(
				axiom.EventTypeFixtureSetupFailed,
				axiom.WithEventName("database"),
				axiom.WithEventMessage("secret password"),
			),
		)
		cfg.Event(axiom.NewEvent(axiom.EventTypeCaseFinish))
	})

	spans := recorder.Ended()
	require.Len(t, spans, 1)
	require.Equal(t, codes.Error, spans[0].Status().Code)
	require.Equal(t, "failed", attributes(spans[0])["axiom.test.status"].AsString())
	require.Equal(t, []string{"fixture.setup.failed"}, eventNames(spans[0].Events()))
	require.Equal(t, "database", spans[0].Events()[0].Attributes[0].Value.AsString())
	require.NotContains(t, spans[0].Status().Description, "secret password")
	require.NotContains(t, fmt.Sprint(spans[0].Attributes(), spans[0].Events()), "secret password")
}

func TestEventsOutsideAttemptDoNotCreateOrChangeSpans(t *testing.T) {
	provider, recorder := recordedProvider(t)
	plugin := testotel.Plugin(testotel.WithTracerProvider(provider))
	noTest := &axiom.Config{}
	plugin(noTest)
	noTest.Event(axiom.NewEvent(axiom.EventTypeCaseStart))
	require.Empty(t, recorder.Started())

	var cfg *axiom.Config
	t.Run("attempt", func(sub *testing.T) {
		cfg = &axiom.Config{RootT: sub}
		plugin(cfg)
		cfg.Event(axiom.NewEvent(axiom.EventTypeStepStart, axiom.WithEventName("too early")))
		cfg.Event(axiom.NewEvent(axiom.EventTypeCaseStart))
		cfg.Event(axiom.NewEvent(axiom.EventTypeCaseStart))
	})
	cfg.Event(axiom.NewEvent(axiom.EventTypeStepFinish, axiom.WithEventName("too late")))

	require.Len(t, recorder.Started(), 1)
	spans := recorder.Ended()
	require.Len(t, spans, 1)
	require.Empty(t, spans[0].Events())
}
