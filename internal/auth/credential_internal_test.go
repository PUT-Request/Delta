package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveStoredKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "empty", value: "", want: ""},
		{name: "whitespace only", value: " \t\n ", want: ""},
		{name: "plain key returned unchanged", value: "sk-123", want: "sk-123"},
		{name: "plain key trims surrounding whitespace", value: "  sk-123  ", want: "sk-123"},
		{name: "unset env reference falls back to literal", value: "LIBRECODE_UNSET_KEY_REF", want: "LIBRECODE_UNSET_KEY_REF"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.want, resolveStoredKey(test.value))
		})
	}
}

func TestResolveStoredKeyReadsReferencedEnvironmentVariable(t *testing.T) {
	t.Setenv("LIBRECODE_STORED_PROVIDER_KEY", "env-secret")

	assert.Equal(t, "env-secret", resolveStoredKey("LIBRECODE_STORED_PROVIDER_KEY"))
	assert.Equal(t, "env-secret", resolveStoredKey("  LIBRECODE_STORED_PROVIDER_KEY  "))
}

func TestCredentialAPIKeyValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		credential Credential
		want       string
		found      bool
	}{
		{
			name:       "api key",
			credential: Credential{Type: CredentialTypeAPIKey, Key: "sk-123"},
			want:       "sk-123",
			found:      true,
		},
		{
			name:       "empty key",
			credential: Credential{Type: CredentialTypeAPIKey, Key: ""},
			want:       "",
			found:      false,
		},
		{
			name:       "whitespace key",
			credential: Credential{Type: CredentialTypeAPIKey, Key: "  "},
			want:       "",
			found:      false,
		},
		{
			name:       "non api key type",
			credential: Credential{Type: CredentialType("custom"), Key: "sk-123"},
			want:       "",
			found:      false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			value, found := test.credential.apiKeyValue()
			assert.Equal(t, test.want, value)
			assert.Equal(t, test.found, found)
		})
	}
}

func TestCredentialAPIKeyValueResolvesStoredEnvReference(t *testing.T) {
	t.Setenv("LIBRECODE_STORED_PROVIDER_KEY", "env-secret")

	credential := Credential{Type: CredentialTypeAPIKey, Key: "LIBRECODE_STORED_PROVIDER_KEY"}

	value, found := credential.apiKeyValue()
	assert.True(t, found)
	assert.Equal(t, "env-secret", value)
}

func TestCredentialHasSecretMaterial(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		credential Credential
		want       bool
	}{
		{
			name:       "api key",
			credential: Credential{Type: CredentialTypeAPIKey, Key: "secret"},
			want:       true,
		},
		{
			name:       "empty api key",
			credential: Credential{Type: CredentialTypeAPIKey, Key: ""},
			want:       false,
		},
		{
			name:       "whitespace api key",
			credential: Credential{Type: CredentialTypeAPIKey, Key: " \t\n "},
			want:       false,
		},
		{
			name:       "non api key type",
			credential: Credential{Type: CredentialType("custom"), Key: "secret"},
			want:       false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.want, test.credential.hasSecretMaterial())
		})
	}
}

func TestParseCredentials(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		content string
		want    map[string]Credential
		wantErr bool
	}{
		{
			name: "empty content",
			want: map[string]Credential{},
		},
		{
			name:    "whitespace only content",
			content: "  \n\t ",
			want:    map[string]Credential{},
		},
		{
			name:    "valid single credential",
			content: `{"custom":{"type":"api_key","key":"sk-123"}}`,
			want:    map[string]Credential{"custom": {Type: CredentialTypeAPIKey, Key: "sk-123"}},
		},
		{
			name:    "valid multiple credentials",
			content: `{"custom":{"type":"api_key","key":"sk-1"},"secondary":{"type":"api_key","key":"sk-2"}}`,
			want: map[string]Credential{
				"custom":    {Type: CredentialTypeAPIKey, Key: "sk-1"},
				"secondary": {Type: CredentialTypeAPIKey, Key: "sk-2"},
			},
		},
		{
			name:    "malformed json",
			content: `{`,
			want:    map[string]Credential{},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			credentials, err := parseCredentials([]byte(test.content))
			if test.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, test.want, credentials)
		})
	}
}
