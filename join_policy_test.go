package axiom_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
)

func TestJoinPolicy_InvalidMode(t *testing.T) {
	assert.PanicsWithValue(t, `axiom: invalid join mode "unknown"`, func() {
		axiom.NewJoinPolicy(axiom.WithJoinMode("unknown"))
	})
}

func TestJoinPolicy_Merge(t *testing.T) {
	base := axiom.NewJoinPolicy(axiom.WithJoinMode(axiom.JoinModeBorrow))
	empty := axiom.NewJoinPolicy()
	override := axiom.NewJoinPolicy(axiom.WithJoinMode(axiom.JoinModeInherit))

	assert.Equal(t, axiom.JoinPolicy{}, empty)
	assert.Equal(t, base, base.Merge(empty))
	assert.Equal(t, override, base.Merge(override))
	assert.Equal(t, axiom.JoinModeBorrow, base.Mode)
}

func TestJoinPolicy_LastExplicitModeWins(t *testing.T) {
	base := axiom.NewJoinPolicy(
		axiom.WithJoinMode(axiom.JoinModeFresh),
		axiom.WithJoinMode(axiom.JoinModeBorrow),
	)
	unset := axiom.NewJoinPolicy(axiom.WithJoinMode(""))

	assert.Equal(t, axiom.JoinModeBorrow, base.Mode)
	assert.Equal(t, base, base.Merge(unset))
	assert.Equal(t, base, unset.Merge(base))
	assert.Equal(t, axiom.JoinPolicy{}, unset.Merge(unset))
}
