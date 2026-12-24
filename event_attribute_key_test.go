package axiom_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
)

func TestEventAttributeKey_UsesNameAndType(t *testing.T) {
	code := axiom.NewEventAttributeKey[int]("http.status")
	same := axiom.NewEventAttributeKey[int]("http.status")
	text := axiom.NewEventAttributeKey[string]("http.status")

	event := axiom.NewEvent(
		"http.response",
		axiom.WithEventAttributes(
			code.Value(200),
			axiom.WithEventAttributeValue(same, 201),
			text.Value("Created"),
		),
	)

	assert.Equal(t, "http.status", code.Name())
	assert.Equal(t, 201, code.Get(event.Attributes))
	assert.Equal(t, 201, axiom.MustEventAttributeValue(event.Attributes, same))
	assert.Equal(t, "Created", text.Get(event.Attributes))
}

func TestEventAttributeKey_MissingValue(t *testing.T) {
	code := axiom.NewEventAttributeKey[int]("http.status")
	other := axiom.NewEventAttributeKey[int]("http.size")
	text := axiom.NewEventAttributeKey[string]("http.status")
	event := axiom.NewEvent(
		"http.response",
		axiom.WithEventAttributes(other.Value(42), text.Value("Created")),
	)

	for _, attributes := range []axiom.EventAttributes{{}, event.Attributes} {
		value, ok := code.TryGet(attributes)
		assert.False(t, ok)
		assert.Zero(t, value)
		assert.PanicsWithValue(t, `event attribute: missing value for key "http.status"`, func() {
			code.Get(attributes)
		})
	}
}

func TestEventAttributeKey_InvalidKey(t *testing.T) {
	assert.PanicsWithValue(t, "event attribute: key name must not be empty", func() {
		axiom.NewEventAttributeKey[int]("")
	})

	var key axiom.EventAttributeKey[int]
	const message = "event attribute: key must be created with NewEventAttributeKey"
	assert.PanicsWithValue(t, message, func() { key.Value(201) })
	assert.PanicsWithValue(t, message, func() { key.TryGet(axiom.EventAttributes{}) })
	assert.PanicsWithValue(t, message, func() { key.Get(axiom.EventAttributes{}) })
}

func ExampleEventAttributeKey() {
	statusCode := axiom.NewEventAttributeKey[int]("http.status_code")
	cfg := &axiom.Config{}
	cfg.Runtime.EmitEventSink(func(e axiom.Event) {
		if code, ok := statusCode.TryGet(e.Attributes); ok {
			fmt.Println(e.Name, code)
		}
	})

	cfg.Event(
		axiom.NewEvent(
			"http.response",
			axiom.WithEventName("POST /users"),
			axiom.WithEventAttributes(statusCode.Value(201)),
		),
	)
	// Output: POST /users 201
}
