package installer

// doctor: chequeo de solo lectura de lo instalado.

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

// hookCommandsOf son todos los comandos de los hooks de settings.json.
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

// hasOwnHook dice si settings.json corre ese subcomando de este binario.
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

// Skills y restos de un stack. Las carpetas son las mismas que escribe install para esos agentes
func stackChecks(key string, agents agentSet, hookCommands []string) []doctorCheck {
	st := stacks[key]
	home := homeDir()
	var checks []doctorCheck
	for _, target := range skillDirs(agents) {
		checks = append(checks, doctorCheck{st.skill + " en " + target.label, existsIn(target.dir, st.skill, "SKILL.md")})
	}
	if agents.has("claude") {
		all := true
		for _, agent := range st.doctorAgents {
			all = all && existsIn(home, ".claude", "agents", agent+".md")
		}
		checks = append(checks, doctorCheck{"subagentes de " + key + " en Claude Code", all})
	}
	if st.oldSkill != "" {
		checks = append(checks, doctorCheck{"sin carpeta con el nombre anterior (" + st.oldSkill + ")",
			!existsIn(home, ".claude", "skills", st.oldSkill) && !existsIn(home, ".agents", "skills", st.oldSkill)})
	}
	// Paquete anterior todavía registrado: install lo migra
	if marker := st.legacyMarker; marker != "" {
		clean := true
		for _, each := range hookCommands {
			clean = clean && !strings.Contains(each, "/"+marker+"/")
		}
		for _, file := range delegationPaths() {
			clean = clean && !fileContains(file, "<!-- "+marker+":start -->")
		}
		checks = append(checks, doctorCheck{"sin restos de " + marker + " (bloque global o hooks)", clean})
	}
	for _, name := range st.npmGlobal {
		checks = append(checks, doctorCheck{"CLI " + name, runShell(name+" --version", home).ok})
	}
	return checks
}

// CLI de Claude Code roto o ausente: el MCP de usuario se lee de ~/.claude.json
func claudeHasMcp(name string) bool {
	return runShell("claude mcp get "+name, homeDir()).ok ||
		truthy(readJSONObject(filepath.Join(homeDir(), ".claude.json")).Object("mcpServers").Value(name))
}

// Lo que install configura en Claude Code. Sin ~/.claude no hay nada que chequear
func claudeChecks(keys []string, agents agentSet, settings *jsonx.Object, hookCommands []string) []doctorCheck {
	if !exists(rootOf("claude")) {
		return nil
	}
	var checks []doctorCheck
	if agents.has("claude") {
		checks = append(checks, doctorCheck{"bloque global en ~/.claude/CLAUDE.md", fileContains(filepath.Join(rootOf("claude"), "CLAUDE.md"), blockStart)})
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
		doctorCheck{"hooks de edición", editHooks},
		doctorCheck{"permissions.deny de secretos", allDeny},
		doctorCheck{"MCP context7", claudeHasMcp("context7")},
	)
}

// Binario y registro del MCP en los agentes que están en la máquina
func memoryChecks(prev *installState) []doctorCheck {
	if prev == nil {
		return nil
	}
	if !prev.memory {
		if prev.memoryOff {
			return nil
		}
		return []doctorCheck{{"memoria: instalada (correr install)", false}}
	}
	checks := []doctorCheck{{"memoria: binario engram", findEngram() != ""}}
	if exists(rootOf("claude")) {
		checks = append(checks, doctorCheck{"memoria: MCP engram en Claude Code", claudeHasMcp("engram")})
	}
	// Agentes instalados que guardan el MCP en un JSON
	for _, target := range mcpJSONTargets {
		if existsIn(homeDir(), target.requires) {
			checks = append(checks, doctorCheck{"memoria: MCP engram en " + target.label,
				truthy(readJSONObject(target.path()).Object("mcpServers").Value("engram"))})
		}
	}
	return checks
}

// Chequeo de solo lectura: qué quedó instalado y qué falta, según los agentes elegidos y los que están
// en la máquina. No escribe nada. Devuelve 1 si falta algo: un script o un pipeline lo detecta sin leer la salida.
func doctor() int {
	prev := readState()
	repoRoot := getRepoRoot(must(os.Getwd()))
	// Sin settings.json válido: los chequeos de Claude Code salen en falta
	settings := readJSONObject(claudeSettingsPath())
	hookCommands := hookCommandsOf(settings)
	keys := stackKeys
	// Estado sin agentes (versión anterior): se chequean los de siempre, no ninguno
	agents := agentSet{all: true}
	installedNote := "sin estado guardado: se chequean todos los stacks"
	if prev != nil {
		keys = prev.stacks
		if len(prev.agents.list) > 0 {
			agents = prev.agents
		}
		installedNote = "instalado: v" + prev.version + ", stacks " + strings.Join(prev.stacks, ", ")
	}
	banner()
	say("\n%s%s v%s%s %s%s%s", bold, pkgName, pkgVersion, reset, dim, installedNote, reset)

	checks := []doctorCheck{{"estado en " + stateDir(), prev != nil}}
	if prev != nil {
		checks = append(checks, doctorCheck{"instalado en la versión de este paquete (v" + pkgVersion + ")", prev.version == pkgVersion})
	}
	for _, key := range keys {
		checks = append(checks, stackChecks(key, agents, hookCommands)...)
	}
	checks = append(checks,
		doctorCheck{"graphify", runCommand("graphify", "--help").ok},
		doctorCheck{"binario de los hooks y de la revisión con evidencia (" + binPath() + ")", exists(binPath())},
	)
	checks = append(checks, claudeChecks(keys, agents, settings, hookCommands)...)
	checks = append(checks, memoryChecks(prev)...)
	if prev != nil && prev.settings.Bool("usageMod") {
		checks = append(checks, doctorCheck{"uso del plan (mod en CLAUDE_CODE_PLUGIN_DIRS)", usageModEnabled(settings)})
	}
	if repoRoot != "" {
		checks = append(checks, doctorCheck{"grafo del repo", existsIn(repoRoot, "graphify-out", "graph.json")})
	}
	failed := false
	for _, each := range checks {
		say("  %s%s %s", pick(each.ok, green+"✔", yellow+"✗"), reset, each.label)
		failed = failed || !each.ok
	}
	snapshots := listSnapshots()
	lastSnapshot := ""
	if len(snapshots) > 0 {
		lastSnapshot = " (último " + snapshots[0].id + ")"
	}
	logDim("Snapshots: %d%s", len(snapshots), lastSnapshot)
	if failed {
		logDim("Para completar: %s install", installCmd)
		return 1
	}
	return 0
}
