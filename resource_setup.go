package axiom

import "fmt"

// A resourceSetup publishes one constructor result to all callers waiting on done.
type resourceSetup struct {
	err   error
	done  chan struct{}
	value any
}

func resolveResource(runner *Runner, name string) (any, error) {
	r := &runner.Resources
	r.Normalize()

	r.mu.Lock()
	if value, ok := r.cache[name]; ok {
		r.mu.Unlock()
		return value, nil
	}

	resource, ok := r.Registry[name]
	if !ok {
		r.mu.Unlock()
		runner.Runtime.event(
			NewEvent(
				EventTypeResourceSetupFailed,
				WithEventName(name),
				WithEventMessage("not found"),
			),
		)
		return nil, fmt.Errorf("resource %q not found", name)
	}

	if setup, ok := r.setups[name]; ok {
		r.mu.Unlock()
		<-setup.done
		return setup.value, setup.err
	}

	setup := &resourceSetup{done: make(chan struct{})}
	r.setups[name] = setup
	r.mu.Unlock()

	setup.run(runner, name, resource)
	return setup.value, setup.err
}

func (s *resourceSetup) run(runner *Runner, name string, resource Resource) {
	r := &runner.Resources
	returned := false
	defer func() {
		if !returned {
			s.fail(r, name, fmt.Errorf("resource %q setup aborted", name))
		}
	}()

	runner.Runtime.event(NewEvent(EventTypeResourceSetupStart, WithEventName(name)))
	value, cleanup, err := resource(runner)
	returned = true

	if err != nil {
		s.fail(r, name, fmt.Errorf("resource %q failed: %w", name, err))
		runner.Runtime.event(
			NewEvent(
				EventTypeResourceSetupFailed,
				WithEventName(name),
				WithEventMessage(err.Error()),
			),
		)
		return
	}

	s.value = value

	r.mu.Lock()
	delete(r.setups, name)
	r.cache[name] = value
	if cleanup != nil {
		r.cleanups = append(r.cleanups, newResourceCleanup(name, cleanup))
	}
	r.mu.Unlock()

	close(s.done)
	runner.Runtime.event(NewEvent(EventTypeResourceSetupFinish, WithEventName(name)))
}

func (s *resourceSetup) fail(r *Resources, name string, err error) {
	s.err = err
	if r.options[name].setup.Failure == SetupFailureModeRetry {
		// Existing waiters keep this result. Only a new lookup can retry.
		r.mu.Lock()
		delete(r.setups, name)
		r.mu.Unlock()
	}
	close(s.done)
}
