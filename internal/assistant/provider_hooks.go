package assistant

import (
	"context"
	"maps"
	"strings"

	"github.com/omarluq/librecode/internal/llm"
)

func blockedProviderHeaderNames() map[string]struct{} {
	return map[string]struct{}{
		"authorization":       {},
		"cookie":              {},
		"proxy-authorization": {},
		"x-api-key":           {},
		"api-key":             {},
	}
}

func (runtime *Runtime) dispatchProviderRequestHook(
	_ context.Context,
	input *llm.HookInput,
) (llm.HookOutput, error) {
	if input == nil {
		return llm.HookOutput{Payload: nil, Headers: nil}, nil
	}

	output := llm.HookOutput{
		Payload: cloneAnyMap(input.Payload),
		Headers: cloneStringMap(input.Headers),
	}

	return output, nil
}

func mergeProviderHeaders(headers, additions map[string]string) map[string]string {
	merged := cloneStringMap(headers)
	maps.Copy(merged, additions)

	return merged
}

func redactedHeaders(headers map[string]string) map[string]string {
	redacted := make(map[string]string, len(headers))
	for key, value := range headers {
		if _, blocked := blockedProviderHeaderNames()[strings.ToLower(strings.TrimSpace(key))]; blocked {
			redacted[key] = "[redacted]"

			continue
		}

		redacted[key] = value
	}

	return redacted
}
