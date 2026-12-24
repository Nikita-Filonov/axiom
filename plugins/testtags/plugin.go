package testtags

import "github.com/Nikita-Filonov/axiom"

// Plugin excludes cases that fail the configured tag filter.
func Plugin(options ...ConfigOption) axiom.Plugin {
	settings := NewConfig(options...)

	return func(cfg *axiom.Config) {
		testTags := MapList(cfg.Meta.Tags)

		if len(settings.Exclude) > 0 && Intersects(testTags, settings.Exclude) {
			cfg.Attempt.Exclude("excluded by tag filter")
			return
		}

		if len(settings.Include) > 0 && !Intersects(testTags, settings.Include) {
			cfg.Attempt.Exclude("not included by tag filter")
		}
	}
}
