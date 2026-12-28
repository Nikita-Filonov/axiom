package axiom

import (
	"testing"
)

// Config is the merged execution state for one test attempt. Retry attempts get
// separate Config values, including separate fixture caches and local state.
// Plugins and the test action receive the Config for the current attempt.
// Meta, Skip, Retry, Hooks, Context, Runtime, Parallel, and Fixtures contain
// merged settings; Local holds state created during this attempt.
type Config struct {
	// tb holds the attempt's decorator chain, built before test wrappers.
	// It remains unchanged through cleanup. Until initialized, TB falls back to T.
	tb testing.TB

	// RootT is the original *testing.T passed to the runner.
	RootT *testing.T
	// SubT is the *testing.T for the current subtest, when one is active.
	SubT *testing.T

	// Runner is the shared runner that owns this attempt.
	Runner *Runner
	// Case is the attempt's copy of the declarative case.
	Case *Case
	// Attempt describes the RunCase invocation and current attempt. It is an
	// immutable prepared snapshot, so Outcome remains nil; terminal attempt
	// sinks receive a separate value with the native outcome. It is the zero
	// value on a Config constructed outside RunCase.
	Attempt Attempt

	Meta     Meta
	Skip     Skip
	Retry    Retry
	Local    Local
	Hooks    Hooks
	Context  Context
	Runtime  Runtime
	Parallel Parallel
	Fixtures Fixtures
}

// T returns the active subtest's *testing.T, or RootT when no subtest is active.
func (c *Config) T() *testing.T {
	if c.SubT != nil {
		return c.SubT
	}

	return c.RootT
}

// TB returns the attempt's decorated testing.TB. Axiom builds the chain once,
// before test wrappers and hooks, and retains it through native cleanup.
// Before that point (including plugin installation and case.start/case.skip
// events), or on a manually constructed Config, TB returns T without decoration.
// If there is no native test, TB returns nil. Calling TB never builds wrappers.
// Concurrent reads are supported after chain construction; decorators must
// themselves support concurrent calls. T always returns the native *testing.T.
func (c *Config) TB() testing.TB {
	if c.tb != nil {
		return c.tb
	}
	if native := c.T(); native != nil {
		return native
	}
	return nil
}

// Log emits the level and text as an [EventTypeLog] event, then sends
// the full [Log], including typed values, to runtime log sinks.
func (c *Config) Log(l Log) {
	c.Event(newLogEvent(l))
	c.Runtime.log(l)
}

// Step executes fn as a named step through hooks and runtime wrappers, emitting
// start, finish, and panic facts as appropriate.
// Options supply operation values to runtime wrappers for this call only.
// Nested operations, hooks, and step events do not inherit these values.
func (c *Config) Step(name string, fn func(), options ...OperationOption) {
	operation := newOperation(name, options...)
	c.Event(NewEvent(EventTypeStepStart, WithEventName(name)))
	defer func() {
		if r := recover(); r != nil {
			c.Event(
				NewEvent(
					EventTypeStepPanic,
					WithEventName(name),
					WithEventMessage(r),
				),
			)
			if c.SubT != nil {
				c.SubT.Helper()
				c.SubT.Errorf("panic in step %q: %v", name, r)
			}
		}

		c.Hooks.applyAfterStep(c, name)
		c.Event(NewEvent(EventTypeStepFinish, WithEventName(name)))
	}()

	c.Hooks.applyBeforeStep(c, name)
	c.Runtime.step(operation, fn)
}

// Event sends a copy of e to runtime event sinks, replacing its Context with
// the current case and attempt.
func (c *Config) Event(e Event) {
	e.Context = newEventContext(c)
	c.Runtime.event(e)
}

// Setup executes fn immediately as a named setup operation through runtime
// wrappers. It does not schedule fn for later execution.
// Options supply invocation-local values to runtime wrappers without inheritance.
func (c *Config) Setup(name string, fn func(), options ...OperationOption) {
	operation := newOperation(name, options...)
	c.Event(NewEvent(EventTypeSetupStart, WithEventName(name)))
	defer func() {
		if r := recover(); r != nil {
			c.Event(
				NewEvent(
					EventTypeSetupPanic,
					WithEventName(name),
					WithEventMessage(r),
				),
			)
			if c.SubT != nil {
				c.SubT.Helper()
				c.SubT.Errorf("panic in setup %q: %v", name, r)
			}
		}

		c.Event(NewEvent(EventTypeSetupFinish, WithEventName(name)))
	}()

	c.Runtime.setup(operation, fn)
}

// Teardown executes fn immediately as a named teardown operation through
// runtime wrappers. It does not schedule fn for end-of-attempt cleanup.
// Options supply invocation-local values to runtime wrappers without inheritance.
func (c *Config) Teardown(name string, fn func(), options ...OperationOption) {
	operation := newOperation(name, options...)
	c.Event(NewEvent(EventTypeTeardownStart, WithEventName(name)))
	defer func() {
		if r := recover(); r != nil {
			c.Event(
				NewEvent(
					EventTypeTeardownPanic,
					WithEventName(name),
					WithEventMessage(r),
				),
			)
			if c.SubT != nil {
				c.SubT.Helper()
				c.SubT.Errorf("panic in teardown %q: %v", name, r)
			}
		}

		c.Event(NewEvent(EventTypeTeardownFinish, WithEventName(name)))
	}()

	c.Runtime.teardown(operation, fn)
}

// Assert emits the type and message as an [EventTypeAssert] event, then sends
// the full [Assert], including typed values, to runtime assert sinks.
// Axiom does not evaluate the assertion or fail the test on its own.
func (c *Config) Assert(a Assert) {
	c.Event(newAssertEvent(a))
	c.Runtime.assert(a)
}

// Artefact emits the type and name as an [EventTypeArtefact] event, then sends
// the full [Artefact], including typed values, to runtime artefact sinks.
func (c *Config) Artefact(a Artefact) {
	c.Event(newArtefactEvent(a))
	c.Runtime.artefact(a)
}

// applyPlugins runs Runner plugins followed by Case plugins on c.
func (c *Config) applyPlugins() {
	for _, p := range c.Runner.Plugins {
		p(c)
	}
	for _, p := range c.Case.Plugins {
		p(c)
	}
}

// applyDecision freezes the instruction submitted to the execution engine.
// A plugin exclusion takes precedence over the merged skip policy.
func (c *Config) applyDecision() {
	if c.Attempt.Decision.Kind == DecisionExclude {
		return
	}

	decision := Decision{Kind: DecisionRun}
	if c.Skip.Enabled {
		decision.Kind = DecisionSkip
		decision.Reason = c.Skip.Reason
	}

	c.Attempt.Decision = decision
}
