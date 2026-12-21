//go:build !windows && !linux && !darwin

package installer

import "os"

// isTerminal dice si hay alguien delante para contestar una pregunta. En los sistemas sin release propio
// (BSD) alcanza con que la entrada sea un dispositivo de caracteres.
func isTerminal() bool {
	info, err := os.Stdin.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
