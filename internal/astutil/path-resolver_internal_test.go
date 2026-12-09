package astutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_discoverModule(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.WriteFile(
		filepath.Join(root, "go.mod"),
		[]byte("// a comment before the directive\nmodule example.com/repro\n\ngo 1.26\n"),
		0o600,
	))

	nested := filepath.Join(root, "internal", "sandbox")
	require.NoError(t, os.MkdirAll(nested, 0o750))

	gotRoot, gotPath, ok := discoverModule(nested)
	require.True(t, ok)
	assert.Equal(t, root, gotRoot)
	assert.Equal(t, "example.com/repro", gotPath)
}

func Test_discoverModule_NoModule(t *testing.T) {
	t.Parallel()

	_, _, ok := discoverModule(t.TempDir())
	assert.False(t, ok)
}

func Test_discoverModule_NoModuleDirective(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("go 1.26\n"), 0o600))

	_, _, ok := discoverModule(root)
	assert.False(t, ok)
}

func Test_discoverModule_UnreadableGoMod(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.WriteFile(
		filepath.Join(root, "go.mod"),
		[]byte("module example.com/outer\n\ngo 1.26\n"),
		0o600,
	))

	inner := filepath.Join(root, "inner")
	require.NoError(t, os.MkdirAll(filepath.Join(inner, "go.mod"), 0o750))

	_, _, ok := discoverModule(inner)
	assert.False(t, ok)
}

func Test_discoverModule_RelativeStart(t *testing.T) {
	t.Parallel()

	_, _, ok := discoverModule(".")
	assert.False(t, ok)
}
