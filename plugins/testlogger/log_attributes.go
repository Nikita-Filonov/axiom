package testlogger

import (
	"log/slog"
	"slices"

	"github.com/Nikita-Filonov/axiom"
)

var logAttributesKey = axiom.NewLogKey[[]slog.Attr]("github.com/Nikita-Filonov/axiom/plugins/testlogger.attributes")

// WithLogAttributes adds slog attributes to one [axiom.Log]. Repeated calls
// append in order and preserve duplicate keys. An empty call has no effect.
// The option copies the slice, but mutable values inside attributes remain
// shared. Keep them safe for concurrent use when reusing the option.
func WithLogAttributes(attrs ...slog.Attr) axiom.LogOption {
	attrs = slices.Clone(attrs)
	return func(entry *axiom.Log) {
		if len(attrs) == 0 {
			return
		}

		combined := attrs
		if previous, ok := logAttributesKey.TryGet(*entry); ok {
			combined = slices.Concat(previous, attrs)
		}

		setAttributes := logAttributesKey.Value(combined)
		setAttributes(entry)
	}
}

func (h *handler) attributesFor(entry axiom.Log) []slog.Attr {
	attrs, _ := logAttributesKey.TryGet(entry)

	// Appending mapper results must never write into a shared log's slice.
	attrs = slices.Clip(attrs)
	for _, mapper := range h.mappers {
		attrs = append(attrs, mapper(entry)...)
	}

	return attrs
}
