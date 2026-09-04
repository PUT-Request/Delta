package di

import (
	"github.com/samber/do/v2"

	"github.com/omarluq/librecode/internal/model"
)

// ModelService owns the provider/model registry.
type ModelService struct {
	Registry *model.Registry
}

// NewModelService wires the model registry from config.yaml.
func NewModelService(injector do.Injector) (*ModelService, error) {
	configService, err := do.Invoke[*ConfigService](injector)
	if err != nil {
		return nil, err
	}

	ctx, err := applicationContext(injector)
	if err != nil {
		return nil, err
	}

	cfg := configService.Get()

	registry := model.NewRegistryContext(ctx, &model.RegistryOptions{
		ConfigReader: nil,
		Model: model.ModelConfig{
			BaseURL:       cfg.Assistant.BaseURL,
			APIKey:        cfg.Assistant.APIKey,
			Model:         cfg.Assistant.Model,
			ContextWindow: cfg.Assistant.ContextWindow,
			MaxTokens:     cfg.Assistant.MaxTokens,
			Headers:       cfg.Assistant.Headers,
			Compat:        cfg.Assistant.Compat,
			API:           cfg.Assistant.API,
		},
	})

	return &ModelService{Registry: registry}, nil
}
