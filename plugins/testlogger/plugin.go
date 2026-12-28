package testlogger

import "github.com/Nikita-Filonov/axiom"

// Plugin forwards cfg.Log to slog using the current cfg.Context.Raw. By default
// it writes text to stdout at Debug and above. Operation and artefact logs are
// opt-in. Repeating a logging option does not duplicate records.
// If logging an operation panics, the wrapper still calls the next action.
// It rethrows the logging panic only if the action returns normally.
//
// Options apply once, in order. A nil option, nil log attribute mapper or
// nil final logger or factory panics. Each installation forwards records
// independently.
func Plugin(options ...ConfigOption) axiom.Plugin {
	settings := newConfig(options...)

	return func(cfg *axiom.Config) {
		current := newHandler(cfg, settings)

		cfg.Runtime.EmitLogSink(current.handleLog)

		if settings.StepLogs {
			cfg.Runtime.EmitStepWrap(current.wrapStep)
		}
		if settings.SetupLogs {
			cfg.Runtime.EmitSetupWrap(current.wrapSetup)
		}
		if settings.TeardownLogs {
			cfg.Runtime.EmitTeardownWrap(current.wrapTeardown)
		}
		if settings.ArtefactLogs {
			cfg.Runtime.EmitArtefactSink(current.handleArtefact)
		}
	}
}
