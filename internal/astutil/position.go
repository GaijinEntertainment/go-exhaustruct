// Package astutil reads source positions as they stand in the file on disk.
package astutil

import (
	"go/token"
)

// PhysicalPosition returns the on-disk position of pos, ignoring //line
// directives. Generated code routinely remaps positions onto a virtual file — a
// template or a grammar — that holds no Go source and often does not exist at
// all, so anything reading, keying, or comparing by position must ask for the
// physical one.
func PhysicalPosition(fset *token.FileSet, pos token.Pos) token.Position {
	return fset.PositionFor(pos, false)
}

// PhysicalFilename returns the on-disk file a position belongs to.
func PhysicalFilename(fset *token.FileSet, pos token.Pos) string {
	return PhysicalPosition(fset, pos).Filename
}

// PhysicalLine returns the on-disk line a position sits on. A generator is free
// to repeat one virtual line number, so lines compared as the same line -- and
// the source bytes read at one -- have to be physical ones.
func PhysicalLine(fset *token.FileSet, pos token.Pos) int {
	return PhysicalPosition(fset, pos).Line
}
