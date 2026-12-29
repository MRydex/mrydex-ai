package installer

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// platformInit prepares the process for the installer's commands.
func platformInit() {
	// Windows looks for an executable first in the current folder, which may be a foreign repo: this way cmd.exe and the
	// child processes use only the PATH. `review run` runs with the value the terminal brought (see Main).
	os.Setenv("NoDefaultCurrentDirectoryInExePath", "1")
	enableColors()
}

// shellCommand builds `cmd.exe /d /s /c "<line>"`. The line goes whole and without re-escaping, as the person would write it in
// the terminal.
func shellCommand(ctx context.Context, line string) *exec.Cmd {
	shell := os.Getenv("ComSpec")
	if shell == "" {
		shell = "cmd.exe"
	}
	cmd := exec.CommandContext(ctx, shell)
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `/d /s /c "` + line + `"`}
	return cmd
}

// shellQuote leaves a text as a single argument of the runShell line.
func shellQuote(text string) string { return `"` + text + `"` }

// Another process has the file open (an editor watching the folder, the antivirus)
func isBusy(err error) bool {
	const sharingViolation, lockViolation = syscall.Errno(32), syscall.Errno(33)
	return errors.Is(err, sharingViolation) || errors.Is(err, lockViolation)
}

// enableColors turns on the ANSI sequences of the Windows console: without this an old console (conhost)
// shows the color codes as text. Node did it on its own.
func enableColors() {
	const virtualTerminal = 0x0004
	setMode := syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode")
	for _, file := range []*os.File{os.Stdout, os.Stderr} {
		handle := syscall.Handle(file.Fd())
		var mode uint32
		if syscall.GetConsoleMode(handle, &mode) == nil && mode&virtualTerminal == 0 {
			setMode.Call(uintptr(handle), uintptr(mode|virtualTerminal))
		}
	}
}
