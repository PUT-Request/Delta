// Package mcp implements MCP client support for connecting to MCP servers
// via Streamable HTTP and Stdio transports.
package mcp

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/samber/oops"

	"github.com/omarluq/librecode/internal/config"
)

// ServerConnection represents a connected MCP server.
type ServerConnection struct {
	Name   string
	Client *client.Client
	Config config.MCPServerConfig
	Tools  []mcp.Tool
}

// Manager manages MCP server connections loaded on startup.
type Manager struct {
	connections []*ServerConnection
	logger      *slog.Logger
	lock        sync.RWMutex
}

// NewManager creates a new MCP manager.
func NewManager(logger *slog.Logger) *Manager {
	return &Manager{
		connections: []*ServerConnection{},
		logger:      logger,
	}
}

// ConnectAll connects to all configured MCP servers in the background.
func (m *Manager) ConnectAll(ctx context.Context, servers []config.MCPServerConfig) {
	for _, server := range servers {
		go m.connectServer(ctx, server)
	}
}

func (m *Manager) connectServer(ctx context.Context, serverConfig config.MCPServerConfig) {
	m.logger.Info("connecting to MCP server", "name", serverConfig.Name, "type", serverConfig.Name)

	var c *client.Client
	var err error

	switch serverConfig.Type {
	case "stdio":
		c, err = m.connectStdio(ctx, serverConfig)
	case "streamable-http":
		c, err = m.connectStreamableHTTP(ctx, serverConfig)
	default:
		m.logger.Error("unknown MCP server type", "name", serverConfig.Name, "type", serverConfig.Type)
		return
	}

	if err != nil {
		m.logger.Error("failed to connect to MCP server", "name", serverConfig.Name, "error", err)
		return
	}

	// Initialize the connection
	initRequest := mcp.InitializeRequest{}
	initRequest.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initRequest.Params.ClientInfo = mcp.Implementation{
		Name:    "delta",
		Version: "1.0.0",
	}

	_, err = c.Initialize(ctx, initRequest)
	if err != nil {
		m.logger.Error("failed to initialize MCP server", "name", serverConfig.Name, "error", err)
		c.Close()
		return
	}

	// List available tools
	toolsRequest := mcp.ListToolsRequest{}
	toolsResponse, err := c.ListTools(ctx, toolsRequest)
	if err != nil {
		m.logger.Warn("failed to list tools from MCP server", "name", serverConfig.Name, "error", err)
	}

	conn := &ServerConnection{
		Name:   serverConfig.Name,
		Client: c,
		Config: serverConfig,
		Tools:  toolsResponse.Tools,
	}

	m.lock.Lock()
	m.connections = append(m.connections, conn)
	m.lock.Unlock()

	m.logger.Info("connected to MCP server", "name", serverConfig.Name, "tools", len(toolsResponse.Tools))
}

func (m *Manager) connectStdio(_ context.Context, serverConfig config.MCPServerConfig) (*client.Client, error) {
	// Build environment slice from config
	env := make([]string, 0, len(serverConfig.Env))
	for key, value := range serverConfig.Env {
		env = append(env, key+"="+value)
	}

	cmdTransport := transport.NewCommandWithEnv(serverConfig.Command, env, serverConfig.Args...)

	c := client.NewClient(cmdTransport)
	return c, nil
}

func (m *Manager) connectStreamableHTTP(_ context.Context, serverConfig config.MCPServerConfig) (*client.Client, error) {
	httpTransport, err := transport.NewStreamableHTTP(serverConfig.URL)
	if err != nil {
		return nil, oops.In("mcp").Code("http_transport").Wrapf(err, "create HTTP transport for %s", serverConfig.Name)
	}

	c := client.NewClient(httpTransport)
	return c, nil
}

// Connections returns all established MCP server connections.
func (m *Manager) Connections() []*ServerConnection {
	m.lock.RLock()
	defer m.lock.RUnlock()

	result := make([]*ServerConnection, len(m.connections))
	copy(result, m.connections)
	return result
}

// GetTools returns all tools from all connected MCP servers.
func (m *Manager) GetTools() []mcp.Tool {
	m.lock.RLock()
	defer m.lock.RUnlock()

	var tools []mcp.Tool
	for _, conn := range m.connections {
		tools = append(tools, conn.Tools...)
	}
	return tools
}

// CallTool calls a tool on the appropriate MCP server.
func (m *Manager) CallTool(ctx context.Context, toolName string, arguments map[string]any) (*mcp.CallToolResult, error) {
	m.lock.RLock()
	defer m.lock.RUnlock()

	for _, conn := range m.connections {
		for _, tool := range conn.Tools {
			if tool.Name == toolName {
				request := mcp.CallToolRequest{
					Params: mcp.CallToolParams{
						Name:      toolName,
						Arguments: arguments,
					},
				}
				return conn.Client.CallTool(ctx, request)
			}
		}
	}

	return nil, fmt.Errorf("tool %q not found in any connected MCP server", toolName)
}

// Shutdown closes all MCP server connections.
func (m *Manager) Shutdown(ctx context.Context) {
	m.lock.Lock()
	defer m.lock.Unlock()

	for _, conn := range m.connections {
		m.logger.Info("disconnecting MCP server", "name", conn.Name)
		if err := conn.Client.Close(); err != nil {
			m.logger.Error("failed to close MCP connection", "name", conn.Name, "error", err)
		}
	}

	m.connections = nil
}
