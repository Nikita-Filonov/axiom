package testlogger

import (
	"log/slog"

	"github.com/Nikita-Filonov/axiom"
)

// MapLevel converts an Axiom log level to its slog equivalent.
// Fatal maps to Error. Empty and unknown levels map to Info.
func MapLevel(level axiom.LogLevel) slog.Level {
	switch level {
	case axiom.LogLevelDebug:
		return slog.LevelDebug
	case axiom.LogLevelWarning:
		return slog.LevelWarn
	case axiom.LogLevelError, axiom.LogLevelFatal:
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
