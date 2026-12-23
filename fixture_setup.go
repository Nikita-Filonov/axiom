package axiom

func setupFixture[T any](cfg *Config, name string) T {
	f := &cfg.Fixtures
	fixture, ok := f.Registry[name]
	if !ok {
		cfg.Event(
			NewEvent(
				EventTypeFixtureSetupFailed,
				WithEventName(name),
				WithEventMessage("not found"),
			),
		)
		cfg.SubT.Fatalf("fixture %q not found", name)
	}
	if fixture == nil {
		cfg.Event(
			NewEvent(
				EventTypeFixtureSetupFailed,
				WithEventName(name),
				WithEventMessage("nil fixture"),
			),
		)
		cfg.SubT.Fatalf("fixture %q is nil", name)
	}

	cfg.Event(NewEvent(EventTypeFixtureSetupStart, WithEventName(name)))
	value, cleanup, err := fixture(cfg)
	if err != nil {
		cfg.Event(
			NewEvent(
				EventTypeFixtureSetupFailed,
				WithEventName(name),
				WithEventMessage(err.Error()),
			),
		)
		cfg.SubT.Fatalf("fixture %q failed: %v", name, err)
	}

	// Register cleanup before checking the caller's requested type.
	if cleanup != nil {
		f.cleanups = append(f.cleanups, newFixtureCleanup(name, cleanup))
	}

	out := fixtureValue[T](cfg, name, value)
	f.cache[name] = value
	cfg.Event(NewEvent(EventTypeFixtureSetupFinish, WithEventName(name)))

	return out
}

func fixtureValue[T any](cfg *Config, name string, value any) T {
	out, ok := value.(T)
	if !ok {
		cfg.Event(
			NewEvent(
				EventTypeFixtureSetupFailed,
				WithEventName(name),
				WithEventMessage("unexpected type"),
			),
		)
		cfg.SubT.Fatalf("fixture %q has unexpected type", name)
	}
	return out
}
