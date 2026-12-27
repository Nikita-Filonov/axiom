package testlogger

import "github.com/Nikita-Filonov/axiom"

// Plugin forwards cfg.Log to slog using the current cfg.Context.Raw. By default
// it writes text to stdout at Debug and above. Operation and artefact logs are
// opt-in. Repeating a logging option does not duplicate records.
// Options apply in order when Plugin is called. The last logger wins.
// A nil option or nil final logger panics. Installations share the logger
// and forward records independently.
func Plugin(options ...ConfigOption) axiom.Plugin {
	settings := newConfig(options...)

	return func(cfg *axiom.Config) {
		h := newHandler(cfg, settings.Logger)

		cfg.Runtime.EmitLogSink(h.handleLog)

		if settings.StepLogs {
			cfg.Runtime.EmitStepWrap(h.wrapStep)
		}
		if settings.SetupLogs {
			cfg.Runtime.EmitSetupWrap(h.wrapSetup)
		}
		if settings.TeardownLogs {
			cfg.Runtime.EmitTeardownWrap(h.wrapTeardown)
		}
		if settings.ArtefactLogs {
			cfg.Runtime.EmitArtefactSink(h.handleArtefact)
		}
	}
}
