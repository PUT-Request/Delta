package di_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/omarluq/librecode/internal/di"
)

func TestDatabaseServicePrefersProjectLibrecodeDatabase(t *testing.T) {
	home := t.TempDir()
	cwd := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("DELTA_HOME", filepath.Join(home, ".delta"))
	t.Chdir(cwd)

	projectPath := filepath.Join(cwd, ".delta", "librecode.db")
	require.NoError(t, os.MkdirAll(filepath.Dir(projectPath), 0o700))
	require.NoError(t, os.WriteFile(projectPath, nil, 0o600))

	container, err := di.NewContainer(context.Background(), "", di.ConfigOverrides{Interactive: false})
	require.NoError(t, err)
	t.Cleanup(func() {
		require.True(t, container.ShutdownWithContext(context.Background()).Succeed)
	})

	databaseService, err := container.DatabaseService()
	require.NoError(t, err)

	assert.Equal(t, projectPath, databaseService.Path())
}
