package testtracing

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_DefaultsAndOverrides(t *testing.T) {
	defaults := newConfig()
	assert.Nil(t, defaults.Trace)
	assert.NotNil(t, defaults.ErrorHandler)
	assert.Empty(t, defaults.OutputDir)
	assert.Nil(t, defaults.PrettyPrint)
	assert.False(t, defaults.FailureOnly)

	trace := NewTrace()
	var buf bytes.Buffer
	options := []ConfigOption{
		WithTrace(NewTrace()),
		WithTrace(trace),
		WithPrettyPrint(&buf),
		WithOutputDir("trees"),
		WithFailureOnly(),
	}
	cfg := newConfig(options...)
	assert.Same(t, trace, cfg.Trace)
	assert.Same(t, &buf, cfg.PrettyPrint)
	dir, err := filepath.Abs("trees")
	require.NoError(t, err)
	assert.Equal(t, dir, cfg.OutputDir)
	assert.True(t, cfg.FailureOnly)
}

func TestConfig_InvalidOptions(t *testing.T) {
	assert.PanicsWithValue(t, "testtracing: nil option", func() { Plugin(nil) })
	assert.PanicsWithValue(t, "testtracing: nil error handler", func() { Plugin(WithErrorHandler(nil)) })
	assert.PanicsWithValue(t, "testtracing: nil writer", func() { WithPrettyPrint(nil) })
	for _, dir := range []string{"", " \t"} {
		assert.PanicsWithValue(t, "testtracing: empty output directory", func() { WithOutputDir(dir) })
	}
}

func TestConfig_UnresolvableOutputDir(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a removable or inaccessible working directory")
	}
	dir := t.TempDir()
	t.Chdir(dir)
	if runtime.GOOS == "linux" {
		// Linux getcwd can resolve a directory even without search permission.
		require.NoError(t, os.Remove(dir))
	} else {
		if os.Geteuid() == 0 {
			t.Skip("root bypasses directory permissions")
		}
		require.NoError(t, os.Chmod(dir, 0))
		t.Cleanup(func() { require.NoError(t, os.Chmod(dir, 0700)) })
	}

	_, err := os.Getwd()
	require.Error(t, err)
	assert.PanicsWithValue(t, "testtracing: resolve output directory: "+err.Error(), func() {
		Plugin(WithOutputDir("trees"))
	})
}
