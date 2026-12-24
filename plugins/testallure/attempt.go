package testallure

import (
	"sync/atomic"

	"github.com/Nikita-Filonov/axiom"
	allure "github.com/allure-framework/allure-go/commons/gotest"
)

type attempt struct {
	cfg      *axiom.Config
	current  atomic.Pointer[allure.Context]
	settings Config
}

func (a *attempt) wrapTest(next axiom.TestAction) axiom.TestAction {
	return func(cfg *axiom.Config) {
		options := a.settings.AllureOptions
		if a.settings.Metadata {
			options = append(BuildAllureOptions(cfg), options...)
		}

		allure.Wrap(cfg.SubT, func(ctx *allure.Context) {
			previous := a.current.Swap(ctx)
			defer a.current.Store(previous)

			next(cfg)
		}, options...)
	}
}

func (a *attempt) wrapStep(operation axiom.Operation, next axiom.StepAction) axiom.StepAction {
	return a.step(operation.Name(), next)
}

func (a *attempt) wrapSetup(operation axiom.Operation, next axiom.SetupAction) axiom.SetupAction {
	return a.step(operation.Name(), next)
}

func (a *attempt) wrapTeardown(operation axiom.Operation, next axiom.TeardownAction) axiom.TeardownAction {
	return a.step(operation.Name(), next)
}

func (a *attempt) step(name string, next func()) func() {
	return func() {
		ctx := a.current.Load()
		if ctx == nil {
			next()
			return
		}

		ctx.Step(name, func(step *allure.Context) {
			previous := a.current.Swap(step)
			defer a.current.Store(previous)

			next()
		})
	}
}

func (a *attempt) observe(event axiom.Event) {
	if event.Type != axiom.EventTypeFixtureSetupFailed {
		return
	}

	if ctx := a.current.Load(); ctx != nil {
		ctx.Errorf("fixture %q failed: %s", event.Name, event.Message)
	}
}
