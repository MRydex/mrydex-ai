package installer

import (
	"os"
	"syscall"
	"unsafe"
)

// isTerminal says whether someone is there to answer a question: the input is a terminal, not a
// file, a pipe or /dev/null.
func isTerminal() bool {
	var termios syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, os.Stdin.Fd(), syscall.TIOCGETA, uintptr(unsafe.Pointer(&termios)))
	return errno == 0
}
