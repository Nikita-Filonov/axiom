package axiom_test

import (
	"encoding/json"
	"sync"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArtefactValue_NilOverridePreservesEarlierSnapshot(t *testing.T) {
	key := axiom.NewArtefactKey[any]("example.value")
	var snapshot axiom.Artefact

	artefact := axiom.NewTextArtefact(
		"note", "ready",
		key.Value(42),
		func(a *axiom.Artefact) { snapshot = *a },
		key.Value(nil),
	)

	value, ok := key.TryGet(artefact)
	assert.True(t, ok)
	assert.Nil(t, value)
	assert.Equal(t, 42, key.Get(snapshot))
	assert.Empty(t, snapshot.Type)
	assert.Empty(t, snapshot.Name)
	assert.Equal(t, axiom.ArtefactTypeText, artefact.Type)
	assert.Equal(t, "note", artefact.Name)
}

func TestArtefactValue_StaysOutOfJSON(t *testing.T) {
	callback := axiom.NewArtefactKey[func()]("example.callback")
	artefact := axiom.NewTextArtefact("note", "ready", callback.Value(func() {}))

	data, err := json.Marshal(artefact)
	require.NoError(t, err)
	assert.JSONEq(t, `{"Name":"note","Type":"text","Data":"cmVhZHk="}`, string(data))
	assert.NotNil(t, callback.Get(artefact))
}

func TestArtefactValue_ConcurrentCopiesAndOptionReuse(t *testing.T) {
	id := axiom.NewArtefactKey[int]("example.id")
	source := axiom.NewArtefactKey[string]("example.source")
	shared := source.Value("client")
	original := axiom.NewTextArtefact("note", "ready", shared)

	var workers sync.WaitGroup
	for i := range 16 {
		workers.Go(func() {
			setID := id.Value(i)
			copied := original
			setID(&copied)
			fresh := axiom.NewTextArtefact("note", "ready", shared, setID)

			for _, artefact := range []axiom.Artefact{copied, fresh} {
				assert.Equal(t, i, id.Get(artefact))
				assert.Equal(t, "client", source.Get(artefact))
			}
		})
	}
	workers.Wait()

	_, ok := id.TryGet(original)
	assert.False(t, ok)
}
