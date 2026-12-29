package installer

// Claude Code mod that shows plan usage above the prompt (`mrydex-ai usage on|off`).
// It is copied to ~/.mrydex-ai/mods/uso-plan and loaded in every session through CLAUDE_CODE_PLUGIN_DIRS, in the
// `env` of ~/.claude/settings.json. That variable is a list: the user's folders are not touched.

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

// pluginDirs are the CLAUDE_CODE_PLUGIN_DIRS folders in settings.json.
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
	// Clean copy: a file that a new version of the mod no longer brings is not left loaded
	check(os.RemoveAll(usageModDir()))
	copyAssets(usageModRoot, usageModDir(), func(rel string) bool {
		return contains(strings.Split(rel, "/"), "tests") // the mod's tests are not installed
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
