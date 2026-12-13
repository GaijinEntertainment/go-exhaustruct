package directive_test

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"dev.gaijin.team/go/exhaustruct/v5/internal/directive/directivetest"
)

// BenchmarkIndex_OneDirectiveInALargeFile indexes a file that declares a great
// deal and directs once. Only the lines a directive comment covers are ever
// asked about, so what the scan keeps has to follow the directives rather than
// the size of the file.
func BenchmarkIndex_OneDirectiveInALargeFile(b *testing.B) {
	for _, decls := range []int{100, 1000, 5000} {
		b.Run(fmt.Sprintf("decls%d", decls), func(b *testing.B) {
			src := largeSource(decls)

			b.ReportAllocs()

			for b.Loop() {
				fset := token.NewFileSet()

				file, err := parser.ParseFile(fset, "big.go", src, parser.ParseComments)
				if err != nil {
					b.Fatal(err)
				}

				d := directivetest.Index(b, fset, nil, file).At(lineOf(fset, file, directedLine))
				if len(d) != 1 {
					b.Fatalf("the directive was not found: %v", d)
				}
			}
		})
	}
}

// directedLine is the line largeSource writes its one directed declaration on.
const directedLine = 4

func largeSource(decls int) string {
	var b strings.Builder

	b.WriteString("package big\n\n//exhaustruct:optional\nvar tagged int\n\n")

	for i := range decls {
		fmt.Fprintf(&b, "type T%d struct {\n\tA%d int\n\tB%d string\n}\n\n", i, i, i)
	}

	return b.String()
}
