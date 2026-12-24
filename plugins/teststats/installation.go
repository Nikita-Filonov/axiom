package teststats

import "github.com/Nikita-Filonov/axiom"

var installedKey = axiom.NewLocalKey[*recorder]("github.com/Nikita-Filonov/axiom/plugins/teststats.installed")

// installRecorder returns the shared recorder and reports whether it is new.
func installRecorder(cfg *axiom.Config) (*recorder, bool) {
	if r, ok := axiom.GetLocal(cfg, installedKey); ok {
		return r, false
	}

	r := &recorder{
		cfg:        cfg,
		collectors: make(map[*Stats]*Attempt),
	}
	axiom.SetLocal(cfg, installedKey, r)
	return r, true
}
