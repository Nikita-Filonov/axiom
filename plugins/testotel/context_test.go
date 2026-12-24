package testotel_test

import (
	"context"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testotel"
	"github.com/stretchr/testify/require"
)

func TestContext_FallbackAndValidation(t *testing.T) {
	parent, cancel := context.WithCancel(t.Context())
	defer cancel()
	cfg := &axiom.Config{Context: axiom.Context{Raw: parent}}
	require.Same(t, parent, testotel.Context(cfg))
	require.NotNil(t, testotel.Context(&axiom.Config{}))
	require.PanicsWithValue(t, "testotel: nil config", func() { testotel.Context(nil) })
}
