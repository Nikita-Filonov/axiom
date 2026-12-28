package axiom

import "fmt"

// WithLogValue stores value under key for one message. It panics for an
// invalid key. Values are stored without deep copying. The option may be
// reused concurrently if the value itself is safe to share.
func WithLogValue[T any](key LogKey[T], value T) LogOption {
	key.validate()
	return func(l *Log) {
		l.values = copyWithValue(l.values, key, value)
	}
}

// GetLogValue returns the value and whether key is present. A stored nil
// interface returns the zero value with true. An invalid key panics.
func GetLogValue[T any](entry Log, key LogKey[T]) (T, bool) {
	key.validate()
	return lookupValue[T](entry.values, key)
}

// MustLogValue returns the value under key or panics if it is absent or the
// key is invalid. A stored nil value counts as present.
func MustLogValue[T any](entry Log, key LogKey[T]) T {
	value, ok := GetLogValue(entry, key)
	if !ok {
		panic(fmt.Sprintf("log: missing value for key %q", key.name))
	}
	return value
}
