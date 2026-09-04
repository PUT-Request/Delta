package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProviderDisplayNamesIncludesOnlyCustom(t *testing.T) {
	t.Parallel()

	names := providerDisplayNames()
	assert.Equal(t, "Custom OpenAI-Compatible", names["custom"])
	assert.Len(t, names, 1)
}
