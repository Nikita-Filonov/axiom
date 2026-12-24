package testallure

import "github.com/Nikita-Filonov/axiom"

const contextStateKey = "github.com/Nikita-Filonov/axiom/plugins/testallure.state"

// T and the runtime callbacks share the active Allure context for this attempt.
func installAttempt(cfg *axiom.Config, settings Config) *attempt {
	state := &attempt{cfg: cfg, settings: settings}
	cfg.Context.SetData(contextStateKey, state)
	return state
}
