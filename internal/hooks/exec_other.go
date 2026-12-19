//go:build !windows

package hooks

import (
	"context"
	"os/exec"
)

// command arma el proceso; fuera de Windows no hay shims que pasen por un intérprete.
func command(ctx context.Context, program string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, program, args...)
}
