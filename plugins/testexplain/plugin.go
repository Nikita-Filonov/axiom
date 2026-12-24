package testexplain

import "github.com/Nikita-Filonov/axiom"

// Plugin records the merged configuration before each test attempt.
// Each installation adds one snapshot to explainer.
func Plugin(explainer *Explainer) axiom.Plugin {
	return func(cfg *axiom.Config) {
		cfg.Runtime.EmitTestWrap(explainer.wrap)
	}
}

func (e *Explainer) wrap(next axiom.TestAction) axiom.TestAction {
	return func(cfg *axiom.Config) {
		e.Record(ExplainConfig(cfg))
		next(cfg)
	}
}
