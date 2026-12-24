package testtracing

import (
	"fmt"
	"io"
	"sync"

	"github.com/Nikita-Filonov/axiom"
)

type outputWriter struct {
	mu          sync.Mutex
	dir         string
	writer      io.Writer
	onError     func(error)
	failureOnly bool
}

func newOutputWriter(settings Config) *outputWriter {
	if settings.PrettyPrint == nil && settings.OutputDir == "" {
		return nil
	}

	return &outputWriter{
		dir:         settings.OutputDir,
		writer:      settings.PrettyPrint,
		onError:     settings.ErrorHandler,
		failureOnly: settings.FailureOnly,
	}
}

func (w *outputWriter) publish(record *TraceRecord) {
	if w.failureOnly && record.Attempt.Outcome.Status != axiom.AttemptFailed {
		return
	}

	tree := record.tree()
	if w.writer != nil {
		if err := w.print(tree); err != nil {
			w.reportError("print", tree, err)
		}
	}

	if w.dir != "" {
		if err := writeTreeFile(w.dir, tree); err != nil {
			w.reportError("export", tree, err)
		}
	}
}

func (w *outputWriter) reportError(action string, tree Tree, err error) {
	w.onError(fmt.Errorf("testtracing: %s run %q attempt %d: %w", action, tree.RunID, tree.Attempt, err))
}

func (w *outputWriter) print(tree Tree) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return tree.writeText(w.writer)
}
