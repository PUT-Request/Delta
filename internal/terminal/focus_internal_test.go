package terminal

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/stretchr/testify/assert"

	"github.com/omarluq/librecode/internal/terminal/panel"
	"github.com/omarluq/librecode/internal/tui"
)

func TestFocusStatePrioritizesPanel(t *testing.T) {
	t.Parallel()

	app := newRenderTestApp(t)
	assert.Equal(t, focusKindComposer, app.focusState().Kind)

	app.openModelPanel()
	panelFocus := app.focusState()
	assert.Equal(t, focusKindPanel, panelFocus.Kind)
	assert.Equal(t, string(panelModel), panelFocus.PanelKind)
	assert.True(t, panelFocus.Exclusive)
}

func TestFocusedPanelSelectsAndComposerStaysQuiet(t *testing.T) {
	t.Parallel()

	const (
		firstPanelItem  = "one"
		secondPanelItem = "two"
	)

	app := newRenderTestApp(t)
	app.openPanel(panel.New(panelModel, "Models", "", []tui.ListItem{
		{Value: firstPanelItem, Title: firstPanelItem, Description: "", Meta: ""},
		{Value: secondPanelItem, Title: secondPanelItem, Description: "", Meta: ""},
	}, true))
	selected := app.panel.SelectedIndex()

	app.composerBuffer.SetText("draft")
	pressTerminalKey(t, app, tcell.KeyDown, "")

	assert.Equal(t, selected+1, app.panel.SelectedIndex())
	assert.Equal(t, "draft", app.composerBuffer.TextValue())
}
