// Package mrydexai carries inside the binary what the installer copies to the machine: the skills, the templates
// of the bridge files and the Claude Code mod. The version comes from package.json, which remains the source
// (the npx launcher and `mrydex-ai version` read it against the main branch).
package mrydexai

import (
	"embed"
	"encoding/json"
)

// Files are the repo's skills/, templates/ and mods/ folders, with `/` as the separator.
//
//go:embed all:skills all:templates all:mods
var Files embed.FS

//go:embed package.json
var packageJSON []byte

// Name and Version are those of package.json.
var Name, Version = func() (string, string) {
	var pkg struct{ Name, Version string }
	if err := json.Unmarshal(packageJSON, &pkg); err != nil || pkg.Name == "" || pkg.Version == "" {
		panic("embedded package.json has no name or version")
	}
	return pkg.Name, pkg.Version
}()
