package core_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/omarluq/librecode/internal/core"
)

func TestDeltaHomeUsesOverride(t *testing.T) {
	t.Setenv("DELTA_HOME", " ./custom-home ")

	home, err := core.DeltaHome()
	require.NoError(t, err)
	assert.Equal(t, "custom-home", filepath.ToSlash(home))
}

func TestDeltaHomeUsesUserHome(t *testing.T) {
	t.Setenv("DELTA_HOME", "")
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)

	home, err := core.DeltaHome()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(homeDir, core.ConfigDirName), home)
}

func TestProjectConfigDir(t *testing.T) {
	t.Parallel()

	workDir := filepath.Join(string(filepath.Separator), "work")
	assert.Equal(t, filepath.Join(workDir, core.ConfigDirName), core.ProjectConfigDir(workDir))
}
