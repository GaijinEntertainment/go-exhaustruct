package directive_test

import (
	"go/ast"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"dev.gaijin.team/go/exhaustruct/v5/internal/directive"
)

func TestAnalyzer_Facts(t *testing.T) {
	t.Parallel()

	analysistest.Run(t, analysistest.TestData(), directive.Analyzer, "decl")
}

// TestIndex reads, at each composite literal, what the index answers for the
// literal's type, for its fields and for the literal's own line, and the
// diagnostics about the package's own directives.
func TestIndex(t *testing.T) {
	t.Parallel()

	analysistest.Run(t, analysistest.TestData(), newProbe(), "user")
}

func newProbe() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     "probe",
		Doc:      "reports what the directive index answers at each composite literal",
		Requires: []*analysis.Analyzer{directive.Analyzer, inspect.Analyzer},
		Run:      runProbe,
	}
}

func runProbe(pass *analysis.Pass) (any, error) {
	idx := pass.ResultOf[directive.Analyzer].(*directive.Index)    //nolint:forcetypeassert
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector) //nolint:forcetypeassert

	for _, d := range idx.Diagnostics() {
		pass.Report(d)
	}

	insp.Preorder([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node) {
		lit, _ := n.(*ast.CompositeLit)
		typ := pass.TypesInfo.TypeOf(lit)

		if dirs := idx.At(lit.Pos()); len(dirs) > 0 {
			pass.Reportf(lit.Pos(), "at %s", &directive.Fact{Directives: dirs})
		}

		if name := typeName(typ); name != nil {
			if dirs := idx.Type(name); len(dirs) > 0 {
				pass.Reportf(lit.Pos(), "type %s %s", name.Name(), &directive.Fact{Directives: dirs})
			}
		}

		strct, ok := typ.Underlying().(*types.Struct)
		if !ok {
			return
		}

		for field := range strct.Fields() {
			if dirs := idx.Field(field); len(dirs) > 0 {
				pass.Reportf(lit.Pos(), "field %s %s", field.Name(), &directive.Fact{Directives: dirs})
			}
		}
	})

	return nil, nil //nolint:nilnil
}

func typeName(typ types.Type) *types.TypeName {
	switch t := typ.(type) {
	case *types.Alias:
		return t.Obj()

	case *types.Named:
		return t.Obj()

	default:
		return nil
	}
}
