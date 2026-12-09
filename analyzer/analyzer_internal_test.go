package analyzer

import (
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"dev.gaijin.team/go/exhaustruct/v5/internal/directive"
)

// TestNewProcessor_InstallsDefaultResolver guards the wiring that fixes the
// reported case: without it the directive on an imported type is ignored.
func TestNewProcessor_InstallsDefaultResolver(t *testing.T) {
	t.Parallel()

	source, err := os.ReadFile(filepath.Join("..", "internal", "astutil", "file-parser.go"))
	require.NoError(t, err)

	line := directiveLine(t, string(source))

	processor, err := newProcessor(&Config{})
	require.NoError(t, err)

	got := processor.Directives().Lookup(token.NewFileSet(), token.Position{
		Filename: "dev.gaijin.team/go/exhaustruct/v5/internal/astutil/file-parser.go",
		Line:     line,
	})
	assert.Contains(t, got, directive.Optional)
}

// directiveLine returns the 1-based line of the first //exhaustruct:optional
// comment in source.
func directiveLine(t *testing.T, source string) int {
	t.Helper()

	for i, line := range strings.Split(source, "\n") {
		if strings.Contains(line, "//exhaustruct:optional") {
			return i + 1
		}
	}

	t.Fatal("no //exhaustruct:optional line in source")

	return 0
}
