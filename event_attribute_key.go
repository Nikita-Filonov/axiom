package axiom

// EventAttributeKey identifies a typed value in [EventAttributes]. Keys with the same
// name and type address the same entry. Use a package-qualified name to avoid
// collisions between libraries. Its zero value is invalid.
type EventAttributeKey[T any] struct {
	name string
}

// NewEventAttributeKey creates a typed key and panics if name is empty.
func NewEventAttributeKey[T any](name string) EventAttributeKey[T] {
	if name == "" {
		panic("event attribute: key name must not be empty")
	}
	return EventAttributeKey[T]{name: name}
}

// Name returns the key's name.
func (k EventAttributeKey[T]) Name() string { return k.name }

// Value returns an option that stores value under this key.
func (k EventAttributeKey[T]) Value(value T) EventAttributeOption {
	return WithEventAttributeValue(k, value)
}

// Get returns the key's value or panics if it is absent or the key is invalid.
func (k EventAttributeKey[T]) Get(attributes EventAttributes) T {
	return MustEventAttributeValue(attributes, k)
}

// TryGet returns the key's value and whether it is present. It panics for an
// invalid key.
func (k EventAttributeKey[T]) TryGet(attributes EventAttributes) (T, bool) {
	return GetEventAttributeValue(attributes, k)
}

func (k EventAttributeKey[T]) validate() {
	if k.name == "" {
		panic("event attribute: key must be created with NewEventAttributeKey")
	}
}
