// Package testutil provides shared test helpers for internal packages.
package testutil

import (
	"context"
	"testing"

	"github.com/omarluq/librecode/internal/auth"
)

// NewAuthStorage creates simplified auth storage with a test API key.
func NewAuthStorage(_ *testing.T, _ map[string]auth.Credential) *auth.Storage {
	storage := auth.NewStorage(context.Background(), "TEST_API_KEY")
	storage.SetRuntimeAPIKey("test-key")
	return storage
}
