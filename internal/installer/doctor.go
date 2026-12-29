package installer

// doctor: read-only check of what is installed.

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
)

type doctorCheck struct {
	label string
	ok    bool
}

// hookCommandsOf are all the commands of the settings.json hooks.
func hookCommandsOf(settings *jsonx.Object) []string {
	var all []string
	hooks := settings.Object("hooks")
	for _, event := range hooks.Keys() {
		list, _ := hooks.Array(event)
		for _, entry := range list {
			all = append(all, entryCommands(entry)...)
		}
	}
	return all
}

// hasOwnHook says whether settings.json runs that subcommand of this binary.
func hasOwnHook(hookCommands []string, subcommand string) bool {
	for _, each := range hookCommands {
		if ownBinaryHook.MatchString(each) && strings.HasSuffix(each, " "+subcommand) {
			return true
		}
	}
	return false
}

func fileContains(file, text string) bool {
	content, err := os.ReadFile(file)
	return err == nil && strings.Contains(string(content), text)
}

// Skills and leftovers of a stack. The folders are the same ones install writes for those agents
func stackChecks(key string, agents agentSet, hookCommands []string) []doctorCheck {
	st := stacks[key]
	home := homeDir()
	var checks []doctorCheck
	for _, target := range skillDirs(agents) {
		checks = append(checks, doctorCheck{st.skill + " in " + target.label, existsIn(target.dir, st.skill, "SKILL.md")})
	}
	if agents.has("claude") {
		all := true
		for _, agent := range st.doctorAgents {
			all = all && existsIn(home, ".claude", "agents", agent+".md")
		}
		checks = append(checks, doctorCheck{key + " subagents in Claude Code", all})
	}
	if st.oldSkill != "" {
		checks = append(checks, doctorCheck{"no folder with the old name (" + st.oldSkill + ")",
			!existsIn(home, ".claude", "skills", st.oldSkill) && !existsIn(home, ".agents", "skills", st.oldSkill)})
	}
	// Previous package still registered: install migrates it
	if marker := st.legacyMarker; marker != "" {
		clean := true
		for _, each := range hookCommands {
			clean = clean && !strings.Contains(each, "/"+marker+"/")
		}
		for _, file := range delegationPaths() {
			clean = clean && !fileContains(file, "<!-- "+marker+":start -->")
		}
		checks = append(checks, doctorCheck{"no leftovers of " + marker + " (global block or hooks)", clean})
	}
	for _, name := range st.npmGlobal {
		checks = append(checks, doctorCheck{"CLI " + name, runShell(name+" --version", home).ok})
	}
	return checks
}

// Claude Code CLI broken or missing: the user MCP is read from ~/.claude.json
func claudeHasMcp(name string) bool {
	return runShell("claude mcp get "+name, homeDir()).ok ||
		truthy(readJSONObject(filepath.Join(homeDir(), ".claude.json")).Object("mcpServers").Value(name))
}

// What install configures in Claude Code. Without ~/.claude there is nothing to check
func claudeChecks(keys []string, agents agentSet, settings *jsonx.Object, hookCommands []string) []doctorCheck {
	if !exists(rootOf("claude")) {
		return nil
	}
	var checks []doctorCheck
	if agents.has("claude") {
		checks = append(checks, doctorCheck{"global block in ~/.claude/CLAUDE.md", fileContains(filepath.Join(rootOf("claude"), "CLAUDE.md"), blockStart)})
	}
	editHooks := true
	for _, each := range hooksFor(keys) {
		editHooks = editHooks && hasOwnHook(hookCommands, each.command())
	}
	deny, _ := settings.Object("permissions").Array("deny")
	allDeny := true
	for _, rule := range secretDeny {
		allDeny = allDeny && listHas(deny, rule)
	}
	return append(checks,
		doctorCheck{"hook SessionStart", hasOwnHook(hookCommands, "hook session-start")},
		doctorCheck{"edit hooks", editHooks},
		doctorCheck{"permissions.deny for secrets", allDeny},
		doctorCheck{"MCP context7", claudeHasMcp("context7")},
	)
}

// Binary and MCP registration in the agents present on the machine
func memoryChecks(prev *installState) []doctorCheck {
	if prev == nil {
		return nil
	}
	if !prev.memory {
		if prev.memoryOff {
			return nil
		}
		return []doctorCheck{{"memory: installed (run install)", false}}
	}
	checks := []doctorCheck{{"memory: engram binary", findEngram() != ""}}
	if exists(rootOf("claude")) {
		checks = append(checks, doctorCheck{"memory: engram MCP in Claude Code", claudeHasMcp("engram")})
	}
	// Installed agents that keep the MCP in a JSON
	for _, target := range mcpJSONTargets {
		if existsIn(homeDir(), target.requires) {
			checks = append(checks, doctorCheck{"memory: engram MCP in " + target.label,
				truthy(readJSONObject(target.path()).Object("mcpServers").Value("engram"))})
		}
	}
	return checks
}

// Read-only check: what was left installed and what is missing, according to the chosen agents and the ones on
// the machine. It writes nothing. Returns 1 if anything is missing: a script or a pipeline detects it without reading the output.
func doctor() int {
	prev := readState()
	repoRoot := getRepoRoot(must(os.Getwd()))
	// Without a valid settings.json: the Claude Code checks come out as missing
	settings := readJSONObject(claudeSettingsPath())
	hookCommands := hookCommandsOf(settings)
	keys := stackKeys
	// State without agents (previous version): the usual ones are checked, not none
	agents := agentSet{all: true}
	installedNote := "no saved state: all stacks are checked"
	if prev != nil {
		keys = prev.stacks
		if len(prev.agents.list) > 0 {
			agents = prev.agents
		}
		installedNote = "installed: v" + prev.version + ", stacks " + strings.Join(prev.stacks, ", ")
	}
	banner()
	say("\n%s%s v%s%s %s%s%s", bold, pkgName, pkgVersion, reset, dim, installedNote, reset)

	checks := []doctorCheck{{"state in " + stateDir(), prev != nil}}
	if prev != nil {
		checks = append(checks, doctorCheck{"installed at this package's version (v" + pkgVersion + ")", prev.version == pkgVersion})
	}
	for _, key := range keys {
		checks = append(checks, stackChecks(key, agents, hookCommands)...)
	}
	checks = append(checks,
		doctorCheck{"graphify", runCommand("graphify", "--help").ok},
		doctorCheck{"binary for the hooks and the review with evidence (" + binPath() + ")", exists(binPath())},
	)
	checks = append(checks, claudeChecks(keys, agents, settings, hookCommands)...)
	checks = append(checks, memoryChecks(prev)...)
	if prev != nil && prev.settings.Bool("usageMod") {
		checks = append(checks, doctorCheck{"plan usage (mod in CLAUDE_CODE_PLUGIN_DIRS)", usageModEnabled(settings)})
	}
	if repoRoot != "" {
		checks = append(checks, doctorCheck{"repo graph", existsIn(repoRoot, "graphify-out", "graph.json")})
	}
	failed := false
	for _, each := range checks {
		say("  %s%s %s", pick(each.ok, green+"✔", yellow+"✗"), reset, each.label)
		failed = failed || !each.ok
	}
	snapshots := listSnapshots()
	lastSnapshot := ""
	if len(snapshots) > 0 {
		lastSnapshot = " (latest " + snapshots[0].id + ")"
	}
	logDim("Snapshots: %d%s", len(snapshots), lastSnapshot)
	if failed {
		logDim("To complete: %s install", installCmd)
		return 1
	}
	return 0
}
