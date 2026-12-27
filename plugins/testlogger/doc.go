// Package testlogger forwards Axiom logs to the standard library log/slog package.
// By default, [Plugin] writes text logs to stdout at Debug level and above:
//
//	runner := axiom.NewRunner(
//		axiom.WithRunnerPlugins(testlogger.Plugin()),
//	)
//
// Use [WithLogger] to configure the output, format, filtering, and attributes:
//
//	logger := slog.New(
//		slog.NewJSONHandler(
//			os.Stderr,
//			&slog.HandlerOptions{Level: slog.LevelInfo},
//		),
//	).With("service", "payments")
//
//	runner := axiom.NewRunner(
//		axiom.WithRunnerPlugins(
//			testlogger.Plugin(testlogger.WithLogger(logger)),
//		),
//	)
//
// Each cfg.Log call uses [MapLevel] and the current cfg.Context.Raw.
// [WithStepLogs], [WithSetupLogs] and [WithTeardownLogs] independently log
// operation names at Info. [WithArtefactLogs] includes the full text and
// JSON contents of artefacts at Debug.
//
// Use [WithLogger] to share one logger or [WithLoggerFactory] to create
// a logger per attempt, for example to write to cfg.T().Output(). Handlers
// must support concurrent calls. The caller owns flushing and closing outputs.
package testlogger
