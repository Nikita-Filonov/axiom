package axiom

// EventGroup identifies the subject of a built-in [EventType].
// The zero value means the event type is unclassified.
type EventGroup string

const (
	// EventGroupRunner covers the runner's BeforeAll and AfterAll phases.
	EventGroupRunner EventGroup = "runner"
	// EventGroupCase covers attempt execution, retries, skips and exclusions.
	EventGroupCase EventGroup = "case"
	// EventGroupStep covers named steps.
	EventGroupStep EventGroup = "step"
	// EventGroupSetup covers calls to [Config.Setup].
	EventGroupSetup EventGroup = "setup"
	// EventGroupTeardown covers calls to [Config.Teardown].
	EventGroupTeardown EventGroup = "teardown"
	// EventGroupFixture covers fixture lookups, setup and cleanup.
	EventGroupFixture EventGroup = "fixture"
	// EventGroupResource covers resource lookups, setup and cleanup.
	EventGroupResource EventGroup = "resource"

	// EventGroupLog covers log entries.
	EventGroupLog EventGroup = "log"
	// EventGroupAssert covers assertion facts.
	EventGroupAssert EventGroup = "assert"
	// EventGroupArtefact covers emitted artefacts.
	EventGroupArtefact EventGroup = "artefact"
)

// String returns the event group name.
func (g EventGroup) String() string {
	return string(g)
}
