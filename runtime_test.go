package axiom_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRuntime_Defaults(t *testing.T) {
	rt := axiom.NewRuntime()

	assert.Empty(t, rt.TBWraps)
	assert.Empty(t, rt.TestWraps)
	assert.Empty(t, rt.StepWraps)
	assert.Empty(t, rt.SetupWraps)
	assert.Empty(t, rt.TeardownWraps)

	assert.Empty(t, rt.LogSinks)
	assert.Empty(t, rt.EventSinks)
	assert.Empty(t, rt.AssertSinks)
	assert.Empty(t, rt.ArtefactSinks)
}

func TestWithRuntimeTestWrap(t *testing.T) {
	wrap := func(next axiom.TestAction) axiom.TestAction {
		return next
	}

	rt := axiom.NewRuntime(
		axiom.WithRuntimeTestWrap(wrap),
	)

	assert.Len(t, rt.TestWraps, 1)
}

func TestWithRuntimeStepWrap(t *testing.T) {
	wrap := func(operation axiom.Operation, next axiom.StepAction) axiom.StepAction {
		return next
	}

	rt := axiom.NewRuntime(
		axiom.WithRuntimeStepWrap(wrap),
	)

	assert.Len(t, rt.StepWraps, 1)
}

func TestWithRuntimeSetupWrap(t *testing.T) {
	wrap := func(operation axiom.Operation, next axiom.SetupAction) axiom.SetupAction {
		return next
	}

	rt := axiom.NewRuntime(
		axiom.WithRuntimeSetupWrap(wrap),
	)

	assert.Len(t, rt.SetupWraps, 1)
}

func TestWithRuntimeTeardownWrap(t *testing.T) {
	wrap := func(operation axiom.Operation, next axiom.TeardownAction) axiom.TeardownAction {
		return next
	}

	rt := axiom.NewRuntime(
		axiom.WithRuntimeTeardownWrap(wrap),
	)

	assert.Len(t, rt.TeardownWraps, 1)
}

func TestWithRuntimeLogSink(t *testing.T) {
	sink := func(l axiom.Log) {}

	rt := axiom.NewRuntime(
		axiom.WithRuntimeLogSink(sink),
	)

	assert.Len(t, rt.LogSinks, 1)
}

func TestWithRuntimeEventSink(t *testing.T) {
	sink := func(e axiom.Event) {}

	rt := axiom.NewRuntime(
		axiom.WithRuntimeEventSink(sink),
	)

	assert.Len(t, rt.EventSinks, 1)
}

func TestWithRuntimeAssertSink(t *testing.T) {
	sink := func(a axiom.Assert) {}

	rt := axiom.NewRuntime(
		axiom.WithRuntimeAssertSink(sink),
	)

	assert.Len(t, rt.AssertSinks, 1)
}

func TestWithRuntimeArtefactSink(t *testing.T) {
	sink := func(a axiom.Artefact) {}

	rt := axiom.NewRuntime(
		axiom.WithRuntimeArtefactSink(sink),
	)

	assert.Len(t, rt.ArtefactSinks, 1)
}

func TestRuntime_EmitIgnoresNil(t *testing.T) {
	rt := axiom.NewRuntime()

	rt.EmitTBWrap(nil)
	rt.EmitTestWrap(nil)
	rt.EmitStepWrap(nil)
	rt.EmitSetupWrap(nil)
	rt.EmitTeardownWrap(nil)

	rt.EmitLogSink(nil)
	rt.EmitEventSink(nil)
	rt.EmitAssertSink(nil)
	rt.EmitArtefactSink(nil)

	assert.Empty(t, rt.TBWraps)
	assert.Empty(t, rt.TestWraps)
	assert.Empty(t, rt.StepWraps)
	assert.Empty(t, rt.SetupWraps)
	assert.Empty(t, rt.TeardownWraps)

	assert.Empty(t, rt.LogSinks)
	assert.Empty(t, rt.EventSinks)
	assert.Empty(t, rt.AssertSinks)
	assert.Empty(t, rt.ArtefactSinks)
}

func TestRuntime_TBWrapCopyAndJoin(t *testing.T) {
	first := func(next testing.TB) testing.TB { return next }
	second := func(testing.TB) testing.TB { return nil }
	runtime := axiom.NewRuntime(
		axiom.WithRuntimeTBWrap(nil),
		axiom.WithRuntimeTBWrap(first),
	)
	require.Len(t, runtime.TBWraps, 1)

	copied := runtime.Copy()
	copied.TBWraps[0] = second
	assert.Same(t, t, runtime.TBWraps[0](t))
	assert.Nil(t, copied.TBWraps[0](t))

	other := axiom.NewRuntime(axiom.WithRuntimeTBWrap(second))
	joined := runtime.Join(other)
	require.Len(t, joined.TBWraps, 2)
	assert.Same(t, t, joined.TBWraps[0](t))
	assert.Nil(t, joined.TBWraps[1](t))

	joined.TBWraps[0] = second
	joined.TBWraps[1] = first
	assert.Same(t, t, runtime.TBWraps[0](t))
	assert.Nil(t, other.TBWraps[0](t))
}

func TestRuntime_LogCallsAllSinks(t *testing.T) {
	var calls int

	rt := axiom.NewRuntime(
		axiom.WithRuntimeLogSink(func(l axiom.Log) { calls++ }),
		axiom.WithRuntimeLogSink(func(l axiom.Log) { calls++ }),
	)

	rt.Log(axiom.Log{Text: "hello"})

	assert.Equal(t, 2, calls)
}

func TestRuntime_EventCallsAllSinks(t *testing.T) {
	var calls int

	rt := axiom.NewRuntime(
		axiom.WithRuntimeEventSink(func(e axiom.Event) { calls++ }),
		axiom.WithRuntimeEventSink(func(e axiom.Event) { calls++ }),
	)

	rt.Event(axiom.NewEvent(axiom.EventTypeCaseStart))

	assert.Equal(t, 2, calls)
}

func TestRuntime_AssertCallsAllSinks(t *testing.T) {
	var calls int

	rt := axiom.NewRuntime(
		axiom.WithRuntimeAssertSink(func(a axiom.Assert) { calls++ }),
		axiom.WithRuntimeAssertSink(func(a axiom.Assert) { calls++ }),
	)

	rt.Assert(axiom.Assert{Type: axiom.AssertEqual})

	assert.Equal(t, 2, calls)
}

func TestRuntime_ArtefactCallsAllSinks(t *testing.T) {
	var calls int

	rt := axiom.NewRuntime(
		axiom.WithRuntimeArtefactSink(func(a axiom.Artefact) { calls++ }),
		axiom.WithRuntimeArtefactSink(func(a axiom.Artefact) { calls++ }),
	)

	rt.Artefact(axiom.Artefact{Name: "file"})

	assert.Equal(t, 2, calls)
}

func TestRuntime_StepWrapOrder(t *testing.T) {
	var order []string

	w1 := func(operation axiom.Operation, next axiom.StepAction) axiom.StepAction {
		return func() {
			order = append(order, "w1-before")
			next()
			order = append(order, "w1-after")
		}
	}

	w2 := func(operation axiom.Operation, next axiom.StepAction) axiom.StepAction {
		return func() {
			order = append(order, "w2-before")
			next()
			order = append(order, "w2-after")
		}
	}

	rt := axiom.NewRuntime(
		axiom.WithRuntimeStepWrap(w1),
		axiom.WithRuntimeStepWrap(w2),
	)

	rt.Step("step", func() {
		order = append(order, "step")
	})

	assert.Equal(t, []string{
		"w1-before",
		"w2-before",
		"step",
		"w2-after",
		"w1-after",
	}, order)
}

func TestRuntime_TestWrapOrder(t *testing.T) {
	var order []string

	w1 := func(next axiom.TestAction) axiom.TestAction {
		return func(c *axiom.Config) {
			order = append(order, "w1-before")
			next(c)
			order = append(order, "w1-after")
		}
	}

	w2 := func(next axiom.TestAction) axiom.TestAction {
		return func(c *axiom.Config) {
			order = append(order, "w2-before")
			next(c)
			order = append(order, "w2-after")
		}
	}

	rt := axiom.NewRuntime(
		axiom.WithRuntimeTestWrap(w1),
		axiom.WithRuntimeTestWrap(w2),
	)

	rt.Test(nil, func(_ *axiom.Config) {
		order = append(order, "test")
	})

	assert.Equal(t, []string{
		"w1-before",
		"w2-before",
		"test",
		"w2-after",
		"w1-after",
	}, order)
}

func TestRuntime_SetupWrapOrder(t *testing.T) {
	var order []string

	w1 := func(operation axiom.Operation, next axiom.SetupAction) axiom.SetupAction {
		return func() {
			order = append(order, "w1-before")
			next()
			order = append(order, "w1-after")
		}
	}

	w2 := func(operation axiom.Operation, next axiom.SetupAction) axiom.SetupAction {
		return func() {
			order = append(order, "w2-before")
			next()
			order = append(order, "w2-after")
		}
	}

	rt := axiom.NewRuntime(
		axiom.WithRuntimeSetupWrap(w1),
		axiom.WithRuntimeSetupWrap(w2),
	)

	rt.Setup("setup", func() {
		order = append(order, "setup")
	})

	assert.Equal(t, []string{
		"w1-before",
		"w2-before",
		"setup",
		"w2-after",
		"w1-after",
	}, order)
}

func TestRuntime_TeardownWrapOrder(t *testing.T) {
	var order []string

	w1 := func(operation axiom.Operation, next axiom.TeardownAction) axiom.TeardownAction {
		return func() {
			order = append(order, "w1-before")
			next()
			order = append(order, "w1-after")
		}
	}

	w2 := func(operation axiom.Operation, next axiom.TeardownAction) axiom.TeardownAction {
		return func() {
			order = append(order, "w2-before")
			next()
			order = append(order, "w2-after")
		}
	}

	rt := axiom.NewRuntime(
		axiom.WithRuntimeTeardownWrap(w1),
		axiom.WithRuntimeTeardownWrap(w2),
	)

	rt.Teardown("teardown", func() {
		order = append(order, "teardown")
	})

	assert.Equal(t, []string{
		"w1-before",
		"w2-before",
		"teardown",
		"w2-after",
		"w1-after",
	}, order)
}

func TestRuntimeJoin(t *testing.T) {
	rt1 := axiom.NewRuntime(
		axiom.WithRuntimeLogSink(func(l axiom.Log) {}),
		axiom.WithRuntimeEventSink(func(e axiom.Event) {}),
		axiom.WithRuntimeAssertSink(func(a axiom.Assert) {}),
		axiom.WithRuntimeTestWrap(func(next axiom.TestAction) axiom.TestAction { return next }),
		axiom.WithRuntimeSetupWrap(func(operation axiom.Operation, next axiom.SetupAction) axiom.SetupAction { return next }),
	)

	rt2 := axiom.NewRuntime(
		axiom.WithRuntimeEventSink(func(e axiom.Event) {}),
		axiom.WithRuntimeAssertSink(func(a axiom.Assert) {}),
		axiom.WithRuntimeArtefactSink(func(a axiom.Artefact) {}),
		axiom.WithRuntimeStepWrap(func(operation axiom.Operation, next axiom.StepAction) axiom.StepAction { return next }),
		axiom.WithRuntimeSetupWrap(func(operation axiom.Operation, next axiom.SetupAction) axiom.SetupAction { return next }),
		axiom.WithRuntimeTeardownWrap(func(operation axiom.Operation, next axiom.TeardownAction) axiom.TeardownAction { return next }),
	)

	joined := rt1.Join(rt2)

	assert.Len(t, joined.StepWraps, 1)
	assert.Len(t, joined.TestWraps, 1)
	assert.Len(t, joined.SetupWraps, 2)
	assert.Len(t, joined.TeardownWraps, 1)

	assert.Len(t, joined.LogSinks, 1)
	assert.Len(t, joined.EventSinks, 2)
	assert.Len(t, joined.AssertSinks, 2)
	assert.Len(t, joined.ArtefactSinks, 1)
}

func TestRuntime_Emitters_DoNotMutateRuntime(t *testing.T) {
	rt := axiom.NewRuntime()

	rt.Log(axiom.Log{Text: "log"})
	rt.Event(axiom.NewEvent(axiom.EventTypeLog))
	rt.Assert(axiom.Assert{Type: axiom.AssertTrue})
	rt.Artefact(axiom.Artefact{Name: "file"})

	assert.Empty(t, rt.LogSinks)
	assert.Empty(t, rt.EventSinks)
	assert.Empty(t, rt.AssertSinks)
	assert.Empty(t, rt.ArtefactSinks)
}

func TestRuntimeCopy_SlicesAreIndependent(t *testing.T) {
	rt := axiom.NewRuntime(
		axiom.WithRuntimeTestWrap(func(next axiom.TestAction) axiom.TestAction { return next }),
		axiom.WithRuntimeStepWrap(func(operation axiom.Operation, next axiom.StepAction) axiom.StepAction { return next }),
		axiom.WithRuntimeSetupWrap(func(operation axiom.Operation, next axiom.SetupAction) axiom.SetupAction { return next }),
		axiom.WithRuntimeTeardownWrap(func(operation axiom.Operation, next axiom.TeardownAction) axiom.TeardownAction { return next }),
		axiom.WithRuntimeLogSink(func(l axiom.Log) {}),
		axiom.WithRuntimeEventSink(func(e axiom.Event) {}),
		axiom.WithRuntimeAssertSink(func(a axiom.Assert) {}),
		axiom.WithRuntimeArtefactSink(func(a axiom.Artefact) {}),
	)

	cp := rt.Copy()
	cp.TestWraps = append(cp.TestWraps, func(next axiom.TestAction) axiom.TestAction { return next })
	cp.StepWraps = append(cp.StepWraps, func(operation axiom.Operation, next axiom.StepAction) axiom.StepAction { return next })
	cp.SetupWraps = append(cp.SetupWraps, func(operation axiom.Operation, next axiom.SetupAction) axiom.SetupAction { return next })
	cp.TeardownWraps = append(cp.TeardownWraps, func(operation axiom.Operation, next axiom.TeardownAction) axiom.TeardownAction { return next })
	cp.LogSinks = append(cp.LogSinks, func(l axiom.Log) {})
	cp.EventSinks = append(cp.EventSinks, func(e axiom.Event) {})
	cp.AssertSinks = append(cp.AssertSinks, func(a axiom.Assert) {})
	cp.ArtefactSinks = append(cp.ArtefactSinks, func(a axiom.Artefact) {})

	assert.Len(t, rt.TestWraps, 1)
	assert.Len(t, rt.StepWraps, 1)
	assert.Len(t, rt.SetupWraps, 1)
	assert.Len(t, rt.TeardownWraps, 1)
	assert.Len(t, rt.LogSinks, 1)
	assert.Len(t, rt.EventSinks, 1)
	assert.Len(t, rt.AssertSinks, 1)
	assert.Len(t, rt.ArtefactSinks, 1)
	assert.Len(t, cp.TestWraps, 2)
	assert.Len(t, cp.StepWraps, 2)
	assert.Len(t, cp.SetupWraps, 2)
	assert.Len(t, cp.TeardownWraps, 2)
	assert.Len(t, cp.LogSinks, 2)
	assert.Len(t, cp.EventSinks, 2)
	assert.Len(t, cp.AssertSinks, 2)
	assert.Len(t, cp.ArtefactSinks, 2)
}

func TestAttemptSinksCopyAndJoin(t *testing.T) {
	var calls []string
	var received []axiom.Attempt
	runtime := axiom.NewRuntime(axiom.WithRuntimeAttemptSink(func(axiom.Attempt) {
		calls = append(calls, "first")
	}))
	runtime.EmitAttemptSink(nil)
	joined := runtime.Join(axiom.NewRuntime(
		axiom.WithRuntimeAttemptSink(func(e axiom.Attempt) {
			calls = append(calls, "second")
			received = append(received, e)
		}),
	))
	assert.Len(t, runtime.AttemptSinks, 1)
	assert.Len(t, joined.AttemptSinks, 2)
	runner := axiom.NewRunner(axiom.WithRunnerRuntime(
		axiom.WithRuntimeAttemptSink(joined.AttemptSinks[0]),
		axiom.WithRuntimeAttemptSink(joined.AttemptSinks[1]),
	))
	runner.RunCase(t, axiom.NewCase(), func(*axiom.Config) {})
	require.NotEmpty(t, received)
	assert.Equal(t, []string{"first", "second"}, calls)
	assert.Equal(t, axiom.AttemptPassed, received[len(received)-1].Outcome.Status)
}

func TestTestWrapperCanForwardAnotherConfig(t *testing.T) {
	var received *axiom.Config
	alternate := &axiom.Config{SubT: t}
	runner := axiom.NewRunner(axiom.WithRunnerRuntime(
		axiom.WithRuntimeTestWrap(func(next axiom.TestAction) axiom.TestAction {
			return func(*axiom.Config) { next(alternate) }
		}),
	))
	runner.RunCase(t, axiom.NewCase(), func(c *axiom.Config) { received = c })
	assert.Same(t, alternate, received)
}
