package axiom_test

import (
	"encoding/json"
	"sync"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAssertValue_NilOverridePreservesEarlierSnapshot(t *testing.T) {
	key := axiom.NewAssertKey[any]("example.value")
	var snapshot axiom.Assert

	assertion := axiom.NewEqualAssert(
		200, 500, "status",
		key.Value(42),
		func(a *axiom.Assert) { snapshot = *a },
		key.Value(nil),
	)

	value, ok := key.TryGet(assertion)
	assert.True(t, ok)
	assert.Nil(t, value)
	assert.Equal(t, 42, key.Get(snapshot))
	assert.Empty(t, snapshot.Type)
	assert.Empty(t, snapshot.Message)
	assert.Equal(t, axiom.AssertEqual, assertion.Type)
	assert.Equal(t, "status", assertion.Message)
}

func TestAssertValue_StaysOutOfJSON(t *testing.T) {
	callback := axiom.NewAssertKey[func()]("example.callback")
	assertion := axiom.NewTrueAssert(true, "ready", callback.Value(func() {}))

	data, err := json.Marshal(assertion)
	require.NoError(t, err)
	assert.JSONEq(t, `{"Type":"true","Message":"ready","Expected":true,"Actual":true,"Error":null}`, string(data))
	assert.NotNil(t, callback.Get(assertion))
}

func TestAssertValue_ConcurrentCopiesAndOptionReuse(t *testing.T) {
	id := axiom.NewAssertKey[int]("example.id")
	source := axiom.NewAssertKey[string]("example.source")
	shared := source.Value("client")
	original := axiom.NewTrueAssert(true, "ready", shared)

	var workers sync.WaitGroup
	for i := range 16 {
		workers.Go(func() {
			setID := id.Value(i)
			copied := original
			setID(&copied)
			fresh := axiom.NewTrueAssert(true, "ready", shared, setID)

			for _, assertion := range []axiom.Assert{copied, fresh} {
				assert.Equal(t, i, id.Get(assertion))
				assert.Equal(t, "client", source.Get(assertion))
			}
		})
	}
	workers.Wait()

	_, ok := id.TryGet(original)
	assert.False(t, ok)
}
