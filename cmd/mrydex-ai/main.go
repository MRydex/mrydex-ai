// mrydex-ai: installer of the team's skills for AI agents. The same binary serves the hooks of
// Claude Code (`hook <name>`) and the review with evidence (`review <option>`).
package main

import (
	"os"

	"github.com/MRydex/mrydex-ai/internal/hooks"
	"github.com/MRydex/mrydex-ai/internal/installer"
	"github.com/MRydex/mrydex-ai/internal/review"
)

func main() {
	args := os.Args[1:]
	switch {
	case len(args) > 0 && args[0] == "hook":
		name := ""
		if len(args) > 1 {
			name = args[1]
		}
		os.Exit(hooks.Main(name, args[min(2, len(args)):]))
	// `review` has its own options (and `run -- <command>` carries the command's own): it does not go through the installer's
	case len(args) > 1 && args[0] == "review":
		os.Exit(review.Main(args[1:]))
	}
	os.Exit(installer.Main(args))
}
