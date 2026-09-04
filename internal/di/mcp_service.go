package di

import (
	"github.com/samber/do/v2"

	"github.com/omarluq/librecode/internal/mcp"
)

// MCPService owns the MCP client manager.
type MCPService struct {
	Manager *mcp.Manager
}

// NewMCPService wires MCP server connections from config.yaml.
func NewMCPService(injector do.Injector) (*MCPService, error) {
	configService, err := do.Invoke[*ConfigService](injector)
	if err != nil {
		return nil, err
	}

	loggerService, err := do.Invoke[*LoggerService](injector)
	if err != nil {
		return nil, err
	}

	cfg := configService.Get()
	manager := mcp.NewManager(loggerService.SlogLogger)

	// Connect to MCP servers in background on startup
	if len(cfg.MCP.Servers) > 0 {
		ctx, err := applicationContext(injector)
		if err != nil {
			return nil, err
		}

		manager.ConnectAll(ctx, cfg.MCP.Servers)
	}

	return &MCPService{Manager: manager}, nil
}
