package terminal

import (
	"context"

	"github.com/gdamore/tcell/v3"

	"github.com/omarluq/librecode/internal/extension"
	"github.com/omarluq/librecode/internal/terminal/extui"
)

const (
	extensionDataAssistantEntryID = "assistant_entry_id"
	extensionDataCached           = "cached"
	extensionDataDetailsJSON      = "details_json"
	extensionDataEntryID          = "entry_id"
	extensionDataError            = "error"
	extensionDataHeight           = "height"
	extensionDataName             = "name"
	extensionDataPromptID         = "prompt_id"
	extensionDataResult           = "result"
	extensionDataSessionID        = "session_id"
	extensionDataText             = "text"
	extensionDataToolArgsJSON     = "arguments_json"
	extensionDataToolCallID       = "tool_call_id"
	extensionDataUserEntryID      = "user_entry_id"
	extensionDataWidth            = "width"
	extensionEventKey             = "key"
	extensionEventModelDelta      = "model_delta"
	extensionEventPromptDone      = "prompt_done"
	extensionEventPromptSubmit    = "prompt_submit"
	extensionEventPromptUser      = "prompt_user_entry"
	extensionEventRender          = "render"
	extensionEventRetryEnd        = "retry_end"
	extensionEventRetryStart      = "retry_start"
	extensionEventResize          = "resize"
	extensionEventStartup         = "startup"
	extensionEventTick            = "tick"
	extensionEventThinkingDelta   = "thinking_delta"
	extensionEventToolEnd         = "tool_end"
	extensionEventToolStart       = "tool_start"
)

func (app *App) runStartupExtensions(_ context.Context) error { return nil }

func (app *App) handleExtensionKey(_ context.Context, _ *tcell.EventKey) (bool, error) {
	return false, nil
}

func (app *App) handleResizeExtensions(_ context.Context) error { return nil }

func (app *App) runRenderExtensions(_ context.Context, _ *extui.Layout) {}

func (app *App) hasExtensionHandlers(_ string) bool { return false }

func (app *App) emitExtensionRuntimeEventOrMessage(_ context.Context, _ string, _ map[string]any) {}

func (app *App) applyPromptSubmitExtensions(
	_ context.Context,
	_ extension.ComposerKeyEvent,
	_ promptDelivery,
) (bool, error) {
	return false, nil
}
