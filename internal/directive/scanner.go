package directive

import (
	"cmp"
	"go/ast"
	"go/token"
	"slices"

	"golang.org/x/tools/go/analysis"

	"dev.gaijin.team/go/exhaustruct/v5/internal/astutil"
)

// fileDirectives holds directives found in a single file, indexed by line number.
type fileDirectives map[int]Directives

// parseFileDirectives parses an AST file and extracts all exhaustruct directives.
// Returns diagnostics in case file parsing errors, directive parsing errors, or
// conflicting directives for the same target line.
func parseFileDirectives(fset *token.FileSet, file *ast.File) (fileDirectives, []analysis.Diagnostic) {
	directives, diagnostics := parseCommentDirectives(fset, file.Comments)

	if len(directives) == 0 {
		return nil, diagnostics
	}

	retargetInline(directives, codeLines(fset, file, commentLines(directives)))

	result, conflicts := reduceByTarget(directives)

	return result, append(diagnostics, conflicts...)
}

// commentLines lists the lines of a directive comment that code can share.
// Only these are ever asked of the code lines, so a file's whole line table
// need not be built to answer them.
//
// A comment holds every line between its first and its last, so code reaches
// only those two: one before the comment opens, the other after it closes.
func commentLines(directives map[int][]parsedDirective) map[int]bool {
	lines := make(map[int]bool, len(directives))

	for _, ds := range directives {
		for _, d := range ds {
			for _, line := range d.sharableLines() {
				lines[line] = true
			}
		}
	}

	return lines
}

// codeLines maps each line of file that carries code and is asked about to the
// line a directive beside it targets, which is what tells such a directive from
// one written on a line of its own.
//
// A line usually targets itself. The line a multiline construct closes on holds
// no node that starts there, and targets the line the construct opened on
// instead: that is the line a lookup asks for the construct by, so a directive
// written beside the closing token reaches it. Constructs closing on one line
// are nested, and the innermost is the one the directive stands beside, so the
// latest opening line wins. A line that opens something of its own still
// targets itself, which no opening line above it can outrank.
func codeLines(fset *token.FileSet, file *ast.File, asked map[int]bool) map[int]int {
	lines := make(map[int]int, len(asked))

	ast.Inspect(file, func(n ast.Node) bool {
		switch n.(type) {
		case nil, *ast.Comment, *ast.CommentGroup:
			return false
		}

		start := astutil.PhysicalLine(fset, n.Pos())

		if end := astutil.PhysicalLine(fset, n.End()); end != start && asked[end] {
			if target, taken := lines[end]; !taken || start > target {
				lines[end] = start
			}
		}

		if asked[start] {
			lines[start] = start
		}

		return true
	})

	return lines
}

// retargetInline points a directive that shares a line with code at that line.
// One whose comment stands alone keeps the line below, which it already
// carries. A block comment spans lines and code can sit against either end of
// it, so every line it covers is asked.
func retargetInline(directives map[int][]parsedDirective, codeLines map[int]int) {
	for _, ds := range directives {
		for i := range ds {
			if line, ok := ds[i].codeLine(codeLines); ok {
				ds[i].targetLine = line
			}
		}
	}
}

// reduceByTarget keeps one directive set for each target line -- the first
// written -- and reports every other directive aimed at that line as a
// conflict.
func reduceByTarget(directives map[int][]parsedDirective) (fileDirectives, []analysis.Diagnostic) {
	byTarget := make(map[int][]parsedDirective, len(directives))

	for _, ds := range directives {
		for _, d := range ds {
			byTarget[d.targetLine] = append(byTarget[d.targetLine], d)
		}
	}

	var diagnostics []analysis.Diagnostic

	result := make(fileDirectives, len(byTarget))

	for target, ds := range byTarget {
		slices.SortFunc(ds, func(a, b parsedDirective) int {
			return cmp.Compare(a.pos, b.pos)
		})

		result[target] = ds[0].directives

		for _, d := range ds[1:] {
			diagnostics = append(diagnostics, analysis.Diagnostic{
				Pos:     d.pos,
				Message: "directive ignored, conflicting directive already exists for the same target line",
			})
		}
	}

	return result, diagnostics
}

type parsedDirective struct {
	pos token.Pos
	// line and endLine bound the comment the directive is written in. A line
	// comment occupies one line; a block comment covers a range, and code
	// beside any line of it makes the directive inline with that code.
	line       int
	endLine    int
	targetLine int
	directives Directives
}

// codeLine returns what the first line of the directive's comment that carries
// code targets.
func (d parsedDirective) codeLine(codeLines map[int]int) (int, bool) {
	for _, line := range d.sharableLines() {
		if target, ok := codeLines[line]; ok {
			return target, true
		}
	}

	return 0, false
}

// sharableLines returns the lines of the directive's comment that code can
// share: the one it is written on and the one its comment closes on, which are
// one line for a line comment.
func (d parsedDirective) sharableLines() [2]int {
	return [2]int{d.line, d.endLine}
}

func parseCommentDirectives(
	fset *token.FileSet,
	comments []*ast.CommentGroup,
) (map[int][]parsedDirective, []analysis.Diagnostic) {
	var (
		// Keyed by the line the directive is written on, and holding every
		// directive on it: two comment groups can share one line, and both
		// reach the reduction by target line.
		directives  = make(map[int][]parsedDirective)
		diagnostics []analysis.Diagnostic
	)

	for _, cg := range comments {
		hasDirective := false

		for _, comment := range cg.List {
			found, parsed, errs := Parse(comment.Text)
			if !found {
				continue
			}

			pos := comment.Pos()

			for _, err := range errs {
				diagnostics = append(diagnostics, analysis.Diagnostic{
					Pos:     pos,
					Message: err.Error(),
				})
			}

			if len(parsed) == 0 {
				continue
			}

			if hasDirective {
				diagnostics = append(diagnostics, analysis.Diagnostic{
					Pos:     pos,
					Message: "multiple exhaustruct directives in a single comment group, ignoring",
				})

				continue
			}

			hasDirective = true

			line := astutil.PhysicalLine(fset, pos)

			directives[line] = append(directives[line], parsedDirective{
				pos:     pos,
				line:    line,
				endLine: astutil.PhysicalLine(fset, comment.End()),
				// The whole group carries the directive down to the code, so a
				// note written under it does not cut the reach short.
				targetLine: astutil.PhysicalLine(fset, cg.End()) + 1,
				directives: parsed,
			})
		}
	}

	return directives, diagnostics
}
