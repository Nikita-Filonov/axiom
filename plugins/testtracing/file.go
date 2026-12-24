package testtracing

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
)

func writeTreeFile(dir string, tree Tree) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	name := fmt.Sprintf("run-%s-attempt-%d.json", url.PathEscape(tree.RunID), tree.Attempt)
	return writeFile(filepath.Join(dir, name), func(w io.Writer) error {
		return writeJSON(w, tree)
	})
}

// Stage the JSON next to its destination so readers only see complete trees.
func writeFile(path string, write func(io.Writer) error) (err error) {
	file, err := os.CreateTemp(filepath.Dir(path), ".testtracing-*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if cleanupErr := os.Remove(file.Name()); cleanupErr != nil && !errors.Is(cleanupErr, os.ErrNotExist) {
			err = errors.Join(err, cleanupErr)
		}
	}()

	if err := errors.Join(write(file), file.Close()); err != nil {
		return err
	}

	return os.Rename(file.Name(), path)
}
