package installer

import (
	"os"
	"syscall"
	"unsafe"
)

// isTerminal dice si hay alguien delante para contestar una pregunta: la entrada es una terminal, no un
// archivo, un pipe ni /dev/null.
func isTerminal() bool {
	var termios syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, os.Stdin.Fd(), syscall.TIOCGETA, uintptr(unsafe.Pointer(&termios)))
	return errno == 0
}
