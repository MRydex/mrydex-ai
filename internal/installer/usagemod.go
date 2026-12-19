package installer

// Mod de Claude Code que muestra el uso del plan arriba del prompt (`mrydex-ai usage on|off`).
// Se copia a ~/.mrydex-ai/mods/uso-plan y se carga en todas las sesiones por CLAUDE_CODE_PLUGIN_DIRS, en el
// `env` de ~/.claude/settings.json. Esa variable es una lista: las carpetas del usuario no se tocan.

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
)

const (
	pluginDirsKey = "CLAUDE_CODE_PLUGIN_DIRS"
	usageModRoot  = "mods/uso-plan"
)

func usageModDir() string { return filepath.Join(stateDir(), "mods", "uso-plan") }

// pluginDirs son las carpetas de CLAUDE_CODE_PLUGIN_DIRS en settings.json.
func pluginDirs(settings *jsonx.Object) []string {
	return strings.Split(settings.Object("env").String(pluginDirsKey), string(os.PathListSeparator))
}

func otherPluginDirs(settings *jsonx.Object) []string {
	return filter(pluginDirs(settings), func(dir string) bool { return dir != "" && dir != usageModDir() })
}

func usageModEnabled(settings *jsonx.Object) bool {
	return contains(pluginDirs(settings), usageModDir()) && exists(filepath.Join(usageModDir(), "hooks", "register.tsx"))
}

func enableUsageMod(settings *jsonx.Object) {
	childObject(settings, "env").Set(pluginDirsKey, strings.Join(append(otherPluginDirs(settings), usageModDir()), string(os.PathListSeparator)))
	if opts.dryRun {
		return
	}
	// Copia limpia: un archivo que una versión nueva del mod ya no trae no queda cargándose
	check(os.RemoveAll(usageModDir()))
	copyAssets(usageModRoot, usageModDir(), func(rel string) bool {
		return contains(strings.Split(rel, "/"), "tests") // las pruebas del mod no se instalan
	})
}

func disableUsageMod(settings *jsonx.Object) {
	if others := otherPluginDirs(settings); len(others) > 0 {
		settings.Object("env").Set(pluginDirsKey, strings.Join(others, string(os.PathListSeparator)))
	} else if env := settings.Object("env"); env != nil {
		env.Delete(pluginDirsKey)
		dropIfEmpty(settings, "env")
	}
	if !opts.dryRun {
		check(os.RemoveAll(usageModDir()))
	}
}
