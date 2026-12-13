// Package directivetest runs directive.Analyzer outside an analysis driver,
// over files a test parsed and, where it needs declarations, type-checked.
package directivetest

import (
	"go/ast"
	"go/token"
	"go/types"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis"

	"dev.gaijin.team/go/exhaustruct/v5/internal/directive"
)

// Index returns the index directive.Analyzer builds over files, with the facts
// it records about the declarations info defines. info may be nil for files
// that were only parsed; their lines are indexed all the same.
func Index(
	tb testing.TB,
	fset *token.FileSet,
	info *types.Info,
	files ...*ast.File,
) *directive.Index {
	tb.Helper()

	if info == nil {
		info = &types.Info{}
	}

	facts := make(map[types.Object]*directive.Fact)

	pass := &analysis.Pass{
		Analyzer:  directive.Analyzer,
		Fset:      fset,
		Files:     files,
		TypesInfo: info,
		Report:    func(analysis.Diagnostic) {},
		ExportObjectFact: func(obj types.Object, fact analysis.Fact) {
			exported, ok := fact.(*directive.Fact)
			require.True(tb, ok)

			facts[obj] = exported
		},
		ImportObjectFact: func(obj types.Object, fact analysis.Fact) bool {
			found, ok := facts[obj]
			if !ok {
				return false
			}

			imported, ok := fact.(*directive.Fact)
			require.True(tb, ok)

			*imported = *found

			return true
		},
	}

	result, err := directive.Analyzer.Run(pass)
	require.NoError(tb, err)

	idx, ok := result.(*directive.Index)
	require.True(tb, ok)

	return idx
}
