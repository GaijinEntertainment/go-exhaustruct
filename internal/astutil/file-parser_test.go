package astutil_test

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis"

	"dev.gaijin.team/go/exhaustruct/v5/internal/astutil"
)

func TestFileParser_ProcessFilename(t *testing.T) {
	t.Parallel()

	fp := astutil.NewFileParser()
	fset := token.NewFileSet()
	filename := filepath.Join("testdata", "sample.go")

	var (
		callbackInvoked bool
		parsedFile      *ast.File
	)

	fp.OnFileParsed(func(_ *token.FileSet, file *ast.File) []analysis.Diagnostic {
		callbackInvoked = true
		parsedFile = file

		return nil
	})

	diags := fp.ProcessFilename(fset, filename)

	require.Empty(t, diags)
	assert.True(t, callbackInvoked)
	require.NotNil(t, parsedFile)
	assert.Equal(t, "sample", parsedFile.Name.Name)
}

func TestFileParser_ProcessFilename_HasComments(t *testing.T) {
	t.Parallel()

	fp := astutil.NewFileParser()
	fset := token.NewFileSet()
	filename := filepath.Join("testdata", "sample.go")

	var hasDirective bool

	fp.OnFileParsed(func(_ *token.FileSet, file *ast.File) []analysis.Diagnostic {
		for _, cg := range file.Comments {
			for _, c := range cg.List {
				if c.Text == "//exhaustruct:optional" {
					hasDirective = true

					return nil
				}
			}
		}

		return nil
	})

	diags := fp.ProcessFilename(fset, filename)

	require.Empty(t, diags)
	assert.True(t, hasDirective)
}

// A definition file that cannot be opened carries no directives anyone can act
// on, and it belongs to no package in the current run, so the failure has no
// position to be reported at. -trimpath records module-relative paths and
// //line directives name templates and grammars; both reach here through export
// data and open nothing.
func TestFileParser_ProcessFilename_Unreadable(t *testing.T) {
	t.Parallel()

	fp := astutil.NewFileParser()
	fset := token.NewFileSet()

	for _, filename := range []string{
		"nonexistent.go",
		"example.com/module@v1.2.3/trimmed.go",
		"generated.tmpl",
	} {
		assert.Empty(t, fp.ProcessFilename(fset, filename), "filename %q", filename)
	}
}

// Regression test for issue #166: positions of standard library types loaded
// from export data carry the compiler's literal "$GOROOT" placeholder, which
// is not an openable path. Such files must be skipped silently instead of
// producing a positionless read diagnostic.
func TestFileParser_ProcessFilename_GoRoot(t *testing.T) {
	t.Parallel()

	require.NotEmpty(t, build.Default.GOROOT, "the real GOROOT case needs a resolvable GOROOT")

	tests := []struct {
		name         string
		giveFilename string
	}{
		{
			name:         "goroot placeholder",
			giveFilename: "$GOROOT/src/strings/builder.go",
		},
		{
			name:         "real goroot path",
			giveFilename: filepath.Join(build.Default.GOROOT, "src", "strings", "builder.go"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fp := astutil.NewFileParser()
			fset := token.NewFileSet()

			var callbackInvoked bool

			fp.OnFileParsed(func(_ *token.FileSet, _ *ast.File) []analysis.Diagnostic {
				callbackInvoked = true

				return nil
			})

			diags := fp.ProcessFilename(fset, tt.giveFilename)

			assert.Empty(t, diags)
			assert.False(t, callbackInvoked)
		})
	}
}

func TestFileParser_ProcessFilename_SyntaxError(t *testing.T) {
	t.Parallel()

	fp := astutil.NewFileParser()
	fset := token.NewFileSet()
	filename := filepath.Join("testdata", "invalid.go")

	// A file that does not parse yields no directives, and the compiler will
	// report the syntax error itself.
	assert.Empty(t, fp.ProcessFilename(fset, filename))
}

// TestFileParser_ProcessFilename_FailureRemembered covers a filename that
// cannot be read or parsed. Export data names such a file once for every type
// it carries, so the failure is recorded and later lookups answer from the
// record instead of reaching the disk again.
func TestFileParser_ProcessFilename_FailureRemembered(t *testing.T) {
	t.Parallel()

	for _, filename := range []string{
		"nonexistent.go",
		filepath.Join("testdata", "invalid.go"),
	} {
		t.Run(filename, func(t *testing.T) {
			t.Parallel()

			fp := astutil.NewFileParser()
			fset := token.NewFileSet()

			assert.Empty(t, fp.ProcessFilename(fset, filename))

			hits, misses, size := fp.Stats()
			assert.Equal(t, uint64(0), hits)
			assert.Equal(t, uint64(1), misses)
			assert.Equal(t, uint64(1), size, "the failure has to be recorded")

			assert.Empty(t, fp.ProcessFilename(fset, filename))

			hits, misses, size = fp.Stats()
			assert.Equal(t, uint64(1), hits, "the second lookup has to answer from the record")
			assert.Equal(t, uint64(1), misses, "the second lookup must not reach the disk")
			assert.Equal(t, uint64(1), size)
		})
	}
}

func TestFileParser_ProcessFilename_MultipleCallbacks(t *testing.T) {
	t.Parallel()

	fp := astutil.NewFileParser()
	fset := token.NewFileSet()
	filename := filepath.Join("testdata", "sample.go")

	invocations := []string{}

	fp.OnFileParsed(func(_ *token.FileSet, _ *ast.File) []analysis.Diagnostic {
		invocations = append(invocations, "first")

		return nil
	})

	fp.OnFileParsed(func(_ *token.FileSet, _ *ast.File) []analysis.Diagnostic {
		invocations = append(invocations, "second")

		return nil
	})

	diags := fp.ProcessFilename(fset, filename)

	require.Empty(t, diags)
	assert.Equal(t, []string{"first", "second"}, invocations)
}

func TestFileParser_ProcessFilename_CallbackDiagnostics(t *testing.T) {
	t.Parallel()

	fp := astutil.NewFileParser()
	fset := token.NewFileSet()
	filename := filepath.Join("testdata", "sample.go")

	fp.OnFileParsed(func(_ *token.FileSet, _ *ast.File) []analysis.Diagnostic {
		return []analysis.Diagnostic{{Message: "diag1"}}
	})

	fp.OnFileParsed(func(_ *token.FileSet, _ *ast.File) []analysis.Diagnostic {
		return []analysis.Diagnostic{{Message: "diag2"}, {Message: "diag3"}}
	})

	diags := fp.ProcessFilename(fset, filename)

	require.Len(t, diags, 3)
	assert.Equal(t, "diag1", diags[0].Message)
	assert.Equal(t, "diag2", diags[1].Message)
	assert.Equal(t, "diag3", diags[2].Message)
}

func TestFileParser_ProcessFiles(t *testing.T) {
	t.Parallel()

	fp := astutil.NewFileParser()
	fset := token.NewFileSet()
	filename := filepath.Join("testdata", "sample.go")

	file, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	require.NoError(t, err)

	var callbackInvoked bool

	fp.OnFileParsed(func(_ *token.FileSet, f *ast.File) []analysis.Diagnostic {
		callbackInvoked = true

		assert.Equal(t, "sample", f.Name.Name)

		return nil
	})

	diags := fp.ProcessFiles(fset, file)

	require.Empty(t, diags)
	assert.True(t, callbackInvoked)
}

func TestFileParser_WithParseFlags(t *testing.T) {
	t.Parallel()

	// SkipObjectResolution without ParseComments should omit comments.
	fp := astutil.NewFileParser(astutil.WithParseFlags(parser.SkipObjectResolution))
	fset := token.NewFileSet()
	filename := filepath.Join("testdata", "sample.go")

	var hasComments bool

	fp.OnFileParsed(func(_ *token.FileSet, file *ast.File) []analysis.Diagnostic {
		hasComments = len(file.Comments) > 0

		return nil
	})

	diags := fp.ProcessFilename(fset, filename)

	require.Empty(t, diags)
	assert.False(t, hasComments)
}

func TestFileParser_NoCallbacks(t *testing.T) {
	t.Parallel()

	fp := astutil.NewFileParser()
	fset := token.NewFileSet()
	filename := filepath.Join("testdata", "sample.go")

	diags := fp.ProcessFilename(fset, filename)

	assert.Empty(t, diags)
}

func TestFileParser_ProcessFilename_DuplicateSkipped(t *testing.T) {
	t.Parallel()

	fp := astutil.NewFileParser()
	fset := token.NewFileSet()
	filename := filepath.Join("testdata", "sample.go")

	var invocationCount int

	fp.OnFileParsed(func(_ *token.FileSet, _ *ast.File) []analysis.Diagnostic {
		invocationCount++

		return nil
	})

	diags1 := fp.ProcessFilename(fset, filename)
	require.Empty(t, diags1)
	assert.Equal(t, 1, invocationCount)

	diags2 := fp.ProcessFilename(fset, filename)
	assert.Empty(t, diags2)
	assert.Equal(t, 1, invocationCount)
}

func TestFileParser_ProcessFiles_DuplicateSkipped(t *testing.T) {
	t.Parallel()

	fp := astutil.NewFileParser()
	fset := token.NewFileSet()
	filename := filepath.Join("testdata", "sample.go")

	file, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	require.NoError(t, err)

	var invocationCount int

	fp.OnFileParsed(func(_ *token.FileSet, _ *ast.File) []analysis.Diagnostic {
		invocationCount++

		return nil
	})

	diags1 := fp.ProcessFiles(fset, file)
	require.Empty(t, diags1)
	assert.Equal(t, 1, invocationCount)

	diags2 := fp.ProcessFiles(fset, file)
	assert.Empty(t, diags2)
	assert.Equal(t, 1, invocationCount)
}

func TestFileParser_ProcessFiles_SameFileTwice(t *testing.T) {
	t.Parallel()

	fp := astutil.NewFileParser()
	fset := token.NewFileSet()
	filename := filepath.Join("testdata", "sample.go")

	file, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	require.NoError(t, err)

	var invocationCount int

	fp.OnFileParsed(func(_ *token.FileSet, _ *ast.File) []analysis.Diagnostic {
		invocationCount++

		return nil
	})

	diags := fp.ProcessFiles(fset, file, file)

	assert.Empty(t, diags)
	assert.Equal(t, 1, invocationCount)
}

func TestFileParser_Stats(t *testing.T) {
	t.Parallel()

	fp := astutil.NewFileParser()
	fset := token.NewFileSet()
	filename := filepath.Join("testdata", "sample.go")

	fp.OnFileParsed(func(_ *token.FileSet, _ *ast.File) []analysis.Diagnostic {
		return nil
	})

	hits, misses, size := fp.Stats()
	assert.Equal(t, uint64(0), hits)
	assert.Equal(t, uint64(0), misses)
	assert.Equal(t, uint64(0), size)

	fp.ProcessFilename(fset, filename)

	hits, misses, size = fp.Stats()
	assert.Equal(t, uint64(0), hits)
	assert.Equal(t, uint64(1), misses)
	assert.Equal(t, uint64(1), size)

	fp.ProcessFilename(fset, filename)

	hits, misses, size = fp.Stats()
	assert.Equal(t, uint64(1), hits)
	assert.Equal(t, uint64(1), misses)
	assert.Equal(t, uint64(1), size)

	fp.ProcessFilename(fset, filename)

	hits, misses, size = fp.Stats()
	assert.Equal(t, uint64(2), hits)
	assert.Equal(t, uint64(1), misses)
	assert.Equal(t, uint64(1), size)
}

func TestFileParser_ProcessFilename_ConcurrentSameFile(t *testing.T) {
	t.Parallel()

	fp := astutil.NewFileParser()
	fset := token.NewFileSet()
	filename := filepath.Join("testdata", "sample.go")

	var callbackCount atomic.Int32

	fp.OnFileParsed(func(_ *token.FileSet, _ *ast.File) []analysis.Diagnostic {
		callbackCount.Add(1)

		return nil
	})

	var wg sync.WaitGroup

	for range 100 {
		wg.Go(func() {
			fp.ProcessFilename(fset, filename)
		})
	}

	wg.Wait()

	assert.Equal(t, int32(1), callbackCount.Load(),
		"callback should be invoked exactly once")

	_, misses, _ := fp.Stats()
	assert.Equal(t, uint64(1), misses, "file should be parsed once")
}

func TestFileParser_ProcessFiles_EmptySlice(t *testing.T) {
	t.Parallel()

	fp := astutil.NewFileParser()
	fset := token.NewFileSet()

	var invoked bool

	fp.OnFileParsed(func(_ *token.FileSet, _ *ast.File) []analysis.Diagnostic {
		invoked = true

		return nil
	})

	diags := fp.ProcessFiles(fset)

	assert.Empty(t, diags)
	assert.False(t, invoked)
}

func TestFileParser_ProcessFilename_EmptyFilename(t *testing.T) {
	t.Parallel()

	fp := astutil.NewFileParser()
	fset := token.NewFileSet()

	assert.Empty(t, fp.ProcessFilename(fset, ""))
}

// TestPhysicalPosition covers what the three readers promise: the file on disk
// and the line the bytes sit on, whatever a //line directive renames them.
func TestPhysicalPosition(t *testing.T) {
	t.Parallel()

	const src = `//line generated.tmpl:100
package p

var V int
`

	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, "real.go", src, parser.ParseComments)
	require.NoError(t, err)

	pos := file.Decls[0].Pos()

	adjusted := fset.Position(pos)
	require.Equal(t, "generated.tmpl", adjusted.Filename,
		"the directive has to rename the position the test reads against")
	require.Equal(t, 102, adjusted.Line)

	physical := astutil.PhysicalPosition(fset, pos)
	assert.Equal(t, "real.go", physical.Filename)
	assert.Equal(t, 4, physical.Line)

	assert.Equal(t, physical.Filename, astutil.PhysicalFilename(fset, pos))
	assert.Equal(t, physical.Line, astutil.PhysicalLine(fset, pos))
}

// stubResolver stands in for a module resolver, counting the lookups that
// reach it so a readable file can prove it skipped resolution entirely.
type stubResolver struct { //exhaustruct:optional
	calls int
	path  string
	ok    bool
}

func (r *stubResolver) Resolve(string) (string, bool) {
	r.calls++

	return r.path, r.ok
}

func TestFileParser_ProcessFilename_Resolved(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "model"), 0o750))
	require.NoError(t, os.WriteFile(
		filepath.Join(root, "model", "model.go"),
		[]byte("package model\n\n//exhaustruct:optional\ntype Filter struct{ Name string }\n"),
		0o600,
	))

	fp := astutil.NewFileParser(astutil.WithPathResolver(astutil.NewModuleResolverAt(root, "example.com/repro")))
	fset := token.NewFileSet()

	var parsed *ast.File

	fp.OnFileParsed(func(_ *token.FileSet, file *ast.File) []analysis.Diagnostic {
		parsed = file

		return nil
	})

	fp.ProcessFilename(fset, "example.com/repro/model/model.go")

	require.NotNil(t, parsed)
	assert.Equal(t, "example.com/repro/model/model.go", astutil.PhysicalFilename(fset, parsed.Pos()))
	assert.Equal(t, "model", parsed.Name.Name)
}

func TestFileParser_ProcessFilename_ReadableFileSkipsResolver(t *testing.T) {
	t.Parallel()

	resolver := &stubResolver{ok: true}
	fp := astutil.NewFileParser(astutil.WithPathResolver(resolver))
	fset := token.NewFileSet()

	var parsed bool

	fp.OnFileParsed(func(_ *token.FileSet, _ *ast.File) []analysis.Diagnostic {
		parsed = true

		return nil
	})

	fp.ProcessFilename(fset, filepath.Join("testdata", "sample.go"))

	assert.True(t, parsed)
	assert.Zero(t, resolver.calls)
}

func TestFileParser_ProcessFilename_ResolverDeclines(t *testing.T) {
	t.Parallel()

	resolver := &stubResolver{}
	fp := astutil.NewFileParser(astutil.WithPathResolver(resolver))
	fset := token.NewFileSet()

	assert.Empty(t, fp.ProcessFilename(fset, "example.com/repro/model/model.go"))
	assert.Empty(t, fp.ProcessFilename(fset, "example.com/repro/model/model.go"))

	_, misses, _ := fp.Stats()
	assert.Equal(t, uint64(1), misses)
	assert.Equal(t, 1, resolver.calls)
}

func TestFileParser_ProcessFilename_ResolvedFileMissing(t *testing.T) {
	t.Parallel()

	resolver := &stubResolver{path: filepath.Join(t.TempDir(), "gone.go"), ok: true}
	fp := astutil.NewFileParser(astutil.WithPathResolver(resolver))
	fset := token.NewFileSet()

	assert.Empty(t, fp.ProcessFilename(fset, "example.com/repro/gone.go"))
	assert.Empty(t, fp.ProcessFilename(fset, "example.com/repro/gone.go"))

	_, misses, _ := fp.Stats()
	assert.Equal(t, uint64(1), misses)
	assert.Equal(t, 1, resolver.calls)
}

func TestFileParser_ProcessFilename_ResolvedSyntaxError(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.WriteFile(
		filepath.Join(root, "broken.go"),
		[]byte("package model\n\ntype Filter struct {\n"),
		0o600,
	))

	fp := astutil.NewFileParser(astutil.WithPathResolver(astutil.NewModuleResolverAt(root, "example.com/repro")))
	fset := token.NewFileSet()

	assert.Empty(t, fp.ProcessFilename(fset, "example.com/repro/broken.go"))
	assert.Empty(t, fp.ProcessFilename(fset, "example.com/repro/broken.go"))

	_, misses, _ := fp.Stats()
	assert.Equal(t, uint64(1), misses)
}
