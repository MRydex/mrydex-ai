// Comando dev: herramientas de desarrollo del paquete. No va en el binario que se instala.
//
//	go run ./cmd/dev check [--online]   chequeo de los .md, las versiones y las skills externas
//	go run ./cmd/dev sync-version       pone la versión de package.json en cada SKILL.md
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

func main() {
	root, err := repoRoot()
	if err == nil {
		switch command := append(os.Args[1:], "")[0]; command {
		case "check":
			var failed bool
			if failed, err = check(root, len(os.Args) > 2 && os.Args[2] == "--online"); failed {
				os.Exit(1)
			}
		case "sync-version":
			err = syncVersion(root)
		default:
			err = fmt.Errorf("comando desconocido %q: check [--online] | sync-version", command)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// repoRoot sube desde la carpeta actual hasta la que tiene el go.mod del paquete.
func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no se encontró go.mod: correr desde el repo de mrydex-ai")
		}
		dir = parent
	}
}

func packageVersion(root string) (string, error) {
	text, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return "", err
	}
	var pkg struct{ Version string }
	if err := json.Unmarshal(text, &pkg); err != nil {
		return "", fmt.Errorf("package.json: %w", err)
	}
	if pkg.Version == "" {
		return "", errors.New("package.json: sin versión")
	}
	return pkg.Version, nil
}

var versionLine = regexp.MustCompile(`(?m)^([ \t]*version:[ \t]*)"?[\d.]+"?`)

// syncVersion pone la versión de package.json en el frontmatter de cada SKILL.md (corre en `npm version`).
func syncVersion(root string) error {
	version, err := packageVersion(root)
	if err != nil {
		return err
	}
	skillsDir := filepath.Join(root, "skills")
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		skillPath := filepath.Join(skillsDir, entry.Name(), "SKILL.md")
		content, err := os.ReadFile(skillPath)
		if err != nil {
			return err
		}
		text := string(content)
		next := text
		// Solo la primera: la del frontmatter
		if at := versionLine.FindStringSubmatchIndex(text); at != nil {
			next = text[:at[3]] + version + text[at[1]:]
		}
		if next != text {
			if err := os.WriteFile(skillPath, []byte(next), 0o644); err != nil {
				return err
			}
		}
		fmt.Printf("%s: %s\n", entry.Name(), version)
	}
	return nil
}
