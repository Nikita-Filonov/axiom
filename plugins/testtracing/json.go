package testtracing

import (
	"encoding/json"
	"errors"
	"io"
)

// WriteJSON writes a JSON array of the current trees in first-event order.
// The caller owns w and must synchronize shared writers.
func (t *Trace) WriteJSON(w io.Writer) error {
	if w == nil {
		return errors.New("testtracing: nil writer")
	}
	return writeJSON(w, t.Trees())
}

func writeJSON(w io.Writer, value any) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}
