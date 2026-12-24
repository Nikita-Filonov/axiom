package axiom

import (
	"testing"

	"github.com/Nikita-Filonov/axiom/internal/execution"
)

// runCase is the single entry from Axiom into the execution engine.
func (r *Runner) runCase(t *testing.T, testCase Case, action TestAction) {
	execution.Run(t, r.plan(t, testCase, action))
}

// plan resolves scheduling from a planning Config and prepares fresh attempt
// Configs lazily when the engine requests them.
func (r *Runner) plan(t *testing.T, testCase Case, action TestAction) execution.Plan {
	template := testCase.Copy()
	base := newAttempt()
	planning := r.prepare(t, template, base)

	return execution.Plan{
		Name:        planning.Case.Name,
		Parallel:    planning.Parallel.Enabled,
		MaxAttempts: planning.Retry.Times,
		RetryDelay:  planning.Retry.Delay,

		Prepare: func(ctx execution.PrepareContext) execution.Spec {
			cfg := r.prepare(t, template, Attempt{
				RunID:  base.RunID,
				Number: ctx.Number,
			})

			return cfg.spec(action)
		},
	}
}

// prepare builds one isolated Config, installs plugins, and freezes the engine
// decision. Exclude is the only plugin decision that overrides merged Skip.
func (r *Runner) prepare(t *testing.T, template Case, attempt Attempt) *Config {
	testCase := template.Copy()
	cfg := r.buildConfig(t, &testCase, attempt)
	cfg.applyPlugins()
	cfg.applyDecision()

	return cfg
}

// spec maps one prepared Config to the engine callback contract. The engine
// never sees a Config, Runner, Case, fixture registry, or plugin.
func (c *Config) spec(action TestAction) execution.Spec {
	attempt := c.Attempt

	name := ""
	if c.Case != nil {
		name = c.Case.Name
	}

	return execution.Spec{
		Name: name,
		Decision: execution.Decision{
			Kind:   execution.DecisionKind(attempt.Decision.Kind),
			Reason: attempt.Decision.Reason,
		},

		Bind: func(t *testing.T) { c.SubT = t },

		Lifecycle: c.lifecycle(action),
		Observer:  c.observer(attempt),
	}
}

func (c *Config) lifecycle(action TestAction) execution.Lifecycle {
	current := c

	return execution.Lifecycle{
		Around: func(next func()) {
			c.tb = c.Runtime.tb(c.T())

			c.Runtime.test(c, func(cfg *Config) {
				current = cfg
				next()
			})
		},

		Before:  func() { current.Hooks.applyBeforeTest(current) },
		Body:    func() { action(current) },
		After:   func() { current.Hooks.applyAfterTest(current) },
		Release: func() { current.Fixtures.teardown(current) },
	}
}

func (c *Config) observer(attempt Attempt) execution.Observer {
	return execution.Observer{
		OnEvent:    c.observe,
		OnComplete: func(result execution.Result) { c.complete(attempt, result) },
	}
}

// observe translates execution and scheduling facts into Axiom events.
func (c *Config) observe(event execution.Event) {
	switch event.Type {
	case execution.AttemptStarted:
		if event.Decision.Kind == execution.DecisionSkip {
			c.Event(NewEvent(EventTypeCaseSkip, WithEventMessage(event.Decision.Reason)))
		} else {
			c.Event(NewEvent(EventTypeCaseStart))
		}

	case execution.AttemptPanicRecovered:
		c.Event(NewEvent(EventTypeCasePanic, WithEventMessage(event.Message)))

	case execution.AttemptExecutionFinished:
		if event.Decision.Kind == execution.DecisionRun {
			c.Event(NewEvent(EventTypeCaseFinish))
		}

	case execution.AttemptRetryScheduled:
		c.Event(NewEvent(EventTypeCaseRetry))
	}
}

// complete publishes one terminal attempt after native completion.
func (c *Config) complete(attempt Attempt, result execution.Result) {
	if result.Kind == execution.ResultExcluded {
		c.Event(NewEvent(EventTypeCaseExcluded, WithEventMessage(attempt.Decision.Reason)))
	}

	attempt.Outcome = newAttemptOutcome(result.Outcome)
	c.Runtime.attempt(attempt)
}

func newAttemptOutcome(outcome *execution.Outcome) *AttemptOutcome {
	if outcome == nil {
		return nil
	}

	return &AttemptOutcome{
		Status:    AttemptStatus(outcome.Status),
		TestName:  outcome.TestName,
		StartedAt: outcome.StartedAt,
		CleanupAt: outcome.CleanupAt,
	}
}
