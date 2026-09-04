package auth

import (
	"context"
	"encoding/json"
	"os"
	"strings"

	"github.com/samber/oops"
)

// CredentialType identifies the stored credential kind.
type CredentialType string

const (
	// CredentialTypeAPIKey stores a provider API key.
	CredentialTypeAPIKey CredentialType = "api_key"
)

// Source describes where a provider credential is configured.
type Source string

const (
	// SourceStored comes from auth.json.
	SourceStored Source = "stored"
	// SourceRuntime comes from a process-only override.
	SourceRuntime Source = "runtime"
	// SourceEnvironment comes from an environment variable.
	SourceEnvironment Source = "environment"
)

// Credential stores an API key credential.
type Credential struct {
	Type CredentialType `json:"type"`
	Key  string         `json:"key,omitempty"`
}

// Status reports whether auth exists without revealing secrets.
type Status struct {
	Source      Source `json:"source,omitempty"`
	Label       string `json:"label,omitempty"`
	Configured  bool   `json:"configured"`
}

// Storage provides credential lookup with stored, runtime, and env sources.
type Storage struct {
	credentials map[string]Credential
	envKey      string
	lock        *storageLock
}

type storageLock struct {
	mu interface{ Lock(); Unlock(); RLock(); RUnlock() }
}

// NewStorage creates credential storage for a single custom provider.
func NewStorage(_ context.Context, envKey string) *Storage {
	return &Storage{
		credentials: map[string]Credential{},
		envKey:      envKey,
	}
}

// SetRuntimeAPIKey sets a process-only provider API key.
func (storage *Storage) SetRuntimeAPIKey(apiKey string) {
	storage.credentials["custom"] = Credential{Type: CredentialTypeAPIKey, Key: apiKey}
}

// APIKey resolves the API key from stored, environment, or runtime sources.
func (storage *Storage) APIKey() (string, bool) {
	// Check stored credentials
	if cred, ok := storage.credentials["custom"]; ok && cred.Key != "" {
		resolved := resolveStoredKey(cred.Key)
		if resolved != "" {
			return resolved, true
		}
	}

	// Check environment variable
	if storage.envKey != "" {
		if value := strings.TrimSpace(os.Getenv(storage.envKey)); value != "" {
			return value, true
		}
	}

	return "", false
}

// HasAuth reports whether any source can provide auth.
func (storage *Storage) HasAuth() bool {
	_, ok := storage.APIKey()
	return ok
}

// Set stores a provider credential.
func (storage *Storage) Set(_ context.Context, credential *Credential) error {
	if credential == nil {
		return oops.In("auth").Code("nil_credential").Errorf("credential is required")
	}

	storage.credentials["custom"] = *credential
	return nil
}

// Remove deletes the stored credential.
func (storage *Storage) Remove(_ context.Context) error {
	delete(storage.credentials, "custom")
	return nil
}

// AuthStatus reports credential availability without exposing values.
func (storage *Storage) AuthStatus() Status {
	if _, ok := storage.APIKey(); ok {
		return Status{Source: SourceStored, Configured: true}
	}

	return Status{Source: "", Configured: false}
}

func resolveStoredKey(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}

	if envValue := strings.TrimSpace(os.Getenv(trimmed)); envValue != "" {
		return envValue
	}

	return trimmed
}

func parseCredentials(content []byte) (map[string]Credential, error) {
	if strings.TrimSpace(string(content)) == "" {
		return map[string]Credential{}, nil
	}

	credentials := map[string]Credential{}
	if err := json.Unmarshal(content, &credentials); err != nil {
		return map[string]Credential{}, oops.In("auth").Code("parse").Wrapf(err, "parse credentials")
	}

	return credentials, nil
}
