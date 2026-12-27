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
// The logger is shared across test attempts. Its handler must support
// concurrent calls. The caller owns the handler and output, including any
// flushing or closing.
package testlogger
