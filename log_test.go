package axiom_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
)

func TestNewLog_Empty(t *testing.T) {
	l := axiom.NewLog()

	assert.Equal(t, "", l.Text)
	assert.Equal(t, axiom.LogLevel(""), l.Level)
}

func TestLogLevelString(t *testing.T) {
	assert.Equal(t, "info", axiom.LogLevelInfo.String())
}

func TestNewLog_WithOptions(t *testing.T) {
	l := axiom.NewLog(
		axiom.WithLogText("hello"),
		axiom.WithLogLevel(axiom.LogLevelInfo),
	)

	assert.Equal(t, "hello", l.Text)
	assert.Equal(t, axiom.LogLevelInfo, l.Level)
}

func TestNewLog_NilOptionPanics(t *testing.T) {
	assert.Panics(t, func() { axiom.NewLog(nil) })
	assert.Panics(t, func() { axiom.NewInfoLog("invalid", nil) })
}

func TestNewWarningLog_PreservesCallerOptions(t *testing.T) {
	code := axiom.NewLogKey[int]("http.status_code")
	options := []axiom.LogOption{
		axiom.WithLogText("fallback"),
		axiom.WithLogLevel(axiom.LogLevelError),
		code.Value(503),
	}
	before := axiom.NewLog(options...)

	// The constructor must leave the unused tail of the slice intact.
	entry := axiom.NewWarningLog("", options[:1]...)
	assert.Empty(t, entry.Text)
	assert.Equal(t, before, axiom.NewLog(options...))
}

func TestLogConstructors_RequiredFieldsTakePrecedence(t *testing.T) {
	code := axiom.NewLogKey[int]("http.status_code")
	for _, tc := range []struct {
		level axiom.LogLevel
		build func(string, ...axiom.LogOption) axiom.Log
	}{
		{axiom.LogLevelDebug, axiom.NewDebugLog},
		{axiom.LogLevelInfo, axiom.NewInfoLog},
		{axiom.LogLevelWarning, axiom.NewWarningLog},
		{axiom.LogLevelError, axiom.NewErrorLog},
		{axiom.LogLevelFatal, axiom.NewFatalLog},
	} {
		t.Run(tc.level.String(), func(t *testing.T) {
			entry := tc.build(
				"progress: 100%",
				axiom.WithLogLevel("custom"),
				axiom.WithLogTextf("request failed: %d", 503),
				code.Value(200),
				code.Value(201),
			)

			assert.Equal(t, tc.level, entry.Level)
			assert.Equal(t, "progress: 100%", entry.Text)
			assert.Equal(t, 201, code.Get(entry))
		})
	}
}

func TestNewLog_LastOptionWins(t *testing.T) {
	entry := axiom.NewLog(
		axiom.WithLogLevel(axiom.LogLevelWarning),
		axiom.WithLogText("response"),
		axiom.WithLogLevel(axiom.LogLevelError),
		axiom.WithLogTextf("request failed: %d", 503),
	)

	assert.Equal(t, axiom.LogLevelError, entry.Level)
	assert.Equal(t, "request failed: 503", entry.Text)
}

func TestWithLogText(t *testing.T) {
	l := axiom.NewLog(
		axiom.WithLogText("text"),
	)

	assert.Equal(t, "text", l.Text)
}

func TestWithLogTextf(t *testing.T) {
	l := axiom.NewLog(
		axiom.WithLogLevel(axiom.LogLevelInfo),
		axiom.WithLogText("initial"),
		axiom.WithLogTextf("%s: %d%%", "progress", 100),
	)

	assert.Equal(t, "progress: 100%", l.Text)
	assert.Equal(t, axiom.LogLevelInfo, l.Level)
}

func TestWithLogTextf_WithoutArguments(t *testing.T) {
	l := axiom.NewLog(axiom.WithLogTextf("progress: 100%%"))

	assert.Equal(t, "progress: 100%", l.Text)
}

func TestWithLogTextf_OverriddenByText(t *testing.T) {
	l := axiom.NewLog(
		axiom.WithLogTextf("user: %s", "123"),
		axiom.WithLogText("progress: 100%"),
	)

	assert.Equal(t, "progress: 100%", l.Text)
}

func TestWithLogLevel(t *testing.T) {
	l := axiom.NewLog(
		axiom.WithLogLevel(axiom.LogLevelWarning),
	)

	assert.Equal(t, axiom.LogLevelWarning, l.Level)
}

func TestNewDebugLog(t *testing.T) {
	l := axiom.NewDebugLog("debug msg")

	assert.Equal(t, axiom.LogLevelDebug, l.Level)
	assert.Equal(t, "debug msg", l.Text)
}

func TestNewDebugLogf(t *testing.T) {
	l := axiom.NewDebugLogf("%s: %d%%", "progress", 100)

	assert.Equal(t, axiom.LogLevelDebug, l.Level)
	assert.Equal(t, "progress: 100%", l.Text)
}

func TestNewInfoLog(t *testing.T) {
	l := axiom.NewInfoLog("progress: 100%")

	assert.Equal(t, axiom.LogLevelInfo, l.Level)
	assert.Equal(t, "progress: 100%", l.Text)
}

func TestNewInfoLogf(t *testing.T) {
	l := axiom.NewInfoLogf("%s: %d%%", "progress", 100)

	assert.Equal(t, axiom.LogLevelInfo, l.Level)
	assert.Equal(t, "progress: 100%", l.Text)
}

func TestNewWarningLog(t *testing.T) {
	l := axiom.NewWarningLog("warn msg")

	assert.Equal(t, axiom.LogLevelWarning, l.Level)
	assert.Equal(t, "warn msg", l.Text)
}

func TestNewWarningLogf(t *testing.T) {
	l := axiom.NewWarningLogf("%s: %d%%", "progress", 100)

	assert.Equal(t, axiom.LogLevelWarning, l.Level)
	assert.Equal(t, "progress: 100%", l.Text)
}

func TestNewErrorLog(t *testing.T) {
	l := axiom.NewErrorLog("error msg")

	assert.Equal(t, axiom.LogLevelError, l.Level)
	assert.Equal(t, "error msg", l.Text)
}

func TestNewErrorLogf(t *testing.T) {
	l := axiom.NewErrorLogf("%s: %d%%", "progress", 100)

	assert.Equal(t, axiom.LogLevelError, l.Level)
	assert.Equal(t, "progress: 100%", l.Text)
}

func TestNewFatalLog(t *testing.T) {
	l := axiom.NewFatalLog("fatal msg")

	assert.Equal(t, axiom.LogLevelFatal, l.Level)
	assert.Equal(t, "fatal msg", l.Text)
}

func TestNewFatalLogf(t *testing.T) {
	l := axiom.NewFatalLogf("%s: %d%%", "progress", 100)

	assert.Equal(t, axiom.LogLevelFatal, l.Level)
	assert.Equal(t, "progress: 100%", l.Text)
}

func TestNewInfoLogf_WithoutArguments(t *testing.T) {
	l := axiom.NewInfoLogf("progress: 100%%")

	assert.Equal(t, axiom.LogLevelInfo, l.Level)
	assert.Equal(t, "progress: 100%", l.Text)
}
