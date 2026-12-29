//go:build !windows && !linux && !darwin

package installer

import "os"

// isTerminal says whether someone is there to answer a question. On systems without their own release
// it is enough that the input is a character device.
func isTerminal() bool {
	info, err := os.Stdin.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
