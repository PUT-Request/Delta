package di

import (
	"testing"

	"github.com/samber/do/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewModelServiceWiresRegistryFromConfig(t *testing.T) {
	t.Parallel()

	cfg := testServiceConfig()
	cfg.Assistant.BaseURL = "https://example.test/v1"
	cfg.Assistant.APIKey = "test-key"
	cfg.Assistant.Model = "test-model"
	cfg.Assistant.API = "openai-completions"
	cfg.Assistant.Headers = map[string]string{"X-Test": "value"}

	injector := do.New()
	provideTestApplicationContext(injector)
	do.ProvideValue(injector, &ConfigService{cfg: cfg, path: "", interactive: false})

	service, err := NewModelService(injector)
	require.NoError(t, err)
	require.NotNil(t, service.Registry)

	models := service.Registry.All()
	require.Len(t, models, 1)
	assert.Equal(t, "test-model", models[0].ID)
	assert.Equal(t, "https://example.test/v1", models[0].BaseURL)
	assert.Equal(t, "custom", models[0].Provider)

	assert.True(t, service.Registry.HasAuth("custom"))
	requestAuth := service.Registry.RequestAuth("custom")
	assert.True(t, requestAuth.OK)
	assert.Equal(t, "test-key", requestAuth.APIKey)
}

func TestNewModelServiceReturnsDependencyErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		prepare func(do.Injector)
		name    string
	}{
		{prepare: provideTestApplicationContext, name: "config"},
		{name: "application context", prepare: func(injector do.Injector) {
			do.ProvideValue(injector, &ConfigService{cfg: testServiceConfig(), path: "", interactive: false})
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			injector := do.New()
			test.prepare(injector)

			service, err := NewModelService(injector)
			require.Error(t, err)
			assert.Nil(t, service)
		})
	}
}
