//go:build !windows

package hooks

import (
	"context"
	"os/exec"
)

// command builds the process; outside Windows there are no shims that go through an interpreter.
func command(ctx context.Context, program string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, program, args...)
}
