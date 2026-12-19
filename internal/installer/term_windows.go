package installer

import (
	"os"
	"syscall"
)

// isTerminal dice si hay alguien delante para contestar una pregunta: la entrada es una consola, no un
// archivo, un pipe ni NUL.
func isTerminal() bool {
	var mode uint32
	return syscall.GetConsoleMode(syscall.Handle(os.Stdin.Fd()), &mode) == nil
}
