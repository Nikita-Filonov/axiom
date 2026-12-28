package axiom

import "maps"

// An option can be applied to a copy of a log, assertion or artefact.
// Copy the map before writing so earlier copies keep their values.
func copyWithValue(values map[any]any, key, value any) map[any]any {
	updated := make(map[any]any, len(values)+1)
	maps.Copy(updated, values)
	updated[key] = value
	return updated
}

// A stored nil interface is present even though it has no dynamic type.
func lookupValue[T any](values map[any]any, key any) (T, bool) {
	value, ok := values[key]
	if !ok || value == nil {
		var zero T
		return zero, ok
	}
	return value.(T), true
}
