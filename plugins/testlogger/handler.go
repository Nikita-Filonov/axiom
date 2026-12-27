package testlogger

import (
	"log/slog"
	"sync"

	"github.com/Nikita-Filonov/axiom"
)

type handler struct {
	cfg    *axiom.Config
	logger func() *slog.Logger
}

func newHandler(cfg *axiom.Config, settings Config) *handler {
	if settings.LoggerFactory == nil {
		return &handler{cfg: cfg, logger: func() *slog.Logger { return settings.Logger }}
	}

	initLogger := sync.OnceValue(func() *slog.Logger {
		if logger := settings.LoggerFactory(cfg); logger != nil {
			return logger
		}

		panic("testlogger: logger factory returned nil")
	})

	return &handler{cfg: cfg, logger: initLogger}
}

func (h *handler) handleLog(entry axiom.Log) {
	logger := h.logger()
	logger.Log(h.cfg.Context.Raw, MapLevel(entry.Level), entry.Text)
}

func (h *handler) wrapStep(operation axiom.Operation, next axiom.StepAction) axiom.StepAction {
	return h.wrapOperation("step", operation, next)
}

func (h *handler) wrapSetup(operation axiom.Operation, next axiom.SetupAction) axiom.SetupAction {
	return h.wrapOperation("setup", operation, next)
}

func (h *handler) wrapTeardown(operation axiom.Operation, next axiom.TeardownAction) axiom.TeardownAction {
	return h.wrapOperation("teardown", operation, next)
}

func (h *handler) wrapOperation(kind string, operation axiom.Operation, next func()) func() {
	return func() {
		logger := h.logger()
		logger.InfoContext(h.cfg.Context.Raw, operation.Name(), "operation", kind)
		next()
	}
}

func (h *handler) handleArtefact(artefact axiom.Artefact) {
	ctx := h.cfg.Context.Raw
	logger := h.logger()
	if !logger.Enabled(ctx, slog.LevelDebug) {
		return
	}

	var message string
	if artefact.Type == axiom.ArtefactTypeText || artefact.Type == axiom.ArtefactTypeJSON {
		message = string(artefact.Data)
	}

	logger.LogAttrs(ctx, slog.LevelDebug, message,
		slog.String("artefact", artefact.Name),
		slog.String("type", artefact.Type.String()),
		slog.Int("bytes", len(artefact.Data)),
	)
}
