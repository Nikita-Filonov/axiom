package testleaks

import (
	"context"
	"crypto/rand"
	"runtime/pprof"
	"strconv"

	"github.com/Nikita-Filonov/axiom"
)

const labelKey = "github.com/Nikita-Filonov/axiom/plugins/testleaks.attempt"

func wrapAttempt(state *attemptState, settings Config) axiom.WrapTestAction {
	return func(next axiom.TestAction) axiom.TestAction {
		return func(cfg *axiom.Config) {
			if cfg.Attempt.Decision.Kind != axiom.DecisionRun {
				next(cfg)
				return
			}

			t := cfg.T()
			if t == nil {
				next(cfg)
				return
			}

			id := attemptID(cfg)
			t.Cleanup(func() { verify(t, state, id, settings, findGoroutines) })

			parent := cfg.Context.Raw
			if parent == nil {
				parent = context.Background()
			}

			pprof.Do(parent, pprof.Labels(labelKey, id), func(context.Context) {
				next(cfg)
			})
		}
	}
}

func attemptID(cfg *axiom.Config) string {
	if cfg.Attempt.RunID != "" {
		return cfg.Attempt.RunID + "/" + strconv.Itoa(cfg.Attempt.Number)
	}
	return rand.Text()
}
