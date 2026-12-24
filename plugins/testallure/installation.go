package testallure

import "github.com/Nikita-Filonov/axiom"

var attemptKey = axiom.NewLocalKey[*attempt]("github.com/Nikita-Filonov/axiom/plugins/testallure.attempt")

// T and the runtime callbacks share the active Allure context for this attempt.
func installAttempt(cfg *axiom.Config, settings Config) *attempt {
	state := &attempt{cfg: cfg, settings: settings}
	axiom.SetLocal(cfg, attemptKey, state)
	return state
}
