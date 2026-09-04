package assistant

import (
	"context"
	"log/slog"

	"github.com/omarluq/librecode/internal/provider"
)

func (runtime *Runtime) emitProviderRequest(_ context.Context, _ *CompletionRequest, _ int) {}

func (runtime *Runtime) emitProviderResponse(
	_ context.Context,
	_ *CompletionRequest,
	_ int,
	_ *CompletionResult,
) {
}

func (runtime *Runtime) emitProviderError(ctx context.Context, request *CompletionRequest, attempt int, err error) {
	if request == nil || err == nil {
		return
	}

	if runtime.logger != nil {
		attributes := []any{
			slog.String("provider", request.Model.Provider),
			slog.String("model", request.Model.ID),
			slog.String("api", request.Model.API),
			slog.Int("attempt", attempt),
			slog.String("error", err.Error()),
		}
		if code, ok := providerFailureCode(err); ok {
			attributes = append(attributes, slog.String("provider_code", code))
		}

		if requestID := providerErrorContextString(err, provider.ProviderRequestIDContextKey); requestID != "" {
			attributes = append(attributes, slog.String("provider_request_id", requestID))
		}

		if responseID := providerErrorContextString(err, provider.ProviderResponseIDContextKey); responseID != "" {
			attributes = append(attributes, slog.String("provider_response_id", responseID))
		}

		runtime.logger.WarnContext(ctx, "provider request failed", attributes...)
	}
}
