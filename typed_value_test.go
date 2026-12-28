package axiom_test

import (
	"encoding/json"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTypedValues_PreserveValues(t *testing.T) {
	t.Run("zero", func(t *testing.T) { checkTypedValue(t, 0) })
	t.Run("false", func(t *testing.T) { checkTypedValue(t, false) })
	t.Run("empty string", func(t *testing.T) { checkTypedValue(t, "") })
	t.Run("nil interface", func(t *testing.T) { checkTypedValue[any](t, nil) })
	t.Run("nil pointer", func(t *testing.T) { checkTypedValue(t, (*int)(nil)) })
	t.Run("typed nil in interface", func(t *testing.T) { checkTypedValue[any](t, (*int)(nil)) })
	t.Run("nil error", func(t *testing.T) { checkTypedValue[error](t, nil) })
	t.Run("typed nil in error", func(t *testing.T) { checkTypedValue[error](t, (*json.SyntaxError)(nil)) })
	t.Run("nil slice", func(t *testing.T) { checkTypedValue(t, []byte(nil)) })
	t.Run("empty slice", func(t *testing.T) { checkTypedValue(t, []byte{}) })
	t.Run("slice", func(t *testing.T) { checkTypedValue(t, []string{"first", "second"}) })
	t.Run("map", func(t *testing.T) { checkTypedValue(t, map[string]int{"count": 3}) })
	t.Run("map in interface", func(t *testing.T) { checkTypedValue[any](t, map[string]int{"count": 3}) })
	t.Run("struct with slice", func(t *testing.T) {
		checkTypedValue(t, struct{ Items []int }{Items: []int{1, 2}})
	})
}

func checkTypedValue[T any](t *testing.T, value T) {
	t.Helper()

	t.Run("Log", func(t *testing.T) {
		key := axiom.NewLogKey[T]("example.value")
		entry := axiom.NewLog(key.Value(value))
		got, ok := axiom.GetLogValue(entry, key)
		require.True(t, ok)
		assert.Equal(t, value, got)
		assert.Equal(t, value, key.Get(entry))
	})

	t.Run("Assert", func(t *testing.T) {
		key := axiom.NewAssertKey[T]("example.value")
		assertion := axiom.NewAssert(key.Value(value))
		got, ok := axiom.GetAssertValue(assertion, key)
		require.True(t, ok)
		assert.Equal(t, value, got)
		assert.Equal(t, value, key.Get(assertion))
	})

	t.Run("Artefact", func(t *testing.T) {
		key := axiom.NewArtefactKey[T]("example.value")
		artefact := axiom.NewArtefact(key.Value(value))
		got, ok := axiom.GetArtefactValue(artefact, key)
		require.True(t, ok)
		assert.Equal(t, value, got)
		assert.Equal(t, value, key.Get(artefact))
	})

	t.Run("EventAttributes", func(t *testing.T) {
		key := axiom.NewEventAttributeKey[T]("example.value")
		event := axiom.NewEvent("example", axiom.WithEventAttributes(key.Value(value)))
		got, ok := axiom.GetEventAttributeValue(event.Attributes, key)
		require.True(t, ok)
		assert.Equal(t, value, got)
		assert.Equal(t, value, key.Get(event.Attributes))
	})

	t.Run("Local", func(t *testing.T) {
		key := axiom.NewLocalKey[T]("example.value")
		cfg := &axiom.Config{}
		axiom.SetLocal(cfg, key, value)
		got, ok := axiom.GetLocal(cfg, key)
		require.True(t, ok)
		assert.Equal(t, value, got)
		assert.Equal(t, value, axiom.MustLocal(cfg, key))
	})

	t.Run("Operation", func(t *testing.T) {
		key := axiom.NewOperationKey[T]("example.value")
		var observed int
		cfg := operationConfig(func(o axiom.Operation, next func()) {
			observed++
			got, ok := axiom.GetOperationValue(o, key)
			assert.True(t, ok)
			assert.Equal(t, value, got)
			assert.Equal(t, value, axiom.MustOperationValue(o, key))
			next()
		})
		for _, run := range []func(string, func(), ...axiom.OperationOption){cfg.Step, cfg.Setup, cfg.Teardown} {
			run("operation", func() {}, key.Value(value))
		}
		assert.Equal(t, 3, observed)
	})
}
