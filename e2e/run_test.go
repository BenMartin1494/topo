package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arm/topo/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun(t *testing.T) {
	container := testutil.StartContainer(t, testutil.DinDContainer)
	topo := buildBinary(t)

	t.Run("runs a one-shot service to completion and tears down", func(t *testing.T) {
		projectDir := t.TempDir()
		composeFile := filepath.Join(projectDir, "compose.yaml")
		composeContent := `
services:
  one-shot:
    image: busybox
    command: ["echo", "hello from topo run"]
`
		require.NoError(t, os.WriteFile(composeFile, []byte(composeContent), 0o600))
		t.Cleanup(func() {
			composeDown(t, composeFile, container.SSHDestination)
		})

		runCmd := exec.Command(topo, "run",
			"--target", container.SSHDestination,
			"--service", "one-shot",
			"--skip-project-checks",
		)
		runCmd.Dir = projectDir
		out, err := runCmd.CombinedOutput()

		require.NoErrorf(t, err, "run failed: %s", out)
		assert.Contains(t, string(out), "hello from topo run")

		assertNoContainersRemain(t, composeFile, container.SSHDestination)
	})
}

func assertNoContainersRemain(t *testing.T, composeFile, sshDestination string) {
	t.Helper()
	cmd := exec.Command("docker", "-H", sshDestination, "compose", "-f", composeFile, "ps", "--all", "--quiet")
	out, err := cmd.CombinedOutput()
	require.NoErrorf(t, err, "ps failed: %s", out)
	assert.Empty(t, strings.TrimSpace(string(out)), "expected no containers, got: %s", out)
}
