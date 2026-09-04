package terminal

import (
	"testing"

	"github.com/omarluq/librecode/internal/model"
)

func TestEnsureCurrentModel(t *testing.T) {
	t.Parallel()

	const testGPT5Model = "gpt-5"

	models := ensureCurrentModel(nil, testProviderOpenAI, testGPT5Model)
	if got, want := len(models), 1; got != want {
		t.Fatalf("len(models) = %d, want %d", got, want)
	}

	if got, want := models[0].Provider, testProviderOpenAI; got != want {
		t.Fatalf("models[0].Provider = %q, want %q", got, want)
	}

	if got, want := models[0].ID, testGPT5Model; got != want {
		t.Fatalf("models[0].ID = %q, want %q", got, want)
	}

	models = ensureCurrentModel(models, promptSendTestProvider, promptSendTestModel)
	if got, want := len(models), 2; got != want {
		t.Fatalf("len(models) after second call = %d, want %d", got, want)
	}

	if got, want := models[1].Provider, promptSendTestProvider; got != want {
		t.Fatalf("models[1].Provider = %q, want %q", got, want)
	}
}

func TestModelPanelListsConfiguredModelAndSelection(t *testing.T) {
	t.Parallel()

	app := newRenderTestApp(t)
	app.cfg = promptSendTestConfig()
	app.cfg.Assistant.Provider = "custom"
	app.models = model.NewRegistryContext(t.Context(), &model.RegistryOptions{
		Model: model.ModelConfig{
			BaseURL: "https://example.invalid/v1",
			APIKey:  "test-key",
			Model:   promptSendTestModel,
			Headers: nil,
			Compat:  nil,
			API:     "openai-completions",
		},
	})

	app.openModelPanel()

	if got, want := app.selectedPanelKind, panelModel; got != want {
		t.Fatalf("selectedPanelKind = %q, want %q", got, want)
	}

	if app.panel == nil || app.panel.Kind != panelModel {
		t.Fatal("model panel should be open")
	}

	items := app.panel.Items()
	if len(items) != 1 {
		t.Fatalf("panel items = %d, want 1: %#v", len(items), items)
	}

	if got, want := items[0].Value, "custom/"+promptSendTestModel; got != want {
		t.Fatalf("panel item value = %q, want %q", got, want)
	}

	app.applyModelSelection(items[0].Value)

	if got, want := app.currentModel(), promptSendTestModel; got != want {
		t.Fatalf("currentModel = %q, want %q", got, want)
	}

	if app.sessionID != "" {
		t.Fatal("render test app should not persist model settings without a session")
	}

	app.cycleModel(1)

	if got, want := app.currentModel(), promptSendTestModel; got != want {
		t.Fatalf("cycleModel should wrap the single model, got %q", got)
	}
}

func TestAvailableModelsIncludesCurrentModel(t *testing.T) {
	t.Parallel()

	app := newRenderTestApp(t)
	app.cfg = promptSendTestConfig()
	app.models = model.NewRegistryContext(t.Context(), &model.RegistryOptions{
		Model: model.ModelConfig{
			BaseURL: "https://example.invalid/v1",
			APIKey:  "test-key",
			Model:   promptSendTestModel,
			Headers: nil,
			Compat:  nil,
			API:     "openai-completions",
		},
	})

	models := app.availableModels()
	if len(models) != 2 {
		t.Fatalf("len(availableModels) = %d, want configured plus current model", len(models))
	}

	if got, want := models[len(models)-1].Provider, promptSendTestProvider; got != want {
		t.Fatalf("availableModels should include the current provider, got %q", got)
	}
}
