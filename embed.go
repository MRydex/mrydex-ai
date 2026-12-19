// Package mrydexai lleva dentro del binario lo que el instalador copia a la máquina: las skills, los templates
// de los archivos puente y el mod de Claude Code. La versión sale de package.json, que sigue siendo la fuente
// (la leen el lanzador de npx y `mrydex-ai version` contra la rama principal).
package mrydexai

import (
	"embed"
	"encoding/json"
)

// Files son las carpetas skills/, templates/ y mods/ del repo, con `/` como separador.
//
//go:embed all:skills all:templates all:mods
var Files embed.FS

//go:embed package.json
var packageJSON []byte

// Name y Version son los de package.json.
var Name, Version = func() (string, string) {
	var pkg struct{ Name, Version string }
	if err := json.Unmarshal(packageJSON, &pkg); err != nil || pkg.Name == "" || pkg.Version == "" {
		panic("package.json embebido sin name o version")
	}
	return pkg.Name, pkg.Version
}()
