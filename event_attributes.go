package axiom

import (
	"fmt"
	"maps"
)

// EventAttributes holds typed values for one [Event]. Its zero value is empty.
// Entries are immutable. Values are stored without deep copying, so callers
// must synchronize access to mutable payloads.
type EventAttributes struct {
	values map[any]any
}

type eventAttributesBuilder struct {
	values map[any]any
}

// EventAttributeOption supplies a typed value to [WithEventAttributes].
// Create options with [EventAttributeKey.Value] or [WithEventAttributeValue].
type EventAttributeOption func(*eventAttributesBuilder)

func (a EventAttributes) with(options ...EventAttributeOption) EventAttributes {
	if len(options) == 0 {
		return a
	}

	b := eventAttributesBuilder{values: make(map[any]any, len(a.values)+len(options))}
	maps.Copy(b.values, a.values)

	for _, option := range options {
		option(&b)
	}

	a.values = b.values
	return a
}

// WithEventAttributeValue stores value under key. It panics for an invalid key.
// The option may be reused concurrently if the value itself is safe to share.
func WithEventAttributeValue[T any](key EventAttributeKey[T], value T) EventAttributeOption {
	key.validate()
	return func(b *eventAttributesBuilder) { b.values[key] = value }
}

// GetEventAttributeValue returns the value and whether key is present.
// A stored nil interface returns the zero value with true. An invalid key panics.
func GetEventAttributeValue[T any](attributes EventAttributes, key EventAttributeKey[T]) (T, bool) {
	key.validate()
	value, ok := attributes.values[key]
	if !ok || value == nil {
		var zero T
		return zero, ok
	}
	return value.(T), true
}

// MustEventAttributeValue returns the value under key or panics if it is absent
// or the key is invalid. A stored nil value counts as present.
func MustEventAttributeValue[T any](attributes EventAttributes, key EventAttributeKey[T]) T {
	value, ok := GetEventAttributeValue(attributes, key)
	if !ok {
		panic(fmt.Sprintf("event attribute: missing value for key %q", key.name))
	}
	return value
}
