//go:build windows

package review

import (
	"os"
	"os/exec"
	"syscall"
)

// shellCommand builds `cmd.exe /d /s /c "<line>"` with the line as is: cmd interprets it, not Go.
func shellCommand(line string) *exec.Cmd {
	shell := os.Getenv("comspec")
	if shell == "" {
		shell = "cmd.exe"
	}
	cmd := exec.Command(lookPath(shell))
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: shell + ` /d /s /c "` + line + `"`}
	return cmd
}
