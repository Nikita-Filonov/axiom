// Package testlogger forwards Axiom logs to [log/slog].
// By default, [Plugin] writes only cfg.Log messages to stdout in text format
// at Debug and above. Each cfg.Log call uses [MapLevel] and the current cfg.Context.Raw.
//
// Use [WithLogger] to share a logger or [WithLoggerFactory] to create one
// on first use in each attempt. The caller owns the outputs.
//
// Use [WithLogAttributes] on a message to supply slog attributes directly.
// Register [WithLogAttributeMapper] on the plugin to export selected typed
// log values as attributes.
//
// [WithStepLogs], [WithSetupLogs] and [WithTeardownLogs] independently log
// operation names at Info. [WithArtefactLogs] includes the full text and
// JSON contents of artefacts at Debug.
package testlogger
