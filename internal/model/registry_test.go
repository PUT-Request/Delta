package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/omarluq/librecode/internal/model"
)

const (
	registryTestBaseURL = "https://example.test/v1"
	registryTestAPIKey  = "test-key"
	registryTestModelID = "my-model"
)

func TestRegistryResolvesConfiguredProviderModel(t *testing.T) {
	t.Parallel()

	registry := model.NewRegistryContext(t.Context(), &model.RegistryOptions{
		ConfigReader: nil,
		Model: model.ModelConfig{
			BaseURL: registryTestBaseURL,
			APIKey:  registryTestAPIKey,
			Model:   registryTestModelID,
			Headers: map[string]string{"X-Test": "yes"},
			Compat:  map[string]any{"mode": "base"},
		},
	})

	require.NoError(t, registry.Error())
	require.NoError(t, registry.ConfigError())
	require.NoError(t, registry.DiscoveryError())
	require.True(t, registry.HasAuth("custom"))

	all := registry.All()
	require.Len(t, all, 1)
	assert.Equal(t, "custom", all[0].Provider)
	assert.Equal(t, registryTestModelID, all[0].ID)
	assert.Equal(t, "openai-completions", all[0].API)
	assert.Equal(t, registryTestBaseURL, all[0].BaseURL)

	available := registry.Available()
	require.Len(t, available, 1)
	assert.Equal(t, "custom", available[0].Provider)

	auth := registry.RequestAuth("custom")
	require.True(t, auth.OK)
	assert.Equal(t, registryTestAPIKey, auth.APIKey)
	assert.Equal(t, map[string]string{"X-Test": "yes"}, auth.Headers)

	contextAuth := registry.RequestAuthContext(t.Context(), "custom")
	require.True(t, contextAuth.OK)
	assert.Equal(t, registryTestAPIKey, contextAuth.APIKey)
}

func TestRegistryRequestAuthRequiresConfiguredKey(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		config    model.ModelConfig
		wantOK    bool
		wantError string
	}{
		{
			name:      "no model configured",
			config:    model.ModelConfig{},
			wantOK:    false,
			wantError: "missing API key",
		},
		{
			name: "model without api key",
			config: model.ModelConfig{
				BaseURL: registryTestBaseURL,
				Model:   registryTestModelID,
			},
			wantOK:    false,
			wantError: "missing API key",
		},
		{
			name: "model with api key",
			config: model.ModelConfig{
				BaseURL: registryTestBaseURL,
				APIKey:  registryTestAPIKey,
				Model:   registryTestModelID,
			},
			wantOK: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			registry := model.NewRegistryContext(t.Context(), &model.RegistryOptions{
				Model: testCase.config,
			})

			auth := registry.RequestAuth("custom")
			assert.Equal(t, testCase.wantOK, auth.OK)
			if testCase.wantError != "" {
				assert.Contains(t, auth.Error, testCase.wantError)
			}
		})
	}
}

func TestRegistrySetModelRebuildsModels(t *testing.T) {
	t.Parallel()

	registry := model.NewRegistryContext(t.Context(), &model.RegistryOptions{
		Model: model.ModelConfig{Model: registryTestModelID, APIKey: registryTestAPIKey},
	})
	require.Len(t, registry.All(), 1)

	registry.SetModel(model.ModelConfig{})
	assert.Empty(t, registry.All())
	assert.False(t, registry.HasAuth("custom"))

	registry.SetModel(model.ModelConfig{
		Model: "replacement", APIKey: registryTestAPIKey, API: "openai-responses",
	})
	replaced := registry.All()
	require.Len(t, replaced, 1)
	assert.Equal(t, "replacement", replaced[0].ID)
	assert.Equal(t, "openai-responses", replaced[0].API)
}
