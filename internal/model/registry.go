package model

import (
	"context"
	"sync"
)

// ConfigReader reads model registry configuration from database-backed runtime documents.
type ConfigReader interface {
	Read() (content []byte, found bool, err error)
}

// RegistryOptions configures a model registry.
type RegistryOptions struct {
	ConfigReader ConfigReader  `json:"-"`
	Model        ModelConfig   `json:"model"`
	Models       []ModelConfig `json:"models,omitempty"`
}

// ModelConfig holds a single model configuration from config.yaml.
type ModelConfig struct {
	BaseURL       string            `json:"base_url"`
	APIKey        string            `json:"api_key"`
	Model         string            `json:"model"`
	ContextWindow int               `json:"context_window,omitempty"`
	MaxTokens     int               `json:"max_tokens,omitempty"`
	Headers       map[string]string `json:"headers,omitempty"`
	Compat        map[string]any    `json:"compat,omitempty"`
	API           string            `json:"api,omitempty"`
	Name          string            `json:"name,omitempty"`
}

// Registry loads models from config and resolves provider request auth.
type Registry struct {
	models []Model
	config ModelConfig
	lock   sync.RWMutex
}

// NewRegistryContext creates a registry from config.yaml model settings.
func NewRegistryContext(_ context.Context, options *RegistryOptions) *Registry {
	models := buildAllModels(options)
	config := options.Model
	if len(options.Models) > 0 {
		config = options.Models[0]
	}
	registry := &Registry{
		models: models,
		config: config,
	}
	return registry
}

func buildAllModels(options *RegistryOptions) []Model {
	var all []Model

	for _, cfg := range options.Models {
		all = append(all, buildOneModel(cfg))
	}

	if len(all) == 0 && options.Model.Model != "" {
		all = append(all, buildOneModel(options.Model))
	}

	return all
}

func buildOneModel(config ModelConfig) Model {
	api := config.API
	if api == "" {
		api = "openai-completions"
	}

	name := config.Name
	if name == "" {
		name = config.Model
	}

	return Model{
		Provider:      "custom",
		ID:            config.Model,
		Name:          name,
		API:           api,
		BaseURL:       config.BaseURL,
		Input:         []InputMode{InputText, InputImage},
		Cost:          Cost{Input: 0, Output: 0, CacheRead: 0, CacheWrite: 0},
		ContextWindow: config.ContextWindow,
		MaxTokens:     config.MaxTokens,
		Reasoning:     false,
		Headers:       cloneStringMap(config.Headers),
		Compat:        cloneAnyMap(config.Compat),
	}
}

// Refresh reloads models from config.
func (registry *Registry) Refresh() {
	registry.lock.Lock()
	defer registry.lock.Unlock()
	registry.models = buildOneModelList(registry.config)
}

func buildOneModelList(config ModelConfig) []Model {
	if config.Model == "" {
		return []Model{}
	}
	return []Model{buildOneModel(config)}
}

// Error returns nil (no discovery/config errors in simplified mode).
func (registry *Registry) Error() error {
	return nil
}

// ConfigError returns nil.
func (registry *Registry) ConfigError() error {
	return nil
}

// DiscoveryError returns nil.
func (registry *Registry) DiscoveryError() error {
	return nil
}

// All returns all known models.
func (registry *Registry) All() []Model {
	registry.lock.RLock()
	defer registry.lock.RUnlock()
	return cloneModels(registry.models)
}

// Available returns all models (always available when config is set).
func (registry *Registry) Available() []Model {
	return registry.All()
}

// HasAuth reports whether any model has an API key configured.
func (registry *Registry) HasAuth(_ string) bool {
	registry.lock.RLock()
	defer registry.lock.RUnlock()
	return registry.config.APIKey != ""
}

// RequestAuth returns auth for a model request.
func (registry *Registry) RequestAuth(provider string) RequestAuth {
	registry.lock.RLock()
	defer registry.lock.RUnlock()

	if registry.config.APIKey != "" {
		return RequestAuth{
			Headers: cloneStringMap(registry.config.Headers),
			APIKey:  registry.config.APIKey,
			Error:   "",
			OK:      true,
		}
	}

	return RequestAuth{APIKey: "", Error: "missing API key", OK: false}
}

// RequestAuthContext returns auth (no OAuth refresh needed).
func (registry *Registry) RequestAuthContext(_ context.Context, provider string) RequestAuth {
	return registry.RequestAuth(provider)
}

// SetModel updates the model configuration and rebuilds the model list.
func (registry *Registry) SetModel(config ModelConfig) {
	registry.lock.Lock()
	defer registry.lock.Unlock()
	registry.config = config
	registry.models = buildOneModelList(config)
}
