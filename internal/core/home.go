package core

import (
	"os"
	"path/filepath"
	"strings"
)

const deltaHomeEnv = "DELTA_HOME"

// DeltaHome returns the user-level delta home directory.
//
// DELTA_HOME overrides the default ~/.delta location. The returned path
// is cleaned and may be relative only when the caller explicitly configured a
// relative DELTA_HOME.
func DeltaHome() (string, error) {
	if home := strings.TrimSpace(os.Getenv(deltaHomeEnv)); home != "" {
		return filepath.Clean(normalizeResourcePath(home)), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", coreError(err, "resolve user home directory")
	}

	return filepath.Join(home, ConfigDirName), nil
}

// ProjectConfigDir returns the project-local delta directory for cwd.
func ProjectConfigDir(cwd string) string {
	return filepath.Join(cwd, ConfigDirName)
}
