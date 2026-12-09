package astutil

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// PathResolver maps a filename the compiler recorded to a file that can be
// read. A recorded name is only sometimes a real path: -trimpath stores
// module-relative names, and generated code remaps positions onto templates.
type PathResolver interface {
	Resolve(filename string) (string, bool)
}

// ModuleResolver resolves the module-relative filenames of a single module to
// files under its root.
type ModuleResolver struct {
	root       string
	modulePath string
}

// NewModuleResolverAt returns a resolver that maps modulePath-relative names
// to files under root.
func NewModuleResolverAt(root, modulePath string) *ModuleResolver {
	return &ModuleResolver{root: root, modulePath: modulePath}
}

// Resolve returns the file a module-relative filename names. The filename must
// sit under the module path at an element boundary, the result must stay inside
// the module root, and only an existing regular file is accepted.
func (r *ModuleResolver) Resolve(filename string) (string, bool) {
	if r.root == "" || r.modulePath == "" || filepath.IsAbs(filename) {
		return "", false
	}

	remainder, ok := strings.CutPrefix(filepath.ToSlash(filename), filepath.ToSlash(r.modulePath)+"/")
	if !ok || remainder == "" || slices.Contains(strings.Split(remainder, "/"), "..") {
		return "", false
	}

	resolved := filepath.Join(r.root, filepath.FromSlash(remainder))
	if !isWithin(r.root, resolved) {
		return "", false
	}

	info, err := os.Stat(resolved)
	if err != nil || !info.Mode().IsRegular() {
		return "", false
	}

	return resolved, true
}

// isWithin reports whether path is root or a file below it.
func isWithin(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}

	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
