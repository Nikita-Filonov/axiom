package testtimeout

import (
	"fmt"
	"runtime"

	"github.com/Nikita-Filonov/axiom"
)

func reportTimeout(cfg *axiom.Config, settings Config) {
	if settings.DumpGoroutines {
		cfg.Artefact(axiom.NewTextArtefact("testtimeout-goroutines.txt", goroutineDump()))
	}

	message := settings.Message
	if message == "" {
		message = fmt.Sprintf("testtimeout: case exceeded %s", settings.Timeout)
	}

	if t := cfg.T(); t != nil {
		t.Errorf("%s", message)
	}
}

func goroutineDump() string {
	buf := make([]byte, 1<<20)
	n := runtime.Stack(buf, true)

	return string(buf[:n])
}
