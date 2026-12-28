package axiom

// AssertKey identifies a typed value on an [Assert]. Keys with the same
// name and type address the same entry. Use a package-qualified name to
// avoid collisions between libraries. Its zero value is invalid.
type AssertKey[T any] struct {
	name string
}

// NewAssertKey creates a typed key and panics if name is empty.
func NewAssertKey[T any](name string) AssertKey[T] {
	if name == "" {
		panic("assert: key name must not be empty")
	}
	return AssertKey[T]{name: name}
}

// Name returns the key's name.
func (k AssertKey[T]) Name() string { return k.name }

// Value returns an option that stores value under this key. It panics for an
// invalid key.
func (k AssertKey[T]) Value(value T) AssertOption {
	return WithAssertValue(k, value)
}

// Get returns the key's value or panics if it is absent or the key is invalid.
func (k AssertKey[T]) Get(assertion Assert) T {
	return MustAssertValue(assertion, k)
}

// TryGet returns the key's value and whether it is present. It panics for an
// invalid key.
func (k AssertKey[T]) TryGet(assertion Assert) (T, bool) {
	return GetAssertValue(assertion, k)
}

func (k AssertKey[T]) validate() {
	if k.name == "" {
		panic("assert: key must be created with NewAssertKey")
	}
}
