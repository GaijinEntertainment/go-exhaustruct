package main

import (
	"os"
	"os/exec"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const runMainEnv = "EXHAUSTRUCT_TEST_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(runMainEnv) == "1" {
		main()
		os.Exit(0)
	}

	m.Run()
}

func runMain(t *testing.T, args ...string) string {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), os.Args[0], args...) //nolint:gosec // re-executes this test binary

	cmd.Env = append(os.Environ(), runMainEnv+"=1")

	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "output: %s", out)

	return string(out)
}

func TestVersionFlag(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		give string
	}{
		{name: "single dash", give: "-V"},
		{name: "double dash", give: "--V"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, "exhaustruct version "+mainVersion()+"\n", runMain(t, tt.give))
		})
	}
}

// TestVersionFlagFull pins the go vet -vettool protocol: go vet keys its cache
// on this exact line, which x/tools prints.
func TestVersionFlagFull(t *testing.T) {
	t.Parallel()

	exe, err := os.Executable()
	require.NoError(t, err)

	want := "^" + regexp.QuoteMeta(exe) + " version devel comments-go-here buildID=[0-9a-f]{64}\n$"
	assert.Regexp(t, want, runMain(t, "-V=full"))
}
