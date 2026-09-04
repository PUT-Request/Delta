package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	registryTestBaseURL = "https://example.test/v1"
	registryTestAPIKey  = "test-key"
	registryTestHeader  = "X-Test"
	registryTestHeaderV = "yes"
	registryTestModelID = "my-model"
	registryTestCompat  = "mode"
)

func TestNewRegistryContextBuildsConfiguredModel(t *testing.T) {
	t.Parallel()

	registry := NewRegistryContext(t.Context(), &RegistryOptions{
		ConfigReader: nil,
		Model: ModelConfig{
			BaseURL: registryTestBaseURL,
			APIKey:  registryTestAPIKey,
			Model:   registryTestModelID,
			Headers: map[string]string{registryTestHeader: registryTestHeaderV},
			Compat:  map[string]any{registryTestCompat: "base"},
		},
	})

	models := registry.All()
	require.Len(t, models, 1)

	configured := models[0]
	assert.Equal(t, "custom", configured.Provider)
	assert.Equal(t, registryTestModelID, configured.ID)
	assert.Equal(t, registryTestModelID, configured.Name)
	assert.Equal(t, "openai-completions", configured.API)
	assert.Equal(t, registryTestBaseURL, configured.BaseURL)
	assert.Equal(t, []InputMode{InputText, InputImage}, configured.Input)
	assert.Equal(t, Cost{}, configured.Cost)
	assert.Zero(t, configured.ContextWindow)
	assert.Zero(t, configured.MaxTokens)
	assert.False(t, configured.Reasoning)
	assert.Equal(t, map[string]string{registryTestHeader: registryTestHeaderV}, configured.Headers)
	assert.Equal(t, map[string]any{registryTestCompat: "base"}, configured.Compat)
	assert.Nil(t, configured.ThinkingLevelMap)
}

func TestRegistryHasNoModelsWithoutConfiguredModel(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		config ModelConfig
	}{
		{name: "zero config", config: ModelConfig{}},
		{name: "api without model id", config: ModelConfig{API: "openai-responses"}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			registry := NewRegistryContext(t.Context(), &RegistryOptions{Model: testCase.config})

			assert.Empty(t, registry.All())
			assert.Empty(t, registry.Available())
		})
	}
}

func TestBuildModelsFromConfigPreservesExplicitAPI(t *testing.T) {
	t.Parallel()

	models := buildModelsFromConfig(ModelConfig{
		BaseURL: registryTestBaseURL,
		APIKey:  registryTestAPIKey,
		Model:   registryTestModelID,
		API:     "openai-responses",
	})

	require.Len(t, models, 1)
	assert.Equal(t, "openai-responses", models[0].API)
	assert.Equal(t, registryTestModelID, models[0].Name)
}

func TestRegistryAccessorsCloneInternalState(t *testing.T) {
	t.Parallel()

	registry := NewRegistryContext(t.Context(), &RegistryOptions{
		Model: ModelConfig{
			BaseURL: registryTestBaseURL,
			APIKey:  registryTestAPIKey,
			Model:   registryTestModelID,
			Headers: map[string]string{registryTestHeader: registryTestHeaderV},
			Compat:  map[string]any{registryTestCompat: "base"},
		},
	})

	models := registry.All()
	require.Len(t, models, 1)
	models[0].Provider = "mutated"
	models[0].Headers[registryTestHeader] = "mutated"
	models[0].Compat[registryTestCompat] = "mutated"

	internal := registry.All()
	require.Len(t, internal, 1)
	assert.Equal(t, "custom", internal[0].Provider)
	assert.Equal(t, registryTestHeaderV, internal[0].Headers[registryTestHeader])
	assert.Equal(t, "base", internal[0].Compat[registryTestCompat])
}

func TestRegistrySetModelAndRefreshReload(t *testing.T) {
	t.Parallel()

	registry := NewRegistryContext(t.Context(), &RegistryOptions{
		Model: ModelConfig{Model: registryTestModelID, APIKey: registryTestAPIKey},
	})
	require.Len(t, registry.All(), 1)

	registry.SetModel(ModelConfig{})
	assert.Empty(t, registry.All())

	registry.SetModel(ModelConfig{
		Model: "replacement", APIKey: registryTestAPIKey, API: "openai-responses",
	})
	models := registry.All()
	require.Len(t, models, 1)
	assert.Equal(t, "replacement", models[0].ID)
	assert.Equal(t, "openai-responses", models[0].API)

	registry.Refresh()
	models = registry.All()
	require.Len(t, models, 1)
	assert.Equal(t, "replacement", models[0].ID)
}

func TestRegistryErrorsRemainNilWithoutDiscovery(t *testing.T) {
	t.Parallel()

	registry := NewRegistryContext(t.Context(), &RegistryOptions{})
	require.NoError(t, registry.Error())
	require.NoError(t, registry.ConfigError())
	require.NoError(t, registry.DiscoveryError())
}

func TestRegistryRequestAuthBranches(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		config    ModelConfig
		wantOK    bool
		wantKey   string
		wantError string
	}{
		{
			name: "configured key and headers",
			config: ModelConfig{
				BaseURL: registryTestBaseURL,
				APIKey:  registryTestAPIKey,
				Model:   registryTestModelID,
				Headers: map[string]string{registryTestHeader: registryTestHeaderV},
			},
			wantOK:  true,
			wantKey: registryTestAPIKey,
		},
		{
			name:      "missing api key",
			config:    ModelConfig{BaseURL: registryTestBaseURL, Model: registryTestModelID},
			wantOK:    false,
			wantKey:   "",
			wantError: "missing API key",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			registry := NewRegistryContext(t.Context(), &RegistryOptions{Model: testCase.config})

			assert.Equal(t, testCase.wantOK, registry.HasAuth("custom"))

			auth := registry.RequestAuth("custom")
			assert.Equal(t, testCase.wantOK, auth.OK)
			assert.Equal(t, testCase.wantKey, auth.APIKey)
			if testCase.wantError != "" {
				assert.Contains(t, auth.Error, testCase.wantError)
			}
		})
	}
}

func TestRegistryRequestAuthIgnoresProviderAndContext(t *testing.T) {
	t.Parallel()

	registry := NewRegistryContext(t.Context(), &RegistryOptions{
		Model: ModelConfig{
			BaseURL: registryTestBaseURL,
			APIKey:  registryTestAPIKey,
			Model:   registryTestModelID,
			Headers: map[string]string{registryTestHeader: registryTestHeaderV},
		},
	})

	for _, provider := range []string{"custom", "unrelated", ""} {
		auth := registry.RequestAuth(provider)
		require.True(t, auth.OK)
		assert.Equal(t, registryTestAPIKey, auth.APIKey)
		assert.Equal(t, map[string]string{registryTestHeader: registryTestHeaderV}, auth.Headers)

		contextAuth := registry.RequestAuthContext(t.Context(), provider)
		require.True(t, contextAuth.OK)
		assert.Equal(t, auth, contextAuth)
	}
}

func TestRegistryRequestAuthClonesHeaders(t *testing.T) {
	t.Parallel()

	registry := NewRegistryContext(t.Context(), &RegistryOptions{
		Model: ModelConfig{
			BaseURL: registryTestBaseURL,
			APIKey:  registryTestAPIKey,
			Model:   registryTestModelID,
			Headers: map[string]string{registryTestHeader: registryTestHeaderV},
		},
	})

	first := registry.RequestAuth("custom")
	require.True(t, first.OK)
	first.Headers[registryTestHeader] = "changed"

	second := registry.RequestAuth("custom")
	require.True(t, second.OK)
	assert.Equal(t, registryTestHeaderV, second.Headers[registryTestHeader])
}
