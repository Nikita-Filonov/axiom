package axiom_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
)

func TestEventType_Classification(t *testing.T) {
	cases := []struct {
		kind  axiom.EventType
		name  string
		group axiom.EventGroup
		phase string
	}{
		{axiom.EventTypeRunnerBeforeAllStart, "runner.before-all.start", axiom.EventGroupRunner, "start"},
		{axiom.EventTypeRunnerBeforeAllFinish, "runner.before-all.finish", axiom.EventGroupRunner, "finish"},
		{axiom.EventTypeRunnerBeforeAllPanic, "runner.before-all.panic", axiom.EventGroupRunner, "panic"},
		{axiom.EventTypeRunnerAfterAllStart, "runner.after-all.start", axiom.EventGroupRunner, "start"},
		{axiom.EventTypeRunnerAfterAllFinish, "runner.after-all.finish", axiom.EventGroupRunner, "finish"},
		{axiom.EventTypeRunnerAfterAllPanic, "runner.after-all.panic", axiom.EventGroupRunner, "panic"},

		{axiom.EventTypeCaseStart, "case.start", axiom.EventGroupCase, "start"},
		{axiom.EventTypeCaseFinish, "case.finish", axiom.EventGroupCase, "finish"},
		{axiom.EventTypeCasePanic, "case.panic", axiom.EventGroupCase, "panic"},
		{axiom.EventTypeCaseSkip, "case.skip", axiom.EventGroupCase, "skip"},
		{axiom.EventTypeCaseExcluded, "case.excluded", axiom.EventGroupCase, "excluded"},

		{axiom.EventTypeStepStart, "step.start", axiom.EventGroupStep, "start"},
		{axiom.EventTypeStepFinish, "step.finish", axiom.EventGroupStep, "finish"},
		{axiom.EventTypeStepPanic, "step.panic", axiom.EventGroupStep, "panic"},

		{axiom.EventTypeSetupStart, "setup.start", axiom.EventGroupSetup, "start"},
		{axiom.EventTypeSetupFinish, "setup.finish", axiom.EventGroupSetup, "finish"},
		{axiom.EventTypeSetupPanic, "setup.panic", axiom.EventGroupSetup, "panic"},

		{axiom.EventTypeTeardownStart, "teardown.start", axiom.EventGroupTeardown, "start"},
		{axiom.EventTypeTeardownFinish, "teardown.finish", axiom.EventGroupTeardown, "finish"},
		{axiom.EventTypeTeardownPanic, "teardown.panic", axiom.EventGroupTeardown, "panic"},

		{axiom.EventTypeFixtureSetupStart, "fixture.setup.start", axiom.EventGroupFixture, "start"},
		{axiom.EventTypeFixtureSetupFinish, "fixture.setup.finish", axiom.EventGroupFixture, "finish"},
		{axiom.EventTypeFixtureSetupFailed, "fixture.setup.failed", axiom.EventGroupFixture, "failed"},
		{axiom.EventTypeFixtureCleanupStart, "fixture.cleanup.start", axiom.EventGroupFixture, "start"},
		{axiom.EventTypeFixtureCleanupFinish, "fixture.cleanup.finish", axiom.EventGroupFixture, "finish"},
		{axiom.EventTypeFixtureCleanupPanic, "fixture.cleanup.panic", axiom.EventGroupFixture, "panic"},

		{axiom.EventTypeResourceSetupStart, "resource.setup.start", axiom.EventGroupResource, "start"},
		{axiom.EventTypeResourceSetupFinish, "resource.setup.finish", axiom.EventGroupResource, "finish"},
		{axiom.EventTypeResourceSetupFailed, "resource.setup.failed", axiom.EventGroupResource, "failed"},
		{axiom.EventTypeResourceCleanupStart, "resource.cleanup.start", axiom.EventGroupResource, "start"},
		{axiom.EventTypeResourceCleanupFinish, "resource.cleanup.finish", axiom.EventGroupResource, "finish"},
		{axiom.EventTypeResourceCleanupPanic, "resource.cleanup.panic", axiom.EventGroupResource, "panic"},

		{axiom.EventTypeLog, "log", axiom.EventGroupLog, ""},
		{axiom.EventTypeAssert, "assert", axiom.EventGroupAssert, ""},
		{axiom.EventTypeArtefact, "artefact", axiom.EventGroupArtefact, ""},

		{"", "", "", ""},
		{"http.response", "http.response", "", ""},
		{"case.custom.start", "case.custom.start", "", ""},
		{"resource.custom.finish", "resource.custom.finish", "", ""},
		{"step.custom.panic", "step.custom.panic", "", ""},
		{"fixture.custom.failed", "fixture.custom.failed", "", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			kind := tc.kind
			assert.Equal(t, tc.name, kind.String())
			assert.Equal(t, tc.group, kind.Group())

			assert.Equal(t, tc.group == axiom.EventGroupRunner, kind.IsRunner())
			assert.Equal(t, tc.group == axiom.EventGroupCase, kind.IsCase())
			assert.Equal(t, tc.group == axiom.EventGroupStep, kind.IsStep())
			assert.Equal(t, tc.group == axiom.EventGroupSetup, kind.IsSetup())
			assert.Equal(t, tc.group == axiom.EventGroupTeardown, kind.IsTeardown())
			assert.Equal(t, tc.group == axiom.EventGroupFixture, kind.IsFixture())
			assert.Equal(t, tc.group == axiom.EventGroupResource, kind.IsResource())
			assert.Equal(t, tc.group == axiom.EventGroupLog, kind.IsLog())
			assert.Equal(t, tc.group == axiom.EventGroupAssert, kind.IsAssert())
			assert.Equal(t, tc.group == axiom.EventGroupArtefact, kind.IsArtefact())

			assert.Equal(t, tc.phase != "", kind.IsLifecycle())
			assert.Equal(t, tc.phase == "start", kind.IsStart())
			assert.Equal(t, tc.phase == "finish", kind.IsFinish())
			assert.Equal(t, tc.phase == "panic", kind.IsPanic())
			assert.Equal(t, tc.phase == "panic" || tc.phase == "failed", kind.IsFailure())
		})
	}
}

func ExampleEventType_Group() {
	counts := make(map[axiom.EventGroup]int)
	cfg := &axiom.Config{}
	cfg.Runtime.EmitEventSink(func(e axiom.Event) {
		if e.Type.IsStart() {
			counts[e.Type.Group()]++
		}
	})

	cfg.Setup("prepare account", func() {})
	cfg.Step("create user", func() {})
	cfg.Step("verify user", func() {})

	fmt.Println("setups:", counts[axiom.EventGroupSetup])
	fmt.Println("steps:", counts[axiom.EventGroupStep])
	// Output:
	// setups: 1
	// steps: 2
}
