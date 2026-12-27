package testlogger_test

import (
	"io"
	"os"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testlogger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	file, err := os.CreateTemp(t.TempDir(), "stdout")
	require.NoError(t, err)
	defer func() { assert.NoError(t, file.Close()) }()

	previous := os.Stdout
	os.Stdout = file
	defer func() { os.Stdout = previous }()

	fn()

	_, err = file.Seek(0, io.SeekStart)
	require.NoError(t, err)
	output, err := io.ReadAll(file)
	require.NoError(t, err)
	return string(output)
}

func TestPlugin_DefaultLogger(t *testing.T) {
	text := captureStdout(t, func() {
		cfg := &axiom.Config{}
		testlogger.Plugin()(cfg)

		cfg.Log(axiom.NewDebugLog("hello world"))
		cfg.Log(axiom.NewFatalLog(""))
	})

	assert.Contains(t, text, `level=DEBUG msg="hello world"`)
	assert.Contains(t, text, `level=ERROR msg=""`)
}
