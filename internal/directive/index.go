package directive

import (
	"go/token"
	"go/types"
	"reflect"
	"strings"

	"golang.org/x/tools/go/analysis"

	"dev.gaijin.team/go/exhaustruct/v5/internal/astutil"
)

// Fact holds the directives written at the declaration of a named type, an
// alias or a struct field. It carries what the comment says and nothing a
// configuration derives from it, so one fact answers every analyzer reading it.
type Fact struct {
	Directives Directives
}

func (*Fact) AFact() {}

func (f *Fact) String() string {
	names := make([]string, len(f.Directives))
	for i, d := range f.Directives {
		names[i] = string(d)
	}

	return "exhaustruct:" + strings.Join(names, ",")
}

// Analyzer reads the directives of a package's files and records those written
// at a declaration as a Fact on the declared object, which an importing package
// reads in place of the source. Its result is the package's *Index.
//
// One analyzer serves every exhaustruct analyzer: a driver accepts each fact
// type from a single analyzer only.
var Analyzer = &analysis.Analyzer{ //nolint:gochecknoglobals // one fact type, one analyzer
	Name:       "exhaustructdirectives",
	Doc:        "Records exhaustruct directives written at declarations as facts",
	Run:        run,
	ResultType: reflect.TypeFor[*Index](),
	FactTypes:  []analysis.Fact{new(Fact)},
}

// Index answers which directives apply where, for one package under analysis.
// A nil Index holds no directives.
type Index struct {
	fset        *token.FileSet
	files       map[*token.File]fileDirectives
	importFact  func(types.Object, analysis.Fact) bool
	diagnostics []analysis.Diagnostic
}

func run(pass *analysis.Pass) (any, error) {
	idx := &Index{
		fset:        pass.Fset,
		files:       make(map[*token.File]fileDirectives, len(pass.Files)),
		importFact:  pass.ImportObjectFact,
		diagnostics: nil,
	}

	for _, file := range pass.Files {
		fd, diags := parseFileDirectives(pass.Fset, file)

		idx.files[pass.Fset.File(file.Pos())] = fd
		idx.diagnostics = append(idx.diagnostics, diags...)
	}

	for _, obj := range pass.TypesInfo.Defs {
		if !isDeclarationTarget(obj) {
			continue
		}

		if dirs := idx.At(obj.Pos()); len(dirs) > 0 {
			pass.ExportObjectFact(obj, &Fact{Directives: dirs})
		}
	}

	return idx, nil
}

// isDeclarationTarget reports whether obj is a declaration whose directives a
// lookup asks for: a named type or alias, or a struct field. A type parameter
// declares no type of its own to carry them.
func isDeclarationTarget(obj types.Object) bool {
	switch obj := obj.(type) {
	case *types.TypeName:
		_, isParam := obj.Type().(*types.TypeParam)

		return !isParam

	case *types.Var:
		return obj.IsField()

	default:
		return false
	}
}

// Type returns the directives written at the declaration of a named type or an
// alias, declared in the package under analysis or in any package it reaches.
func (ix *Index) Type(name *types.TypeName) Directives {
	return ix.object(name)
}

// Field returns the directives written at a struct field, declared in the
// package under analysis or in any package it reaches. A field of an instance
// of a generic type answers as the field it is instantiated from.
func (ix *Index) Field(field *types.Var) Directives {
	return ix.object(field.Origin())
}

func (ix *Index) object(obj types.Object) Directives {
	if ix == nil {
		return nil
	}

	var fact Fact

	if !ix.importFact(obj, &fact) {
		return nil
	}

	return fact.Directives
}

// At returns the directives targeting the physical line of pos, which must lie
// in a file of the package under analysis; a position anywhere else finds none.
func (ix *Index) At(pos token.Pos) Directives {
	if ix == nil {
		return nil
	}

	f := ix.fset.File(pos)
	if f == nil {
		return nil
	}

	return ix.files[f][astutil.PhysicalLine(ix.fset, pos)]
}

// Diagnostics returns the findings about the directives written in the files of
// the package under analysis.
func (ix *Index) Diagnostics() []analysis.Diagnostic {
	if ix == nil {
		return nil
	}

	return ix.diagnostics
}
