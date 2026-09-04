package auth_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/omarluq/librecode/internal/auth"
)

func apiKeyCredential(key string) auth.Credential {
	return auth.Credential{Type: auth.CredentialTypeAPIKey, Key: key}
}

func TestStorageReadsAPIKeyFromEnvironment(t *testing.T) {
	t.Setenv("LIBRECODE_TEST_API_KEY", "env-secret")

	storage := auth.NewStorage(t.Context(), "LIBRECODE_TEST_API_KEY")

	key, found := storage.APIKey()
	require.True(t, found)
	assert.Equal(t, "env-secret", key)
	assert.True(t, storage.HasAuth())
	assert.Equal(t, auth.Status{Source: auth.SourceStored, Configured: true}, storage.AuthStatus())
}

func TestStorageIgnoresEnvironmentWithoutMatchingEnvKey(t *testing.T) {
	t.Setenv("LIBRECODE_TEST_API_KEY", "env-secret")

	storage := auth.NewStorage(t.Context(), "LIBRECODE_TEST_UNSET_ENV_KEY")

	_, found := storage.APIKey()
	assert.False(t, found)
	assert.False(t, storage.HasAuth())
	assert.Equal(t, auth.Status{Configured: false}, storage.AuthStatus())
}

func TestStorageWithoutCredentialsHasNoAuth(t *testing.T) {
	t.Parallel()

	storage := auth.NewStorage(t.Context(), "")

	_, found := storage.APIKey()
	assert.False(t, found)
	assert.False(t, storage.HasAuth())
	assert.Equal(t, auth.Status{Configured: false}, storage.AuthStatus())
}

func TestStorageRuntimeAPIKeyBeatsEnvironment(t *testing.T) {
	t.Setenv("LIBRECODE_TEST_API_KEY", "env-secret")

	storage := auth.NewStorage(t.Context(), "LIBRECODE_TEST_API_KEY")
	storage.SetRuntimeAPIKey("runtime-secret")

	key, found := storage.APIKey()
	require.True(t, found)
	assert.Equal(t, "runtime-secret", key)

	require.NoError(t, storage.Remove(t.Context()))

	key, found = storage.APIKey()
	require.True(t, found)
	assert.Equal(t, "env-secret", key)
}

func TestStorageStoredCredentialBeatsEnvironment(t *testing.T) {
	t.Setenv("LIBRECODE_TEST_API_KEY", "env-secret")

	storage := auth.NewStorage(t.Context(), "LIBRECODE_TEST_API_KEY")
	credential := apiKeyCredential("stored-secret")
	require.NoError(t, storage.Set(t.Context(), &credential))

	key, found := storage.APIKey()
	require.True(t, found)
	assert.Equal(t, "stored-secret", key)
}

func TestStorageEmptyStoredCredentialDefersToEnvironment(t *testing.T) {
	t.Setenv("LIBRECODE_TEST_API_KEY", "env-secret")

	storage := auth.NewStorage(t.Context(), "LIBRECODE_TEST_API_KEY")
	emptyCredential := apiKeyCredential("")
	require.NoError(t, storage.Set(t.Context(), &emptyCredential))

	key, found := storage.APIKey()
	require.True(t, found)
	assert.Equal(t, "env-secret", key)
}

func TestStorageSetRemoveLifecycle(t *testing.T) {
	t.Parallel()

	storage := auth.NewStorage(t.Context(), "")

	assert.False(t, storage.HasAuth())
	assert.Equal(t, auth.Status{Configured: false}, storage.AuthStatus())

	err := storage.Set(t.Context(), nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "credential is required")

	credential := apiKeyCredential("sk-123")
	require.NoError(t, storage.Set(t.Context(), &credential))

	key, found := storage.APIKey()
	require.True(t, found)
	assert.Equal(t, "sk-123", key)
	assert.True(t, storage.HasAuth())
	assert.Equal(t, auth.Status{Source: auth.SourceStored, Configured: true}, storage.AuthStatus())

	require.NoError(t, storage.Remove(t.Context()))

	_, found = storage.APIKey()
	assert.False(t, found)
	assert.False(t, storage.HasAuth())
	assert.Equal(t, auth.Status{Configured: false}, storage.AuthStatus())
}

func TestStorageRuntimeAPIKeyOverridesStoredCredential(t *testing.T) {
	t.Parallel()

	storage := auth.NewStorage(t.Context(), "")
	credential := apiKeyCredential("stored-secret")
	require.NoError(t, storage.Set(t.Context(), &credential))

	storage.SetRuntimeAPIKey("runtime-secret")

	key, found := storage.APIKey()
	require.True(t, found)
	assert.Equal(t, "runtime-secret", key)
	assert.Equal(t, auth.Status{Source: auth.SourceStored, Configured: true}, storage.AuthStatus())
}

func TestStorageSetResolvesEnvironmentReferencedKey(t *testing.T) {
	t.Setenv("LIBRECODE_TEST_STORED_KEY_REF", "resolved-secret")

	storage := auth.NewStorage(t.Context(), "")
	credential := apiKeyCredential("LIBRECODE_TEST_STORED_KEY_REF")
	require.NoError(t, storage.Set(t.Context(), &credential))

	key, found := storage.APIKey()
	require.True(t, found)
	assert.Equal(t, "resolved-secret", key)
}
