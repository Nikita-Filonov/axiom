package testlogger

import (
	"log/slog"

	"github.com/Nikita-Filonov/axiom"
)

type handler struct {
	cfg    *axiom.Config
	logger *slog.Logger
}

func newHandler(cfg *axiom.Config, logger *slog.Logger) *handler {
	return &handler{cfg: cfg, logger: logger}
}

func (h *handler) handleLog(entry axiom.Log) {
	h.logger.Log(h.cfg.Context.Raw, MapLevel(entry.Level), entry.Text)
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
		h.logger.InfoContext(h.cfg.Context.Raw, operation.Name(), "operation", kind)
		next()
	}
}

func (h *handler) handleArtefact(artefact axiom.Artefact) {
	ctx := h.cfg.Context.Raw
	if !h.logger.Enabled(ctx, slog.LevelDebug) {
		return
	}

	var message string
	if artefact.Type == axiom.ArtefactTypeText || artefact.Type == axiom.ArtefactTypeJSON {
		message = string(artefact.Data)
	}

	h.logger.LogAttrs(ctx, slog.LevelDebug, message,
		slog.String("artefact", artefact.Name),
		slog.String("type", artefact.Type.String()),
		slog.Int("bytes", len(artefact.Data)),
	)
}
