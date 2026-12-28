package axiom

import "fmt"

// WithAssertValue stores value under key for one assertion. It panics for
// an invalid key. Values are stored without deep copying. The option may
// be reused concurrently if the value itself is safe to share.
func WithAssertValue[T any](key AssertKey[T], value T) AssertOption {
	key.validate()
	return func(a *Assert) {
		a.values = copyWithValue(a.values, key, value)
	}
}

// GetAssertValue returns the value and whether key is present. A stored nil
// interface returns the zero value with true. An invalid key panics.
func GetAssertValue[T any](assertion Assert, key AssertKey[T]) (T, bool) {
	key.validate()
	return lookupValue[T](assertion.values, key)
}

// MustAssertValue returns the value under key or panics if it is absent or the
// key is invalid. A stored nil value counts as present.
func MustAssertValue[T any](assertion Assert, key AssertKey[T]) T {
	value, ok := GetAssertValue(assertion, key)
	if !ok {
		panic(fmt.Sprintf("assert: missing value for key %q", key.name))
	}
	return value
}
