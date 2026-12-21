//go:build !windows

package installer

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"syscall"
)

func platformInit() {}

func shellCommand(ctx context.Context, line string) *exec.Cmd {
	return exec.CommandContext(ctx, "/bin/sh", "-c", line)
}

// shellQuote deja un texto como un solo argumento de la línea de runShell: entre comillas simples el shell no
// expande `$`, comillas invertidas ni espacios.
func shellQuote(text string) string { return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'" }

func isBusy(err error) bool { return errors.Is(err, syscall.EBUSY) || errors.Is(err, syscall.ETXTBSY) }
