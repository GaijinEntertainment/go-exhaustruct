package analyzer_test

import (
	"archive/zip"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// directiveKinds declares a type for each directive a declaring package can
// carry, on the type and on a field, and a type for each way a literal reaches
// a field other than through the named type that declares it. Only the source
// holds the directives: export data keeps the position of each declaration and
// none of its comments.
const directiveKinds = `package %s

//exhaustruct:optional
type Optional struct{ Name string }

//exhaustruct:ignore
type Ignored struct{ Name string }

//exhaustruct:enforce
type Enforced struct{ Name string }

type OptionalField struct {
	Name string
	Note string //exhaustruct:optional
}

//exhaustruct:optional
type EnforcedField struct {
	Name string
	//exhaustruct:enforce
	Note string
}

type Unmarked struct{ Name string }

type unexported struct {
	Name string
	Note string //exhaustruct:optional
}

type Aliased = unexported

type Generic[T any] struct {
	Name T
	Note T //exhaustruct:optional
}

type Embedding struct {
	OptionalField
	Extra string
}

type Listed []struct {
	Name string
	Note string //exhaustruct:optional
}

type (
	//exhaustruct:optional
	Grouped struct{ Name string }
)
`

// trimpathFixture is a tree of modules the go command runs in. Its consumer
// package builds a literal of every type in directiveKinds from each declaring
// package. Its indirect package builds one of a type it reaches only through
// the package between them, without importing the declaring package.
type trimpathFixture struct {
	dir       string
	env       []string
	declaring []string
}

// trimpathCase names a fixture every driver runs over.
type trimpathCase struct {
	name        string
	giveFixture func(t *testing.T) trimpathFixture
}

func trimpathCases() []trimpathCase {
	return []trimpathCase{
		{name: "main module", giveFixture: mainModuleFixture},
		{name: "module cache", giveFixture: moduleCacheFixture},
		{name: "replace directive", giveFixture: replaceFixture},
		{name: "workspace", giveFixture: workspaceFixture},
	}
}

// trimpathDriver runs the binary built from this checkout over the consumer of
// a fixture the way one kind of direct user does.
type trimpathDriver struct {
	name string
	args func(tool string, flags []string) []string
}

func trimpathDrivers() []trimpathDriver {
	return []trimpathDriver{
		{name: "vet tool", args: vetArgs},
		{name: "standalone", args: standaloneArgs},
	}
}

// TestAnalyzer_Trimpath runs the analyzer built from this checkout over
// packages compiled with -trimpath, where the file a declaration is recorded
// at is not a path on disk.
func TestAnalyzer_Trimpath(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("builds the analyzer and runs the go command")
	}

	tool := buildTool(t)

	for _, driver := range trimpathDrivers() {
		for _, tt := range trimpathCases() {
			t.Run(driver.name+"/"+tt.name, func(t *testing.T) {
				t.Parallel()

				fixture := tt.giveFixture(t)

				fixture.env = append(fixture.env, "GOCACHE="+t.TempDir())

				got, output := driverMessages(t, fixture, driver.args(tool, nil))
				assert.ElementsMatch(t, wantImplicit(fixture), got, output)

				got, output = driverMessages(t, fixture, driver.args(tool, []string{"-explicit"}))
				assert.ElementsMatch(t, wantExplicit(fixture), got, output)
			})
		}
	}
}

// vetArgs runs the tool under go vet, which hands it one package at a time.
func vetArgs(tool string, flags []string) []string {
	return append(append([]string{"go", "vet", "-vettool=" + tool}, flags...), "./consumer/", "./indirect/")
}

// standaloneArgs runs the tool as a command of its own, which loads the
// packages itself.
func standaloneArgs(tool string, flags []string) []string {
	return append(append([]string{tool}, flags...), "./consumer/", "./indirect/")
}

// TestAnalyzer_TrimpathVetCache runs the vet tool where go vet takes the vetx
// of a dependency from the build cache. Under -trimpath the cache key holds no
// directory, so a checkout of the same module elsewhere writes the entry this
// one reads, at the paths of that checkout, which is gone by then.
func TestAnalyzer_TrimpathVetCache(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("builds the analyzer and runs the go command")
	}

	tool := buildTool(t)
	cache := "GOCACHE=" + t.TempDir()

	gone := mainModuleFixture(t)

	gone.env = append(gone.env, cache)

	writeFixture(t, filepath.Join(gone.dir, "warm", "warm.go"),
		"package warm\n\nimport \"example.com/app/model\"\n\nvar _ = model.Unmarked{Name: \"\"}\n")

	got, output := driverMessages(t, gone, []string{"go", "vet", "-vettool=" + tool, "./warm/"})
	require.Empty(t, got, output)
	require.NoError(t, os.RemoveAll(gone.dir))

	fixture := mainModuleFixture(t)

	fixture.env = append(fixture.env, cache)

	got, output = driverMessages(t, fixture, vetArgs(tool, nil))
	assert.ElementsMatch(t, wantImplicit(fixture), got, output)
}

func mainModuleFixture(t *testing.T) trimpathFixture {
	t.Helper()

	root := t.TempDir()
	writeFixture(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.21\n")
	writeDeclaring(t, filepath.Join(root, "model"))

	fixture := trimpathFixture{dir: root, env: nil, declaring: []string{"example.com/app/model"}}
	writeConsumer(t, fixture)

	return fixture
}

// moduleCacheFixture requires a module the go command downloads into a module
// cache of its own, from a proxy on disk.
func moduleCacheFixture(t *testing.T) trimpathFixture {
	t.Helper()

	root := t.TempDir()
	proxy := filepath.Join(root, "proxy")
	app := filepath.Join(root, "app")

	writeProxyModule(t, proxy, "example.com/cached", "v1.0.0")
	writeFixture(t, filepath.Join(app, "go.mod"),
		"module example.com/app\n\ngo 1.21\n\nrequire example.com/cached v1.0.0\n")

	fixture := trimpathFixture{
		dir: app,
		env: []string{
			"GOPROXY=" + fileURL(proxy),
			"GOSUMDB=off",
			"GOMODCACHE=" + filepath.Join(root, "modcache"),
			"GOFLAGS=-trimpath -mod=mod -modcacherw",
		},
		declaring: []string{"example.com/cached"},
	}
	writeConsumer(t, fixture)

	return fixture
}

// replaceFixture requires a module that a replace directive points at a
// directory beside the main module.
func replaceFixture(t *testing.T) trimpathFixture {
	t.Helper()

	root := t.TempDir()
	app := filepath.Join(root, "app")

	writeFixture(t, filepath.Join(root, "rep", "go.mod"), "module example.com/rep\n\ngo 1.21\n")
	writeDeclaring(t, filepath.Join(root, "rep"))
	writeFixture(t, filepath.Join(app, "go.mod"), `module example.com/app

go 1.21

require example.com/rep v1.2.3

replace example.com/rep v1.2.3 => ../rep
`)

	fixture := trimpathFixture{dir: app, env: nil, declaring: []string{"example.com/rep"}}
	writeConsumer(t, fixture)

	return fixture
}

// workspaceFixture runs in a module of a go.work that uses a second module
// beside it.
func workspaceFixture(t *testing.T) trimpathFixture {
	t.Helper()

	root := t.TempDir()
	app := filepath.Join(root, "app")

	writeFixture(t, filepath.Join(root, "go.work"), "go 1.21\n\nuse (\n\t./app\n\t./wk\n)\n")
	writeFixture(t, filepath.Join(root, "wk", "go.mod"), "module example.com/wk\n\ngo 1.21\n")
	writeDeclaring(t, filepath.Join(root, "wk"))
	writeFixture(t, filepath.Join(app, "go.mod"), "module example.com/app\n\ngo 1.21\n")
	writeDeclaring(t, filepath.Join(app, "model"))

	fixture := trimpathFixture{
		dir:       app,
		env:       []string{"GOWORK="},
		declaring: []string{"example.com/app/model", "example.com/wk"},
	}
	writeConsumer(t, fixture)

	return fixture
}

// writeProxyModule publishes a module of directiveKinds to a GOPROXY tree.
func writeProxyModule(t *testing.T, proxy, modulePath, version string) {
	t.Helper()

	dir := filepath.Join(proxy, filepath.FromSlash(modulePath), "@v")
	gomod := "module " + modulePath + "\n\ngo 1.21\n"

	writeFixture(t, filepath.Join(dir, "list"), version+"\n")
	writeFixture(t, filepath.Join(dir, version+".info"), `{"Version":"`+version+`","Time":"2026-01-01T00:00:00Z"}`)
	writeFixture(t, filepath.Join(dir, version+".mod"), gomod)

	var archive strings.Builder

	zipped := zip.NewWriter(&archive)
	prefix := modulePath + "@" + version + "/"

	for name, content := range map[string]string{
		"go.mod":   gomod,
		"types.go": fmt.Sprintf(directiveKinds, path.Base(modulePath)),
	} {
		entry, err := zipped.Create(prefix + name)
		require.NoError(t, err)

		_, err = entry.Write([]byte(content))
		require.NoError(t, err)
	}

	require.NoError(t, zipped.Close())
	writeFixture(t, filepath.Join(dir, version+".zip"), archive.String())
}

// fileURL returns the file URL of an absolute directory, which on Windows
// starts with a drive letter rather than a slash.
func fileURL(dir string) string {
	slashed := filepath.ToSlash(dir)
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed
	}

	return "file://" + slashed
}

// writeDeclaring writes a package of directiveKinds named after its directory.
func writeDeclaring(t *testing.T, dir string) {
	t.Helper()

	writeFixture(t, filepath.Join(dir, "types.go"), fmt.Sprintf(directiveKinds, filepath.Base(dir)))
}

func writeConsumer(t *testing.T, fixture trimpathFixture) {
	t.Helper()

	var src strings.Builder

	src.WriteString("package consumer\n\nimport (\n")

	for _, importPath := range fixture.declaring {
		fmt.Fprintf(&src, "\t%q\n", importPath)
	}

	src.WriteString(")\n\nvar (\n")

	for _, importPath := range fixture.declaring {
		fmt.Fprintf(&src, `	%[1]sOptional      = %[1]s.Optional{}
	%[1]sIgnored       = %[1]s.Ignored{}
	%[1]sEnforced      = %[1]s.Enforced{}
	%[1]sOptionalField = %[1]s.OptionalField{Name: ""}
	%[1]sEnforcedField = %[1]s.EnforcedField{}
	%[1]sUnmarked      = %[1]s.Unmarked{}
	%[1]sAliased       = %[1]s.Aliased{}
	%[1]sGeneric       = %[1]s.Generic[string]{}
	%[1]sEmbedding     = %[1]s.Embedding{OptionalField: %[1]s.OptionalField{}}
	%[1]sListed        = %[1]s.Listed{{}}
	%[1]sGrouped       = %[1]s.Grouped{}
`, path.Base(importPath))
	}

	src.WriteString(")\n")

	writeFixture(t, filepath.Join(fixture.dir, "consumer", "consumer.go"), src.String())
	writeIndirect(t, fixture)
}

// writeIndirect writes a package that aliases a type of each declaring package,
// and a package that builds a literal of each alias.
func writeIndirect(t *testing.T, fixture trimpathFixture) {
	t.Helper()

	var through, indirect strings.Builder

	through.WriteString("package through\n\nimport (\n")

	for _, importPath := range fixture.declaring {
		fmt.Fprintf(&through, "\t%q\n", importPath)
	}

	through.WriteString(")\n\ntype (\n")
	indirect.WriteString("package indirect\n\nimport \"example.com/app/through\"\n\nvar (\n")

	for _, importPath := range fixture.declaring {
		name := path.Base(importPath)

		fmt.Fprintf(&through, "\t%s = %s.OptionalField\n", throughAlias(importPath), name)
		fmt.Fprintf(&indirect, "\t%s = through.%s{}\n", name, throughAlias(importPath))
	}

	through.WriteString(")\n")
	indirect.WriteString(")\n")

	writeFixture(t, filepath.Join(fixture.dir, "through", "through.go"), through.String())
	writeFixture(t, filepath.Join(fixture.dir, "indirect", "indirect.go"), indirect.String())
}

// throughAlias names the alias package through declares for the OptionalField
// of a declaring package.
func throughAlias(importPath string) string {
	name := path.Base(importPath)

	return strings.ToUpper(name[:1]) + name[1:] + "Field"
}

// wantImplicit lists what the consumer reports by default once every directive
// of its declaring packages is read. A literal that reaches an optional field
// some other way than by its type's name leaves a required field out as well,
// so one the analyzer skipped is a finding that goes missing.
func wantImplicit(fixture trimpathFixture) []string {
	want := wantFindings(fixture,
		"Enforced is missing field Name",
		"EnforcedField is missing field Note",
		"Unmarked is missing field Name",
		"Aliased is missing field Name",
		"Generic is missing field Name",
		"OptionalField is missing field Name",
		"Embedding is missing field Extra",
	)

	for _, importPath := range fixture.declaring {
		want = append(want,
			"consumer.<anonymous> is missing field Name",
			"through."+throughAlias(importPath)+" is missing field Name",
		)
	}

	return want
}

// wantExplicit lists what the consumer reports under -explicit, where only an
// enforce directive selects a type.
func wantExplicit(fixture trimpathFixture) []string {
	return wantFindings(fixture, "Enforced is missing field Name")
}

// wantFindings qualifies each finding with the name of every declaring package.
func wantFindings(fixture trimpathFixture, findings ...string) []string {
	want := make([]string, 0, len(fixture.declaring)*len(findings))

	for _, importPath := range fixture.declaring {
		for _, finding := range findings {
			want = append(want, path.Base(importPath)+"."+finding)
		}
	}

	return want
}

// diagnosticLine matches a finding a driver prints, capturing its message.
var diagnosticLine = regexp.MustCompile(`(?m)^\S+:\d+:\d+: (.+?)\r?$`)

// driverMessages returns the findings of one driver run in the fixture, and the
// whole output to show beside them. A driver exits non-zero both when the tool
// reports and when the build fails, so a failed run counts as one only where it
// reports nothing.
func driverMessages(t *testing.T, fixture trimpathFixture, args []string) ([]string, string) {
	t.Helper()

	cmd := toolCommand(t, args[0], args[1:]...)

	cmd.Dir = fixture.dir
	cmd.Env = append(trimpathEnv(), fixture.env...)

	output, err := cmd.CombinedOutput()

	matches := diagnosticLine.FindAllStringSubmatch(string(output), -1)
	messages := make([]string, 0, len(matches))

	for _, match := range matches {
		messages = append(messages, match[1])
	}

	if len(messages) == 0 {
		require.NoError(t, err, string(output))
	}

	return messages, string(output)
}

// buildTool builds the command of this checkout.
func buildTool(t *testing.T) string {
	t.Helper()

	tool := filepath.Join(t.TempDir(), "exhaustruct"+executableSuffix())

	build := toolCommand(t, "go", "build", "-o", tool, "./cmd/exhaustruct")

	build.Dir = repositoryRoot(t)

	build.Env = append(os.Environ(), "GOPROXY=off", "GOWORK=off", "GO111MODULE=on")

	output, err := build.CombinedOutput()
	require.NoError(t, err, string(output))

	return tool
}

// trimpathEnv keeps the go command offline, out of any workspace around the
// fixture, and compiling with -trimpath.
func trimpathEnv() []string {
	return append(os.Environ(), "GOPROXY=off", "GOWORK=off", "GO111MODULE=on", "GOFLAGS=-trimpath")
}

func toolCommand(t *testing.T, name string, args ...string) *exec.Cmd {
	t.Helper()

	return exec.CommandContext(t.Context(), name, args...) //nolint:gosec // go from PATH, the tool from buildTool
}

// repositoryRoot returns this module's root. The test binary runs with the
// package directory as its working directory, which -trimpath does not change;
// runtime.Caller would hand back a module-relative path under -trimpath.
func repositoryRoot(t *testing.T) string {
	t.Helper()

	root, err := filepath.Abs("..")
	require.NoError(t, err)

	return root
}

func executableSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}

	return ""
}

func writeFixture(t *testing.T, path, content string) {
	t.Helper()

	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}
