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
	ConfigReader ConfigReader `json:"-"`
	Model        ModelConfig  `json:"model"`
}

// ModelConfig holds the single custom model configuration from config.yaml.
type ModelConfig struct {
	BaseURL       string            `json:"base_url"`
	APIKey        string            `json:"api_key"`
	Model         string            `json:"model"`
	ContextWindow int               `json:"context_window,omitempty"`
	MaxTokens     int               `json:"max_tokens,omitempty"`
	Headers       map[string]string `json:"headers,omitempty"`
	Compat        map[string]any    `json:"compat,omitempty"`
	API           string            `json:"api,omitempty"`
}

// Registry loads models from config and resolves provider request auth.
type Registry struct {
	config    ModelConfig
	models    []Model
	lock      sync.RWMutex
}

// NewRegistryContext creates a registry from config.yaml model settings.
func NewRegistryContext(_ context.Context, options *RegistryOptions) *Registry {
	config := options.Model
	models := buildModelsFromConfig(config)
	registry := &Registry{
		config: config,
		models: models,
	}
	return registry
}

func buildModelsFromConfig(config ModelConfig) []Model {
	if config.Model == "" {
		return []Model{}
	}

	api := config.API
	if api == "" {
		api = "openai-completions"
	}

	name := config.Model

	return []Model{
		{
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
		},
	}
}

// Refresh reloads models from config.
func (registry *Registry) Refresh() {
	registry.lock.Lock()
	defer registry.lock.Unlock()
	registry.models = buildModelsFromConfig(registry.config)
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

// HasAuth reports whether the custom model has an API key configured.
func (registry *Registry) HasAuth(_ string) bool {
	registry.lock.RLock()
	defer registry.lock.RUnlock()
	return registry.config.APIKey != ""
}

// RequestAuth returns auth for a model request.
func (registry *Registry) RequestAuth(_ string) RequestAuth {
	registry.lock.RLock()
	config := registry.config
	registry.lock.RUnlock()

	if config.APIKey == "" {
		return RequestAuth{APIKey: "", Error: "missing API key", OK: false}
	}

	return RequestAuth{
		Headers: cloneStringMap(config.Headers),
		APIKey:  config.APIKey,
		Error:   "",
		OK:      true,
	}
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
	registry.models = buildModelsFromConfig(config)
}
