package testotel_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testotel"
	"github.com/stretchr/testify/require"
)

func TestPlugin_RejectsNilOptions(t *testing.T) {
	require.PanicsWithValue(t, "testotel: nil option", func() { testotel.Plugin(nil) })
	require.PanicsWithValue(t, "testotel: nil tracer provider", func() {
		testotel.Plugin(testotel.WithTracerProvider(nil))
	})
}

func TestPlugin_LastProviderWinsWithinTheFirstInstallation(t *testing.T) {
	first, ignored := recordedProvider(t)
	second, selected := recordedProvider(t)
	options := []testotel.ConfigOption{
		testotel.WithTracerProvider(first),
		testotel.WithTracerProvider(second),
	}
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(testotel.Plugin(options...)),
	)
	c := axiom.NewCase(
		axiom.WithCasePlugins(testotel.Plugin(testotel.WithTracerProvider(first))),
	)

	runner.RunCase(t, c, func(*axiom.Config) {})

	require.Empty(t, ignored.Ended())
	require.Len(t, selected.Ended(), 1)
}
