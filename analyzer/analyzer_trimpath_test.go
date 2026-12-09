package analyzer_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTrimpathExportData guards the reported case end to end: the compiler
// records a module-relative filename for the imported type, so the run only
// stays silent when the analyzer resolves that name. It builds the vet tool
// from this checkout and runs it over a fresh module.
func TestTrimpathExportData(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("builds the vet tool and runs the go command")
	}

	goCommand, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go command unavailable")
	}

	tool := filepath.Join(t.TempDir(), "exhaustruct"+executableSuffix())

	build := toolCommand(t, goCommand, "build", "-o", tool, "./cmd/exhaustruct")

	build.Dir = repositoryRoot(t)

	build.Env = commandEnv()

	buildOutput, err := build.CombinedOutput()
	require.NoError(t, err, string(buildOutput))

	module := t.TempDir()
	writeFixture(t, filepath.Join(module, "go.mod"), "module example.com/repro\n\ngo 1.21\n")
	writeFixture(t, filepath.Join(module, "model", "model.go"), `package model

//exhaustruct:optional
type Filter struct{ Name string }

//exhaustruct:ignore
type Ignored struct{ Name string }

type Unmarked struct{ Name string }
`)
	writeFixture(t, filepath.Join(module, "consumer", "consumer.go"), `package consumer

import "example.com/repro/model"

var First = model.Filter{}
var Second = model.Unmarked{}
var Third = model.Ignored{}
`)

	vet := toolCommand(t, goCommand, "vet", "-vettool="+tool, "./consumer/")

	vet.Dir = module

	vet.Env = append(commandEnv(), "GOFLAGS=-trimpath")

	output, err := vet.CombinedOutput()
	require.Error(t, err, "the unmarked literal must still be reported")

	assert.NotContains(t, string(output), "Filter is missing field Name")
	assert.NotContains(t, string(output), "Ignored is missing field Name")
	assert.Contains(t, string(output), "Unmarked is missing field Name")
}

// toolCommand runs the go command from PATH against this checkout.
func toolCommand(t *testing.T, name string, args ...string) *exec.Cmd {
	t.Helper()

	return exec.CommandContext(t.Context(), name, args...) //nolint:gosec // the go command comes from PATH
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

// commandEnv pins the go command to this module and keeps it offline.
func commandEnv() []string {
	return append(os.Environ(), "GOPROXY=off", "GOWORK=off", "GO111MODULE=on")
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
