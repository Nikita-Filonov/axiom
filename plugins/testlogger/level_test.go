package testlogger_test

import (
	"log/slog"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testlogger"
	"github.com/stretchr/testify/assert"
)

func TestMapLevel(t *testing.T) {
	tests := []struct {
		level axiom.LogLevel
		want  slog.Level
	}{
		{axiom.LogLevelDebug, slog.LevelDebug},
		{axiom.LogLevelInfo, slog.LevelInfo},
		{axiom.LogLevelWarning, slog.LevelWarn},
		{axiom.LogLevelError, slog.LevelError},
		{axiom.LogLevelFatal, slog.LevelError},
		{"unknown", slog.LevelInfo},
		{"", slog.LevelInfo},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.want, testlogger.MapLevel(tt.level), "level %q", tt.level)
	}
}
