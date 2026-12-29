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

// shellQuote leaves a text as a single argument of the runShell line: inside single quotes the shell does not
// expand `$`, backticks or spaces.
func shellQuote(text string) string { return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'" }

func isBusy(err error) bool { return errors.Is(err, syscall.EBUSY) || errors.Is(err, syscall.ETXTBSY) }
