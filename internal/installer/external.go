package installer

// Third-party code: caveman, external skills, Claude Code plugins and the context7 MCP.
// None of this runs with `--no-external` or in `sync`.

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// Route to the Headroom proxy that previous versions of the installer left
const legacyHeadroomURL = "http://127.0.0.1:8787"

// Caveman: the skill alone is not enough (measured: +33% words without the plugin). The official installer is used,
// which detects the agents; in a repo, --with-init leaves always-on rules.
const cavemanPkg = "github:JuliusBrussee/caveman"

type claudePlugin struct {
	id string
	// Marketplace repo; "" for the official one (already known to Claude Code)
	repo string
}

func pluginName(id string) string { name, _, _ := strings.Cut(id, "@"); return name }
func pluginMarketplace(id string) string {
	_, marketplace, _ := strings.Cut(id, "@")
	return marketplace
}

func pluginIDs(plugins []claudePlugin) []string {
	ids := make([]string, len(plugins))
	for i, plugin := range plugins {
		ids[i] = plugin.id
	}
	return ids
}

func warnLine(format string, args ...any) { say("  "+yellow+"⚠"+reset+" "+format, args...) }

// Enables Claude Code plugins from settings.json: Claude Code installs them on startup.
func enableClaudePlugins(plugins []claudePlugin) {
	if !exists(rootOf("claude")) {
		return
	}
	settingsPath := claudeSettingsPath()
	settings := readJSONObject(settingsPath)
	if settings == nil {
		warnLine("~/.claude/settings.json is not valid JSON: plugins were not enabled")
		return
	}
	// A plugin already active from another marketplace is not duplicated (same name before '@')
	enabledNames := map[string]bool{}
	enabled := settings.Object("enabledPlugins")
	for _, key := range enabled.Keys() {
		if enabled.Value(key) == true {
			enabledNames[pluginName(key)] = true
		}
	}
	var missing []claudePlugin
	for _, plugin := range plugins {
		if !enabledNames[pluginName(plugin.id)] {
			missing = append(missing, plugin)
		}
	}
	if len(missing) == 0 {
		return
	}
	marketplaces := childObject(settings, "extraKnownMarketplaces")
	enabled = childObject(settings, "enabledPlugins")
	for _, plugin := range missing {
		if marketplace := pluginMarketplace(plugin.id); plugin.repo != "" && marketplaces.Value(marketplace) == nil {
			// Same format as `claude plugin marketplace add`: if it differs, the CLI rejects the marketplace
			marketplaces.Set(marketplace, jsonx.Obj("source", jsonx.Obj("source", "github", "repo", plugin.repo)))
		}
		enabled.Set(plugin.id, true)
	}
	writeJSON(settingsPath, settings)
	logOk("Claude Code: %s enabled in ~/.claude/settings.json", strings.Join(pluginIDs(missing), ", "))
}

var (
	cavemanDetected = regexp.MustCompile(`→ ([^\n\r\x{2028}\x{2029}]+?) detected`)
	cavemanNpxLine  = jsre.Compile(`^[ \t]*\$ npx (.+)$`, "m")
	cavemanSource   = regexp.MustCompile(`^JuliusBrussee/caveman(?:[@#][\w.-]+)?$`)
	spaces          = jsre.Compile(`\s+`, "")
)

func installCaveman(repoRoots []string) {
	say("\n%s%sCaveman:%s installing the plugin for the detected agents...", bold, cyan, reset)
	// --no-hooks: in Claude Code the plugin brings the hooks; adding them in settings.json duplicates them
	// --allow-git=root: npm 12 does not download from a git origin by default (EALLOWGIT); npm 10 and 11 ignore the flag
	base := []string{"-y", "--allow-git=root", cavemanPkg, "--", "--non-interactive", "--no-color", "--no-hooks"}
	withInit := append(append([]string{}, base...), "--with-init")
	if opts.dryRun {
		say("%s[dry-run] npx %s%s", dim, strings.Join(base, " "), reset)
		for _, root := range repoRoots {
			say("%s[dry-run] (in %s) npx %s%s", dim, root, strings.Join(withInit, " "), reset)
		}
		return
	}

	global := runNpx(homeDir(), base...)
	var agents []string
	for _, match := range cavemanDetected.FindAllStringSubmatch(global.output, -1) {
		agents = append(agents, match[1])
	}
	globalOk := global.ok
	if !globalOk {
		// On Windows the caveman installer fails to launch its own `npx skills add`:
		// the same commands it listed are retried directly.
		ran := 0
		globalOk = true
		for _, match := range cavemanNpxLine.FindAllStringSubmatch(lineEnds(global.output), -1) {
			args := filter(spaces.Split(jsTrim(match[1]), -1), func(arg string) bool { return arg != "-y" })
			if len(args) < 3 || args[0] != "skills" || args[1] != "add" || !cavemanSource.MatchString(args[2]) {
				continue
			}
			ran++
			globalOk = globalOk && runNpx(homeDir(), append([]string{"-y", skillsCLI}, args[1:]...)...).ok
		}
		globalOk = globalOk && ran > 0
	}
	if globalOk {
		detected := "no agents detected"
		if len(agents) > 0 {
			detected = strings.Join(agents, ", ")
		}
		logOk("caveman global: %s", detected)
	} else {
		warnLine("caveman global failed. Run by hand: npx -y --allow-git=root %s", cavemanPkg)
	}
	// If the official installer does not find the `claude` CLI, the plugin is enabled from settings.json
	enableClaudePlugins([]claudePlugin{{id: "caveman@caveman", repo: "JuliusBrussee/caveman"}})

	for _, root := range repoRoots {
		if runNpx(root, withInit...).ok {
			logOk("caveman: always-on rules in %s", root)
		} else {
			warnLine("caveman --with-init failed in %s", root)
		}
	}
}

// Without links: one inside a third-party repo can point to any file on the machine
func copyWithoutLinks(source, dest string) error {
	return copyTree(source, dest, func(path string, entry fs.DirEntry) bool { return isSymlink(path) })
}

// Positions where a line starts, as `^` sees them with JavaScript's `m` flag
func lineStarts(text string) []int {
	starts := []int{0}
	normalized := lineEnds(text)
	for i := 0; i < len(normalized); i++ {
		if normalized[i] == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

// findAtLineStart finds the first line where the rule (anchored with \A) matches from its start.
func findAtLineStart(rule *regexp.Regexp, text string) []int {
	for _, start := range lineStarts(text) {
		if match := rule.FindStringSubmatchIndex(text[start:]); match != nil {
			for i := range match {
				if match[i] >= 0 {
					match[i] += start
				}
			}
			return match
		}
	}
	return nil
}

// JavaScript whitespace that is not a line end (`[^\S\r\n]`)
const blank = `[\t\x0b\f \x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}]`

var (
	frontmatterBlock = regexp.MustCompile(`\A---\r?\n(?s:.*?)\r?\n---`)
	noModelFlag      = jsre.Compile(`^disable-model-invocation:\s*true[ \t]*\r?\n`, "")
	descriptionTitle = regexp.MustCompile(`\A## Description(?:` + blank + `*\r?\n)+([^\r\n]+)`)
)

// Skills their author marked as `/name` only (`disable-model-invocation: true`): the agent does not see them in its
// listing nor can it load them on its own. The mark is removed in the installed copy, so all the skills the
// package brings are usable by the agent. Returns the ones it changed.
func enableModelInvocation(names []string) []string {
	var enabled []string
	for _, name := range names {
		for _, dir := range []string{".agents", ".claude"} {
			file := filepath.Join(homeDir(), dir, "skills", name, "SKILL.md")
			content, err := os.ReadFile(file)
			if err != nil {
				continue
			}
			text := string(content)
			frontmatter := frontmatterBlock.FindString(text)
			if frontmatter == "" {
				continue
			}
			match := findAtLineStart(noModelFlag, frontmatter)
			if match == nil {
				continue
			}
			check(os.WriteFile(file, []byte(frontmatter[:match[0]]+frontmatter[match[1]:]+text[len(frontmatter):]), 0o644))
			enabled = append(enabled, name)
		}
	}
	return unique(enabled)
}

// `skills add` exits with 0 even if it skips a skill: it happens when the source repo publishes the SKILL.md without
// frontmatter. Those are copied from a clone with a minimal frontmatter (folder name and the paragraph
// of "## Description"), so the agent lists them and can load them. Returns the ones that ended up installed.
func installWithoutFrontmatter(repo, ref string, names []string) []string {
	tmp := must(os.MkdirTemp("", "skills-src-"))
	defer os.RemoveAll(tmp)
	// The same pinned commit as `skills add`: a clone of HEAD would bring unreviewed code
	git := func(args ...string) bool { return runCommand("git", append([]string{"-C", tmp}, args...)...).ok }
	if !(git("init", "--quiet") && git("fetch", "--depth", "1", "--quiet", "https://github.com/"+repo+".git", ref) && git("checkout", "--quiet", "FETCH_HEAD")) {
		warnLine("%s: could not download commit %s (was it deleted from the repo?)", repo, ref[:7])
		return nil
	}
	// Folder of each skill in the clone, by name
	sources := map[string]string{}
	check(filepath.WalkDir(tmp, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && entry.Name() == "SKILL.md" {
			sources[filepath.Base(filepath.Dir(path))] = filepath.Dir(path)
		}
		return err
	}))
	var installed []string
	for _, name := range names {
		source, ok := sources[name]
		if !ok || isSymlink(filepath.Join(source, "SKILL.md")) {
			continue
		}
		text := string(must(os.ReadFile(filepath.Join(source, "SKILL.md"))))
		match := findAtLineStart(descriptionTitle, text)
		if strings.HasPrefix(text, "---") || match == nil {
			continue
		}
		description := jsTrim(text[match[2]:match[3]])
		if description == "" {
			continue
		}
		for _, dir := range []string{".agents", ".claude"} {
			if !existsIn(homeDir(), dir) {
				continue
			}
			dest := filepath.Join(homeDir(), dir, "skills", name)
			check(copyWithoutLinks(source, dest))
			check(os.WriteFile(filepath.Join(dest, "SKILL.md"), []byte("---\nname: "+name+"\ndescription: "+jsonx.Quote(description)+"\n---\n\n"+text), 0o644))
		}
		installed = append(installed, name)
	}
	return installed
}

// Reports which skills of a repo ended up installed, copied without frontmatter or not installed
func reportRepoSkills(source pinnedSource) {
	isInstalled := func(name string) bool {
		return name == "*" || existsIn(homeDir(), ".agents", "skills", name, "SKILL.md") || existsIn(homeDir(), ".claude", "skills", name, "SKILL.md")
	}
	skipped := filter(source.skills, func(name string) bool { return !isInstalled(name) })
	var copied []string
	if len(skipped) > 0 {
		copied = installWithoutFrontmatter(source.repo, source.ref, skipped)
	}
	missing := filter(skipped, func(name string) bool { return !contains(copied, name) })
	logOk("%s: %s", source.repo, strings.Join(filter(source.skills, func(name string) bool { return !contains(missing, name) }), ", "))
	if len(copied) > 0 {
		say("  %s%s: %d without frontmatter at the source, copied with a minimal one (%s)%s", dim, source.repo, len(copied), strings.Join(copied, ", "), reset)
	}
	// On Windows, Defender may quarantine a SKILL.md with example payloads (false positive).
	// No exclusions are added (rule §11.9 / §15.15): it says where to look and the user decides.
	if len(missing) > 0 {
		antivirus := pick(runtime.GOOS == "windows", ". If it was the antivirus: Windows Security > Virus & threat protection > Protection history", "")
		warnLine("%s: %s not installed%s", source.repo, strings.Join(missing, ", "), antivirus)
	}
	if enabled := enableModelInvocation(source.skills); len(enabled) > 0 {
		say("  %s%s: the agent can now load %s on its own (they came only for /name)%s", dim, source.repo, strings.Join(enabled, ", "), reset)
	}
}

func installRepoSkills(source pinnedSource) {
	args := append([]string{"-y", skillsCLI, "add", source.repo + "#" + source.ref, "--global", "--yes", "--skill"}, source.skills...)
	if opts.dryRun {
		say("%s[dry-run] npx %s%s", dim, strings.Join(args, " "), reset)
		return
	}
	if runNpx(homeDir(), args...).ok {
		reportRepoSkills(source)
	} else {
		warnLine("%s failed. Run by hand: npx %s. If it fails again, the pinned commit %s is no longer in the repo: report it at github.com/MRydex/mrydex-ai", source.repo, strings.Join(args, " "), source.ref[:7])
	}
}

func removeSkillsArgs(names []string) []string {
	return append(append([]string{"-y", skillsCLI, "remove"}, names...), "--global", "--yes")
}

func installExternalSkills(sources []pinnedSource) {
	say("\n%s%sExternal skills:%s installing the reviewed commit of each repo (global)...", bold, cyan, reset)
	for _, source := range sources {
		installRepoSkills(source)
	}
	removeArgs := removeSkillsArgs(unusedSkills)
	if opts.dryRun {
		say("%s[dry-run] npx %s%s", dim, strings.Join(removeArgs, " "), reset)
	} else if runNpx(homeDir(), removeArgs...).ok {
		logOk("no unused skills: %s", strings.Join(unusedSkills, ", "))
	}
}

// Claude Code-only plugins (no equivalent as a standalone skill).
// claude-mem was left out: its hosted memory is paid and, without a subscription, spends plan tokens.
var claudePlugins = []claudePlugin{
	{id: "claude-code-setup@claude-plugins-official"},
	// Deep vulnerability scan of the own code, with verification of each finding
	{id: "claude-security@claude-plugins-official"},
}

// Headroom of previous versions outside settings.json (MCP, user variables, scheduled task).
// The ANTHROPIC_BASE_URL user variable pointing at the proxy keeps diverting every session even if settings.json is
// clean, and the task relaunches the proxy every 2 min. The plugin and its marketplace are uninstalled here; if the CLI fails,
// applyClaudeSettings (claude.go) removes them from settings.json anyway.
func removeLegacyHeadroom() {
	home := homeDir()
	if runCommand("headroom", "--version").ok {
		runCommand("headroom", "install", "remove", "--profile", "init-user")
		runCommand("headroom", "unwrap", "claude")
	}
	if runShell("claude mcp get headroom", home).ok {
		runShell("claude mcp remove headroom --scope user", home)
	}
	runShell("claude plugin uninstall headroom@headroom-marketplace --scope user", home)
	runShell("claude plugin marketplace remove headroom-marketplace", home)
	if runtime.GOOS == "windows" {
		script := strings.Join([]string{
			"[Environment]::GetEnvironmentVariables('User').Keys | Where-Object { $_ -like 'HEADROOM_*' } | ForEach-Object { [Environment]::SetEnvironmentVariable($_, $null, 'User') }",
			"if ([Environment]::GetEnvironmentVariable('ANTHROPIC_BASE_URL', 'User') -eq '" + legacyHeadroomURL + "') { [Environment]::SetEnvironmentVariable('ANTHROPIC_BASE_URL', $null, 'User') }",
			"Unregister-ScheduledTask -TaskName 'headroom-init-user-health' -Confirm:$false -ErrorAction SilentlyContinue",
		}, "; ")
		runCommand("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	}
	logOk("Claude Code: Headroom leftovers removed (close the editor and the terminal so the variables take effect)")
}

// Leaves the `claude` CLI installed and updated; returns whether it ended up available
func ensureClaudeCli() bool {
	home := homeDir()
	works := func() bool { return runShell("claude --version", "").ok }
	if works() {
		runShell("claude update", home)
	}
	// npm 12 does not run the postinstall without approval and the CLI is left without its native binary ("claude native
	// binary not installed"). Only this package is approved; npm 10 and 11 accept the flag. A `claude update`
	// through npm 12 breaks it again (Claude Code doc, "Fix an npm 12 install"): it is reinstalled afterwards.
	if !works() {
		runNpm("npm", command{args: []string{"install", "-g", "--allow-scripts=@anthropic-ai/claude-code", "@anthropic-ai/claude-code"}, dir: home})
	}
	// With that version already on disk npm neither reinstalls nor runs the postinstall: it is run by hand
	if !works() {
		root := runNpm("npm", command{args: []string{"root", "-g"}, dir: home})
		script := filepath.Join(lastLine(root.output), "@anthropic-ai", "claude-code", "install.cjs")
		if root.ok && exists(script) {
			runIn(home, nodePath(), script)
		}
	}
	return works()
}

func installOneClaudePlugin(plugin claudePlugin) {
	home := homeDir()
	official := plugin.repo == ""
	if !official {
		runShell("claude plugin marketplace add "+plugin.repo, home)
	}
	install := runShell("claude plugin install "+plugin.id+" --scope user", home)
	// New Claude Code versions renamed the official marketplace
	if !install.ok && official {
		install = runShell("claude plugin install "+pluginName(plugin.id)+"@anthropic-plugin-directory --scope user", home)
	}
	// The built-in directory does not list all the official plugins (claude-security is missing in a fresh
	// installation): the official repo's marketplace does
	if !install.ok && official {
		runShell("claude plugin marketplace add anthropics/claude-plugins-official", home)
		install = runShell("claude plugin install "+plugin.id+" --scope user", home)
	}
	if !install.ok {
		warnLine("%s failed: %s", plugin.id, lastLine(install.output))
		return
	}
	// `install` on an already installed plugin does not update it
	runShell("claude plugin update "+plugin.id+" --scope user", home)
	logOk("Claude Code: plugin %s", plugin.id)
}

const context7URL = "https://mcp.context7.com/mcp"

// Context7: current library docs through MCP (free, no API key). Step 2 of §14.2.
func installContext7() {
	if runShell("claude mcp get context7", homeDir()).ok {
		logOk("Claude Code: MCP context7 already installed")
		return
	}
	mcp := runShell("claude mcp add --transport http --scope user context7 "+context7URL, homeDir())
	if mcp.ok {
		logOk("Claude Code: MCP context7")
	} else {
		warnLine("context7 failed: %s", lastLine(mcp.output))
	}
}

// Plugins with the Claude Code CLI, which downloads them on the spot: enabling them only in settings.json
// can leave them registered without downloading.
func installClaudePlugins() {
	if !exists(rootOf("claude")) {
		return
	}
	if !ensureClaudeCli() {
		warnLine("no Claude Code CLI: plugins enabled in settings.json (they are downloaded on restart)")
		enableClaudePlugins(claudePlugins)
		return
	}
	// A plugin already active from another marketplace is not duplicated (same name before '@', other id).
	// The same id is reinstalled anyway: it may be active without being downloaded.
	// Without a valid settings.json there are no previous plugins to respect
	enabled := readJSONObject(claudeSettingsPath()).Object("enabledPlugins")
	fromOtherMarketplace := func(id string) bool {
		for _, key := range enabled.Keys() {
			if enabled.Value(key) == true && key != id && pluginName(key) == pluginName(id) {
				return true
			}
		}
		return false
	}
	runShell("claude plugin marketplace update", homeDir())
	for _, plugin := range claudePlugins {
		if !fromOtherMarketplace(plugin.id) {
			installOneClaudePlugin(plugin)
		}
	}

	if enabled.Value("caveman@caveman") == true {
		runShell("claude plugin update caveman@caveman --scope user", homeDir())
	}
	installContext7()
}

// npm CLIs that some skill needs to work (agent-browser: Chromium is not downloaded here, it is heavy;
// `agent-browser install` brings it when used). No pinned version: each run leaves the latest.
func installNpmGlobals(names []string) {
	for _, name := range names {
		switch {
		case opts.dryRun:
			say("%s[dry-run] npm install -g %s%s", dim, name, reset)
		case runNpm("npm", command{args: []string{"install", "-g", name}, dir: homeDir()}).ok:
			logOk("CLI %s", name)
		case runShell(name+" --version", homeDir()).ok:
			logOk("CLI %s already installed (could not update: npm install -g %s)", name, name)
		default:
			warnLine("CLI %s failed. Run by hand: npm install -g %s", name, name)
		}
	}
}
