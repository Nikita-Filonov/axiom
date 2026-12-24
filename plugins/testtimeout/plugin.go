package testtimeout

import "github.com/Nikita-Filonov/axiom"

// Plugin reports test attempts that exceed the configured timeout and marks
// their test as failed. On timeout the wrapper returns, but the test body keeps
// running in its goroutine. WithContextDeadline cancels its contexts, but does
// not forcibly stop the body.
func Plugin(options ...ConfigOption) axiom.Plugin {
	settings := NewConfig(options...)

	return func(cfg *axiom.Config) {
		if settings.Timeout <= 0 {
			return
		}

		cfg.Runtime.EmitTestWrap(settings.wrap)
	}
}
