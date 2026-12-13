package directive_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"dev.gaijin.team/go/exhaustruct/v5/internal/directive"
	"dev.gaijin.team/go/exhaustruct/v5/internal/directive/directivetest"
)

// lineOf returns the position at the start of a physical line of file.
func lineOf(fset *token.FileSet, file *ast.File, line int) token.Pos {
	return fset.File(file.Pos()).LineStart(line)
}

// varDecl returns the position of the last var declaration of file.
func varDecl(t *testing.T, file *ast.File) token.Pos {
	t.Helper()

	var target token.Pos

	for _, decl := range file.Decls {
		if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.VAR {
			target = gd.Pos()
		}
	}

	require.NotEqual(t, token.NoPos, target)

	return target
}

func Test_Index_Diagnostics(t *testing.T) {
	t.Parallel()

	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, "testdata/directives.go", nil, parser.ParseComments)
	require.NoError(t, err)

	assert.NotEmpty(t, directivetest.Index(t, fset, nil, file).Diagnostics())
}

func Test_Index_At_MultipleFiles(t *testing.T) {
	t.Parallel()

	fset := token.NewFileSet()

	src1 := "package foo\n//exhaustruct:ignore\nvar x int\n"
	file1, err := parser.ParseFile(fset, "file1.go", src1, parser.ParseComments)
	require.NoError(t, err)

	src2 := "package foo\n//exhaustruct:enforce\nvar y int\n"
	file2, err := parser.ParseFile(fset, "file2.go", src2, parser.ParseComments)
	require.NoError(t, err)

	idx := directivetest.Index(t, fset, nil, file1, file2)

	assert.Equal(t, directive.Directives{directive.Ignore}, idx.At(lineOf(fset, file1, 3)))
	assert.Equal(t, directive.Directives{directive.Enforce}, idx.At(lineOf(fset, file2, 3)))
}

// Test_Index_At_OtherFile covers a position in a file the index was not built
// from, as a declaration of another package has: the index holds the lines of
// its own package only.
func Test_Index_At_OtherFile(t *testing.T) {
	t.Parallel()

	fset := token.NewFileSet()

	src := "package foo\n//exhaustruct:optional\nvar x int\n"

	own, err := parser.ParseFile(fset, "own.go", src, parser.ParseComments)
	require.NoError(t, err)

	other, err := parser.ParseFile(fset, "other.go", src, parser.ParseComments)
	require.NoError(t, err)

	idx := directivetest.Index(t, fset, nil, own)

	assert.Equal(t, directive.Directives{directive.Optional}, idx.At(lineOf(fset, own, 3)))
	assert.Nil(t, idx.At(lineOf(fset, other, 3)))
	assert.Nil(t, idx.At(token.NoPos))
}

func Test_Index_At_NoDirectiveAtLine(t *testing.T) {
	t.Parallel()

	fset := token.NewFileSet()

	src := "package foo\n//exhaustruct:optional\nvar x int\n"
	file, err := parser.ParseFile(fset, "test.go", src, parser.ParseComments)
	require.NoError(t, err)

	assert.Nil(t, directivetest.Index(t, fset, nil, file).At(lineOf(fset, file, 1)))
}

func Test_Index_At(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		src  string
		line int
		want directive.Directives
	}{
		{
			name: "no directives returns nil",
			src:  "package foo\n// regular comment\nvar x int\n",
			line: 3,
			want: nil,
		},
		{
			name: "doc comment on previous line",
			src:  "package foo\n//exhaustruct:optional\nvar x int\n",
			line: 3,
			want: directive.Directives{directive.Optional},
		},
		{
			name: "inline comment on same line",
			src:  "package foo\nvar x int //exhaustruct:ignore\n",
			line: 2,
			want: directive.Directives{directive.Ignore},
		},
		{
			name: "doc and inline on same target line - first wins",
			src: `package foo
//exhaustruct:optional
var x int //exhaustruct:enforce
`,
			line: 3,
			want: directive.Directives{directive.Optional},
		},
		{
			name: "directive two lines above returns nil",
			src:  "package foo\n//exhaustruct:optional\n\nvar x int\n",
			line: 4,
			want: nil,
		},
		{
			name: "multi-directive on previous line",
			src:  "package foo\n//exhaustruct:enforce,optional\nvar x int\n",
			line: 3,
			want: directive.Directives{directive.Enforce, directive.Optional},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fset := token.NewFileSet()

			file, err := parser.ParseFile(fset, "test.go", tt.src, parser.ParseComments)
			require.NoError(t, err)

			got := directivetest.Index(t, fset, nil, file).At(lineOf(fset, file, tt.line))

			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_Index_Testdata(t *testing.T) {
	t.Parallel()

	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, "testdata/directives.go", nil, parser.ParseComments)
	require.NoError(t, err)

	idx := directivetest.Index(t, fset, nil, file)

	// Lines where we expect directives to apply
	expectDirective := map[int]directive.Directives{
		// Doc comments
		9:  {directive.Optional}, // docCommentApplies (doc on line 8)
		12: {directive.Enforce},  // docCommentEnforce (doc on line 11)

		// Inline comments
		16: {directive.Optional}, // inlineCommentApplies
		18: {directive.Enforce},  // inlineCommentEnforce

		// Inline does not affect next line
		22: {directive.Optional}, // lineWithInline

		// Multiple directives - first wins
		35: {directive.Optional}, // multipleDirectives (doc on lines 33-34)

		// Mixed doc and inline - first wins
		52: {directive.Optional}, // mixedDocAndInline

		// Ignore directive
		83: {directive.Ignore}, // ignoreDirective (doc on line 82)

		// Nested code
		89: {directive.Optional}, // nestedDoc (doc on line 88)
		92: {directive.Enforce},  // nestedInline

		// Struct fields
		100: {directive.Optional}, // DocField (doc on line 99)
		102: {directive.Optional}, // InlineField
		104: {directive.Optional}, // InlineFieldA

		// Block comments
		40: {directive.Optional}, // blockDocComment
		47: {directive.Optional}, // blockInline

		// A directive beside a closing token
		126: {directive.Optional}, // closingBeside, written on line 128
		135: {directive.Enforce},  // the inner value of nestedClosing, written on line 137
		144: {directive.Optional}, // the second value of closesAndOpens, written on the same line

		// Block comments spanning lines
		115: {directive.Optional}, // blockClosingBesideCode (block opens on line 114)
		117: {directive.Enforce},  // blockOpeningBesideCode (block closes on line 118)
		122: {directive.Optional}, // blockClosingAlone (block spans lines 120-121)
	}

	// Lines where we expect NO directive
	expectNoDirective := []int{
		23,  // lineAfterInline (inline above doesn't carry over)
		29,  // lineAfterGap (blank line breaks association)
		43,  // blockDocWithSpaces (space after /* makes the comment prose)
		57,  // regularComment
		59,  // regularInline
		64,  // directiveInMiddle (must start with //exhaustruct:)
		69,  // partialDirective (invalid directive name)
		72,  // emptyDirective
		77,  // directiveWithSpace (space after //)
		80,  // directiveWithTwoSpaces
		105, // NextField (inline above doesn't carry over)
		109, // FieldAfterGap (gap breaks association)
		116, // between the two spanning blocks
		118, // the closing line of blockOpeningBesideCode carries no target
		128, // the closing line itself targets the line the value opened on
		130, // afterClosing (the directive above belongs to the value)
		134, // nestedClosing: the outer value the innermost one closes with
		137, // the closing line itself targets the line the inner value opened on
	}

	for line, want := range expectDirective {
		got := idx.At(lineOf(fset, file, line))
		assert.Equal(t, want, got, "line %d: expected %v, got %v", line, want, got)
	}

	for _, line := range expectNoDirective {
		got := idx.At(lineOf(fset, file, line))
		assert.Empty(t, got, "line %d: expected no directive, got %v", line, got)
	}

	// Expect 4 diagnostics:
	// 1. Multiple directives in same comment group (lines 33-34)
	// 2. Mixed doc and inline targeting same line (line 52)
	// 3. Invalid directive on line 68 (//exhaustruct:opt)
	// 4. Invalid directive on line 71 (//exhaustruct:)
	assert.Len(t, idx.Diagnostics(), 4, "expected 4 diagnostics")
}

// Test_Index_LineDirective covers files carrying a //line directive. The
// virtual filename it names does not exist on disk, so the index has to read
// lines by their physical position.
func Test_Index_LineDirective(t *testing.T) {
	t.Parallel()

	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, "testdata/lined.go", nil, parser.ParseComments)
	require.NoError(t, err)

	idx := directivetest.Index(t, fset, nil, file)

	assert.Empty(t, idx.Diagnostics(), "a virtual filename must not produce a diagnostic")

	target := varDecl(t, file)

	// The adjusted position names virtual.y; the physical one names the file
	// the directive was actually written in.
	assert.Equal(t, filepath.Join("testdata", "virtual.y"), fset.Position(target).Filename)
	assert.Equal(t, directive.Directives{directive.Optional}, idx.At(target))
}

// Test_Index_LineDirectiveBeforePackage covers a //line ahead of the package
// clause, which remaps the file's own position.
func Test_Index_LineDirectiveBeforePackage(t *testing.T) {
	t.Parallel()

	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, filepath.Join("testdata", "line-before-package.go"), nil, parser.ParseComments)
	require.NoError(t, err)

	require.Equal(t, filepath.Join("testdata", "generated.y"), fset.Position(file.Pos()).Filename)

	idx := directivetest.Index(t, fset, nil, file)

	assert.Empty(t, idx.Diagnostics())
	assert.Equal(t, directive.Directives{directive.Optional}, idx.At(varDecl(t, file)))
}

// Test_Index_TwoDirectivesOnOneLine covers two comment groups sharing one
// source line. Both target that line, so the second is a conflict; keying the
// collection by the line alone dropped it before the conflict was found, and
// whichever directive the second carried took effect in silence.
func Test_Index_TwoDirectivesOnOneLine(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		give      string
		wantDiags int
		want      directive.Directives
	}{
		{
			name:      "two block directives around one declaration",
			give:      "/*exhaustruct:optional*/ var v int /*exhaustruct:enforce*/\n",
			wantDiags: 1,
			want:      directive.Directives{directive.Optional},
		},
		{
			name:      "restating one directive is still a conflict",
			give:      "/*exhaustruct:optional*/ var v int /*exhaustruct:optional*/\n",
			wantDiags: 1,
			want:      directive.Directives{directive.Optional},
		},
		{
			name:      "a single block directive stands alone",
			give:      "/*exhaustruct:enforce*/ var v int\n",
			wantDiags: 0,
			want:      directive.Directives{directive.Enforce},
		},
		{
			name:      "a directive above the code is written first and wins over one beside it",
			give:      "//exhaustruct:optional\nvar v int /*exhaustruct:enforce*/\n",
			wantDiags: 1,
			want:      directive.Directives{directive.Optional},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fset := token.NewFileSet()

			file, err := parser.ParseFile(fset, "oneline.go", "package p\n\n"+tt.give, parser.ParseComments)
			require.NoError(t, err)

			idx := directivetest.Index(t, fset, nil, file)

			diags := idx.Diagnostics()
			assert.Len(t, diags, tt.wantDiags)

			if tt.wantDiags > 0 {
				// The conflict belongs to the directive that lost, which is the
				// one written second on the line.
				ignored := file.Comments[len(file.Comments)-1]

				assert.Equal(t,
					fset.PositionFor(ignored.Pos(), false),
					fset.PositionFor(diags[0].Pos, false),
					"the diagnostic has to name the ignored comment")
			}

			assert.Equal(t, tt.want, idx.At(varDecl(t, file)))
		})
	}
}
