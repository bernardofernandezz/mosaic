package cli

import (
	"os"
	"strings"
)

// The few terminal commands that a live table needs. The alternate screen keeps the scrollback of
// the user as it was.
const (
	enterScreen = "\x1b[?1049h\x1b[?25l" // alternate screen, hide the cursor
	leaveScreen = "\x1b[?25h\x1b[?1049l"
	topLeft     = "\x1b[H"
	clearLine   = "\x1b[K"
	clearBelow  = "\x1b[J"
)

// openScreen prepares a live view. It returns false if the output is not a terminal.
func openScreen(f *os.File) bool {
	if columns, rows := screenSize(f); columns == 0 || rows == 0 || !allowCommands(f) {
		return false
	}
	_, err := f.WriteString(enterScreen)
	return err == nil
}

func closeScreen(f *os.File) { _, _ = f.WriteString(leaveScreen) }

// drawScreen replaces the picture without clearing first, which would flicker.
func drawScreen(f *os.File, frame string) error {
	_, err := f.WriteString(topLeft + strings.ReplaceAll(frame, "\n", clearLine+"\n") + clearBelow)
	return err
}
