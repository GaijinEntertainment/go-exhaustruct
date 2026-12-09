package astutil

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/mod/modfile"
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

// NewModuleResolver returns a resolver for the module above the working
// directory. Without a go.mod it resolves nothing, which leaves every recorded
// name exactly as unreadable as it is without a resolver. The returned
// resolver is never nil: a nil pointer stored in PathResolver would pass an
// interface nil check and panic when resolved.
func NewModuleResolver() *ModuleResolver {
	root, modulePath, ok := discoverModule("")
	if !ok {
		return NewModuleResolverAt("", "")
	}

	return NewModuleResolverAt(root, modulePath)
}

// NewModuleResolverAt returns a resolver that maps modulePath-relative names
// to files under root.
func NewModuleResolverAt(root, modulePath string) *ModuleResolver {
	if root != "" {
		root = filepath.Clean(root)
	}

	return &ModuleResolver{root: root, modulePath: modulePath}
}

// Resolve returns the file a module-relative filename names. The filename must
// sit under the module path at an element boundary, the result must stay inside
// the module root, it must not cross into a nested module, and only an existing
// regular file is accepted.
func (r *ModuleResolver) Resolve(filename string) (string, bool) {
	remainder, ok := r.relativePath(filename)
	if !ok {
		return "", false
	}

	resolved := filepath.Join(r.root, filepath.FromSlash(remainder))
	if !isWithin(r.root, resolved) || hasNestedModule(r.root, resolved) {
		return "", false
	}

	info, err := os.Stat(resolved)
	if err != nil || !info.Mode().IsRegular() {
		return "", false
	}

	return resolved, true
}

// relativePath returns filename's path below the module root, or false when the
// name is not a module-relative path this resolver may read.
func (r *ModuleResolver) relativePath(filename string) (string, bool) {
	if r == nil || r.root == "" || r.modulePath == "" || filepath.IsAbs(filename) {
		return "", false
	}

	remainder, ok := strings.CutPrefix(filepath.ToSlash(filename), filepath.ToSlash(r.modulePath)+"/")
	if !ok || remainder == "" || remainder == "." || slices.Contains(strings.Split(remainder, "/"), "..") {
		return "", false
	}

	return remainder, true
}

// hasNestedModule reports whether a directory between root and path holds its
// own go.mod. Such a file belongs to another module: resolving it under root
// would read a stale or unrelated copy instead of the compiled source.
func hasNestedModule(root, path string) bool {
	for dir := filepath.Dir(path); dir != root; dir = filepath.Dir(dir) {
		info, err := os.Stat(filepath.Join(dir, "go.mod"))
		if err == nil && !info.IsDir() {
			return true
		}

		if dir == filepath.Dir(dir) {
			return false
		}
	}

	return false
}

// isWithin reports whether path is root or a file below it.
func isWithin(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}

	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// discoverModule walks up from start, or from the working directory when start
// is empty, to the first go.mod and returns its directory and module path.
func discoverModule(start string) (root, modulePath string, ok bool) {
	dir := start
	if dir == "" {
		workingDir, err := os.Getwd()
		if err != nil {
			return "", "", false
		}

		dir = workingDir
	}

	if !filepath.IsAbs(dir) {
		return "", "", false
	}

	for {
		//nolint:gosec // walking up from the working directory, not user input
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil {
			path := modfile.ModulePath(data)
			if path == "" {
				return "", "", false
			}

			return dir, path, true
		}

		if !errors.Is(err, fs.ErrNotExist) {
			return "", "", false
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", "", false
		}

		dir = parent
	}
}
