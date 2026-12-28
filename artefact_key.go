package axiom

// ArtefactKey identifies a typed value on an [Artefact]. Keys with the same
// name and type address the same entry. Use a package-qualified name to
// avoid collisions between libraries. Its zero value is invalid.
type ArtefactKey[T any] struct {
	name string
}

// NewArtefactKey creates a typed key and panics if name is empty.
func NewArtefactKey[T any](name string) ArtefactKey[T] {
	if name == "" {
		panic("artefact: key name must not be empty")
	}
	return ArtefactKey[T]{name: name}
}

// Name returns the key's name.
func (k ArtefactKey[T]) Name() string { return k.name }

// Value returns an option that stores value under this key. It panics for an
// invalid key.
func (k ArtefactKey[T]) Value(value T) ArtefactOption {
	return WithArtefactValue(k, value)
}

// Get returns the key's value or panics if it is absent or the key is invalid.
func (k ArtefactKey[T]) Get(artefact Artefact) T {
	return MustArtefactValue(artefact, k)
}

// TryGet returns the key's value and whether it is present. It panics for an
// invalid key.
func (k ArtefactKey[T]) TryGet(artefact Artefact) (T, bool) {
	return GetArtefactValue(artefact, k)
}

func (k ArtefactKey[T]) validate() {
	if k.name == "" {
		panic("artefact: key must be created with NewArtefactKey")
	}
}
