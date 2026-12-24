package testtracing

import "github.com/Nikita-Filonov/axiom"

type installation struct {
	trace  *Trace
	output *outputWriter
}

var installedKey = axiom.NewLocalKey[map[installation]bool]("github.com/Nikita-Filonov/axiom/plugins/testtracing.installed")

// The first installation of a shared trace selects its outputs. Without a
// trace, the output writer identifies a single Plugin call.
func markInstalled(cfg *axiom.Config, trace *Trace, output *outputWriter) bool {
	if trace == nil && output == nil {
		return false
	}

	key := installation{trace: trace}
	if trace == nil {
		key.output = output
	}

	installed, _ := axiom.GetLocal(cfg, installedKey)
	if installed[key] {
		return false
	}
	if installed == nil {
		installed = make(map[installation]bool)
		axiom.SetLocal(cfg, installedKey, installed)
	}
	installed[key] = true
	return true
}
