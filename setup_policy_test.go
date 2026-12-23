package axiom_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
)

func TestSetupPolicy_InvalidFailureMode(t *testing.T) {
	assert.PanicsWithValue(t, `axiom: invalid setup failure mode "unknown"`, func() {
		axiom.NewSetupPolicy(axiom.WithSetupFailure("unknown"))
	})
}

func TestSetupPolicy_Merge(t *testing.T) {
	empty := axiom.NewSetupPolicy()
	retry := axiom.NewSetupPolicy(axiom.WithSetupFailure(axiom.SetupFailureModeRetry))
	cache := axiom.NewSetupPolicy(axiom.WithSetupFailure(axiom.SetupFailureModeCache))

	assert.Equal(t, axiom.SetupPolicy{}, empty)
	assert.Equal(t, retry, retry.Merge(empty))
	assert.Equal(t, cache, retry.Merge(cache))
	assert.Equal(t, axiom.SetupFailureModeRetry, retry.Failure)
}

func TestSetupPolicy_LastOptionWins(t *testing.T) {
	policy := axiom.NewSetupPolicy(
		axiom.WithSetupFailure(axiom.SetupFailureModeCache),
		axiom.WithSetupFailure(axiom.SetupFailureModeRetry),
	)

	assert.Equal(t, axiom.SetupFailureModeRetry, policy.Failure)
}
