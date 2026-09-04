package di

import (
	"context"
	"os"
	"path/filepath"

	"github.com/samber/do/v2"
	"github.com/samber/oops"

	"github.com/omarluq/librecode/internal/auth"
	"github.com/omarluq/librecode/internal/core"
)

// AuthService owns provider credential storage.
type AuthService struct {
	Storage *auth.Storage
}

// NewAuthService wires simplified auth storage.
func NewAuthService(injector do.Injector) (*AuthService, error) {
	configService, err := do.Invoke[*ConfigService](injector)
	if err != nil {
		return nil, err
	}

	cfg := configService.Get()

	ctx := context.Background()
	envKey := "DELTA_API_KEY"
	storage := auth.NewStorage(ctx, envKey)

	// If API key is in config, set it as runtime
	if cfg.Assistant.APIKey != "" {
		storage.SetRuntimeAPIKey(cfg.Assistant.APIKey)
	}

	return &AuthService{Storage: storage}, nil
}

func projectDataPath(filename string) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", oops.In("config").Code("cwd").Wrapf(err, "resolve current directory")
	}

	return filepath.Join(core.ProjectConfigDir(cwd), filename), nil
}

func userDataPath(filename string) (string, error) {
	home, err := core.DeltaHome()
	if err != nil {
		return "", oops.In("config").Code("delta_home").Wrapf(err, "resolve delta home")
	}

	return filepath.Join(home, filename), nil
}

func fileExists(path string) bool {
	if path == "" {
		return false
	}

	_, err := os.Stat(path)

	return err == nil
}
