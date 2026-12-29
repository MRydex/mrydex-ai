package installer

// Where each agent's global configuration lives. An agent counts as installed if its folder exists:
// the installer never creates it for an agent that is not there.
//
// Paths for OpenCode, Kilo Code, Qwen Code, Windsurf, Kiro and Copilot CLI checked in 2026-11: they are the
// ones each agent uses for global skills and instructions. When adding an agent, confirm its path in the
// agent's documentation (row "Agent docs" of FUENTES.md).

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// XDG_CONFIG_HOME only if it is absolute, as OpenCode does
func xdgConfig() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(dir) {
		return dir
	}
	return filepath.Join(homeDir(), ".config")
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// Keys of agentRoots, in order
var agentKeys = []string{"claude", "codex", "copilot", "cursor", "gemini", "antigravity", "opencode", "kilo", "qwen", "windsurf", "kiro"}

// rootOf is an agent's global folder.
func rootOf(key string) string {
	home := homeDir()
	switch key {
	case "claude":
		return filepath.Join(home, ".claude")
	// Codex and Copilot CLI accept moving their folder with an environment variable
	case "codex":
		return envOr("CODEX_HOME", filepath.Join(home, ".codex"))
	case "copilot":
		return envOr("COPILOT_HOME", filepath.Join(home, ".copilot"))
	case "cursor":
		return filepath.Join(home, ".cursor")
	case "gemini":
		return filepath.Join(home, ".gemini")
	case "antigravity":
		return filepath.Join(home, ".gemini", "config")
	case "opencode":
		return filepath.Join(xdgConfig(), "opencode")
	case "kilo":
		return filepath.Join(home, ".config", "kilo")
	case "qwen":
		return filepath.Join(home, ".qwen")
	case "windsurf":
		return filepath.Join(home, ".codeium", "windsurf")
	case "kiro":
		return filepath.Join(home, ".kiro")
	}
	panic("agent without folder: " + key)
}

// On Windows paths are case-insensitive
func samePath(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(absPath(a), absPath(b))
	}
	return absPath(a) == absPath(b)
}

// An agent's root folder is never deleted: its existence is what marks it as installed
func isAgentRoot(dir string) bool {
	for _, key := range agentKeys {
		if samePath(rootOf(key), dir) {
			return true
		}
	}
	return false
}

type agentFile struct{ label, root, file string }

// Global instructions file of each agent: it receives the marked block.
// Windsurf (global_rules.md) is left out: its character limit is smaller than the block.
var instructionFiles = []agentFile{
	{"Claude Code", "claude", "CLAUDE.md"},
	{"Codex", "codex", "AGENTS.md"},
	{"Gemini CLI", "gemini", "GEMINI.md"},
	{"OpenCode", "opencode", "AGENTS.md"},
	{"Kilo Code", "kilo", "AGENTS.md"},
	{"Qwen Code", "qwen", "QWEN.md"},
	{"Copilot CLI", "copilot", "copilot-instructions.md"},
}

// Skills folders of each agent, besides the usual three (~/.claude/skills,
// ~/.agents/skills and ~/.gemini/config/skills). Only with `--agent all` and if the agent is installed.
var extraSkillRoots = []agentFile{
	{label: "OpenCode", root: "opencode"},
	{label: "Kilo Code", root: "kilo"},
	{label: "Qwen Code", root: "qwen"},
	{label: "Windsurf", root: "windsurf"},
	{label: "Kiro", root: "kiro"},
	{label: "Cursor", root: "cursor"},
	{label: "Gemini CLI", root: "gemini"},
	{label: "Copilot CLI", root: "copilot"},
}

type skillDir struct{ dir, label string }

// Global skills folders of the agents that can be chosen with --agent. `all` (and cursor, windsurf,
// universal, copilot) uses the three.
var coreSkillAgents = []string{"antigravity", "claude", "codex"}

func coreSkillDir(agent string) (skillDir, bool) {
	home := homeDir()
	switch agent {
	case "antigravity":
		return skillDir{filepath.Join(home, ".gemini", "config", "skills"), "Antigravity"}, true
	case "claude":
		return skillDir{filepath.Join(home, ".claude", "skills"), "Claude Code"}, true
	// Codex user skills folder (documented: $HOME/.agents/skills)
	case "codex":
		return skillDir{filepath.Join(home, ".agents", "skills"), "Codex"}, true
	}
	return skillDir{}, false
}

// skillDirs are the global skills folders of the chosen agents.
func skillDirs(agents agentSet) []skillDir {
	var dirs []skillDir
	core := agents.list
	if agents.all {
		core = coreSkillAgents
	}
	for _, agent := range core {
		// With all agents, Antigravity only if present: creating ~/.gemini would make Gemini CLI look installed
		if agents.all && agent == "antigravity" && !exists(rootOf("gemini")) {
			continue
		}
		if dir, ok := coreSkillDir(agent); ok {
			dirs = append(dirs, dir)
		}
	}
	if !agents.all {
		return dirs
	}
	// With all agents, also the own skills folder of each installed agent
	for _, extra := range extraSkillRoots {
		if exists(rootOf(extra.root)) {
			dirs = append(dirs, skillDir{filepath.Join(rootOf(extra.root), "skills"), extra.label})
		}
	}
	return dirs
}

type noticeTarget struct {
	key, label, root string
	file             []string
	// The file is hooks-only, so it is deleted when empty; Gemini CLI's is its settings.json
	dedicated bool
}

// File where each agent reads its session-start hooks: this is where the new-version notice hook that
// a version registered up to 4.0.37 was left, and it is removed from there (noticehooks.go).
var noticeHooks = []noticeTarget{
	{"codex", "Codex", "codex", []string{"hooks.json"}, true},
	{"gemini", "Gemini CLI", "gemini", []string{"settings.json"}, false},
	{"cursor", "Cursor", "cursor", []string{"hooks.json"}, true},
	{"copilot", "Copilot CLI", "copilot", []string{"hooks", "mrydex-ai.json"}, true},
	{"antigravity", "Antigravity", "antigravity", []string{"hooks.json"}, true},
}

// Folders that appeared after computing `known`: an agent whose folder was created mid-run
func lateSkillDirs(agents agentSet, known []skillDir) []skillDir {
	var late []skillDir
	for _, dir := range skillDirs(agents) {
		seen := false
		for _, each := range known {
			seen = seen || each.dir == dir.dir
		}
		if !seen {
			late = append(late, dir)
		}
	}
	return late
}
