package cli

import (
	"os"

	"golang.org/x/sys/unix"
)

// screenSize returns zeros if the file is not a terminal.
func screenSize(f *os.File) (columns, rows int) {
	size, err := unix.IoctlGetWinsize(int(f.Fd()), unix.TIOCGWINSZ)
	if err != nil {
		return 0, 0
	}
	return int(size.Col), int(size.Row)
}

func allowCommands(*os.File) bool { return os.Getenv("TERM") != "dumb" }
