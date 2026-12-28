package axiom

// LogKey identifies a typed value on a [Log]. Keys with the same name and
// type address the same entry. Use a package-qualified name to avoid
// collisions between libraries. Its zero value is invalid.
type LogKey[T any] struct {
	name string
}

// NewLogKey creates a typed key and panics if name is empty.
func NewLogKey[T any](name string) LogKey[T] {
	if name == "" {
		panic("log: key name must not be empty")
	}
	return LogKey[T]{name: name}
}

// Name returns the key's name.
func (k LogKey[T]) Name() string { return k.name }

// Value returns an option that stores value under this key. It panics for an
// invalid key.
func (k LogKey[T]) Value(value T) LogOption {
	return WithLogValue(k, value)
}

// Get returns the key's value or panics if it is absent or the key is invalid.
func (k LogKey[T]) Get(entry Log) T {
	return MustLogValue(entry, k)
}

// TryGet returns the key's value and whether it is present. It panics for an
// invalid key.
func (k LogKey[T]) TryGet(entry Log) (T, bool) {
	return GetLogValue(entry, k)
}

func (k LogKey[T]) validate() {
	if k.name == "" {
		panic("log: key must be created with NewLogKey")
	}
}
