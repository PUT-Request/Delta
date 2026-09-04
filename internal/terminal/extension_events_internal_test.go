package terminal

import (
	"context"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/omarluq/librecode/internal/extension"
)

func TestExtensionEventDispatchIsInert(t *testing.T) {
	t.Parallel()

	app := newRenderTestApp(t)

	assert.False(t, app.hasExtensionHandlers(extensionEventTick))
	assert.False(t, app.hasExtensionHandlers("missing"))

	consumed, err := app.handleExtensionKey(t.Context(), tcell.NewEventKey(tcell.KeyRune, "x", tcell.ModNone))
	require.NoError(t, err)
	assert.False(t, consumed)

	consumed, err = app.applyPromptSubmitExtensions(t.Context(), extension.ComposerKeyEvent{}, promptDelivery(""))
	require.NoError(t, err)
	assert.False(t, consumed)

	require.NoError(t, app.runStartupExtensions(t.Context()))
	require.NoError(t, app.handleResizeExtensions(t.Context()))

	app.emitExtensionRuntimeEventOrMessage(t.Context(), extensionEventTick, map[string]any{})
	app.runRenderExtensions(t.Context(), nil)
}

func TestExtensionPromptSubmitKeepsHostDelivery(t *testing.T) {
	t.Parallel()

	app := newRenderTestApp(t)
	app.working = true
	app.composerBuffer.SetText("later")

	_, err := app.submit(t.Context(), tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModShift))
	require.NoError(t, err)
	assert.True(t, app.composerDraftEmpty())
	assert.Equal(t, []string{"later"}, promptDraftTexts(app.queuedMessages))
	assert.Empty(t, app.steeringMessages)
}

func TestTerminalKeyEventFallsBackToTcellName(t *testing.T) {
	t.Parallel()

	keyEvent := terminalKeyEvent(tcell.NewEventKey(tcell.KeyF1, "", tcell.ModNone))

	if keyEvent.Key == "" {
		t.Fatal("key event name should not be empty")
	}
}

func TestExtensionPromptSubmitRevalidatesSlashDraftWithImages(t *testing.T) {
	t.Parallel()

	app := newRenderTestApp(t)
	app.composerBuffer.SetText("/model")
	app.composerImages = []imageAttachment{{
		Name: testImageAttachmentName, MIMEType: clipboardImageMIME, Data: []byte{1}, Width: 1, Height: 1,
	}}

	shouldQuit, err := app.submit(context.Background())
	require.NoError(t, err)
	assert.False(t, shouldQuit)
	assert.Equal(t, "/model", app.composerBuffer.TextValue())
	assert.Len(t, app.composerImages, 1)
	assert.Equal(t, "slash commands do not accept image attachments", app.statusMessage)
}
