// Package terminal renders a child PTY's output stream into text the left
// pane can display, and turns stateful keyboard, paste, and mouse input back
// into the protocol selected by the child.
//
// VT wraps charmbracelet/x/vt, a cell-grid VT100/xterm emulator supporting
// absolute cursor positioning, scroll regions, and an alternate screen buffer.
// Full-screen TUI targets like vim, htop, and claude render accurately alongside
// ordinary line-oriented shell output.
//
// The package exposes that behavior through the Emulator interface rather than
// the concrete type. Keeping the interface separate made swapping the
// underlying emulator library from hinshun/vt10x to charmbracelet/x/vt a
// contained change, because internal/tui depends only on Emulator.
package terminal

// CursorKey identifies an unmodified cursor key whose byte sequence depends on
// the child-controlled DECCKM mode.
type CursorKey int

const (
	CursorUp CursorKey = iota
	CursorDown
	CursorRight
	CursorLeft
)

// Emulator consumes PTY bytes and renders a viewport at the requested size. It
// also turns input over that viewport back into the protocol selected by the
// emulated child.
type Emulator interface {
	Write(p []byte) (int, error)
	Render(width, height int) string
	// Resize informs the emulator of the terminal grid size.
	Resize(cols, rows int)
	// CursorKeyBytes returns an unmodified arrow encoded as CSI or SS3
	// according to the child-controlled DECCKM mode.
	CursorKeyBytes(key CursorKey) []byte
	// PasteBytes restores bracketed-paste markers only when the child enabled
	// DECSET 2004.
	PasteBytes(text string) []byte
	// Close stops the emulator and its reply pump.
	Close() error
	// ForwardMouse translates a mouse event landing on the pane's content
	// grid into the terminal's native mouse-reporting protocol and feeds it
	// to the emulated child. Whether anything is actually sent, and in
	// which encoding, is entirely the emulator's call: a child that never
	// opted into mouse tracking via DECSET gets nothing at all, so callers
	// don't need to ask first whether forwarding is safe.
	ForwardMouse(ev MouseEvent)
}
