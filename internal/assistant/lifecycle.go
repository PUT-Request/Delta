package assistant

import (
	"context"

	"github.com/omarluq/librecode/internal/assistant/lifecyclepayload"
	"github.com/omarluq/librecode/internal/contextwindow"
	"github.com/omarluq/librecode/internal/database"
	"github.com/omarluq/librecode/internal/model"
)

type promptTurnLifecycle struct {
	runtime     *Runtime
	sessionID   string
	userEntryID string
	ended       bool
}

func newPromptTurnLifecycle(
	runtime *Runtime,
	sessionID string,
	userEntryID string,
) *promptTurnLifecycle {
	return &promptTurnLifecycle{
		runtime:     runtime,
		sessionID:   sessionID,
		userEntryID: userEntryID,
		ended:       false,
	}
}

func (lifecycle *promptTurnLifecycle) dispatchEnd(
	ctx context.Context,
	assistantEntryID string,
	cached bool,
	usage *model.TokenUsage,
) {
	if lifecycle == nil || lifecycle.ended {
		return
	}

	lifecycle.ended = true
	lifecycle.runtime.dispatchTurnEndLifecycle(
		ctx,
		lifecycle.sessionID,
		lifecycle.userEntryID,
		assistantEntryID,
		cached,
		usage,
	)
}

func (lifecycle *promptTurnLifecycle) dispatchError(ctx context.Context, err error) {
	if lifecycle == nil || lifecycle.ended || err == nil {
		return
	}

	lifecycle.ended = true
	lifecycle.runtime.dispatchTurnErrorLifecycle(ctx, lifecycle.sessionID, lifecycle.userEntryID, err)
}

func (runtime *Runtime) dispatchMessageAppend(_ context.Context, _ *database.EntryEntity) {}

func (runtime *Runtime) dispatchTurnStartLifecycle(
	_ context.Context,
	_ string,
	_ *PromptRequest,
	_ string,
	_ *string,
) {
}

func (runtime *Runtime) dispatchTurnEndLifecycle(
	_ context.Context,
	_ string,
	_ string,
	_ string,
	_ bool,
	_ *model.TokenUsage,
) {
}

func (runtime *Runtime) dispatchTurnErrorLifecycle(
	_ context.Context,
	_ string,
	_ string,
	_ error,
) {
}

func (runtime *Runtime) dispatchContextBuild(
	_ context.Context,
	_ string,
	_ string,
	_ *contextwindow.Base,
	_ *contextwindow.BuildResult,
) error {
	return nil
}

func (runtime *Runtime) dispatchToolCallLifecycle(_ context.Context, _ *ToolCallEvent) error {
	return nil
}

func (runtime *Runtime) dispatchToolResultLifecycle(_ context.Context, _ *ToolEvent) error {
	return nil
}

func lifecyclePromptRequest(request *PromptRequest) *lifecyclepayload.PromptRequest {
	if request == nil {
		return &lifecyclepayload.PromptRequest{}
	}

	attachments := make([]map[string]any, len(request.Images))
	for index := range request.Images {
		attachments[index] = imageMetadata(request.Images[index])
	}

	return &lifecyclepayload.PromptRequest{
		ParentEntryID: request.ParentEntryID,
		Attachments:   attachments,
		CWD:           request.CWD,
		Name:          request.Name,
		SessionID:     request.SessionID,
		Text:          request.Text,
		ResumeLatest:  request.ResumeLatest,
	}
}
