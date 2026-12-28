package axiom

import "fmt"

// LogLevel classifies a structured Log for runtime sinks.
type LogLevel string

// LogLevel values classify structured log messages.
const (
	LogLevelDebug   LogLevel = "debug"
	LogLevelInfo    LogLevel = "info"
	LogLevelWarning LogLevel = "warning"
	LogLevelError   LogLevel = "error"
	LogLevelFatal   LogLevel = "fatal"
)

// String returns the log level name.
func (l LogLevel) String() string {
	return string(l)
}

// Log is a structured message emitted through [Config.Log]. Its level alone
// does not change the Go test result. The zero value has empty text, an empty
// level and no values.
//
// Log sinks can read typed values with [LogKey]. Setting a key on a copy
// leaves the original unchanged. JSON and the automatic [EventTypeLog]
// event omit these values. Log is not comparable.
type Log struct {
	Text  string
	Level LogLevel

	values map[any]any
}

// LogOption configures a [Log] after the constructor sets its initial text
// and level. Options run in order. The last setting for each field or key
// wins. A nil option panics when applied.
type LogOption func(*Log)

// NewLog applies options to an empty [Log].
func NewLog(options ...LogOption) Log {
	l := Log{}
	for _, option := range options {
		option(&l)
	}

	return l
}

// WithLogText sets the structured log message.
func WithLogText(text string) LogOption {
	return func(l *Log) { l.Text = text }
}

// WithLogTextf sets the structured log message using [fmt.Sprintf].
func WithLogTextf(format string, args ...any) LogOption {
	return WithLogText(fmt.Sprintf(format, args...))
}

// WithLogLevel sets the level dispatched to log sinks.
func WithLogLevel(level LogLevel) LogOption {
	return func(l *Log) { l.Level = level }
}

// NewDebugLog sets the literal text and [LogLevelDebug], then applies options.
func NewDebugLog(text string, options ...LogOption) Log {
	defaults := []LogOption{
		WithLogLevel(LogLevelDebug),
		WithLogText(text),
	}

	return NewLog(append(defaults, options...)...)
}

// NewDebugLogf creates a debug-level log message using [fmt.Sprintf].
func NewDebugLogf(format string, args ...any) Log {
	return NewDebugLog(fmt.Sprintf(format, args...))
}

// NewInfoLog sets the literal text and [LogLevelInfo], then applies options.
func NewInfoLog(text string, options ...LogOption) Log {
	defaults := []LogOption{
		WithLogLevel(LogLevelInfo),
		WithLogText(text),
	}

	return NewLog(append(defaults, options...)...)
}

// NewInfoLogf creates an info-level log message using [fmt.Sprintf].
func NewInfoLogf(format string, args ...any) Log {
	return NewInfoLog(fmt.Sprintf(format, args...))
}

// NewWarningLog sets the literal text and [LogLevelWarning], then applies options.
func NewWarningLog(text string, options ...LogOption) Log {
	defaults := []LogOption{
		WithLogLevel(LogLevelWarning),
		WithLogText(text),
	}

	return NewLog(append(defaults, options...)...)
}

// NewWarningLogf creates a warning-level log message using [fmt.Sprintf].
func NewWarningLogf(format string, args ...any) Log {
	return NewWarningLog(fmt.Sprintf(format, args...))
}

// NewErrorLog sets the literal text and [LogLevelError], then applies options.
func NewErrorLog(text string, options ...LogOption) Log {
	defaults := []LogOption{
		WithLogLevel(LogLevelError),
		WithLogText(text),
	}

	return NewLog(append(defaults, options...)...)
}

// NewErrorLogf creates an error-level log message using [fmt.Sprintf].
func NewErrorLogf(format string, args ...any) Log {
	return NewErrorLog(fmt.Sprintf(format, args...))
}

// NewFatalLog sets the literal text and [LogLevelFatal], then applies options.
func NewFatalLog(text string, options ...LogOption) Log {
	defaults := []LogOption{
		WithLogLevel(LogLevelFatal),
		WithLogText(text),
	}

	return NewLog(append(defaults, options...)...)
}

// NewFatalLogf creates a fatal-level log message using [fmt.Sprintf].
func NewFatalLogf(format string, args ...any) Log {
	return NewFatalLog(fmt.Sprintf(format, args...))
}
