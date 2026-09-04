package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/omarluq/librecode/internal/config"
)

func TestLoadPrefersProjectDeltaConfig(t *testing.T) {
	home := t.TempDir()
	cwd := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("DELTA_HOME", filepath.Join(home, ".delta"))
	t.Chdir(cwd)

	writeConfig(t, filepath.Join(cwd, ".delta", "config.yaml"), "app:\n  env: test\n")

	cfg := config.Load("").MustGet()
	assert.Equal(t, "test", cfg.App.Env)
}

func TestLoadRejectsInvalidDatabaseConfig(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name:     "negative busy timeout",
			content:  "database:\n  busy_timeout: -1s\n",
			expected: "database.busy_timeout cannot be negative",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertLoadError(t, testCase.content, testCase.expected)
		})
	}
}

func TestLoadMCPConfig(t *testing.T) {
	home := t.TempDir()
	cwd := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("DELTA_HOME", filepath.Join(home, ".delta"))
	t.Chdir(cwd)

	writeConfig(t, filepath.Join(cwd, ".delta", "config.yaml"), `mcp:
  servers:
    - name: filesystem
      type: stdio
      command: npx
      args:
        - -y
        - "@modelcontextprotocol/server-filesystem"
        - /tmp
    - name: remote-tools
      type: streamable-http
      url: http://localhost:8080/mcp
`)

	cfg := config.Load("").MustGet()
	require.Len(t, cfg.MCP.Servers, 2)

	assert.Equal(t, "filesystem", cfg.MCP.Servers[0].Name)
	assert.Equal(t, "stdio", cfg.MCP.Servers[0].Type)
	assert.Equal(t, "npx", cfg.MCP.Servers[0].Command)
	assert.Equal(t, []string{"-y", "@modelcontextprotocol/server-filesystem", "/tmp"}, cfg.MCP.Servers[0].Args)

	assert.Equal(t, "remote-tools", cfg.MCP.Servers[1].Name)
	assert.Equal(t, "streamable-http", cfg.MCP.Servers[1].Type)
	assert.Equal(t, "http://localhost:8080/mcp", cfg.MCP.Servers[1].URL)
}

func TestLoadRejectsMCPServerMissingName(t *testing.T) {
	assertLoadError(t, "mcp:\n  servers:\n    - type: stdio\n      command: echo\n", "mcp.servers name is required")
}

func TestLoadRejectsMCPServerMissingCommand(t *testing.T) {
	assertLoadError(t, "mcp:\n  servers:\n    - name: test\n      type: stdio\n", "command is required for stdio")
}

func TestLoadRejectsMCPServerMissingURL(t *testing.T) {
	assertLoadError(t, "mcp:\n  servers:\n    - name: test\n      type: streamable-http\n", "url is required for streamable-http")
}

func TestLoadRejectsMCPServerInvalidType(t *testing.T) {
	assertLoadError(t, "mcp:\n  servers:\n    - name: test\n      type: invalid\n", "type must be stdio or streamable-http")
}

func assertLoadError(t *testing.T, content, expected string) {
	t.Helper()

	configPath := filepath.Join(t.TempDir(), "config.yaml")
	writeConfig(t, configPath, content)

	result := config.Load(configPath)
	assert.True(t, result.IsError())
	assert.ErrorContains(t, result.Error(), expected)
}

func writeConfig(t *testing.T, path, content string) {
	t.Helper()

	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}
