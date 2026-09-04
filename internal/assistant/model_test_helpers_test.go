package assistant_test

import (
	"github.com/omarluq/librecode/internal/model"
)

func newTestRegistry(config model.ModelConfig) *model.Registry {
	return model.NewRegistryContext(nil, &model.RegistryOptions{
		Model: config,
	})
}
