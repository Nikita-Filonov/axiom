package testlogger

import (
	"log/slog"
	"sync"

	"github.com/Nikita-Filonov/axiom"
)

func newLoggerProvider(cfg *axiom.Config, settings Config) func() *slog.Logger {
	if settings.LoggerFactory == nil {
		return func() *slog.Logger { return settings.Logger }
	}

	var (
		once         sync.Once
		logger       *slog.Logger
		factoryPanic any
	)

	initialize := func() {
		defer func() {
			if cause := recover(); cause != nil {
				factoryPanic = cause
				panic(cause)
			}

			// SkipNow and FailNow exit the goroutine without returning or panicking.
			// Leave a disabled logger for cleanup and concurrent callers.
			if logger == nil {
				logger = slog.New(slog.DiscardHandler)
			}
		}()

		logger = settings.LoggerFactory(cfg)
		if logger == nil {
			panic("testlogger: logger factory returned nil")
		}
	}

	return func() *slog.Logger {
		once.Do(initialize)
		if factoryPanic != nil {
			panic(factoryPanic)
		}
		return logger
	}
}
