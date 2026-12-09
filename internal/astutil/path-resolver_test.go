package astutil_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"dev.gaijin.team/go/exhaustruct/v5/internal/astutil"
)

func Test_ModuleResolver_Resolve(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "model"), 0o750))
	require.NoError(t, os.MkdirAll(filepath.Join(root, "empty"), 0o750))
	require.NoError(t, os.WriteFile(
		filepath.Join(root, "model", "model.go"),
		[]byte("package model\n"),
		0o600,
	))

	nested := filepath.Join(root, "sub")
	require.NoError(t, os.MkdirAll(nested, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(nested, "go.mod"), []byte("module example.com/stale\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(nested, "types.go"), []byte("package sub\n"), 0o600))

	// A directory named go.mod is not a module boundary: the go command treats
	// the package as part of this module.
	notAModule := filepath.Join(root, "notamodule")
	require.NoError(t, os.MkdirAll(filepath.Join(notAModule, "go.mod"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(notAModule, "types.go"), []byte("package notamodule\n"), 0o600))

	deep := filepath.Join(root, "a", "b")
	require.NoError(t, os.MkdirAll(filepath.Join(deep, "c"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(deep, "go.mod"), []byte("module example.com/deep\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(deep, "c", "f.go"), []byte("package c\n"), 0o600))

	resolver := astutil.NewModuleResolverAt(root, "example.com/repro")

	tests := []struct {
		name         string
		giveFilename string
		wantPath     string
		wantOK       bool
	}{
		{
			name:         "main module file",
			giveFilename: "example.com/repro/model/model.go",
			wantPath:     filepath.Join(root, "model", "model.go"),
			wantOK:       true,
		},
		{
			name:         "prefix is not an element boundary",
			giveFilename: "example.com/reprofoo/model/model.go",
			wantPath:     "",
			wantOK:       false,
		},
		{
			name:         "module path alone",
			giveFilename: "example.com/repro",
			wantPath:     "",
			wantOK:       false,
		},
		{
			name:         "absolute filename",
			giveFilename: filepath.Join(root, "model", "model.go"),
			wantPath:     "",
			wantOK:       false,
		},
		{
			name:         "parent traversal",
			giveFilename: "example.com/repro/../secret.go",
			wantPath:     "",
			wantOK:       false,
		},
		{
			name:         "inner parent traversal",
			giveFilename: "example.com/repro/model/../../secret.go",
			wantPath:     "",
			wantOK:       false,
		},
		{
			name:         "goroot placeholder",
			giveFilename: "$GOROOT/src/strings/builder.go",
			wantPath:     "",
			wantOK:       false,
		},
		{
			name:         "missing file",
			giveFilename: "example.com/repro/model/missing.go",
			wantPath:     "",
			wantOK:       false,
		},
		{
			name:         "directory",
			giveFilename: "example.com/repro/empty",
			wantPath:     "",
			wantOK:       false,
		},
		{
			name:         "nested module under the module path",
			giveFilename: "example.com/repro/sub/types.go",
			wantPath:     "",
			wantOK:       false,
		},
		{
			name:         "nested module deeper than one level",
			giveFilename: "example.com/repro/a/b/c/f.go",
			wantPath:     "",
			wantOK:       false,
		},
		{
			name:         "go.mod directory is not a boundary",
			giveFilename: "example.com/repro/notamodule/types.go",
			wantPath:     filepath.Join(notAModule, "types.go"),
			wantOK:       true,
		},
		{
			name:         "versioned dependency name",
			giveFilename: "example.com/repro@v1.2.3/model/model.go",
			wantPath:     "",
			wantOK:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := resolver.Resolve(tt.giveFilename)
			assert.Equal(t, tt.wantOK, ok)
			assert.Equal(t, tt.wantPath, got)
		})
	}
}

func Test_ModuleResolver_Resolve_EmptyModulePath(t *testing.T) {
	t.Parallel()

	got, ok := astutil.NewModuleResolverAt(t.TempDir(), "").Resolve("model/model.go")
	assert.False(t, ok)
	assert.Empty(t, got)
}

// Test_NewModuleResolver exercises the real upward walk: go test runs with the
// package directory as the working directory, and the recorded name is this
// module's path. A fork that renames the module must update both.
func Test_NewModuleResolver(t *testing.T) {
	t.Parallel()

	resolver := astutil.NewModuleResolver()
	require.NotNil(t, resolver)

	got, ok := resolver.Resolve("dev.gaijin.team/go/exhaustruct/v5/internal/astutil/path-resolver.go")
	require.True(t, ok)
	assert.True(t, strings.HasSuffix(got, filepath.Join("internal", "astutil", "path-resolver.go")))
	assert.FileExists(t, got)
}

func Test_ModuleResolver_Resolve_NilReceiver(t *testing.T) {
	t.Parallel()

	got, ok := (*astutil.ModuleResolver)(nil).Resolve("example.com/repro/model/model.go")
	assert.False(t, ok)
	assert.Empty(t, got)
}

func Test_ModuleResolver_Resolve_NonCleanRoot(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/repro\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "model.go"), []byte("package model\n"), 0o600))

	resolver := astutil.NewModuleResolverAt(root+string(filepath.Separator), "example.com/repro")

	got, ok := resolver.Resolve("example.com/repro/model.go")
	require.True(t, ok)
	assert.Equal(t, filepath.Join(root, "model.go"), got)
}

func Test_ModuleResolver_Resolve_DotRemainder(t *testing.T) {
	t.Parallel()

	resolver := astutil.NewModuleResolverAt(t.TempDir(), "example.com/repro")

	got, ok := resolver.Resolve("example.com/repro/.")
	assert.False(t, ok)
	assert.Empty(t, got)
}
