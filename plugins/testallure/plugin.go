package testallure

import "github.com/Nikita-Filonov/axiom"

// Plugin reports Axiom tests, steps and artefacts to Allure. Install it once
// per case. A nil plugin or Allure option panics at construction.
func Plugin(options ...ConfigOption) axiom.Plugin {
	settings := newConfig(options...)

	return func(cfg *axiom.Config) {
		state := installAttempt(cfg, settings)

		cfg.Runtime.EmitTestWrap(state.wrapTest)
		cfg.Runtime.EmitStepWrap(state.wrapStep)
		cfg.Runtime.EmitEventSink(state.observe)

		if settings.SetupSteps {
			cfg.Runtime.EmitSetupWrap(state.wrapSetup)
		}
		if settings.TeardownSteps {
			cfg.Runtime.EmitTeardownWrap(state.wrapTeardown)
		}
		if settings.Attachments {
			cfg.Runtime.EmitArtefactSink(state.handleArtefact)
		}
	}
}
