package axiom_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
)

func TestAssertKey_UsesNameAndType(t *testing.T) {
	id := axiom.NewAssertKey[int]("example.id")
	same := axiom.NewAssertKey[int]("example.id")
	text := axiom.NewAssertKey[string]("example.id")

	assertion := axiom.NewAssert(
		id.Value(1),
		axiom.WithAssertValue(same, 2),
		text.Value("second"),
	)

	assert.Equal(t, "example.id", id.Name())
	assert.Equal(t, 2, id.Get(assertion))
	assert.Equal(t, 2, axiom.MustAssertValue(assertion, same))
	assert.Equal(t, "second", text.Get(assertion))
}

func TestAssertKey_MissingValue(t *testing.T) {
	id := axiom.NewAssertKey[int]("example.id")
	other := axiom.NewAssertKey[int]("example.other")
	text := axiom.NewAssertKey[string]("example.id")
	populated := axiom.NewAssert(other.Value(1), text.Value("first"))

	for _, assertion := range []axiom.Assert{{}, populated} {
		value, ok := id.TryGet(assertion)
		assert.False(t, ok)
		assert.Zero(t, value)
		assert.PanicsWithValue(t, `assert: missing value for key "example.id"`, func() {
			id.Get(assertion)
		})
	}
}

func TestAssertKey_InvalidKey(t *testing.T) {
	assert.PanicsWithValue(t, "assert: key name must not be empty", func() {
		axiom.NewAssertKey[int]("")
	})

	var key axiom.AssertKey[int]
	const message = "assert: key must be created with NewAssertKey"
	assert.PanicsWithValue(t, message, func() { key.Value(1) })
	assert.PanicsWithValue(t, message, func() { key.TryGet(axiom.Assert{}) })
	assert.PanicsWithValue(t, message, func() { key.Get(axiom.Assert{}) })
}

func ExampleAssertKey() {
	severity := axiom.NewAssertKey[string]("example.severity")
	cfg := &axiom.Config{}
	cfg.Runtime.EmitAssertSink(func(a axiom.Assert) {
		if level, ok := severity.TryGet(a); ok {
			fmt.Println(a.Message, level)
		}
	})

	cfg.Assert(axiom.NewEqualAssert(200, 200, "status", severity.Value("critical")))
	// Output: status critical
}
