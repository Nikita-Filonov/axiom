package axiom

import "fmt"

// WithArtefactValue stores value under key for one artefact. It panics for
// an invalid key. Values are stored without deep copying. The option may
// be reused concurrently if the value itself is safe to share.
func WithArtefactValue[T any](key ArtefactKey[T], value T) ArtefactOption {
	key.validate()
	return func(a *Artefact) {
		a.values = copyWithValue(a.values, key, value)
	}
}

// GetArtefactValue returns the value and whether key is present. A stored nil
// interface returns the zero value with true. An invalid key panics.
func GetArtefactValue[T any](artefact Artefact, key ArtefactKey[T]) (T, bool) {
	key.validate()
	return lookupValue[T](artefact.values, key)
}

// MustArtefactValue returns the value under key or panics if it is absent or the
// key is invalid. A stored nil value counts as present.
func MustArtefactValue[T any](artefact Artefact, key ArtefactKey[T]) T {
	value, ok := GetArtefactValue(artefact, key)
	if !ok {
		panic(fmt.Sprintf("artefact: missing value for key %q", key.name))
	}
	return value
}
