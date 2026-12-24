package testtracing

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteFile_FailurePreservesDestination(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tree.json")
	require.NoError(t, os.WriteFile(path, []byte("old"), 0600))

	write := func(w io.Writer) error {
		_, err := io.WriteString(w, "partial")
		require.NoError(t, err)
		return io.ErrClosedPipe
	}
	assert.ErrorIs(t, writeFile(path, write), io.ErrClosedPipe)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "old", string(data))

	assert.Error(t, writeFile(filepath.Join(path, "invalid"), write))
	destination := filepath.Join(dir, "destination")
	require.NoError(t, os.Mkdir(destination, 0755))
	assert.Error(t, writeFile(destination, func(io.Writer) error { return nil }))
	files, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, files, 2)
}

func TestWriteTreeFile_UsesRunIDAndNumber(t *testing.T) {
	dir := t.TempDir()
	tree := Tree{RunID: "a/../b", Name: "../../unsafe", Attempt: 3}
	require.NoError(t, writeTreeFile(dir, tree))
	assert.FileExists(t, filepath.Join(dir, "run-a%2F..%2Fb-attempt-3.json"))
}
