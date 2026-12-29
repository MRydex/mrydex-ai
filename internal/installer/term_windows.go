package installer

import (
	"os"
	"syscall"
)

// isTerminal says whether someone is there to answer a question: the input is a console, not a
// file, a pipe or NUL.
func isTerminal() bool {
	var mode uint32
	return syscall.GetConsoleMode(syscall.Handle(os.Stdin.Fd()), &mode) == nil
}
