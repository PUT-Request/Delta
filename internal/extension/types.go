// Package extension provides minimal stub types for terminal UI types
// that were previously part of the full Lua extension host.
package extension

// BufferState describes an extension-visible mutable runtime buffer.
type BufferState struct {
	Metadata map[string]any  `json:"metadata"`
	Blocks   []BufferBlock   `json:"blocks"`
	Name     string          `json:"name"`
	Text     string          `json:"text"`
	Label    string          `json:"label"`
	Chars    []string        `json:"chars"`
	Cursor   int             `json:"cursor"`
}

// BufferBlock describes one generic structured item inside a runtime buffer.
type BufferBlock struct {
	Metadata  map[string]any `json:"metadata"`
	CreatedAt string         `json:"created_at"`
	ID        string         `json:"id"`
	Kind      string         `json:"kind"`
	Role      string         `json:"role"`
	Text      string         `json:"text"`
	Index     int            `json:"index"`
	Streaming bool           `json:"streaming"`
}

// ComposerKeyEvent describes a key event for the composer.
type ComposerKeyEvent struct {
	Key   string `json:"key"`
	Text  string `json:"text"`
	Ctrl  bool   `json:"ctrl"`
	Alt   bool   `json:"alt"`
	Shift bool   `json:"shift"`
}

// FocusState describes the currently focused input target.
type FocusState struct {
	Kind      string `json:"kind"`
	Window    string `json:"window"`
	Buffer    string `json:"buffer"`
	Role      string `json:"role"`
	PanelKind string `json:"panel_kind"`
	Exclusive bool   `json:"exclusive"`
}

// WindowState describes the extension-visible terminal layout.
type WindowState struct {
	Metadata  map[string]any `json:"metadata"`
	Name      string         `json:"name"`
	Role      string         `json:"role"`
	Buffer    string         `json:"buffer"`
	Renderer  string         `json:"renderer"`
	X         int            `json:"x"`
	Y         int            `json:"y"`
	Width     int            `json:"width"`
	Height    int            `json:"height"`
	CursorRow int            `json:"cursor_row"`
	CursorCol int            `json:"cursor_col"`
	Visible   bool           `json:"visible"`
}

// UIStyle describes a styled text segment.
type UIStyle struct {
	FG     string `json:"fg"`
	BG     string `json:"bg"`
	Bold   bool   `json:"bold"`
	Italic bool   `json:"italic"`
}

// UISpan describes one styled inline segment.
type UISpan struct {
	Text  string  `json:"text"`
	Style UIStyle `json:"style"`
}

// UIDrawOp describes one low-level window-relative drawing operation.
type UIDrawOp struct {
	Window string   `json:"window"`
	Kind   string   `json:"kind"`
	Text   string   `json:"text"`
	Style  UIStyle  `json:"style"`
	Spans  []UISpan `json:"spans"`
	Row    int      `json:"row"`
	Col    int      `json:"col"`
	Width  int      `json:"width"`
	Height int      `json:"height"`
	Clear  bool     `json:"clear"`
}

const (
	UIDrawKindBox   = "box"
	UIDrawKindClear = "clear"
	UIDrawKindSpans = "spans"
	UIDrawKindText  = "text"
)

// Tool describes an extension-provided tool callable by the runtime.
type Tool struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Extension   string `json:"extension"`
}

// ToolResult is returned from tool handlers.
type ToolResult struct {
	Details map[string]any `json:"details"`
	Content string         `json:"content"`
}

// LayoutState describes the extension-visible terminal layout.
type LayoutState struct {
	Width    int                    `json:"width"`
	Height   int                    `json:"height"`
	Windows  map[string]WindowState `json:"windows"`
	StatusBar string                `json:"status_bar"`
}

// UICursor requests a cursor position relative to a window.
type UICursor struct {
	Window string `json:"window"`
	Row    int    `json:"row"`
	Col    int    `json:"col"`
}
