package terminal

import (
	"github.com/omarluq/librecode/internal/model"
)

func promptDrafts(texts ...string) []promptDraft {
	drafts := make([]promptDraft, len(texts))
	for index := range texts {
		drafts[index] = promptDraft{Text: texts[index], Images: nil}
	}

	return drafts
}

func promptDraftTexts(drafts []promptDraft) []string {
	texts := make([]string, len(drafts))
	for index := range drafts {
		texts[index] = drafts[index].Text
	}

	return texts
}

func newTestModelRegistry(t model.Model) *model.Registry {
	return model.NewRegistryContext(nil, &model.RegistryOptions{
		Model: model.ModelConfig{
			BaseURL: t.BaseURL,
			APIKey:  "test-key",
			Model:   t.ID,
			Headers: t.Headers,
			Compat:  t.Compat,
			API:     t.API,
		},
	})
}
