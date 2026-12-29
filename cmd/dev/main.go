// Command dev: development tools for the package. It is not in the binary that gets installed.
//
//	go run ./cmd/dev check [--online]   check of the .md files, the versions and the external skills
//	go run ./cmd/dev sync-version       puts package.json's version in each SKILL.md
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
			err = fmt.Errorf("unknown command %q: check [--online] | sync-version", command)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// repoRoot goes up from the current folder to the one with the package's go.mod.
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
			return "", errors.New("go.mod not found: run from the mrydex-ai repo")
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
		return "", errors.New("package.json: no version")
	}
	return pkg.Version, nil
}

var versionLine = regexp.MustCompile(`(?m)^([ \t]*version:[ \t]*)"?[\d.]+"?`)

// syncVersion puts package.json's version in each SKILL.md's frontmatter (runs on `npm version`).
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
		// Only the first one: the frontmatter's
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
