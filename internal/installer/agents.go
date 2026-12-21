package installer

// Dónde vive la configuración global de cada agente. Un agente cuenta como instalado si su carpeta existe:
// el instalador nunca la crea para un agente que no está.
//
// Rutas de OpenCode, Kilo Code, Qwen Code, Windsurf, Kiro y Copilot CLI revisadas en 2026-11: son las
// que usa cada agente para skills e instrucciones globales. Al sumar un agente, confirmar su ruta en la
// documentación del agente (fila "Docs de agentes" de FUENTES.md).

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// XDG_CONFIG_HOME solo si es absoluto, como hace OpenCode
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

// Claves de agentRoots, en orden
var agentKeys = []string{"claude", "codex", "copilot", "cursor", "gemini", "antigravity", "opencode", "kilo", "qwen", "windsurf", "kiro"}

// rootOf es la carpeta global de un agente.
func rootOf(key string) string {
	home := homeDir()
	switch key {
	case "claude":
		return filepath.Join(home, ".claude")
	// Codex y Copilot CLI aceptan mover su carpeta con una variable de entorno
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
	panic("agente sin carpeta: " + key)
}

// En Windows las rutas no distinguen mayúsculas
func samePath(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(absPath(a), absPath(b))
	}
	return absPath(a) == absPath(b)
}

// La carpeta raíz de un agente no se borra nunca: que exista es lo que lo da por instalado
func isAgentRoot(dir string) bool {
	for _, key := range agentKeys {
		if samePath(rootOf(key), dir) {
			return true
		}
	}
	return false
}

type agentFile struct{ label, root, file string }

// Archivo de instrucciones globales de cada agente: recibe el bloque marcado.
// Windsurf (global_rules.md) queda afuera: su límite de caracteres es menor que el bloque.
var instructionFiles = []agentFile{
	{"Claude Code", "claude", "CLAUDE.md"},
	{"Codex", "codex", "AGENTS.md"},
	{"Gemini CLI", "gemini", "GEMINI.md"},
	{"OpenCode", "opencode", "AGENTS.md"},
	{"Kilo Code", "kilo", "AGENTS.md"},
	{"Qwen Code", "qwen", "QWEN.md"},
	{"Copilot CLI", "copilot", "copilot-instructions.md"},
}

// Carpetas de skills propias de cada agente, además de las tres de siempre (~/.claude/skills,
// ~/.agents/skills y ~/.gemini/config/skills). Solo con `--agent all` y si el agente está instalado.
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

// Carpetas globales de skills de los agentes que se pueden elegir con --agent. `all` (y cursor, windsurf,
// universal, copilot) usa las tres.
var coreSkillAgents = []string{"antigravity", "claude", "codex"}

func coreSkillDir(agent string) (skillDir, bool) {
	home := homeDir()
	switch agent {
	case "antigravity":
		return skillDir{filepath.Join(home, ".gemini", "config", "skills"), "Antigravity"}, true
	case "claude":
		return skillDir{filepath.Join(home, ".claude", "skills"), "Claude Code"}, true
	// Carpeta de skills de usuario de Codex (documentada: $HOME/.agents/skills)
	case "codex":
		return skillDir{filepath.Join(home, ".agents", "skills"), "Codex"}, true
	}
	return skillDir{}, false
}

// skillDirs son las carpetas de skills globales de los agentes elegidos.
func skillDirs(agents agentSet) []skillDir {
	var dirs []skillDir
	core := agents.list
	if agents.all {
		core = coreSkillAgents
	}
	for _, agent := range core {
		// Con todos los agentes, Antigravity solo si está: crear ~/.gemini haría pasar a Gemini CLI por instalado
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
	// Con todos los agentes, también la carpeta de skills propia de cada agente que esté instalado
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
	// El archivo es solo de hooks, así que vacío se borra; el de Gemini CLI es su settings.json
	dedicated bool
}

// Archivo donde cada agente lee sus hooks de inicio de sesión: ahí quedó el hook de aviso de versión nueva que
// registraba una versión hasta la 4.0.37, y de ahí se quita (noticehooks.go).
var noticeHooks = []noticeTarget{
	{"codex", "Codex", "codex", []string{"hooks.json"}, true},
	{"gemini", "Gemini CLI", "gemini", []string{"settings.json"}, false},
	{"cursor", "Cursor", "cursor", []string{"hooks.json"}, true},
	{"copilot", "Copilot CLI", "copilot", []string{"hooks", "mrydex-ai.json"}, true},
	{"antigravity", "Antigravity", "antigravity", []string{"hooks.json"}, true},
}

// Carpetas que aparecieron después de calcular `known`: un agente cuya carpeta se creó a mitad de la corrida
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
