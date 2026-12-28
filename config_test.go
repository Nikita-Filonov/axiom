package axiom_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_T(t *testing.T) {
	subT := &testing.T{}

	cfg := &axiom.Config{
		RootT: t,
		SubT:  subT,
	}

	assert.Same(t, subT, cfg.T())

	cfg.SubT = nil
	assert.Same(t, t, cfg.T())

	cfg.RootT = nil
	assert.Nil(t, cfg.T())
}

func TestConfig_TB_BeforeExecution(t *testing.T) {
	cfg := &axiom.Config{
		RootT: t,
		Runtime: axiom.NewRuntime(axiom.WithRuntimeTBWrap(func(next testing.TB) testing.TB {
			t.Fatal("reading TB before execution must not construct wrappers")
			return next
		})),
	}
	assert.Same(t, t, cfg.TB())

	t.Run("subtest", func(subT *testing.T) {
		cfg.SubT = subT
		assert.Same(t, subT, cfg.TB())
	})

	cfg.SubT = nil
	cfg.RootT = nil
	assert.Nil(t, cfg.TB(), "a missing native test must not become a typed nil interface")
}

func TestConfig_TB_RejectsNilDecoratorResult(t *testing.T) {
	cfg := &axiom.Config{
		SubT: t,
		Runtime: axiom.NewRuntime(axiom.WithRuntimeTBWrap(func(testing.TB) testing.TB {
			return nil
		})),
	}
	spec := cfg.Spec(func(*axiom.Config) {})
	assert.PanicsWithValue(t, "axiom: TB wrapper returned nil", func() {
		spec.Lifecycle.Around(func() { t.Fatal("nil decorator must not reach the body") })
	})
}

func TestConfig_TB_PluginInterceptsAssertionErrors(t *testing.T) {
	var messages []string
	plugin := func(cfg *axiom.Config) {
		cfg.Runtime.EmitTBWrap(func(next testing.TB) testing.TB {
			return &capturingErrorTB{
				TB: next,
				onError: func(message string) {
					messages = append(messages, message)
				},
			}
		})
	}
	runner := axiom.NewRunner(axiom.WithRunnerPlugins(plugin))
	runner.RunCase(t, axiom.NewCase(), func(cfg *axiom.Config) {
		matched := assert.Equal(cfg.TB(), 200, 500)
		assert.False(t, matched)
		assert.False(t, cfg.T().Failed(), "the decorator deliberately does not forward Errorf")
	})
	require.Len(t, messages, 1)
	assert.Contains(t, messages[0], "expected: 200")
	assert.Contains(t, messages[0], "actual  : 500")
}

type capturingErrorTB struct {
	testing.TB
	onError func(string)
}

func (t *capturingErrorTB) Errorf(format string, args ...any) {
	t.Helper()
	t.onError(fmt.Sprintf(format, args...))
}

func TestConfig_Step_HooksOrder(t *testing.T) {
	var calls []string

	cfg := &axiom.Config{
		Hooks: axiom.Hooks{
			BeforeStep: []axiom.StepHook{
				func(_ *axiom.Config, name string) { calls = append(calls, "before:"+name) },
			},
			AfterStep: []axiom.StepHook{
				func(_ *axiom.Config, name string) { calls = append(calls, "after:"+name) },
			},
		},
		SubT: t,
	}

	cfg.Step("X", func() { calls = append(calls, "body") })

	assert.Equal(t,
		[]string{"before:X", "body", "after:X"},
		calls,
	)
}

func TestConfig_Step_WrapsCalled(t *testing.T) {
	var order []string

	rt := axiom.NewRuntime(
		axiom.WithRuntimeStepWrap(
			func(operation axiom.Operation, next axiom.StepAction) axiom.StepAction {
				return func() {
					order = append(order, "wrap1")
					next()
				}
			},
		),
		axiom.WithRuntimeStepWrap(
			func(operation axiom.Operation, next axiom.StepAction) axiom.StepAction {
				return func() {
					order = append(order, "wrap2")
					next()
				}
			},
		),
	)

	cfg := &axiom.Config{
		Runtime: rt,
		SubT:    t,
	}

	cfg.Step("A", func() {
		order = append(order, "body")
	})

	assert.Equal(t,
		[]string{"wrap1", "wrap2", "body"},
		order,
	)
}

func TestConfig_ApplyPlugins_OrderAndRunnerCase(t *testing.T) {
	var calls []string

	r := axiom.NewRunner(
		axiom.WithRunnerPlugins(func(cfg *axiom.Config) {
			calls = append(calls, "runner")
		}),
	)

	c := axiom.NewCase(
		axiom.WithCasePlugins(func(cfg *axiom.Config) {
			calls = append(calls, "case")
		}),
	)

	cfg := &axiom.Config{
		Runner: r,
		Case:   &c,
	}

	cfg.ApplyPlugins()

	assert.Equal(t, []string{"runner", "case"}, calls)
}

func TestConfig_ApplyPlugins_CanDecorateMultipleBuiltConfigs(t *testing.T) {
	var installs int
	r := axiom.NewRunner(
		axiom.WithRunnerPlugins(func(cfg *axiom.Config) {
			installs++
			cfg.Runtime.EmitTestWrap(func(next axiom.TestAction) axiom.TestAction {
				return func(cfg *axiom.Config) { next(cfg) }
			})
		}),
	)

	first := axiom.NewCase()
	firstCfg := r.BuildConfig(t, &first)
	firstCfg.ApplyPlugins()

	second := axiom.NewCase()
	secondCfg := r.BuildConfig(t, &second)
	secondCfg.ApplyPlugins()

	assert.Equal(t, 2, installs)
	assert.Len(t, firstCfg.Runtime.TestWraps, 1)
	assert.Len(t, secondCfg.Runtime.TestWraps, 1)
}

func TestConfig_Log_DelegatesToRuntimeSink(t *testing.T) {
	var received axiom.Log
	var events []axiom.Event

	rt := axiom.NewRuntime(
		axiom.WithRuntimeLogSink(func(l axiom.Log) { received = l }),
		axiom.WithRuntimeEventSink(func(e axiom.Event) { events = append(events, e) }),
	)
	cfg := &axiom.Config{Runtime: rt}
	log := axiom.Log{Text: "hello"}

	cfg.Log(log)

	assert.Equal(t, log, received)
	require.Len(t, events, 1)
	assert.Equal(t, axiom.EventTypeLog, events[0].Type)
	assert.Equal(t, "hello", events[0].Message)
}

func TestConfig_Log_OnlyLogSinksReceiveTypedValues(t *testing.T) {
	code := axiom.NewLogKey[int]("http.status_code")
	cfg := &axiom.Config{}
	var order []string
	cfg.Runtime.EmitEventSink(func(e axiom.Event) {
		order = append(order, "event")
		assert.Equal(t, axiom.EventTypeLog, e.Type)
		assert.Equal(t, "error", e.Name)
		assert.Equal(t, "request failed", e.Message)
		assert.Zero(t, e.Attributes)
	})
	cfg.Runtime.EmitLogSink(func(entry axiom.Log) {
		order = append(order, "log")
		assert.Equal(t, axiom.LogLevelError, entry.Level)
		assert.Equal(t, "request failed", entry.Text)
		assert.Equal(t, 503, code.Get(entry))
	})

	cfg.Log(axiom.NewErrorLog("request failed", code.Value(503)))

	assert.Equal(t, []string{"event", "log"}, order)
}

func TestConfig_Log_SinksReceiveIndependentCopies(t *testing.T) {
	code := axiom.NewLogKey[int]("http.status_code")
	original := axiom.NewInfoLog("response", code.Value(200))
	override := code.Value(500)

	var first, second axiom.Log
	cfg := &axiom.Config{}
	cfg.Runtime.EmitLogSink(func(entry axiom.Log) {
		override(&entry)
		first = entry
	})
	cfg.Runtime.EmitLogSink(func(entry axiom.Log) { second = entry })

	cfg.Log(original)

	assert.Equal(t, 500, code.Get(first))
	assert.Equal(t, 200, code.Get(second))
	assert.Equal(t, 200, code.Get(original))
}

func TestConfig_Assert_DelegatesToRuntimeSink(t *testing.T) {
	severity := axiom.NewAssertKey[string]("example.severity")
	override := severity.Value("minor")
	var received axiom.Assert
	var events []axiom.Event

	rt := axiom.NewRuntime(
		axiom.WithRuntimeAssertSink(func(a axiom.Assert) {
			assert.Len(t, events, 1)
			override(&a)
			assert.Equal(t, "minor", severity.Get(a))
		}),
		axiom.WithRuntimeAssertSink(func(a axiom.Assert) { received = a }),
		axiom.WithRuntimeEventSink(func(e axiom.Event) { events = append(events, e) }),
	)
	cfg := &axiom.Config{Runtime: rt}
	input := axiom.NewEqualAssert(200, 500, "status", severity.Value("critical"))

	cfg.Assert(input)

	assert.Equal(t, input, received)
	assert.Equal(t, "critical", severity.Get(received))
	require.Len(t, events, 1)
	assert.Equal(t, axiom.EventTypeAssert, events[0].Type)
	assert.Equal(t, "equal", events[0].Name)
	assert.Equal(t, "status", events[0].Message)
	assert.Zero(t, events[0].Attributes)
}

func TestConfig_Artefact_DelegatesToRuntimeSink(t *testing.T) {
	source := axiom.NewArtefactKey[string]("example.source")
	override := source.Value("server")
	var received axiom.Artefact
	var events []axiom.Event

	rt := axiom.NewRuntime(
		axiom.WithRuntimeArtefactSink(func(a axiom.Artefact) {
			assert.Len(t, events, 1)
			override(&a)
			assert.Equal(t, "server", source.Get(a))
		}),
		axiom.WithRuntimeArtefactSink(func(a axiom.Artefact) { received = a }),
		axiom.WithRuntimeEventSink(func(e axiom.Event) { events = append(events, e) }),
	)
	cfg := &axiom.Config{Runtime: rt}
	art := axiom.NewTextArtefact("file", "payload", source.Value("client"))

	cfg.Artefact(art)

	assert.Equal(t, art, received)
	assert.Equal(t, "client", source.Get(received))
	require.Len(t, events, 1)
	assert.Equal(t, axiom.EventTypeArtefact, events[0].Type)
	assert.Equal(t, axiom.ArtefactTypeText.String(), events[0].Name)
	assert.Equal(t, "file", events[0].Message)
	assert.Zero(t, events[0].Attributes)
}

func TestConfig_EventSinkPanicStopsDispatch(t *testing.T) {
	cfg := &axiom.Config{}
	cfg.Runtime.EmitEventSink(func(e axiom.Event) { panic(e.Type) })
	cfg.Runtime.EmitEventSink(func(axiom.Event) { t.Error("later event sink ran") })
	cfg.Runtime.EmitLogSink(func(axiom.Log) { t.Error("log sink ran") })
	cfg.Runtime.EmitAssertSink(func(axiom.Assert) { t.Error("assert sink ran") })
	cfg.Runtime.EmitArtefactSink(func(axiom.Artefact) { t.Error("artefact sink ran") })

	assert.PanicsWithValue(t, axiom.EventTypeLog, func() {
		cfg.Log(axiom.NewInfoLog("ready"))
	})
	assert.PanicsWithValue(t, axiom.EventTypeAssert, func() {
		cfg.Assert(axiom.NewEqualAssert(200, 500, "status"))
	})
	assert.PanicsWithValue(t, axiom.EventTypeArtefact, func() {
		cfg.Artefact(axiom.NewTextArtefact("note", "ready"))
	})
}

func TestConfig_Setup_WrapsCalled(t *testing.T) {
	var order []string

	rt := axiom.NewRuntime(
		axiom.WithRuntimeSetupWrap(
			func(operation axiom.Operation, next axiom.SetupAction) axiom.SetupAction {
				return func() {
					order = append(order, "wrap1")
					next()
				}
			},
		),
		axiom.WithRuntimeSetupWrap(
			func(operation axiom.Operation, next axiom.SetupAction) axiom.SetupAction {
				return func() {
					order = append(order, "wrap2")
					next()
				}
			},
		),
	)

	cfg := &axiom.Config{
		Runtime: rt,
		SubT:    t,
	}

	cfg.Setup("S", func() {
		order = append(order, "body")
	})

	assert.Equal(t,
		[]string{"wrap1", "wrap2", "body"},
		order,
	)
}

func TestConfig_Teardown_WrapsCalled(t *testing.T) {
	var order []string

	rt := axiom.NewRuntime(
		axiom.WithRuntimeTeardownWrap(
			func(operation axiom.Operation, next axiom.TeardownAction) axiom.TeardownAction {
				return func() {
					order = append(order, "wrap1")
					next()
				}
			},
		),
		axiom.WithRuntimeTeardownWrap(
			func(operation axiom.Operation, next axiom.TeardownAction) axiom.TeardownAction {
				return func() {
					order = append(order, "wrap2")
					next()
				}
			},
		),
	)

	cfg := &axiom.Config{
		Runtime: rt,
		SubT:    t,
	}

	cfg.Teardown("T", func() {
		order = append(order, "body")
	})

	assert.Equal(t,
		[]string{"wrap1", "wrap2", "body"},
		order,
	)
}

func TestConfig_Setup_DoesNotCallStepHooks(t *testing.T) {
	var called bool

	cfg := &axiom.Config{
		Runtime: axiom.NewRuntime(),
		Hooks: axiom.Hooks{
			BeforeStep: []axiom.StepHook{
				func(_ *axiom.Config, _ string) { called = true },
			},
			AfterStep: []axiom.StepHook{
				func(_ *axiom.Config, _ string) { called = true },
			},
		},
		SubT: t,
	}

	cfg.Setup("setup", func() {})

	assert.False(t, called)
}

func TestConfig_Event_WithoutCaseOrAttempt(t *testing.T) {
	var events []axiom.Event
	cfg := &axiom.Config{
		Runtime: axiom.NewRuntime(
			axiom.WithRuntimeEventSink(func(e axiom.Event) {
				events = append(events, e)
			}),
		),
	}

	cfg.Event(axiom.Event{Type: axiom.EventTypeLog, Message: "raw"})

	require.Len(t, events, 1)
	assert.Equal(t, axiom.Event{Type: axiom.EventTypeLog, Message: "raw"}, events[0])
}

func TestConfig_StepFinish_DoesNotInferStatusFromTestingT(t *testing.T) {
	fakeT := &testing.T{}
	fakeT.Fail()

	var events []axiom.Event
	cfg := &axiom.Config{
		Runtime: axiom.NewRuntime(
			axiom.WithRuntimeEventSink(func(e axiom.Event) {
				events = append(events, e)
			}),
		),
		SubT: fakeT,
	}

	cfg.Step("clean step", func() {})

	require.Len(t, events, 2)
	assert.Equal(t, axiom.EventTypeStepStart, events[0].Type)
	assert.Equal(t, axiom.EventTypeStepFinish, events[1].Type)
}

func TestConfig_StepPanic_EmitsPanicFact(t *testing.T) {
	fakeT := &testing.T{}

	var events []axiom.Event
	cfg := &axiom.Config{
		Runtime: axiom.NewRuntime(
			axiom.WithRuntimeEventSink(func(e axiom.Event) {
				events = append(events, e)
			}),
		),
		SubT: fakeT,
	}

	cfg.Step("panic step", func() { panic("boom") })

	require.Len(t, events, 3)
	assert.Equal(t, axiom.EventTypeStepStart, events[0].Type)
	assert.Equal(t, axiom.EventTypeStepPanic, events[1].Type)
	assert.Equal(t, "boom", events[1].Message)
	assert.Equal(t, axiom.EventTypeStepFinish, events[2].Type)
}

func TestConfig_StepPanic_DoesNotStopNextStep(t *testing.T) {
	fakeT := &testing.T{}

	var calls []string
	var events []axiom.Event
	cfg := &axiom.Config{
		Runtime: axiom.NewRuntime(
			axiom.WithRuntimeEventSink(func(e axiom.Event) {
				events = append(events, e)
			}),
		),
		SubT: fakeT,
	}

	cfg.Step("first", func() {
		calls = append(calls, "first")
		panic("boom")
	})
	cfg.Step("second", func() {
		calls = append(calls, "second")
	})

	assert.Equal(t, []string{"first", "second"}, calls)
	require.Len(t, events, 5)
	assert.Equal(t, axiom.EventTypeStepStart, events[0].Type)
	assert.Equal(t, axiom.EventTypeStepPanic, events[1].Type)
	assert.Equal(t, axiom.EventTypeStepFinish, events[2].Type)
	assert.Equal(t, axiom.EventTypeStepStart, events[3].Type)
	assert.Equal(t, axiom.EventTypeStepFinish, events[4].Type)
}

func TestConfig_Setup_EmitsStartAndFinishFacts(t *testing.T) {
	var events []axiom.Event
	cfg := &axiom.Config{
		Runtime: axiom.NewRuntime(
			axiom.WithRuntimeEventSink(func(e axiom.Event) {
				events = append(events, e)
			}),
		),
		SubT: t,
	}

	cfg.Setup("setup", func() {})

	require.Len(t, events, 2)
	assert.Equal(t, axiom.EventTypeSetupStart, events[0].Type)
	assert.Equal(t, "setup", events[0].Name)
	assert.Equal(t, axiom.EventTypeSetupFinish, events[1].Type)
	assert.Equal(t, "setup", events[1].Name)
}

func TestConfig_SetupPanic_EmitsPanicFact(t *testing.T) {
	var events []axiom.Event
	cfg := &axiom.Config{
		Runtime: axiom.NewRuntime(
			axiom.WithRuntimeEventSink(func(e axiom.Event) {
				events = append(events, e)
			}),
		),
		SubT: &testing.T{},
	}

	cfg.Setup("setup", func() { panic("boom") })

	require.Len(t, events, 3)
	assert.Equal(t, axiom.EventTypeSetupStart, events[0].Type)
	assert.Equal(t, axiom.EventTypeSetupPanic, events[1].Type)
	assert.Equal(t, "boom", events[1].Message)
	assert.Equal(t, axiom.EventTypeSetupFinish, events[2].Type)
}

func TestConfig_Teardown_EmitsStartAndFinishFacts(t *testing.T) {
	var events []axiom.Event
	cfg := &axiom.Config{
		Runtime: axiom.NewRuntime(
			axiom.WithRuntimeEventSink(func(e axiom.Event) {
				events = append(events, e)
			}),
		),
		SubT: t,
	}

	cfg.Teardown("teardown", func() {})

	require.Len(t, events, 2)
	assert.Equal(t, axiom.EventTypeTeardownStart, events[0].Type)
	assert.Equal(t, "teardown", events[0].Name)
	assert.Equal(t, axiom.EventTypeTeardownFinish, events[1].Type)
	assert.Equal(t, "teardown", events[1].Name)
}

func TestConfig_TeardownPanic_EmitsPanicFact(t *testing.T) {
	var events []axiom.Event
	cfg := &axiom.Config{
		Runtime: axiom.NewRuntime(
			axiom.WithRuntimeEventSink(func(e axiom.Event) {
				events = append(events, e)
			}),
		),
		SubT: &testing.T{},
	}

	cfg.Teardown("teardown", func() { panic("boom") })

	require.Len(t, events, 3)
	assert.Equal(t, axiom.EventTypeTeardownStart, events[0].Type)
	assert.Equal(t, axiom.EventTypeTeardownPanic, events[1].Type)
	assert.Equal(t, "boom", events[1].Message)
	assert.Equal(t, axiom.EventTypeTeardownFinish, events[2].Type)
}
