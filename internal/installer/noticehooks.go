package installer

// Until 4.0.37 the installer registered a session-start hook (`update-notice.js --agent <name>`) in
// Codex, Gemini CLI, Cursor, Copilot CLI and Antigravity to notify of a new version. There is no notice now: this
// only removes that entry from whoever has it (the paths are in noticeHooks of agents.go), without touching the
// person's hooks.

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
)

const (
	noticeScript = "update-notice.js"
	noticeEntry  = "mrydex-ai-update-notice"
)

// In the entry's JSON: `…update-notice.js\" --agent x` (command) or `…update-notice.js","--agent"` (Copilot CLI)
var noticeCommand = regexp.MustCompile(`update-notice\.js(\\" |",")--agent`)

func isNoticeEntry(item any) bool { return noticeCommand.MatchString(jsonx.Compact(item)) }

var noticeEvents = map[string]string{"codex": "SessionStart", "gemini": "SessionStart", "cursor": "sessionStart", "copilot": "sessionStart"}

// Removes the own entry from an agent's configuration. The error says which part of the hooks already there does not
// have the shape the agent uses: there the file is not touched.
func withoutNotice(key string, config *jsonx.Object) error {
	if key == "antigravity" {
		config.Delete(noticeEntry)
		return nil
	}
	event := noticeEvents[key]
	if !config.Has("hooks") {
		return nil
	}
	hooks := config.Object("hooks")
	if hooks == nil {
		return errors.New("hooks")
	}
	if !hooks.Has(event) {
		return nil
	}
	list, ok := hooks.Array(event)
	if !ok {
		return errors.New("hooks." + event)
	}
	kept := []any{}
	for _, item := range list {
		if !isNoticeEntry(item) {
			kept = append(kept, item)
		}
	}
	if len(kept) > 0 {
		hooks.Set(event, kept)
	} else {
		hooks.Delete(event)
	}
	dropIfEmpty(config, "hooks")
	return nil
}

// A hooks-only file left with none (empty or with only `version`) is deleted
func onlyVersion(config *jsonx.Object) bool {
	for _, name := range config.Keys() {
		if name != "version" {
			return false
		}
	}
	return true
}

// Returns true if the file changed. If the entry is there and could not be removed, adds the file to `stuck`.
func removeNoticeFrom(target noticeTarget, stuck *[]string) bool {
	filePath := filepath.Join(append([]string{rootOf(target.root)}, target.file...)...)
	if !exists(filePath) {
		return false
	}
	config := readJSONObject(filePath)
	err := errors.New("JSON")
	before := ""
	if config != nil {
		before = jsonx.Compact(config)
		err = withoutNotice(target.key, config)
	}
	if err != nil {
		// An unreadable file without the own entry is not this step's business: no notice
		if !strings.Contains(string(must(os.ReadFile(filePath))), noticeScript) {
			return false
		}
		logWarn("%s: %s does not have the expected format (%s): left untouched. Remove by hand the hook that runs %s", target.label, filePath, err, noticeScript)
		*stuck = append(*stuck, filePath)
		return false
	}
	// Without changes it is not rewritten: the file keeps the format the person gave it
	if jsonx.Compact(config) == before {
		return false
	}
	if target.dedicated && onlyVersion(config) {
		removed := removeFile(filePath)
		removeEmptyParent(filePath)
		return removed
	}
	return writeJSON(filePath, config)
}

// Agents the entry was removed from (`changed`) and files where it remains because they could not be edited (`stuck`)
func uninstallNoticeHooks() (changed, stuck []string) {
	for _, target := range noticeHooks {
		if exists(rootOf(target.root)) && removeNoticeFrom(target, &stuck) {
			changed = append(changed, target.label)
		}
	}
	return changed, stuck
}

// The entry that could not be removed keeps running the script at every session start: instead of pruning it (a broken
// hook), one that neither queries nor notifies is left. Without dangling entries it is not called, and pruning own files deletes it.
func keepSilentScript() {
	script := filepath.Join(stateDir(), noticeScript)
	track(script)
	if !opts.dryRun {
		check(os.WriteFile(script, []byte("process.stdout.write('{}');\n"), 0o644))
	}
}
