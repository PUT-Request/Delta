package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestModelsAreEqualComparesProviderAndID(t *testing.T) {
	t.Parallel()

	base := Model{Provider: "custom", ID: "my-model"}
	same := Model{Provider: "custom", ID: "my-model"}
	differentID := Model{Provider: "custom", ID: "other"}
	differentProvider := Model{Provider: "other", ID: "my-model"}

	assert.True(t, ModelsAreEqual(&base, &same))
	assert.False(t, ModelsAreEqual(&base, &differentID))
	assert.False(t, ModelsAreEqual(&base, &differentProvider))
}

func TestCloneModelDeepCopiesMapsAndSlices(t *testing.T) {
	t.Parallel()

	thinking := "max"
	model := Model{
		ThinkingLevelMap: map[ThinkingLevel]*string{ThinkingMax: &thinking},
		Headers:          map[string]string{"X-Test": "yes"},
		Compat:           map[string]any{"mode": "base"},
		Input:            []InputMode{InputText},
	}

	cloned := cloneModel(&model)
	cloned.ThinkingLevelMap[ThinkingMax] = nil
	cloned.Headers["X-Test"] = "changed"
	cloned.Compat["mode"] = "changed"
	cloned.Input[0] = InputImage

	requireNotNil(t, model.ThinkingLevelMap[ThinkingMax])
	assert.Equal(t, "max", *model.ThinkingLevelMap[ThinkingMax])
	assert.Equal(t, "yes", model.Headers["X-Test"])
	assert.Equal(t, "base", model.Compat["mode"])
	assert.Equal(t, []InputMode{InputText}, model.Input)
}

func requireNotNil(t *testing.T, value *string) {
	t.Helper()

	if value == nil {
		t.Fatal("expected non-nil pointer")
	}
}

func TestCloneThinkingMapCopiesPointedValues(t *testing.T) {
	t.Parallel()

	original := "low"
	mapped := map[ThinkingLevel]*string{ThinkingLow: &original}
	cloned := cloneThinkingMap(mapped)

	requireNotNil(t, cloned[ThinkingLow])
	*cloned[ThinkingLow] = "high"

	assert.Equal(t, "low", original)
}
