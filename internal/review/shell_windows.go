//go:build windows

package review

import (
	"os"
	"os/exec"
	"syscall"
)

// shellCommand arma `cmd.exe /d /s /c "<línea>"` con la línea tal cual: cmd la interpreta, no Go.
func shellCommand(line string) *exec.Cmd {
	shell := os.Getenv("comspec")
	if shell == "" {
		shell = "cmd.exe"
	}
	cmd := exec.Command(lookPath(shell))
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: shell + ` /d /s /c "` + line + `"`}
	return cmd
}
