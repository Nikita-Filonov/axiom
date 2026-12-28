package axiom_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTypedValues_PreserveValues(t *testing.T) {
	t.Run("zero", func(t *testing.T) { checkTypedValue(t, 0) })
	t.Run("false", func(t *testing.T) { checkTypedValue(t, false) })
	t.Run("nil interface", func(t *testing.T) { checkTypedValue[any](t, nil) })
	t.Run("nil pointer", func(t *testing.T) { checkTypedValue(t, (*int)(nil)) })
	t.Run("typed nil in interface", func(t *testing.T) { checkTypedValue[any](t, (*int)(nil)) })
	t.Run("slice", func(t *testing.T) { checkTypedValue(t, []string{"first", "second"}) })
	t.Run("map", func(t *testing.T) { checkTypedValue(t, map[string]int{"count": 3}) })
}

func checkTypedValue[T any](t *testing.T, value T) {
	t.Helper()

	logKey := axiom.NewLogKey[T]("example.value")
	entry := axiom.NewLog(logKey.Value(value))
	got, ok := axiom.GetLogValue(entry, logKey)
	require.True(t, ok)
	assert.Equal(t, value, got)
	assert.Equal(t, value, logKey.Get(entry))

	assertKey := axiom.NewAssertKey[T]("example.value")
	assertion := axiom.NewAssert(assertKey.Value(value))
	got, ok = axiom.GetAssertValue(assertion, assertKey)
	require.True(t, ok)
	assert.Equal(t, value, got)
	assert.Equal(t, value, assertKey.Get(assertion))

	artefactKey := axiom.NewArtefactKey[T]("example.value")
	artefact := axiom.NewArtefact(artefactKey.Value(value))
	got, ok = axiom.GetArtefactValue(artefact, artefactKey)
	require.True(t, ok)
	assert.Equal(t, value, got)
	assert.Equal(t, value, artefactKey.Get(artefact))
}
