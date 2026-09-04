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

	var models []model.ModelConfig
	for _, entry := range cfg.Assistant.Models {
		models = append(models, model.ModelConfig{
			BaseURL:       entry.BaseURL,
			APIKey:        entry.APIKey,
			Model:         entry.Model,
			Name:          entry.Name,
			ContextWindow: entry.ContextWindow,
			MaxTokens:     entry.MaxTokens,
			API:           entry.API,
			Headers:       entry.Headers,
			Compat:        entry.Compat,
		})
	}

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
		Models: models,
	})

	return &ModelService{Registry: registry}, nil
}
