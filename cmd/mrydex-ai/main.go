// mrydex-ai: instalador de las skills del equipo para agentes de IA. El mismo binario atiende los hooks de
// Claude Code (`hook <nombre>`) y la revisión con evidencia (`review <opción>`).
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
	// `review` tiene sus propias opciones (y `run -- <comando>` lleva las del comando): no pasa por las del instalador
	case len(args) > 1 && args[0] == "review":
		os.Exit(review.Main(args[1:]))
	}
	os.Exit(installer.Main(args))
}
