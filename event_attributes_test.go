package axiom_test

import (
	"encoding/json"
	"sync"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEventAttributes_MergeGroups(t *testing.T) {
	method := axiom.NewEventAttributeKey[string]("http.method")
	status := axiom.NewEventAttributeKey[int]("http.status_code")
	size := axiom.NewEventAttributeKey[int]("http.size")

	event := axiom.NewEvent(
		"http.response",
		axiom.WithEventAttributes(method.Value("POST"), status.Value(200)),
		axiom.WithEventName("create user"),
		axiom.WithEventAttributes(status.Value(201), size.Value(42)),
	)

	assert.Equal(t, "create user", event.Name)
	assert.Equal(t, "POST", method.Get(event.Attributes))
	assert.Equal(t, 201, status.Get(event.Attributes))
	assert.Equal(t, 42, size.Get(event.Attributes))
}

func TestEventAttributes_GroupCopiesOptions(t *testing.T) {
	code := axiom.NewEventAttributeKey[int]("http.status_code")
	options := []axiom.EventAttributeOption{code.Value(201)}
	defaults := axiom.WithEventAttributes(options...)

	first := axiom.NewEvent("http.response", defaults)
	options[0] = code.Value(503)
	second := axiom.NewEvent("http.response", defaults)

	assert.Equal(t, 201, code.Get(first.Attributes))
	assert.Equal(t, 201, code.Get(second.Attributes))
}

func TestEventAttributes_EmptyGroup(t *testing.T) {
	empty := axiom.WithEventAttributes()
	assert.Zero(t, axiom.NewEvent("example", empty).Attributes)

	key := axiom.NewEventAttributeKey[int]("example.id")
	event := axiom.NewEvent("example", axiom.WithEventAttributes(key.Value(42)), empty)
	assert.Equal(t, 42, key.Get(event.Attributes))
}

func TestEventAttributes_NilOptionLeavesEventUnchanged(t *testing.T) {
	key := axiom.NewEventAttributeKey[int]("example.id")
	event := axiom.NewEvent("example", axiom.WithEventAttributes(key.Value(1)))
	update := axiom.WithEventAttributes(key.Value(2), nil)

	assert.Panics(t, func() { update(&event) })
	assert.Equal(t, 1, key.Get(event.Attributes))
}

func TestEventAttributes_PreserveValues(t *testing.T) {
	t.Run("zero", func(t *testing.T) { checkEventAttributeValue(t, 0) })
	t.Run("false", func(t *testing.T) { checkEventAttributeValue(t, false) })
	t.Run("nil interface", func(t *testing.T) { checkEventAttributeValue[any](t, nil) })
	t.Run("nil pointer", func(t *testing.T) { checkEventAttributeValue(t, (*int)(nil)) })
	t.Run("typed nil in interface", func(t *testing.T) { checkEventAttributeValue[any](t, (*int)(nil)) })
	t.Run("slice", func(t *testing.T) { checkEventAttributeValue(t, []string{"first", "second"}) })
	t.Run("map", func(t *testing.T) { checkEventAttributeValue(t, map[string]int{"count": 3}) })
}

func checkEventAttributeValue[T any](t *testing.T, value T) {
	t.Helper()
	key := axiom.NewEventAttributeKey[T]("example.value")
	event := axiom.NewEvent("example", axiom.WithEventAttributes(key.Value(value)))

	got, ok := axiom.GetEventAttributeValue(event.Attributes, key)
	require.True(t, ok)
	assert.Equal(t, value, got)
	assert.Equal(t, value, key.Get(event.Attributes))
}

func TestEventAttributes_NilOverrideKeepsTheKey(t *testing.T) {
	value := axiom.NewEventAttributeKey[any]("response")
	text := axiom.NewEventAttributeKey[string]("response")
	original := axiom.NewEvent(
		"http.response",
		axiom.WithEventAttributes(value.Value(201), text.Value("Created")),
	)

	updated := original
	clearValue := axiom.WithEventAttributes(value.Value(nil))
	clearValue(&updated)

	got, ok := value.TryGet(updated.Attributes)
	assert.True(t, ok)
	assert.Nil(t, got)
	assert.Equal(t, "Created", text.Get(updated.Attributes))
	assert.Equal(t, 201, value.Get(original.Attributes))
}

func TestEventAttributes_SinksReceiveIndependentCopies(t *testing.T) {
	code := axiom.NewEventAttributeKey[int]("http.status_code")
	event := axiom.NewEvent("http.response", axiom.WithEventAttributes(code.Value(201)))
	override := axiom.WithEventAttributes(code.Value(202))
	cfg := &axiom.Config{Attempt: axiom.Attempt{RunID: "run", Number: 2}}

	var first, second axiom.Event
	cfg.Runtime.EmitEventSink(func(e axiom.Event) {
		override(&e)
		first = e
	})
	cfg.Runtime.EmitEventSink(func(e axiom.Event) { second = e })

	cfg.Event(event)

	assert.Equal(t, 202, code.Get(first.Attributes))
	assert.Equal(t, 201, code.Get(second.Attributes))
	assert.Equal(t, 201, code.Get(event.Attributes))
	assert.Equal(t, axiom.EventContext{RunID: "run", Attempt: 2}, second.Context)
	assert.Zero(t, event.Context)
}

func TestEventAttributes_GroupsPreserveEarlierSnapshots(t *testing.T) {
	code := axiom.NewEventAttributeKey[int]("http.status_code")
	var snapshot axiom.EventAttributes

	event := axiom.NewEvent(
		"http.response",
		axiom.WithEventAttributes(code.Value(201)),
		func(e *axiom.Event) { snapshot = e.Attributes },
		axiom.WithEventAttributes(code.Value(202)),
	)

	assert.Equal(t, 201, code.Get(snapshot))
	assert.Equal(t, 202, code.Get(event.Attributes))
}

func TestEventAttributes_StayOutOfJSON(t *testing.T) {
	callback := axiom.NewEventAttributeKey[func()]("example.callback")
	event := axiom.NewEvent(
		"example",
		axiom.WithEventTime("2026-06-21T10:00:00Z"),
		axiom.WithEventAttributes(callback.Value(func() {})),
	)

	data, err := json.Marshal(event)
	require.NoError(t, err)
	assert.JSONEq(t, `{"type":"example","time":"2026-06-21T10:00:00Z"}`, string(data))
	assert.NotNil(t, callback.Get(event.Attributes))
}

func TestEventAttributes_ConcurrentCopiesAndOptionReuse(t *testing.T) {
	id := axiom.NewEventAttributeKey[int]("example.id")
	source := axiom.NewEventAttributeKey[string]("example.source")
	shared := axiom.WithEventAttributes(source.Value("client"))
	original := axiom.NewEvent("example", shared)

	var workers sync.WaitGroup
	for i := range 16 {
		workers.Go(func() {
			setID := axiom.WithEventAttributes(id.Value(i))
			copied := original
			setID(&copied)
			fresh := axiom.NewEvent("example", shared, setID)

			for _, event := range []axiom.Event{copied, fresh} {
				assert.Equal(t, i, id.Get(event.Attributes))
				assert.Equal(t, "client", source.Get(event.Attributes))
			}
		})
	}
	workers.Wait()

	_, ok := id.TryGet(original.Attributes)
	assert.False(t, ok)
}
