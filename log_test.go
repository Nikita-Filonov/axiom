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
