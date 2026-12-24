package axiom

// EventContext identifies the source of an event emitted through [Config.Event].
// Runner and resource events have a zero context.
type EventContext struct {
	// RunID identifies one RunCase invocation across all retries.
	RunID string `json:"run_id,omitempty"`
	// CaseID is the optional identifier of the case.
	CaseID string `json:"case_id,omitempty"`
	// Attempt is the one-based attempt number, or zero during planning.
	Attempt int `json:"attempt,omitempty"`
	// CaseName is the case name at the time of emission.
	CaseName string `json:"case_name,omitempty"`
}

func newEventContext(cfg *Config) EventContext {
	ctx := EventContext{
		RunID:   cfg.Attempt.RunID,
		Attempt: cfg.Attempt.Number,
	}

	if cfg.Case != nil {
		ctx.CaseID = cfg.Case.ID
		ctx.CaseName = cfg.Case.Name
	}

	return ctx
}
