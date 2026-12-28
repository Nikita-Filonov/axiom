package axiom

import (
	"encoding/json"
	"slices"
)

// ArtefactType identifies the format of an Artefact's data.
type ArtefactType string

// ArtefactType values describe the format sent to artefact sinks.
const (
	ArtefactTypeText  ArtefactType = "text"
	ArtefactTypeJSON  ArtefactType = "json"
	ArtefactTypeBytes ArtefactType = "bytes"
)

// String returns the artefact format name.
func (t ArtefactType) String() string {
	return string(t)
}

// Artefact carries named output bytes to runtime artefact sinks. Axiom leaves
// storage and reporting to the configured sinks.
//
// Artefact sinks can read typed values with [ArtefactKey]. Setting a key on a
// copy leaves the original unchanged. JSON and the automatic [EventTypeArtefact]
// event omit these values.
type Artefact struct {
	Name string
	Type ArtefactType
	Data []byte

	values map[any]any
}

// ArtefactOption configures an [Artefact]. Options run in order. The last
// setting for each field or key wins. Specialized constructors set their name,
// type and data last. A nil option panics when applied.
type ArtefactOption func(*Artefact)

// NewArtefact applies options to an empty [Artefact] in the order supplied.
func NewArtefact(options ...ArtefactOption) Artefact {
	a := Artefact{}
	for _, option := range options {
		option(&a)
	}

	return a
}

// WithArtefactName sets the name shown to artefact sinks.
func WithArtefactName(name string) ArtefactOption {
	return func(a *Artefact) { a.Name = name }
}

// WithArtefactType identifies the format of the artefact data.
func WithArtefactType(t ArtefactType) ArtefactOption {
	return func(a *Artefact) { a.Type = t }
}

// WithArtefactData assigns data without copying its bytes.
func WithArtefactData(data []byte) ArtefactOption {
	return func(a *Artefact) { a.Data = data }
}

// NewJSONArtefact marshals v as indented JSON. On failure it returns the zero
// [Artefact] and the error without applying options. On success it applies
// options, then sets the name, [ArtefactTypeJSON] and encoded data.
func NewJSONArtefact(name string, v any, options ...ArtefactOption) (Artefact, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return Artefact{}, err
	}

	required := []ArtefactOption{
		WithArtefactName(name),
		WithArtefactType(ArtefactTypeJSON),
		WithArtefactData(data),
	}

	return NewArtefact(slices.Concat(options, required)...), nil
}

// NewTextArtefact applies options, then sets the name, [ArtefactTypeText]
// and the bytes of text.
func NewTextArtefact(name, text string, options ...ArtefactOption) Artefact {
	required := []ArtefactOption{
		WithArtefactName(name),
		WithArtefactType(ArtefactTypeText),
		WithArtefactData([]byte(text)),
	}

	return NewArtefact(slices.Concat(options, required)...)
}

// NewBytesArtefact applies options, then sets the name, [ArtefactTypeBytes]
// and data. It retains the supplied slice without copying it.
func NewBytesArtefact(name string, data []byte, options ...ArtefactOption) Artefact {
	required := []ArtefactOption{
		WithArtefactName(name),
		WithArtefactType(ArtefactTypeBytes),
		WithArtefactData(data),
	}

	return NewArtefact(slices.Concat(options, required)...)
}
