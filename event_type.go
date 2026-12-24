package axiom

// EventType identifies a raw lifecycle or emitted fact in Axiom's event stream.
type EventType string

// EventType values identify lifecycle and emitted facts in the event stream.
const (
	// EventTypeRunnerBeforeAllStart records the start of a runner's BeforeAll phase.
	EventTypeRunnerBeforeAllStart EventType = "runner.before-all.start"
	// EventTypeRunnerBeforeAllFinish records completion of the BeforeAll hooks.
	EventTypeRunnerBeforeAllFinish EventType = "runner.before-all.finish"
	// EventTypeRunnerBeforeAllPanic records a panic during the BeforeAll hooks.
	EventTypeRunnerBeforeAllPanic EventType = "runner.before-all.panic"
	// EventTypeRunnerAfterAllStart records the start of a runner's AfterAll phase.
	EventTypeRunnerAfterAllStart EventType = "runner.after-all.start"
	// EventTypeRunnerAfterAllFinish records completion of AfterAll hooks and resource cleanup.
	EventTypeRunnerAfterAllFinish EventType = "runner.after-all.finish"
	// EventTypeRunnerAfterAllPanic records a panic during AfterAll hooks or resource cleanup.
	EventTypeRunnerAfterAllPanic EventType = "runner.after-all.panic"

	// EventTypeCaseStart records the start of one test case attempt.
	EventTypeCaseStart EventType = "case.start"
	// EventTypeCaseFinish records the end of an attempt, including one with a recovered panic.
	EventTypeCaseFinish EventType = "case.finish"
	// EventTypeCaseRetry records the decision to retry a failed attempt.
	// It carries that attempt's context after its outcome and before the retry delay.
	EventTypeCaseRetry EventType = "case.retry"
	// EventTypeCasePanic records a panic recovered while running a case attempt.
	EventTypeCasePanic EventType = "case.panic"
	// EventTypeCaseSkip records a policy skip before reporting wrappers run,
	// without case.start or case.finish. Test hooks and the body do not run.
	EventTypeCaseSkip EventType = "case.skip"
	// EventTypeCaseExcluded records a filter exclusion, not a policy skip.
	// It has no case.start/finish or test outcome and is delivered after the
	// native subtest ends. Observers must not register cleanup on its T.
	EventTypeCaseExcluded EventType = "case.excluded"

	// EventTypeStepStart records entry into a named step, before its hooks run.
	EventTypeStepStart EventType = "step.start"
	// EventTypeStepFinish records the end of a named step, even after a recovered panic.
	EventTypeStepFinish EventType = "step.finish"
	// EventTypeStepPanic records a panic recovered while running a named step.
	EventTypeStepPanic EventType = "step.panic"

	// EventTypeSetupStart records entry into an immediate named setup operation.
	EventTypeSetupStart EventType = "setup.start"
	// EventTypeSetupFinish records the end of a setup operation, even after a recovered panic.
	EventTypeSetupFinish EventType = "setup.finish"
	// EventTypeSetupPanic records a panic recovered during a setup operation.
	EventTypeSetupPanic EventType = "setup.panic"

	// EventTypeTeardownStart records entry into an immediate named teardown operation.
	EventTypeTeardownStart EventType = "teardown.start"
	// EventTypeTeardownFinish records the end of a teardown operation, even after a recovered panic.
	EventTypeTeardownFinish EventType = "teardown.finish"
	// EventTypeTeardownPanic records a panic recovered during a teardown operation.
	EventTypeTeardownPanic EventType = "teardown.panic"

	// EventTypeFixtureCacheHit records a lookup that finds a cached fixture value.
	EventTypeFixtureCacheHit EventType = "fixture.cache.hit"
	// EventTypeFixtureSetupStart records the start of fixture construction.
	EventTypeFixtureSetupStart EventType = "fixture.setup.start"
	// EventTypeFixtureSetupFinish records successful fixture construction and caching.
	EventTypeFixtureSetupFinish EventType = "fixture.setup.finish"
	// EventTypeFixtureSetupFailed records a fixture lookup, construction, or type failure.
	// Lookup and cached-value type failures can occur without a setup start event.
	EventTypeFixtureSetupFailed EventType = "fixture.setup.failed"
	// EventTypeFixtureCleanupStart records the start of a fixture cleanup callback.
	EventTypeFixtureCleanupStart EventType = "fixture.cleanup.start"
	// EventTypeFixtureCleanupFinish records successful return from fixture cleanup.
	EventTypeFixtureCleanupFinish EventType = "fixture.cleanup.finish"
	// EventTypeFixtureCleanupPanic records a panic in fixture cleanup before it is rethrown.
	EventTypeFixtureCleanupPanic EventType = "fixture.cleanup.panic"

	// EventTypeResourceCacheHit records a lookup that finds a cached resource value.
	EventTypeResourceCacheHit EventType = "resource.cache.hit"
	// EventTypeResourceSetupWait records a caller joining an unfinished resource setup.
	EventTypeResourceSetupWait EventType = "resource.setup.wait"
	// EventTypeResourceSetupRetry records a new setup after a failed or interrupted one.
	EventTypeResourceSetupRetry EventType = "resource.setup.retry"
	// EventTypeResourceSetupStart records the start of resource construction.
	EventTypeResourceSetupStart EventType = "resource.setup.start"
	// EventTypeResourceSetupFinish records successful resource construction and caching.
	EventTypeResourceSetupFinish EventType = "resource.setup.finish"
	// EventTypeResourceSetupFailed records a resource lookup or construction failure.
	// A lookup failure can occur without a setup start event.
	EventTypeResourceSetupFailed EventType = "resource.setup.failed"
	// EventTypeResourceCleanupStart records the start of a resource cleanup callback.
	EventTypeResourceCleanupStart EventType = "resource.cleanup.start"
	// EventTypeResourceCleanupFinish records successful return from resource cleanup.
	EventTypeResourceCleanupFinish EventType = "resource.cleanup.finish"
	// EventTypeResourceCleanupPanic records a panic in resource cleanup before it is rethrown.
	EventTypeResourceCleanupPanic EventType = "resource.cleanup.panic"

	// EventTypeLog records a log entry with its level and text.
	EventTypeLog EventType = "log"
	// EventTypeAssert records an assertion's type and message.
	EventTypeAssert EventType = "assert"
	// EventTypeArtefact records an artefact's type and name.
	EventTypeArtefact EventType = "artefact"
)

// String returns the event type name.
func (t EventType) String() string {
	return string(t)
}

// Group returns the group of a built-in event type. Unknown types return
// the empty group, even when their names share a prefix with a built-in type.
func (t EventType) Group() EventGroup {
	switch t {
	case EventTypeRunnerBeforeAllStart,
		EventTypeRunnerBeforeAllFinish,
		EventTypeRunnerBeforeAllPanic,
		EventTypeRunnerAfterAllStart,
		EventTypeRunnerAfterAllFinish,
		EventTypeRunnerAfterAllPanic:
		return EventGroupRunner
	case EventTypeCaseStart,
		EventTypeCaseFinish,
		EventTypeCaseRetry,
		EventTypeCasePanic,
		EventTypeCaseSkip,
		EventTypeCaseExcluded:
		return EventGroupCase
	case EventTypeStepStart,
		EventTypeStepFinish,
		EventTypeStepPanic:
		return EventGroupStep
	case EventTypeSetupStart,
		EventTypeSetupFinish,
		EventTypeSetupPanic:
		return EventGroupSetup
	case EventTypeTeardownStart,
		EventTypeTeardownFinish,
		EventTypeTeardownPanic:
		return EventGroupTeardown
	case EventTypeFixtureCacheHit,
		EventTypeFixtureSetupStart,
		EventTypeFixtureSetupFinish,
		EventTypeFixtureSetupFailed,
		EventTypeFixtureCleanupStart,
		EventTypeFixtureCleanupFinish,
		EventTypeFixtureCleanupPanic:
		return EventGroupFixture
	case EventTypeResourceCacheHit,
		EventTypeResourceSetupWait,
		EventTypeResourceSetupRetry,
		EventTypeResourceSetupStart,
		EventTypeResourceSetupFinish,
		EventTypeResourceSetupFailed,
		EventTypeResourceCleanupStart,
		EventTypeResourceCleanupFinish,
		EventTypeResourceCleanupPanic:
		return EventGroupResource
	case EventTypeLog:
		return EventGroupLog
	case EventTypeAssert:
		return EventGroupAssert
	case EventTypeArtefact:
		return EventGroupArtefact
	default:
		return ""
	}
}

// IsRunner reports whether t describes a BeforeAll or AfterAll phase.
func (t EventType) IsRunner() bool { return t.Group() == EventGroupRunner }

// IsCase reports whether t describes the case attempt itself, including skips and exclusions.
func (t EventType) IsCase() bool { return t.Group() == EventGroupCase }

// IsStep reports whether t describes a named step.
func (t EventType) IsStep() bool { return t.Group() == EventGroupStep }

// IsSetup reports whether t describes a [Config.Setup] call.
func (t EventType) IsSetup() bool { return t.Group() == EventGroupSetup }

// IsTeardown reports whether t describes a [Config.Teardown] call.
func (t EventType) IsTeardown() bool { return t.Group() == EventGroupTeardown }

// IsFixture reports whether t describes a fixture lookup, setup or cleanup.
func (t EventType) IsFixture() bool { return t.Group() == EventGroupFixture }

// IsResource reports whether t describes a resource lookup, setup or cleanup.
func (t EventType) IsResource() bool { return t.Group() == EventGroupResource }

// IsLog reports whether t records a log entry.
func (t EventType) IsLog() bool { return t.Group() == EventGroupLog }

// IsAssert reports whether t records an assertion.
func (t EventType) IsAssert() bool { return t.Group() == EventGroupAssert }

// IsArtefact reports whether t records an artefact.
func (t EventType) IsArtefact() bool { return t.Group() == EventGroupArtefact }

// IsLifecycle reports whether t describes a built-in lifecycle event,
// including lookups, retries, skips and exclusions.
func (t EventType) IsLifecycle() bool {
	switch t.Group() {
	case EventGroupRunner,
		EventGroupCase,
		EventGroupStep,
		EventGroupSetup,
		EventGroupTeardown,
		EventGroupFixture,
		EventGroupResource:
		return true
	default:
		return false
	}
}

// IsStart reports whether t marks the start of a lifecycle phase.
func (t EventType) IsStart() bool {
	switch t {
	case EventTypeRunnerBeforeAllStart,
		EventTypeRunnerAfterAllStart,
		EventTypeCaseStart,
		EventTypeStepStart,
		EventTypeSetupStart,
		EventTypeTeardownStart,
		EventTypeFixtureSetupStart,
		EventTypeFixtureCleanupStart,
		EventTypeResourceSetupStart,
		EventTypeResourceCleanupStart:
		return true
	default:
		return false
	}
}

// IsFinish reports whether t marks the end of a lifecycle phase.
// A finish can follow a panic.
func (t EventType) IsFinish() bool {
	switch t {
	case EventTypeRunnerBeforeAllFinish,
		EventTypeRunnerAfterAllFinish,
		EventTypeCaseFinish,
		EventTypeStepFinish,
		EventTypeSetupFinish,
		EventTypeTeardownFinish,
		EventTypeFixtureSetupFinish,
		EventTypeFixtureCleanupFinish,
		EventTypeResourceSetupFinish,
		EventTypeResourceCleanupFinish:
		return true
	default:
		return false
	}
}

// IsPanic reports whether t explicitly records a panic.
func (t EventType) IsPanic() bool {
	switch t {
	case EventTypeRunnerBeforeAllPanic,
		EventTypeRunnerAfterAllPanic,
		EventTypeCasePanic,
		EventTypeStepPanic,
		EventTypeSetupPanic,
		EventTypeTeardownPanic,
		EventTypeFixtureCleanupPanic,
		EventTypeResourceCleanupPanic:
		return true
	default:
		return false
	}
}

// IsFailure reports whether t records a panic or a fixture or resource setup
// failure. Use [AttemptOutcome] for the final test status.
func (t EventType) IsFailure() bool {
	return t.IsPanic() || t == EventTypeFixtureSetupFailed || t == EventTypeResourceSetupFailed
}
