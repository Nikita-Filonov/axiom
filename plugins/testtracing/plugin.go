package testtracing

import "github.com/Nikita-Filonov/axiom"

// Plugin records each attempt and publishes output at native completion.
// The first installation of a shared Trace on a Config selects its outputs.
// Without a Trace, each Plugin call owns its outputs and releases completed
// records. With no destinations, Plugin installs no callbacks.
// A nil option or Config panics.
func Plugin(options ...ConfigOption) axiom.Plugin {
	settings := newConfig(options...)
	output := newOutputWriter(settings)

	return func(cfg *axiom.Config) {
		if cfg == nil {
			panic("testtracing: nil config")
		}
		if !markInstalled(cfg, settings.Trace, output) {
			return
		}

		current := newRecorder(cfg, settings.Trace, output)

		cfg.Runtime.EmitEventSink(current.observe)
		cfg.Runtime.EmitAttemptSink(current.complete)
		cfg.Runtime.EmitTestWrap(current.wrap)
	}
}
