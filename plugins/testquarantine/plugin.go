package testquarantine

import "github.com/Nikita-Filonov/axiom"

// Plugin applies quarantine settings to selected cases.
func Plugin(options ...ConfigOption) axiom.Plugin {
	settings := newConfig(options...)

	return func(cfg *axiom.Config) {
		reason, quarantined := settings.decide(cfg)
		if !quarantined || settings.Run {
			return
		}

		if reason == "" {
			reason = DefaultReason
		}

		cfg.Skip = cfg.Skip.Join(axiom.NewSkip(axiom.SkipBecause("quarantined: " + reason)))
	}
}
