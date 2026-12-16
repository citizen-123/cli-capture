package terminal

// MouseButton identifies which button (if any) a forwarded mouse event
// concerns. The vocabulary matches xterm's mouse-reporting button codes, so
// translating it into the underlying emulator's own type is a straight
// lookup. It's defined here, rather than reusing x/vt's or bubbletea's
// button type, so internal/tui can build a MouseEvent without either the
// terminal package importing bubbletea or tui importing x/vt.
type MouseButton int

// Mouse buttons, in the order xterm's protocol numbers them.
const (
	MouseButtonNone MouseButton = iota
	MouseButtonLeft
	MouseButtonMiddle
	MouseButtonRight
	MouseButtonWheelUp
	MouseButtonWheelDown
	MouseButtonWheelLeft
	MouseButtonWheelRight
	MouseButtonBackward
	MouseButtonForward
	MouseButton10
	MouseButton11
)

// MouseAction identifies the kind of mouse event that occurred. Events cover
// button presses, button releases, and pointer motion (with or without a button
// held).
type MouseAction int

const (
	MouseActionPress MouseAction = iota
	MouseActionRelease
	MouseActionMotion
)

// MouseEvent describes a mouse event on the emulator's content grid. It records
// the button, action, modifier keys, and zero-based coordinates used by Render
// and CellAt. internal/tui translates Bubble Tea mouse messages into this type,
// which keeps bubbletea out of this package.
type MouseEvent struct {
	X, Y             int
	Button           MouseButton
	Action           MouseAction
	Shift, Alt, Ctrl bool
}
