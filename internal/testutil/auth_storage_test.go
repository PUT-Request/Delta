package testutil_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/omarluq/librecode/internal/testutil"
)

func TestNewAuthStorageProvidesRuntimeAPIKey(t *testing.T) {
	t.Parallel()

	storage := testutil.NewAuthStorage(t, nil)

	key, found := storage.APIKey()
	require.True(t, found)
	require.Equal(t, "test-key", key)
}
