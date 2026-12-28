package axiom_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
)

func TestArtefactKey_UsesNameAndType(t *testing.T) {
	id := axiom.NewArtefactKey[int]("example.id")
	same := axiom.NewArtefactKey[int]("example.id")
	text := axiom.NewArtefactKey[string]("example.id")

	artefact := axiom.NewArtefact(
		id.Value(1),
		axiom.WithArtefactValue(same, 2),
		text.Value("second"),
	)

	assert.Equal(t, "example.id", id.Name())
	assert.Equal(t, 2, id.Get(artefact))
	assert.Equal(t, 2, axiom.MustArtefactValue(artefact, same))
	assert.Equal(t, "second", text.Get(artefact))
}

func TestArtefactKey_MissingValue(t *testing.T) {
	id := axiom.NewArtefactKey[int]("example.id")
	other := axiom.NewArtefactKey[int]("example.other")
	text := axiom.NewArtefactKey[string]("example.id")
	populated := axiom.NewArtefact(other.Value(1), text.Value("first"))

	for _, artefact := range []axiom.Artefact{{}, populated} {
		value, ok := id.TryGet(artefact)
		assert.False(t, ok)
		assert.Zero(t, value)
		assert.PanicsWithValue(t, `artefact: missing value for key "example.id"`, func() {
			id.Get(artefact)
		})
	}
}

func TestArtefactKey_InvalidKey(t *testing.T) {
	assert.PanicsWithValue(t, "artefact: key name must not be empty", func() {
		axiom.NewArtefactKey[int]("")
	})

	var key axiom.ArtefactKey[int]
	const message = "artefact: key must be created with NewArtefactKey"
	assert.PanicsWithValue(t, message, func() { key.Value(1) })
	assert.PanicsWithValue(t, message, func() { key.TryGet(axiom.Artefact{}) })
	assert.PanicsWithValue(t, message, func() { key.Get(axiom.Artefact{}) })
}

func ExampleArtefactKey() {
	contentType := axiom.NewArtefactKey[string]("example.content_type")
	cfg := &axiom.Config{}
	cfg.Runtime.EmitArtefactSink(func(a axiom.Artefact) {
		if value, ok := contentType.TryGet(a); ok {
			fmt.Println(a.Name, value)
		}
	})

	cfg.Artefact(axiom.NewBytesArtefact("report", []byte("id\n1"), contentType.Value("text/csv")))
	// Output: report text/csv
}
