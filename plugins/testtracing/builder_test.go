package testtracing

import (
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTree_Failures(t *testing.T) {
	const start = "2026-01-01T00:00:00Z"
	const stop = "2026-01-01T00:00:00.050Z"
	record := TraceRecord{Events: []axiom.Event{
		{Type: axiom.EventTypeStepStart, Name: "send", Time: start},
		{Type: axiom.EventTypeStepPanic, Name: "send", Message: "boom"},
		{Type: axiom.EventTypeLog, Message: "after step"},
		{Type: axiom.EventTypeStepFinish, Name: "send", Time: stop},
		{Type: axiom.EventTypeFixtureSetupFailed, Name: "unknown", Message: "not found"},
		{Type: axiom.EventTypeFixtureSetupStart, Name: "db", Time: start},
		{Type: axiom.EventTypeFixtureSetupFailed, Name: "db", Time: stop, Message: "offline"},
		{Type: axiom.EventTypeFixtureCleanupStart, Name: "client", Time: start},
		{Type: axiom.EventTypeFixtureCleanupPanic, Name: "client", Time: stop, Message: "closed"},
		{Type: axiom.EventTypeCasePanic, Message: "body"},
	}}

	tree := record.tree()
	assert.Empty(t, tree.Status, "only the native outcome supplies status")
	assert.Equal(t, []Node{
		{Kind: "step", Name: "send", Duration: 50 * time.Millisecond, Children: []Node{
			{Kind: "step.panic", Name: "send", Message: "boom"},
			{Kind: "log", Message: "after step"},
		}},
		{Kind: "fixture.setup.failed", Name: "unknown", Message: "not found"},
		{Kind: "fixture.setup", Name: "db", Duration: 50 * time.Millisecond, Children: []Node{
			{Kind: "fixture.setup.failed", Name: "db", Message: "offline"},
		}},
		{Kind: "fixture.cleanup", Name: "client", Duration: 50 * time.Millisecond, Children: []Node{
			{Kind: "fixture.cleanup.panic", Name: "client", Message: "closed"},
		}},
		{Kind: "case.panic", Message: "body"},
	}, tree.Children)
}

func TestTree_IncompleteOperationsAndCustomEvents(t *testing.T) {
	record := TraceRecord{Events: []axiom.Event{
		{Type: axiom.EventTypeSetupStart, Name: "outer"},
		{Type: axiom.EventTypeStepStart, Name: "outer"},
		{Type: axiom.EventTypeStepFinish, Name: "other"},
		{Type: axiom.EventTypeSetupFinish, Name: "outer"},
		{Type: "step.custom.start"},
		{Type: "step.custom.finish"},
		{Type: axiom.EventTypeFixtureSetupStart, Name: "broken"},
		{Type: axiom.EventTypeFixtureCleanupStart, Name: "ready"},
		{Type: axiom.EventTypeFixtureCleanupFinish, Name: "ready"},
		{Type: axiom.EventTypeStepStart, Name: "interrupted"},
		{Type: axiom.EventTypeCaseFinish},
		{Type: axiom.EventTypeLog, Message: "cleanup"},
	}}

	tree := record.tree()
	require.Len(t, tree.Children, 7)
	assert.False(t, tree.Children[0].Incomplete)
	child := tree.Children[0].Children[0]
	assert.True(t, child.Incomplete)
	assert.Equal(t, []Node{{Kind: "step.finish", Name: "other"}}, child.Children)
	assert.Equal(t, "step.custom.start", tree.Children[1].Kind)
	assert.Equal(t, "step.custom.finish", tree.Children[2].Kind)
	assert.True(t, tree.Children[3].Incomplete)
	assert.Equal(t, "fixture.cleanup", tree.Children[4].Kind)
	assert.True(t, tree.Children[5].Incomplete)
	assert.Equal(t, "cleanup", tree.Children[6].Message)
}

func TestElapsed(t *testing.T) {
	const earlier = "2026-01-01T00:00:00Z"
	const later = "2026-01-01T00:00:01Z"
	assert.Equal(t, time.Second, elapsed(earlier, later))
	assert.Zero(t, elapsed(later, earlier))
	assert.Zero(t, elapsed("", later))
	assert.Zero(t, elapsed(earlier, "broken"))
}
