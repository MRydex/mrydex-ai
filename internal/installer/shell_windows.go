package installer

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// platformInit prepara el proceso para los comandos del instalador.
func platformInit() {
	// Windows busca un ejecutable primero en la carpeta actual, que puede ser un repo ajeno: así cmd.exe y los
	// procesos hijos solo usan el PATH. `review run` corre con el valor que traía la terminal (ver Main).
	os.Setenv("NoDefaultCurrentDirectoryInExePath", "1")
	enableColors()
}

// shellCommand arma `cmd.exe /d /s /c "<línea>"`. La línea va entera y sin volver a escapar, como la escribiría
// la persona en la terminal.
func shellCommand(ctx context.Context, line string) *exec.Cmd {
	shell := os.Getenv("ComSpec")
	if shell == "" {
		shell = "cmd.exe"
	}
	cmd := exec.CommandContext(ctx, shell)
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `/d /s /c "` + line + `"`}
	return cmd
}

// shellQuote deja un texto como un solo argumento de la línea de runShell.
func shellQuote(text string) string { return `"` + text + `"` }

// Otro proceso tiene abierto el archivo (un editor que mira la carpeta, el antivirus)
func isBusy(err error) bool {
	const sharingViolation, lockViolation = syscall.Errno(32), syscall.Errno(33)
	return errors.Is(err, sharingViolation) || errors.Is(err, lockViolation)
}

// enableColors prende las secuencias ANSI de la consola de Windows: sin esto una consola vieja (conhost)
// muestra los códigos de color como texto. Node lo hacía solo.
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
