package assistant

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/omarluq/librecode/internal/llm"
	"github.com/omarluq/librecode/internal/model"
)

const (
	providerHookOriginalKey   = "original"
	providerHookOriginalValue = "value"
	providerHookTestModelID   = "test-model"
)

func TestProviderRequestHookPassthroughClonesPayloadAndHeaders(t *testing.T) {
	t.Parallel()

	runtime := newRuntimeFromDeps(nil)
	input := &llm.HookInput{
		MaxTokens:       0,
		ProviderOptions: map[string]any{"cwd": "/work"},
		Payload:         map[string]any{providerHookOriginalKey: providerHookOriginalValue},
		Headers:         map[string]string{"authorization": "Bearer secret"},
		SessionID:       "session-1",
		ThinkingLevel:   "off",
		Model:           llm.ModelRef{Provider: "test-provider", ID: providerHookTestModelID},
		Attempt:         1,
	}

	result, err := runtime.dispatchProviderRequestHook(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, providerHookOriginalValue, result.Payload[providerHookOriginalKey])
	assert.Equal(t, "Bearer secret", result.Headers["authorization"])
	assert.NotSame(t, input.Payload, result.Payload)
	assert.NotSame(t, input.Headers, result.Headers)

	result.Payload["mutated"] = true
	assert.NotContains(t, input.Payload, "mutated")
}

func TestProviderRequestHookNilInputReturnsEmptyOutput(t *testing.T) {
	t.Parallel()

	result, err := newRuntimeFromDeps(nil).dispatchProviderRequestHook(context.Background(), nil)

	require.NoError(t, err)
	assert.Nil(t, result.Payload)
	assert.Nil(t, result.Headers)
}

func TestRedactedHeadersBlocksSensitiveHeaders(t *testing.T) {
	t.Parallel()

	redacted := redactedHeaders(map[string]string{
		"Authorization": "Bearer secret",
		"X-Custom":      "value",
	})

	assert.Equal(t, "[redacted]", redacted["Authorization"])
	assert.Equal(t, "value", redacted["X-Custom"])
}

func TestMergeProviderHeadersCopiesBothSides(t *testing.T) {
	t.Parallel()

	merged := mergeProviderHeaders(
		map[string]string{"a": "1", "b": "2"},
		map[string]string{"b": "changed", "c": "3"},
	)

	assert.Equal(t, map[string]string{"a": "1", "b": "changed", "c": "3"}, merged)
}

func providerHookTestRequest() *CompletionRequest {
	return &CompletionRequest{
		Identity:           emptyRequestIdentity(),
		MaxTokens:          0,
		OnEvent:            nil,
		OnProviderObserve:  nil,
		OnProviderResponse: nil,
		OnRoundCheckpoint:  nil,
		OnProviderRequest:  nil,
		ToolRegistry:       nil,
		ExecuteTools:       nil,
		SessionID:          "session-1",
		SystemPrompt:       "",
		ThinkingLevel:      "off",
		CWD:                "/work",
		Auth:               model.RequestAuth{Headers: map[string]string{}, APIKey: "", Error: "", OK: true},
		Messages:           nil,
		Usage:              model.EmptyTokenUsage(),
		Model: model.Model{
			ThinkingLevelMap: nil,
			Headers:          nil,
			Compat:           nil,
			Provider:         "test-provider",
			ID:               providerHookTestModelID,
			Name:             providerHookTestModelID,
			API:              "openai-completions",
			BaseURL:          "",
			Input:            nil,
			Cost:             model.Cost{Input: 0, Output: 0, CacheRead: 0, CacheWrite: 0},
			ContextWindow:    0,
			MaxTokens:        0,
			Reasoning:        false,
		},
		ProviderAttempt:        1,
		DisableTools:           false,
		ToolSideEffectsStarted: false,
	}
}

func testProviderHookLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
