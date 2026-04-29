package operation_test

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/arm/topo/internal/deploy/command"
	"github.com/arm/topo/internal/deploy/operation"
	"github.com/arm/topo/internal/deploy/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDockerCompose(t *testing.T) {
	t.Run("Run", func(t *testing.T) {
		testutil.RequireDocker(t)

		t.Run("executes docker compose command with compose file", func(t *testing.T) {
			tmpDir := t.TempDir()
			composeFilePath := filepath.Join(tmpDir, "compose.yaml")
			composeFileContent := `
services:
  test-service:
    image: alpine:latest
`
			testutil.RequireWriteFile(t, composeFilePath, composeFileContent)
			var buf bytes.Buffer
			op := operation.NewDockerCompose("", composeFilePath, command.LocalHost, []string{"config", "--services"})

			err := op.Run(&buf)

			require.NoError(t, err)
			assert.Contains(t, buf.String(), "test-service")
		})
	})
}

func TestNewDockerComposeBuild(t *testing.T) {
	op := operation.NewDockerComposeBuild("/path/to/compose.yaml", command.LocalHost)

	t.Run("Description", func(t *testing.T) {
		got := op.Description()

		assert.Equal(t, "Build images", got)
	})
}

func TestNewDockerComposePull(t *testing.T) {
	op := operation.NewDockerComposePull("/path/to/compose.yaml", command.LocalHost)

	t.Run("Description", func(t *testing.T) {
		got := op.Description()

		assert.Equal(t, "Pull images", got)
	})

	t.Run("Run", func(t *testing.T) {
		testutil.RequireDocker(t)

		t.Run("skips services that have a build context", func(t *testing.T) {
			tmpDir := t.TempDir()
			composeFilePath := filepath.Join(tmpDir, "compose.yaml")
			composeFileContent := `
services:
  locally-built:
    build:
      context: .
      dockerfile_inline: "FROM alpine:latest"
    image: this-image-does-not-exist-on-docker-hub
`
			testutil.RequireWriteFile(t, composeFilePath, composeFileContent)
			var buf bytes.Buffer
			op := operation.NewDockerComposePull(composeFilePath, command.LocalHost)

			err := op.Run(&buf)

			require.NoError(t, err)
		})
	})
}

func TestNewDockerComposeRunOnce(t *testing.T) {
	op := operation.NewDockerComposeRunOnce("/path/to/compose.yaml", command.LocalHost, "benchmark")

	t.Run("Description includes the service name", func(t *testing.T) {
		assert.Equal(t, "Run service (benchmark)", op.Description())
	})
}

func TestNewDockerComposeDown(t *testing.T) {
	op := operation.NewDockerComposeDown("/path/to/compose.yaml", command.LocalHost)

	t.Run("Description", func(t *testing.T) {
		assert.Equal(t, "Remove containers", op.Description())
	})
}

func TestNewDockerComposeRun(t *testing.T) {
	opDefault := operation.NewDockerComposeUp("/path/to/compose.yaml", command.LocalHost, operation.RecreateModeDefault)

	t.Run("Description", func(t *testing.T) {
		got := opDefault.Description()

		assert.Equal(t, "Start services", got)
	})

	opForce := operation.NewDockerComposeUp("/path/to/compose.yaml", command.LocalHost, operation.RecreateModeForce)

	t.Run("Description with --force-recreate", func(t *testing.T) {
		got := opForce.Description()

		assert.Equal(t, "Start services", got)
	})
}
