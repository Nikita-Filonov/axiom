package testquarantine_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testquarantine"
	"github.com/stretchr/testify/assert"
)

func TestQuarantineExample(t *testing.T) {
	var status axiom.AttemptStatus
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			testquarantine.Plugin(
				testquarantine.WithTag("unstable"),
				testquarantine.WithReason("AUTH-42"),
			),
		),
		axiom.WithRunnerRuntime(
			axiom.WithRuntimeAttemptSink(func(attempt axiom.Attempt) {
				status = attempt.Outcome.Status
			}),
		),
	)

	c := axiom.NewCase(
		axiom.WithCaseName("Refresh session"),
		axiom.WithCaseMeta(axiom.WithMetaTag("unstable")),
	)
	runner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.T().Error("the quarantined case should not run")
	})

	// The skipped case remains visible to reporters.
	assert.Equal(t, axiom.AttemptSkipped, status)
}
