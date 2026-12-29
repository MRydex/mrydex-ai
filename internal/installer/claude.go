package installer

// ~/.claude/settings.json: hooks, variables, skills listing, deny rules and advisor.
// Each key it adds is recorded in the state (`state.settings`), so `uninstall` removes only what
// this installer put and never a configuration that was already there.

import (
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

func claudeSettingsPath() string { return filepath.Join(rootOf("claude"), "settings.json") }

// Folder where versions up to 4.2.9 copied the hooks as Node scripts
func legacyHookDir() string { return filepath.Join(rootOf("claude"), "hooks", pkgName) }

const (
	autocompactPct = "40"
	// §14.3.4: a subagent without `model` (general-purpose, skills, plugins) inherits the session's model;
	// measured with a Fable session: $0.90 per run against $0.15 on Sonnet, same result.
	subagentModel = "sonnet"
	// Skills listing that Claude Code sends to the model: 1% of the context by default. Measured with both skills
	// installed (135 skills in the listing): with 1%, 77 were left with only the name and did not activate on their own;
	// with 2%, 5; with 2.5%, none. Cost: 11,500 more tokens per session (38,600 to 50,100 of initial prompt).
	skillListingFraction = "0.025"
	// Permission mode: `auto`, a Claude Code classifier reviews each action and stops the risky ones. Only set
	// if the user did not choose a mode; `--bypass` sets the no-review mode and `--no-auto` sets none. Both are
	// remembered. Claude Code's first-time notice is not skipped: the person accepts it. Without auto mode on the account
	// or model, Claude Code starts in normal mode.
	permissionMode = "auto"
	bypassMode     = "bypassPermissions"
)

var envDefaults = []struct{ key, value string }{
	{"CLAUDE_AUTOCOMPACT_PCT_OVERRIDE", autocompactPct},
	{"CLAUDE_CODE_SUBAGENT_MODEL", subagentModel},
}

var secretDeny = []string{
	"Read(~/.ssh/**)", "Read(~/.aws/credentials)", "Read(**/.env)", "Read(**/.env.*)",
	"Read(**/*.pem)", "Read(**/*.key)", "Read(**/*.pfx)", "Read(**/secrets/**)",
	// gh and system credentials, writes over keys and deletions of root or home. With
	// permissionMode they are the only thing that stops a tool: deny rules apply in every mode.
	"Read(~/.config/gh/hosts.yml)", "Read(~/.credentials/**)", "Read(~/Library/Keychains/**)",
	"Edit(~/.ssh/**)", "Edit(~/.aws/credentials)",
	"Bash(rm -rf /)", "Bash(rm -rf ~)", "Bash(sudo rm -rf /)", "Bash(sudo rm -rf ~)",
	// Bash rules compare the exact command: the most common variants go separately
	"Bash(rm -rf /*)", "Bash(rm -rf ~/)", "Bash(rm -rf ~/*)", "Bash(rm -rf $HOME)",
}

// Path that sh, Git Bash and PowerShell read the same without quotes. The `~` of a Windows short name
// (`USUARI~1`) is not expanded: it only is at the start of the word.
var plainPath = regexp.MustCompile(`^[A-Za-z0-9_./:-][A-Za-z0-9_./:~-]*$`)

// hookLine is the settings.json command that runs a subcommand of the binary, and the shell it asks for.
// Claude Code runs the command with sh; on Windows with Git Bash, and with PowerShell if there is no Git Bash. A
// path without spaces goes unquoted and works in all three. Any other goes in single quotes, which expand nothing, and
// PowerShell only runs a quoted path with `&` in front: without Git Bash the entry asks for that shell.
func hookLine(binary, subcommand string, windows, gitBash bool) (command, shell string) {
	binary = slashed(binary)
	switch {
	case plainPath.MatchString(binary):
		return binary + " " + subcommand, ""
	case windows && !gitBash:
		return "& '" + strings.ReplaceAll(binary, "'", "''") + "' " + subcommand, "powershell"
	}
	return "'" + strings.ReplaceAll(binary, "'", `'\''`) + "' " + subcommand, ""
}

// hasGitBash says whether Claude Code has a Git Bash to use on Windows: the one configured for it, the one from a git
// on the PATH or the one in the folders where the Git installer leaves it.
func hasGitBash() bool {
	if os.Getenv("CLAUDE_CODE_GIT_BASH_PATH") != "" {
		return true
	}
	if _, err := lookExe("git"); err == nil {
		return true
	}
	for _, base := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LOCALAPPDATA")} {
		if base != "" && (exists(filepath.Join(base, "Git", "bin", "bash.exe")) || exists(filepath.Join(base, "Programs", "Git", "bin", "bash.exe"))) {
			return true
		}
	}
	return false
}

// A hook of this binary: `…/mrydex-ai hook <name>` or `…/mrydex-ai review hook-start|hook-stop`, with the path
// quoted or unquoted
var ownBinaryHook = regexp.MustCompile(`[/\\]` + regexp.QuoteMeta(pkgName) + `(\.exe)?["']? (hook [a-z-]+|review hook-(start|stop))$`)

// entryCommands are the commands of a settings.json hooks entry.
func entryCommands(entry any) []string {
	object, _ := entry.(*jsonx.Object)
	list, _ := object.Array("hooks")
	commands := make([]string, 0, len(list))
	for _, item := range list {
		each, _ := item.(*jsonx.Object)
		commands = append(commands, each.String("command"))
	}
	return commands
}

func anyCommand(entry any, match func(command string) bool) bool {
	for _, command := range entryCommands(entry) {
		if match(command) {
			return true
		}
	}
	return false
}

// Hook of this package (the binary, or the Node scripts of versions up to 4.2.9) or of one of the
// previous packages with those markers
func usesMarker(entry any, markers []string) bool {
	return anyCommand(entry, func(command string) bool {
		if ownBinaryHook.MatchString(command) {
			return true
		}
		for _, marker := range markers {
			if strings.Contains(command, "/"+marker+"/") {
				return true
			}
		}
		return false
	})
}

// eachHookEvent goes through the settings.hooks events that have a list and replaces it with what keep returns.
func filterHookEntries(settings *jsonx.Object, keep func(entry any) bool) {
	hooks := settings.Object("hooks")
	for _, event := range hooks.Keys() {
		list, ok := hooks.Array(event)
		if !ok {
			continue
		}
		kept := []any{}
		for _, entry := range list {
			if keep(entry) {
				kept = append(kept, entry)
			}
		}
		hooks.Set(event, kept)
	}
}

// Removes from settings.hooks the entries of this package and, from the previous packages, the ones that are
// replaced: those of the requested stacks, and always session-start and guard-secrets (they are the same hook in
// all of them: two entries would run it twice).
func stripOwnHooks(settings *jsonx.Object, keys []string) {
	markers := append([]string{pkgName}, legacyMarkersOf(keys)...)
	shared := func(command string) bool {
		for _, marker := range legacyMarkers {
			if strings.Contains(command, "/"+marker+"/session-start.js") || strings.Contains(command, "/"+marker+"/guard-secrets.js") {
				return true
			}
		}
		return false
	}
	filterHookEntries(settings, func(entry any) bool { return !usesMarker(entry, markers) && !anyCommand(entry, shared) })
}

func dropEmptyHooks(settings *jsonx.Object) {
	hooks := settings.Object("hooks")
	for _, event := range hooks.Keys() {
		if list, ok := hooks.Array(event); ok && len(list) == 0 {
			hooks.Delete(event)
		}
	}
	dropIfEmpty(settings, "hooks")
}

// Reinstalling replaces only the own entries; the rest of the hooks are not touched
func addOwnHooks(settings *jsonx.Object, keys []string, hooks []hook) {
	settingsHooks := childObject(settings, "hooks")
	stripOwnHooks(settings, keys)
	windows := runtime.GOOS == "windows"
	gitBash := !windows || hasGitBash()
	entry := func(subcommand string, timeout int) *jsonx.Object {
		command, shell := hookLine(binPath(), subcommand, windows, gitBash)
		item := jsonx.Obj("type", "command", "command", command)
		if shell != "" {
			item.Set("shell", shell)
		}
		item.Set("timeout", timeout)
		return item
	}
	sessionStart, _ := settingsHooks.Array("SessionStart")
	settingsHooks.Set("SessionStart", append(sessionStart, jsonx.Obj("hooks", []any{entry("hook session-start", 30)})))
	for _, each := range hooks {
		item := jsonx.NewObject()
		if each.matcher != "" {
			item.Set("matcher", each.matcher)
		}
		item.Set("hooks", []any{entry(each.command(), each.timeout)})
		settingsHooks.Set(each.event, append(childList(settingsHooks, each.event), item))
	}
}

// Loose caveman hooks that previous versions left next to the plugin (each event was
// injected twice). The subagent one stays: the plugin does not bring it. Also the
// `headroom init hook ensure` and `graphify hook-guard` hooks of previous versions (§14.5).
var (
	cavemanLooseHook = jsre.Compile(`\.claude[\\/]+hooks[\\/]+caveman-(activate|mode-tracker)\.js"?$`, "")
	headroomHook     = jsre.Compile(`headroom(\.exe)?"? init hook ensure`, "i")
	graphifyGuard    = jsre.Compile(`graphify(\.exe)?"? hook-guard`, "i")
)

func dropStaleHooks(settings *jsonx.Object) {
	cavemanPlugin := settings.Object("enabledPlugins").Value("caveman@caveman") == true
	stale := func(command string) bool {
		return (cavemanPlugin && cavemanLooseHook.MatchString(command)) || headroomHook.MatchString(command) || graphifyGuard.MatchString(command)
	}
	filterHookEntries(settings, func(entry any) bool { return !anyCommand(entry, stale) })
	dropEmptyHooks(settings)
}

// Headroom plugin of previous versions: its hooks relaunch the proxy in every session
func dropLegacyHeadroom(settings *jsonx.Object) {
	settings.Object("enabledPlugins").Delete("headroom@headroom-marketplace")
	settings.Object("extraKnownMarketplaces").Delete("headroom-marketplace")
	if env := childObject(settings, "env"); env.Value("ANTHROPIC_BASE_URL") == legacyHeadroomURL {
		env.Delete("ANTHROPIC_BASE_URL")
	}
}

// Default environment variables and skills listing. Returns whether there is another route to the model
func applyEnvAndListing(settings, settingsState *jsonx.Object) bool {
	env := settings.Object("env")
	// Do not override the user's own gateway or provider (system variable, Bedrock or Vertex)
	ownRoute := false
	for _, key := range []string{"ANTHROPIC_BASE_URL", "CLAUDE_CODE_USE_BEDROCK", "CLAUDE_CODE_USE_VERTEX"} {
		for _, value := range []any{env.Value(key), os.Getenv(key)} {
			ownRoute = ownRoute || (truthy(value) && value != legacyHeadroomURL)
		}
	}
	// A value the user already configured is not overridden
	for _, each := range envDefaults {
		if !env.Has(each.key) {
			env.Set(each.key, each.value)
			remember(settingsState, "env", []string{each.key})
		}
	}
	if !settings.Has("skillListingBudgetFraction") {
		settings.Set("skillListingBudgetFraction", jsonx.Number(skillListingFraction))
		settingsState.Set("listing", true)
	}
	return ownRoute
}

// The skills this package installs go in the listing with only the name: the name already says what they are for, and the
// global block and the team skill's tables say when to load them. Measured with 41 requests that do not
// name the skill: 41 hits with full description and 41 with name only, with 14,000 fewer tokens per
// session (56,300 to 42,200 of initial prompt). Returns the number of own skills.
func applySkillOverrides(settings, settingsState *jsonx.Object, keys []string) int {
	overrides := childObject(settings, "skillOverrides")
	installedSkills := dirNames(filepath.Join(rootOf("claude"), "skills"))
	var ownSkills []string
	for _, key := range keys {
		ownSkills = append(ownSkills, stacks[key].skill)
	}
	for _, name := range skillNames(externalFor(keys)) {
		if name == "*" {
			// `*` (ponytail): the folders it left, which all start with the repo name
			ownSkills = append(ownSkills, filter(installedSkills, func(dir string) bool { return strings.HasPrefix(dir, "ponytail") })...)
		} else {
			ownSkills = append(ownSkills, name)
		}
	}
	// The skill of a removed stack is no longer there: its override, if it is the one this installer put, is not either
	for _, key := range stackKeys {
		skill := stacks[key].skill
		if !contains(ownSkills, skill) && contains(settingsState.Strings("overrides"), skill) && overrides.Value(skill) == "name-only" {
			overrides.Delete(skill)
		}
	}
	var newOverrides []string
	for _, name := range ownSkills {
		if !overrides.Has(name) {
			overrides.Set(name, "name-only")
			newOverrides = append(newOverrides, name)
		}
	}
	remember(settingsState, "overrides", newOverrides)
	return len(ownSkills)
}

// Base list of secrets the agent does not read. Adds the new rules without removing the user's.
func applyDenyRules(settings, settingsState *jsonx.Object) {
	permissions := childObject(settings, "permissions")
	deny := childList(permissions, "deny")
	newDeny := filter(secretDeny, func(rule string) bool { return !listHas(deny, rule) })
	permissions.Set("deny", append(deny, jsonx.List(newDeny)...))
	remember(settingsState, "deny", newDeny)
}

// `mode` in the state: the mode this installer set; false = --no-auto was requested and none is set.
// true is from versions up to 2.1.6, which set bypassPermissions without anyone asking: it becomes auto.
func ownMode(settingsState *jsonx.Object) string {
	if settingsState.Value("mode") == true {
		return bypassMode
	}
	return settingsState.String("mode")
}

// Leaves the mode that applies. Returns the notice of a mode that changed on its own or of an option that
// was not applied ("" if there is nothing to notify).
func applyPermissionMode(settings, settingsState *jsonx.Object) string {
	permissions := settings.Object("permissions")
	current, hasCurrent := permissions.Get("defaultMode")
	own := ownMode(settingsState)
	isOurs := own != "" && current == own
	if opts.modeSet && opts.mode == "" {
		if isOurs {
			permissions.Delete("defaultMode")
		}
		settingsState.Set("mode", false)
		return ""
	}
	wanted := opts.mode
	if !opts.modeSet {
		switch remembered := settingsState.Value("mode"); remembered {
		case nil, true:
			wanted = permissionMode
		default:
			wanted, _ = remembered.(string) // false: asked not to set any
		}
	}
	if wanted == "" {
		return ""
	}
	// A mode the person chose is not overridden
	if hasCurrent && !isOurs {
		if opts.modeSet && current != opts.mode {
			return "Claude Code: you had already chosen the " + display(current) + " mode, it is not changed to " + opts.mode + ". To change it, delete permissions.defaultMode from ~/.claude/settings.json and repeat the command with the same option"
		}
		return ""
	}
	note := ""
	if isOurs && current == bypassMode && wanted == permissionMode {
		note = "Claude Code: the mode changed from " + bypassMode + " to " + permissionMode + ". If your account or model does not have auto mode, Claude Code uses the normal mode (asks for approval). Go back to the previous one: install --bypass"
	}
	permissions.Set("defaultMode", wanted)
	settingsState.Set("mode", wanted)
	return note
}

// display shows a settings.json value inside a message: a text as is, anything else as JSON.
func display(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	return jsonx.Compact(value)
}

func logPermissionMode(settings, settingsState *jsonx.Object, note string) {
	if note != "" {
		logWarn("%s", note)
	}
	mode := settings.Object("permissions").String("defaultMode")
	if mode == "" || mode != settingsState.String("mode") {
		return
	}
	if mode == bypassMode {
		logWarn("Claude Code: %s mode, tools run without asking for approval (deny rules still apply). Back to auto mode: install --auto", bypassMode)
	}
	if mode == permissionMode {
		logOk("Claude Code: %s mode, a classifier reviews each action and stops the risky ones (deny rules still apply). Claude Code asks you to accept it the first time. To not set it: install --no-auto", permissionMode)
	}
}

// percent is a settings.json fraction as a percentage: 0.025 → "2.5".
func percent(value any) string {
	number, ok := value.(jsonx.Number)
	fraction, err := strconv.ParseFloat(string(number), 64)
	if !ok || err != nil {
		return display(value)
	}
	return formatNumber(fraction * 100)
}

// Hooks (SessionStart: loads the project's tasks/lessons.md; edit: secrets, format and rules of the
// stack), autocompaction, subagent model, skills listing and deny rules. Removes what Headroom left
// in previous versions (route to the proxy and its hooks): without the proxy, every call to the model fails.
func applyClaudeSettings(keys []string, settingsState *jsonx.Object) {
	claudeDir := rootOf("claude")
	if !exists(claudeDir) {
		return
	}
	settingsPath := claudeSettingsPath()
	settings := readJSONObject(settingsPath)
	if settings == nil {
		logWarn("~/.claude/settings.json is not valid JSON: the hooks were not installed")
		return
	}

	hooks := hooksFor(keys)
	names := []string{"session-start"}
	for _, each := range hooks {
		names = append(names, each.name)
	}
	names = unique(names)
	// Hooks folders of the packages this one replaces
	if !opts.dryRun {
		for _, marker := range legacyMarkersOf(keys) {
			check(os.RemoveAll(filepath.Join(claudeDir, "hooks", marker)))
		}
	}

	addOwnHooks(settings, keys, hooks)
	dropStaleHooks(settings)
	dropLegacyHeadroom(settings)
	ownRoute := applyEnvAndListing(settings, settingsState)
	ownSkillCount := applySkillOverrides(settings, settingsState, keys)
	advisorNote := configureAdvisor(settings, ownRoute)
	applyDenyRules(settings, settingsState)
	modeNote := applyPermissionMode(settings, settingsState)
	if settingsState.Bool("usageMod") {
		enableUsageMod(settings)
	}

	changed := writeJSON(settingsPath, settings)
	logPermissionMode(settings, settingsState, modeNote)
	if opts.dryRun {
		say("%s[dry-run] Claude Code: hooks %s; settings.json %s%s", dim, strings.Join(names, ", "), pick(changed, "would change", "no changes"), reset)
		return
	}
	logOk("Claude Code: hooks %s", strings.Join(names, ", "))
	if ownRoute {
		say("  %sThere is already another route to the model (ANTHROPIC_BASE_URL, Bedrock or Vertex): not changed%s", dim, reset)
	}
	env := settings.Object("env")
	logOk("Claude Code: auto-compaction at %s%%, subagents without their own model on %s, skill listing with %s%% of the context",
		display(env.Value("CLAUDE_AUTOCOMPACT_PCT_OVERRIDE")), display(env.Value("CLAUDE_CODE_SUBAGENT_MODEL")), percent(settings.Value("skillListingBudgetFraction")))
	logOk("Claude Code: %d skills listed by name only (skillOverrides), %d deny rules for reading secrets", ownSkillCount, len(childList(settings.Object("permissions"), "deny")))
	say("%s", advisorNote)
}

// Advisor (§14.3.5): not configured by default. Anthropic (Nov 2026) measured that no pairing clearly beats
// the executor alone and the team measured 10x cost with a same-level advisor. Only with an explicit
// `--advisor <model>`; `off` removes the existing one. Returns the line to show.
func configureAdvisor(settings *jsonx.Object, ownRoute bool) string {
	sessionIsFable := strings.Contains(settings.String("model"), "fable")
	if opts.advisor == "off" {
		settings.Delete("advisorModel")
		return "  " + green + "✔" + reset + " Claude Code: advisor removed"
	}
	if opts.advisor != "" {
		settings.Set("advisorModel", opts.advisor)
	}
	if advisor := settings.Value("advisorModel"); truthy(advisor) {
		warn := ""
		if ownRoute {
			warn = "\n  " + yellow + "⚠" + reset + " The advisor works with the Anthropic API, Claude Platform on AWS and Claude Models on Google Cloud; not with Bedrock, Agent Platform or Foundry. If the plan bills Fable with usage credits, run /model fable first"
		}
		return "  " + green + "✔" + reset + " Claude Code: advisor " + display(advisor) + " (billed at the advisor's price; the model consults it on its own when getting oriented, when stuck and before finishing; remove with --advisor off)" + warn
	}
	if sessionIsFable {
		return "  " + dim + "Advisor: the session is already Fable, an advisor of the same level adds nothing" + reset
	}
	return "  " + dim + "Advisor: not configured by default (measured: it does not improve the executor alone); --advisor fable turns it on" + reset
}

// Removes the keys this installer put, only if they still have the value they were given
func removeOwnValues(settings, settingsState *jsonx.Object) {
	env := settings.Object("env")
	for _, key := range settingsState.Strings("env") {
		for _, each := range envDefaults {
			if each.key == key && env.Value(key) == each.value {
				env.Delete(key)
			}
		}
	}
	if number, ok := settings.Value("skillListingBudgetFraction").(jsonx.Number); ok && settingsState.Bool("listing") {
		fraction, err := strconv.ParseFloat(string(number), 64)
		wanted, _ := strconv.ParseFloat(skillListingFraction, 64)
		if err == nil && math.Abs(fraction-wanted) < 2.220446049250313e-16 {
			settings.Delete("skillListingBudgetFraction")
		}
	}
	overrides := settings.Object("skillOverrides")
	for _, name := range settingsState.Strings("overrides") {
		if overrides.Value(name) == "name-only" {
			overrides.Delete(name)
		}
	}
	permissions := settings.Object("permissions")
	if own := ownMode(settingsState); own != "" && permissions.Value("defaultMode") == own {
		permissions.Delete("defaultMode")
	}
	for _, list := range []string{"deny", "allow"} {
		rules, ok := permissions.Array(list)
		if !ok {
			continue
		}
		own := settingsState.Strings(list)
		kept := []any{}
		for _, rule := range rules {
			if text, isText := rule.(string); !isText || !contains(own, text) {
				kept = append(kept, rule)
			}
		}
		permissions.Set(list, kept)
	}
}

// Objects left empty by this cleanup
func dropEmptyObjects(settings *jsonx.Object) {
	dropIfEmpty(settings, "env")
	dropIfEmpty(settings, "skillOverrides")
	permissions := settings.Object("permissions")
	for _, list := range []string{"deny", "allow"} {
		if rules, ok := permissions.Array(list); ok && len(rules) == 0 {
			permissions.Delete(list)
		}
	}
	dropIfEmpty(settings, "permissions")
}

// Uninstall: removes the own hooks and what the state says this installer added, only if it
// still has the value it was given. What the user changed afterwards stays.
func cleanClaudeSettings(settingsState *jsonx.Object) {
	settingsPath := claudeSettingsPath()
	if !exists(settingsPath) {
		disableUsageMod(jsonx.NewObject()) // without settings.json the mod folder remains
		return
	}
	settings := readJSONObject(settingsPath)
	if settings == nil {
		logWarn("~/.claude/settings.json is not valid JSON: not cleaned")
		return
	}
	stripOwnHooks(settings, nil)
	dropEmptyHooks(settings)
	removeOwnValues(settings, settingsState)
	disableUsageMod(settings)
	dropEmptyObjects(settings)

	if writeJSON(settingsPath, settings) {
		logOk("%sClaude Code: hooks and settings of %s outside settings.json", pick(opts.dryRun, "[dry-run] ", ""), pkgName)
	}
	// Hooks scripts of versions up to 4.2.9
	if !opts.dryRun {
		check(os.RemoveAll(legacyHookDir()))
	}
	removeEmptyParent(legacyHookDir())
}
