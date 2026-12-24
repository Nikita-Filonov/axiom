package testtracing

import (
	"time"

	"github.com/Nikita-Filonov/axiom"
)

// Tree describes one attempt. Retries share a RunID and have different
// attempt numbers. Status, TestName and Duration come from the final outcome.
// Until then they have their zero values. JSON durations are in nanoseconds.
type Tree struct {
	RunID    string              `json:"run_id,omitempty"`
	CaseID   string              `json:"case_id,omitempty"`
	Name     string              `json:"name"`
	Attempt  int                 `json:"attempt"`
	TestName string              `json:"test_name,omitempty"`
	Status   axiom.AttemptStatus `json:"status,omitempty"`
	Duration time.Duration       `json:"duration_ns,omitempty"`
	Children []Node              `json:"children"`
}

// Node represents an operation or a single fact. Kind is the operation
// name (such as "fixture.setup") or the exact event type for a fact.
// Incomplete marks an operation whose closing event has not been observed.
type Node struct {
	Kind       string        `json:"kind"`
	Name       string        `json:"name,omitempty"`
	Message    string        `json:"message,omitempty"`
	Duration   time.Duration `json:"duration_ns,omitempty"`
	Incomplete bool          `json:"incomplete,omitempty"`
	Children   []Node        `json:"children,omitempty"`
}

// Trees builds independent trees in first-event order, excluding filtered
// cases. Nested operations must run synchronously within an attempt.
func (t *Trace) Trees() []Tree {
	records := t.Snapshot()
	trees := make([]Tree, 0, len(records))
	for _, record := range records {
		if record.Attempt.Decision.Kind != axiom.DecisionExclude {
			trees = append(trees, record.tree())
		}
	}
	return trees
}

func (r TraceRecord) tree() Tree {
	tree := Tree{
		RunID:    r.Attempt.RunID,
		CaseID:   r.Case.ID,
		Name:     r.Case.Name,
		Attempt:  r.Attempt.Number,
		Children: buildNodes(r.Events),
	}

	if outcome := r.Attempt.Outcome; outcome != nil {
		tree.Status = outcome.Status
		tree.TestName = outcome.TestName
		tree.Duration = outcome.CleanupAt.Sub(outcome.StartedAt)
	}

	return tree
}
