package axiom

import "fmt"

// A resourceSetup publishes one constructor result to all callers waiting on done.
type resourceSetup struct {
	err   error
	done  chan struct{}
	value any
	retry bool
}

func resolveResource(runner *Runner, name string) (any, error) {
	r := &runner.Resources
	r.Normalize()

	r.mu.Lock()
	if value, ok := r.cache[name]; ok {
		r.mu.Unlock()
		if len(runner.Runtime.EventSinks) > 0 {
			runner.Runtime.event(NewEvent(EventTypeResourceCacheHit, WithEventName(name)))
		}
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

	// A nil entry marks a pending retry without retaining the failed result.
	previous, exists := r.setups[name]
	if previous != nil {
		r.mu.Unlock()
		return previous.wait(runner, name)
	}

	setup := &resourceSetup{done: make(chan struct{}), retry: exists}
	r.setups[name] = setup
	r.mu.Unlock()

	setup.run(runner, name, resource)
	return setup.value, setup.err
}

func (s *resourceSetup) wait(runner *Runner, name string) (any, error) {
	select {
	case <-s.done:
	default:
		runner.Runtime.event(NewEvent(EventTypeResourceSetupWait, WithEventName(name)))
		<-s.done
	}

	return s.value, s.err
}

func (s *resourceSetup) run(runner *Runner, name string, resource Resource) {
	// Sinks can read the failure without starting the next attempt.
	defer func() {
		r := &runner.Resources
		if s.err != nil && r.options[name].setup.Failure == SetupFailureModeRetry {
			r.mu.Lock()
			r.setups[name] = nil
			r.mu.Unlock()
		}
	}()

	if err := s.build(runner, name, resource); err != nil {
		runner.Runtime.event(
			NewEvent(
				EventTypeResourceSetupFailed,
				WithEventName(name),
				WithEventMessage(err.Error()),
			),
		)
		return
	}

	runner.Runtime.event(NewEvent(EventTypeResourceSetupFinish, WithEventName(name)))
}

func (s *resourceSetup) build(runner *Runner, name string, resource Resource) error {
	completed := false
	defer func() {
		if !completed {
			s.err = fmt.Errorf("resource %q setup aborted", name)
		}
		close(s.done)
	}()

	if s.retry {
		runner.Runtime.event(NewEvent(EventTypeResourceSetupRetry, WithEventName(name)))
	}

	runner.Runtime.event(NewEvent(EventTypeResourceSetupStart, WithEventName(name)))
	value, cleanup, err := resource(runner)
	if err != nil {
		s.err = fmt.Errorf("resource %q failed: %w", name, err)
	} else {
		s.value = value
		runner.Resources.store(name, value, cleanup)
	}

	completed = true
	return err
}

func (r *Resources) store(name string, value any, cleanup func()) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.setups, name)
	r.cache[name] = value
	if cleanup != nil {
		r.cleanups = append(r.cleanups, newResourceCleanup(name, cleanup))
	}
}
