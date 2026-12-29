package installer

// mrydex-ai CLI
// Single installer of the team skills (.NET 10 backend, Angular 22+ frontend and games) for
// Antigravity, Claude Code, Cursor, Windsurf, GitHub Copilot, Codex and the Agent Skills standard.
//
// Commands: install (default), update, sync, uninstall, doctor, restore, review, usage, version. The state of what is
// installed lives in ~/.mrydex-ai/state.json and each run that changes user files leaves a snapshot for
// `restore`. `review <option>` and `hook <name>` are handled by cmd/mrydex-ai before getting here.

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
)

var commands = []string{"install", "sync", "uninstall", "doctor", "restore", "review", "usage", "update", "version", "help"}

var (
	agentNames     = []string{"all", "antigravity", "claude", "codex", "cursor", "windsurf", "universal", "copilot"}
	advisorAliases = []string{"fable", "opus", "sonnet", "off"}
	// Options that take a value after them
	valued = []string{"-s", "--stack", "-a", "--agent", "-t", "--target", "--advisor"}
)

// Run arguments, without the command
var args []string

func has(flags ...string) bool {
	for _, flag := range flags {
		if contains(args, flag) {
			return true
		}
	}
	return false
}

// Value of an option. ok = false if the option is not there.
func argValue(flags ...string) (value string, ok bool) {
	for _, flag := range flags {
		for i, arg := range args {
			if arg != flag {
				continue
			}
			// `-a --global`: the value is missing; taking the next flag as a value installed something else without warning
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				fail("%s needs a value.", flag)
			}
			return args[i+1], true
		}
	}
	return "", false
}

// First argument that is not an option, or ""
func firstWord() string {
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			return arg
		}
	}
	return ""
}

func isYes() bool { return has("-y", "--yes") }

// Main runs the command and returns the process exit code.
func Main(argv []string) (code int) {
	defer func() {
		switch failure := recover().(type) {
		case nil:
		case exitError:
			code = failure.code
		case runError:
			sayErr("%sError during execution:%s %v", red, reset, failure.err)
			code = 1
		default:
			sayErr("%sError during execution:%s %v\n%s", red, reset, failure, debug.Stack())
			code = 1
		}
	}()
	platformInit()

	command := "install"
	args = argv
	if len(argv) > 0 && contains(commands, argv[0]) {
		command, args = argv[0], argv[1:]
	} else if contains(argv, "--doctor") {
		command = "doctor"
	}

	if command == "help" || has("-h", "--help") {
		printHelp()
		return 0
	}

	// The command goes first: after an option it is not read, and `--yes uninstall` would install
	if len(argv) > 0 && strings.HasPrefix(argv[0], "-") {
		for i := 1; i < len(argv); i++ {
			if contains(commands, argv[i]) && !contains(valued, argv[i-1]) {
				sayErr("%s✖ The command goes first: %s %s [options]%s", red, pkgName, argv[i], reset)
				return 1
			}
		}
	}

	// A loose word that is not a command (a typo) does not install
	if len(argv) > 0 && !strings.HasPrefix(argv[0], "-") && !contains(commands, argv[0]) {
		sayErr("%s✖ Unknown command: %s. See the commands: %s help%s", red, argv[0], pkgName, reset)
		return 1
	}

	if has("-v", "--version") {
		say("v%s", pkgVersion)
		return 0
	}

	opts.dryRun = has("--dry-run")
	opts.noExternal = has("--no-external")
	switch {
	case has("--no-auto", "--no-bypass"):
		opts.mode, opts.modeSet = "", true
	case has("--bypass"):
		opts.mode, opts.modeSet = bypassMode, true
	case has("--auto"):
		opts.mode, opts.modeSet = permissionMode, true
	}
	// Claude Code advisor (§14.3.5): not configured by default (measured: it does not improve the executor alone).
	// `--advisor <model>` enables it and the model decides when to consult it; `off` removes the existing one.
	opts.advisor, _ = argValue("--advisor")
	if opts.advisor != "" && !contains(advisorAliases, opts.advisor) && !strings.HasPrefix(opts.advisor, "claude-") {
		fail(`--advisor: invalid value "%s". Use %s or a full id (claude-...).`, opts.advisor, strings.Join(advisorAliases, " | "))
	}

	switch command {
	case "install":
		install()
	case "sync":
		syncInstalled()
	case "uninstall":
		uninstall()
	case "doctor":
		return doctor()
	case "restore":
		restore()
	case "usage":
		usage()
	case "update":
		update()
	case "version":
		version()
	case "review":
		fail("review: assess | start | run -- <command> | record | approve | status | mode on|off|status")
	}
	return 0
}

// Stacks of --stack. given = false if the option is not there.
func stacksArg() (keys []string, given bool) {
	value, ok := argValue("-s", "--stack")
	if !ok {
		return nil, false
	}
	keys = parseStacks(value)
	if keys == nil {
		fail("Unknown stack: %s. Use %s | all.", value, strings.Join(stackKeys, " | "))
	}
	return keys, true
}

var stdin = bufio.NewReader(os.Stdin)

func ask(query string) string {
	fmt.Fprint(stdout, query)
	answer, _ := stdin.ReadString('\n')
	return jsTrim(answer)
}

func agentList(value string) []string {
	var names []string
	for _, name := range strings.Split(value, ",") {
		if name = jsTrim(name); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// desiredState is how the machine has to end up.
type desiredState struct {
	stacks            []string
	agents            agentSet
	repos             []string
	memory, memoryOff bool
}

// Leaves the machine in the requested state: skills, repos, subagents, global block and settings of the
// stacks in `desired`. What the previous state had and no longer applies is deleted. Without stacks,
// it uninstalls. `withExternal`: also installs/updates the third-party tools and graphify.
func apply(desired desiredState, prev *installState, withExternal bool) {
	defer func() {
		failure := recover()
		if failure == nil {
			return
		}
		// Cut halfway: your files go back to how they were before this run
		if _, isExit := failure.(exitError); !isExit && !opts.dryRun {
			undoRun()
		}
		panic(failure)
	}()
	applyChanges(desired, prev, withExternal)
}

// undoRun gives back the person's files that the run managed to change. If that also fails, it says
// where the snapshot is.
func undoRun() {
	dir := snapshot.dir
	defer func() {
		if recover() != nil && dir != "" {
			logWarn("The run failed and not all files could be given back: they are in %s", dir)
		}
	}()
	if id := finishSnapshot(); id != "" {
		restoreSnapshot(id)
		finishSnapshot()
		logWarn("The run failed: the files it had changed went back to how they were (snapshot %s).", id)
	}
}

func installGlobalSkills(keys []string, dirs []skillDir) {
	if len(keys) > 0 && len(dirs) > 0 {
		title("Skills", strings.Join(labelsOf(keys), " + "))
	}
	for _, key := range keys {
		for _, target := range dirs {
			if !installSkill(stacks[key], target.dir, target.label+" (global)") {
				panic(runError{fmt.Errorf("could not install %s in %s", stacks[key].skill, target.dir)})
			}
		}
	}
}

func installRepoFiles(keys, repos []string) {
	if len(keys) == 0 {
		return
	}
	for _, root := range repos {
		installWorkspace(root, keys)
	}
	// The binary that the hooks and the evidence-based review run
	installBinary()
}

func installExternalTools(keys, repos []string) {
	if len(repos) == 0 {
		ensureGraphifyCli()
	}
	for _, root := range repos {
		setupGraphifyProject(root)
	}
	if opts.noExternal {
		logDim("\n--no-external: no caveman, external skills or plugins")
		return
	}
	// caveman, the external skills and the npm CLIs are downloaded with npx
	if !opts.dryRun && nodePath() == "" {
		logWarn("No caveman, external skills or npm CLIs: %s. Install Node and run install again", nodeMissing())
		return
	}
	installCaveman(repos)
	installExternalSkills(externalFor(keys))
	var globals []string
	for _, key := range keys {
		globals = append(globals, stacks[key].npmGlobal...)
	}
	installNpmGlobals(globals)
}

func prepareClaudeExternal() {
	if opts.dryRun {
		if !opts.noExternal {
			logDim("[dry-run] Claude Code: enable %s and the context7 MCP", strings.Join(pluginIDs(claudePlugins), ", "))
		}
		logDim("[dry-run] Claude Code: remove Headroom leftovers")
		return
	}
	addUvBinToPath()
	removeLegacyHeadroom()
	if !opts.noExternal {
		installClaudePlugins()
	}
}

func configureClaude(keys []string, withExternal bool, settingsState *jsonx.Object) {
	if len(keys) == 0 {
		cleanClaudeSettings(settingsState)
		return
	}
	title("Claude Code", "hooks and settings...")
	if withExternal {
		prepareClaudeExternal()
	}
	applyClaudeSettings(keys, settingsState)
}

// Memory (default): the binary and MCP only in install; the protocol goes in the global block.
// sync and --no-external download nothing: there it stays as it was.
func resolveMemory(desired desiredState, prev *installState, withExternal bool) bool {
	had := prev != nil && prev.memory
	withMemory := len(desired.stacks) > 0 && desired.memory
	// If the download fails (no network), what was already registered is not removed: the next install retries
	if withMemory && withExternal && !opts.noExternal {
		withMemory = installMemory() || had
	} else if withMemory {
		withMemory = had
	}
	if had && !withMemory {
		uninstallMemory()
	}
	return withMemory
}

// There is no longer a new-version notice on opening a session: the hook that a version up to 4.0.37 left is removed
func removeNoticeHooks(keys []string) {
	changed, stuck := uninstallNoticeHooks()
	removeUpdateStamps()
	// In uninstall nothing own remains: not the script either
	if len(stuck) > 0 && len(keys) > 0 {
		keepSilentScript()
	}
	if len(changed) > 0 {
		logOk("New-version warning hook removed: %s (check the latest version with %s version)", strings.Join(changed, ", "), pkgName)
	}
}

// Removes an own file from the previous state that this run no longer wrote
func pruneFile(file string, edited *[]string) {
	if isDir(file) {
		if !isOwnInstall(file) {
			return // something else occupies that folder: it is not touched
		}
		kept, err := keepEditedFolder(file)
		if err != nil {
			logWarn("%s has your changes and they could not be copied (%s): not removed. Copy it by hand before installing again", file, errCode(err))
			// Still registered with its previous hash: the next run retries the copy
			track(file)
			carryFolder(file)
			return
		}
		if kept != "" {
			logWarn("%s had your changes: %s a copy in %s", file, pick(opts.dryRun, "would leave", "left"), kept)
		}
		if !opts.dryRun {
			check(os.RemoveAll(file))
		}
	} else if isUserEdited(file) {
		*edited = append(*edited, file) // you edited it: it stops being the package's and stays where it is
		return
	} else {
		removeFile(file)
	}
	removeEmptyParent(file)
	logDim("  %s: %s", pick(opts.dryRun, "[dry-run] Remove", "Removed"), file)
}

// Pruning: own files of the previous state that this run no longer wrote. Returns the ones edited by the user
func pruneStale(prev *installState, files []string) []string {
	edited := append([]string{}, preserved...)
	if prev == nil {
		return edited
	}
	for _, file := range prev.files {
		if !contains(files, file) && exists(file) {
			pruneFile(file, &edited)
		}
	}
	return edited
}

func reportEdited(edited []string) {
	if len(edited) == 0 {
		return
	}
	logWarn("%d package files have your changes: they were not overwritten or deleted.", len(edited))
	for _, file := range edited {
		logDim("    %s", file)
	}
	logDim("    To go back to the package version, delete the file and run sync.")
}

// Phases of applyChanges that call stepDone: the total comes from here, so the last step is always 100%
const applySteps = 7

func applyChanges(desired desiredState, prev *installState, withExternal bool) {
	keys, agents := desired.stacks, desired.agents
	repos := filter(desired.repos, exists)
	settingsState := jsonx.NewObject()
	if prev != nil {
		settingsState = jsonx.Clone(prev.settings).(*jsonx.Object)
	}
	written, hashes, preserved = map[string]bool{}, map[string]string{}, nil
	useLedger(prev)
	watch(append(delegationPaths(), claudeSettingsPath()))

	firstDirs := skillDirs(agents)
	startProgress(applySteps)
	installGlobalSkills(keys, firstDirs)
	installRepoFiles(keys, repos)

	// Subagents and global block are written last: `graphify install` rewrites ~/.claude/CLAUDE.md and
	// would delete the block if it ran afterwards. The blocks that were already there are saved before and returned afterwards.
	var saved []savedBlocks
	if !opts.dryRun {
		saved = snapshotBlocks()
	}
	if len(keys) > 0 {
		for _, root := range repos {
			ensureAiGitignore(root)
		}
	}
	stepDone("Skills and repo files")

	if withExternal {
		installExternalTools(keys, repos)
		// A third-party tool may create the folder of an agent that is on the PATH (seen: ~/.gemini).
		// Its skills go in this same run: otherwise doctor marks them missing until the next install
		installGlobalSkills(keys, lateSkillDirs(agents, firstDirs))
	} else if len(keys) > 0 {
		// sync does not run `graphify install`, but someone may have run it by hand: its SKILL.md is patched again
		patchGraphifySkills()
	}
	stepDone("Third-party tools")
	configureClaude(keys, withExternal, settingsState)
	stepDone("Claude Code")
	withMemory := resolveMemory(desired, prev, withExternal)
	stepDone("Memory")
	removeNoticeHooks(keys)
	stepDone("Version warnings")

	if !opts.dryRun {
		restoreBlocks(saved)
	}
	installSubagents(keys, agents, settingsState, pick(withMemory, memoryBlock, ""), mcpAgents)
	stepDone("Subagents and global block")

	reportEdited(pruneStale(prev, trackedFiles()))
	// Claude Code hooks folder: if pruning removed from there the scripts of versions up to 4.2.9 and it was left empty
	removeEmptyParent(legacyHookDir())

	if len(keys) > 0 {
		writeState(installState{stacks: keys, agents: agents, repos: repos, files: trackedFiles(), hashes: hashes,
			settings: settingsState, memory: withMemory, memoryOff: desired.memoryOff})
	} else {
		removeState()
	}
	stepDone("Cleanup and state")
	if opts.dryRun {
		return
	}
	if id := finishSnapshot(); id != "" {
		logDim("\nSnapshot %s saved. Undo the changes in your files: %s restore %s", id, pkgName, id)
	}
}

func cancelInstall() { say("%sInstall cancelled.%s", yellow, reset) }

// Returns the chosen stacks, or nil if cancelled
func askStacks() []string {
	say("%sWhat do you want to install?%s", bold, reset)
	say("  %s1)%s %sAll%s", green, reset, bold, reset)
	for i, key := range stackKeys {
		say("  %s%d)%s %s", green, i+2, reset, stacks[key].label)
	}
	answer := ask(fmt.Sprintf("%sOption [1-%d], or several with a comma: 2,3 (default 1): %s", cyan, len(stackKeys)+1, reset))
	if answer == "" {
		answer = "1"
	}
	var numbers []int
	for _, item := range strings.Split(answer, ",") {
		number, err := strconv.Atoi(jsTrim(item))
		if err != nil {
			number = 0 // it is not an option
		}
		if number == 1 {
			return append([]string{}, stackKeys...)
		}
		numbers = append(numbers, number)
	}
	var picked []string
	for _, number := range numbers {
		if number < 2 || number > len(stackKeys)+1 {
			cancelInstall()
			return nil
		}
		picked = append(picked, stackKeys[number-2])
	}
	return filter(stackKeys, func(key string) bool { return contains(picked, key) })
}

// Returns the chosen agent, or "" if cancelled
func askAgent(repoRoot string) string {
	projectHint := "Global (you are not in a repo)"
	if repoRoot != "" {
		projectHint = "Global + repo " + repoRoot
	}
	say("\n%sWhere?%s", bold, reset)
	say("  %s1)%s %sAll installed agents%s %s(Claude Code, Codex, Cursor, Copilot, Gemini CLI and the rest. %s)%s", green, reset, bold, reset, dim, projectHint, reset)
	say("  %s2)%s Antigravity global %s(~/.gemini/config/skills/)%s", green, reset, dim, reset)
	say("  %s3)%s Claude Code global %s(~/.claude/skills/)%s", green, reset, dim, reset)
	say("  %s4)%s Codex global %s(~/.agents/skills/)%s", green, reset, dim, reset)
	say("  %s5)%s Cancel\n", green, reset)
	answer := ask(fmt.Sprintf("%sOption [1-5] (default 1): %s", cyan, reset))
	if answer == "" {
		answer = "1"
	}
	options := []string{"all", "antigravity", "claude", "codex"}
	number, err := strconv.Atoi(answer)
	if err != nil || number < 1 || number > len(options) {
		cancelInstall()
		return ""
	}
	return options[number-1]
}

// First time, without options and with someone in front: it asks
func shouldPrompt(explicit bool, prev *installState) bool {
	explicit = explicit || has("-g", "--global", "-w", "--workspace", "-b", "--bridge") || isYes() ||
		has("--memory", "--no-memory", "--auto", "--no-auto", "--bypass", "--no-bypass")
	return !explicit && prev == nil && isTerminal()
}

func installCustomTarget(customTarget, agentArg string, keys []string, cwd string) {
	if agentArg != "" {
		logDim("Warning: --target takes priority; --agent %s is ignored.", agentArg)
	}
	targetDir := customTarget
	if !filepath.IsAbs(targetDir) {
		targetDir = filepath.Join(cwd, customTarget)
	}
	if keys == nil {
		keys = stackKeys
	}
	for _, key := range keys {
		if !installSkill(stacks[key], targetDir, "custom directory") {
			panic(exitError{1})
		}
	}
}

// Agents that stay installed: the previous ones plus the requested. Without --agent, the first time (or with --yes) it is
// all of them; the agentArg it returns already says so.
func resolveAgents(prev *installState, agentArg string) (string, agentSet) {
	if agentArg == "" && (prev == nil || isYes()) {
		agentArg = "all"
	}
	var agents agentSet
	if prev != nil {
		agents = prev.agents
	}
	if agentArg == "" {
		return agentArg, agents
	}
	// cursor, windsurf, universal and copilot have no skills folder of their own: they use everyone's
	picked := agentList(agentArg)
	for _, name := range picked {
		if _, ok := coreSkillDir(name); !ok {
			return agentArg, agentSet{all: true}
		}
	}
	if agents.all {
		return agentArg, agents
	}
	return agentArg, agentSet{list: unique(append(append([]string{}, agents.list...), picked...))}
}

// Agents that also receive the skill and the bridge files in the current repo
var repoAgents = []string{"all", "cursor", "windsurf", "universal", "codex", "copilot"}

func resolveRepos(prev *installState, repoRoot, agentArg string, agents agentSet) []string {
	repoAgent := agents.all
	if agentArg != "" {
		repoAgent = false
		for _, name := range agentList(agentArg) {
			repoAgent = repoAgent || contains(repoAgents, name)
		}
	}
	var repos []string
	if prev != nil {
		repos = append(repos, prev.repos...)
	}
	wantsRepo := has("-w", "--workspace", "-b", "--bridge")
	if repoRoot != "" && (wantsRepo || (!has("-g", "--global") && repoAgent)) {
		repos = append(repos, repoRoot)
	}
	return unique(repos)
}

// install adds: it never shrinks what was already there (to remove, uninstall). Without --stack all stacks go, also with a
// previous state: `update` runs this install, and this way a new stack arrives on its own, even from an `update` of an old version
func buildDesired(prev *installState, keys []string, agentArg, repoRoot string) desiredState {
	if keys == nil {
		keys = stackKeys
	}
	agentArg, agents := resolveAgents(prev, agentArg)
	memoryOff := has("--no-memory") || (prev != nil && prev.memoryOff && !has("--memory"))
	return desiredState{
		stacks: filter(stackKeys, func(key string) bool { return contains(keys, key) || (prev != nil && contains(prev.stacks, key)) }),
		agents: agents,
		repos:  resolveRepos(prev, repoRoot, agentArg, agents),
		// On by default. --no-memory removes it and is remembered; --memory puts it back
		memory:    !memoryOff,
		memoryOff: memoryOff,
	}
}

func printInstallDone(desired desiredState) {
	var where, skills []string
	for _, target := range skillDirs(desired.agents) {
		where = append(where, target.label)
	}
	for _, key := range desired.stacks {
		skills = append(skills, "/"+stacks[key].skill)
	}
	repos := ""
	if len(desired.repos) > 0 {
		repos = " " + dim + "· repos: " + strings.Join(desired.repos, ", ") + reset
	}
	say("\n%s%s✔ Setup complete!%s %sStacks: %s%s\n\n%sSkills in:%s %s%s\n%sThey load on their own in a repo of their stack. By hand: %s%s\n",
		bold, green, reset, dim, strings.Join(desired.stacks, ", "), reset, bold, reset, strings.Join(where, ", "), repos, dim, strings.Join(skills, " and "), reset)
	// With npx the package runs from a temporary folder: the command is not left on the PATH if it is not installed
	switch status, installed := installGlobalCommand(npm); {
	case status == globalInstalled:
		say("%s✔%s Command %s%s%s v%s installed. Check the installation: %s%s doctor%s\n%sIf the terminal does not recognize it, open a new one. The other commands: %s help%s\n",
			green, reset, cyan, pkgName, reset, installed, cyan, pkgName, reset, dim, pkgName, reset)
	case status == globalMissing:
		say("%sThe command \"%s\" was not installed (npx does not leave the command): typing it alone gives \"not recognized\".%s\n  Check the installation:       %s%s doctor%s\n  Install the command %s:   %snpm install -g --allow-git=root %s%s\n%ssync, restore and uninstall are run the same way as doctor.%s\n",
			yellow, pkgName, reset, cyan, installCmd, reset, pkgName, cyan, npmRepo, reset, dim, reset)
	case !opts.dryRun && !inPath(binDir()) && !commandInPath():
		// Standalone binary that was not left on the PATH: the command is the one install left in its folder
		say("%sThe command is in %s. To type \"%s\" alone in any terminal, add %s to the PATH.%s\n", dim, binPath(), pkgName, binDir(), reset)
	}
}

// commandInPath says whether typing a bare `mrydex-ai` finds a command.
func commandInPath() bool {
	_, err := lookExe(pkgName)
	return err == nil
}

func install() {
	banner()
	say("\n%s%s=== %s v%s: team skills for AI agents ===%s", bold, magenta, pkgName, pkgVersion, reset)
	logDim("Compatible with Antigravity, Claude Code, Cursor, Windsurf, Copilot & Codex\n")

	cwd := must(os.Getwd())
	// Outside a git repo everything is installed globally; inside, also at the repo root.
	repoRoot := getRepoRoot(cwd)
	prev := readState()
	keys, stacksGiven := stacksArg()
	agentArg, agentGiven := argValue("-a", "--agent")
	agentArg = strings.ToLower(agentArg)
	if agentGiven {
		picked := agentList(agentArg)
		for _, name := range picked {
			if !contains(agentNames, name) {
				fail("Unknown agent: %s. See --help.", name)
			}
		}
		if len(picked) == 0 {
			fail("Unknown agent: %s. See --help.", pick(agentArg != "", agentArg, "(empty)"))
		}
	}

	if customTarget, _ := argValue("-t", "--target"); customTarget != "" {
		installCustomTarget(customTarget, agentArg, keys, cwd)
		return
	}

	if shouldPrompt(stacksGiven || agentArg != "", prev) {
		if keys = askStacks(); keys == nil {
			return
		}
		if agentArg = askAgent(repoRoot); agentArg == "" {
			return
		}
	}

	desired := buildDesired(prev, keys, agentArg, repoRoot)
	apply(desired, prev, true)
	printInstallDone(desired)
}

// The options that follow `update` pass as they are to the new version's `install`
func update() {
	installArgs := filter(args, func(arg string) bool { return arg != "--dry-run" })
	updated := false
	if launchedByNpm() {
		updated = updateByNpx(installArgs)
	} else {
		updated = updateByRelease(installArgs)
	}
	if !updated {
		fail("Could not update. By hand: %s install", installCmd)
	}
}

// Read-only: this command's version, the installed one's and the latest published (queries the network every time)
func version() {
	prev := readState()
	say("%s%s v%s%s", bold, pkgName, pkgVersion, reset)
	if prev == nil {
		logDim("No installation registered. Install: %s install", pkgName)
	} else if prev.version != pkgVersion {
		logWarn("What is installed stayed at v%s. Bring it up to date: %s install", prev.version, pkgName)
	}
	latest := publishedVersion()
	switch {
	case latest == "":
		logDim("Could not check the latest version (no network, no access to the repo or check turned off).")
	case isNewer(latest, pkgVersion):
		logWarn("There is a new version: v%s. Update: %s update", latest, pkgName)
	default:
		logOk("You are on the latest version (published: v%s).", latest)
	}
}

// desired is what is installed, as requested: what `sync` reapplies.
func (state *installState) desired() desiredState {
	return desiredState{stacks: state.stacks, agents: state.agents, repos: state.repos, memory: state.memory, memoryOff: state.memoryOff}
}

func syncInstalled() {
	prev := readState()
	if prev == nil {
		fail("There is no %s installation registered. Run first: %s install", pkgName, pkgName)
	}
	say("\n%s%s=== %s sync ===%s %s%s%s", bold, magenta, pkgName, reset, dim, strings.Join(prev.stacks, ", "), reset)
	apply(prev.desired(), prev, false)
	say("\n%s%s✔ Synced.%s %sThird-party tools (caveman, external skills, plugins, graphify): %s install%s", bold, green, reset, dim, pkgName, reset)
}

// With --yes or --dry-run it does not ask; without a terminal there is no one to ask
func confirmUninstall() bool {
	if isYes() || opts.dryRun {
		return true
	}
	if !isTerminal() {
		fail("No interactive terminal: confirm with --yes.")
	}
	return contains([]string{"s", "si", "sí", "y", "yes"}, strings.ToLower(ask(cyan+"Continue? [y/N]: "+reset)))
}

func uninstall() {
	prev := readState()
	if prev == nil {
		fail("There is no %s installation registered (%s). The earlier packages (skills-backend-mrydex, skills-frontend-mrydex) left no state: they are not removed from here.", pkgName, stateDir())
	}
	wanted, given := stacksArg()
	if !given {
		wanted = prev.stacks
	}
	removed := filter(wanted, func(key string) bool { return contains(prev.stacks, key) })
	if len(removed) == 0 {
		fail("That stack is not installed. Installed: %s", strings.Join(prev.stacks, ", "))
	}
	remaining := filter(prev.stacks, func(key string) bool { return !contains(removed, key) })
	withExternal := has("--all")
	// Without being able to read it the hooks cannot be removed: deleting the rest would leave them running with nothing installed
	if settingsPath := claudeSettingsPath(); exists(settingsPath) && readJSONObject(settingsPath) == nil {
		fail("%s is not valid JSON: nothing was removed. Fix it and run uninstall again.", settingsPath)
	}

	say("\n%s%s=== %s uninstall ===%s", bold, magenta, pkgName, reset)
	remainingNote := ""
	if len(remaining) > 0 {
		remainingNote = " (" + strings.Join(remaining, ", ") + " kept)"
	}
	say("Removing: %s%s%s%s", bold, strings.Join(labelsOf(removed), ", "), reset, remainingNote)
	say("%sSkills, subagents, global block, hooks and the settings this installer added%s.%s", dim, pick(withExternal, ", plus external skills, plugins and context7", ""), reset)
	if !confirmUninstall() {
		say("%sCancelled.%s", yellow, reset)
		return
	}

	desired := prev.desired()
	desired.stacks = remaining
	apply(desired, prev, false)
	if withExternal {
		uninstallExternal(removed, remaining)
	}

	say("\n%s%s✔ %s%s", bold, green, pick(opts.dryRun, "[dry-run] Nothing was removed.", "Uninstalled."), reset)
	logDim("Left alone: graphify (uv tool uninstall graphifyy / pip uninstall graphifyy), caveman (claude plugin uninstall caveman@caveman)%s.", pick(withExternal, "", ", external skills and plugins (--all removes them)"))
	// The command is not removed on its own: deleting itself while running is not safe
	if len(remaining) == 0 {
		logDim("To also remove the %s command: delete %s (and, if you installed it with npm, npm uninstall -g %s)", pkgName, binDir(), pkgName)
	}
}

// External skills that no installed stack uses anymore; plugins and context7 only if none remains
func uninstallExternal(removed, remaining []string) {
	home := homeDir()
	kept := skillNames(externalFor(remaining))
	var ponytail []string
	for _, dir := range []string{".claude", ".agents"} {
		ponytail = append(ponytail, filter(dirNames(filepath.Join(home, dir, "skills")), func(name string) bool { return strings.HasPrefix(name, "ponytail") })...)
	}
	ponytail = unique(ponytail)
	// Without installed stacks those of all of them are removed: those of a stack removed earlier without --all are still there
	from := removed
	if len(remaining) == 0 {
		from = stackKeys
	}
	var names []string
	for _, name := range skillNames(externalFor(from)) {
		switch {
		case contains(kept, name):
		case name == "*":
			names = append(names, ponytail...)
		default:
			names = append(names, name)
		}
	}
	title("External skills", fmt.Sprintf("%d to remove", len(names)))
	if len(names) > 0 {
		removeArgs := removeSkillsArgs(names)
		switch {
		case opts.dryRun:
			logDim("[dry-run] npx %s", strings.Join(removeArgs, " "))
		case runNpx(home, removeArgs...).ok:
			logOk("removed: %s", strings.Join(names, ", "))
		default:
			logWarn("could not be removed. Run by hand: npx %s", strings.Join(removeArgs, " "))
		}
	}
	if len(remaining) > 0 {
		return
	}
	// Each plugin is active with the id of the marketplace it was installed from (the official one changed its name)
	var lines []string
	enabled := readJSONObject(claudeSettingsPath()).Object("enabledPlugins").Keys()
	for _, plugin := range claudePlugins {
		for _, id := range enabled {
			if pluginName(id) == pluginName(plugin.id) {
				lines = append(lines, "claude plugin uninstall "+id+" --scope user")
			}
		}
	}
	if runShell("claude mcp get context7", home).ok {
		lines = append(lines, "claude mcp remove context7 --scope user")
	}
	for _, line := range lines {
		switch {
		case opts.dryRun:
			logDim("[dry-run] %s", line)
		case runShell(line, home).ok:
			logOk("%s", line)
		default:
			logWarn("failed: %s", line)
		}
	}
}

func printSnapshots(snapshots []snapshotInfo) {
	if len(snapshots) == 0 {
		say("No snapshots yet.")
		return
	}
	for _, item := range snapshots {
		say("%s%s%s %sv%s, %d files%s", bold, item.id, reset, dim, item.version, len(item.entries), reset)
		for _, entry := range item.entries {
			say("  %s%s: %s%s", dim, pick(entry.existed, "goes back to how it was", "is deleted (did not exist)"), entry.path, reset)
		}
	}
	say("\nRestore: %s restore latest | <id>", pkgName)
}

func restore() {
	snapshots := listSnapshots()
	id := firstWord()
	if id == "" || has("--list") {
		printSnapshots(snapshots)
		return
	}
	target := id
	if id == "latest" {
		target = ""
		if len(snapshots) > 0 {
			target = snapshots[0].id
		}
	}
	changed := -1
	if target != "" {
		changed = restoreSnapshot(target)
	}
	if changed < 0 {
		fail("Snapshot %s does not exist. See: %s restore --list", id, pkgName)
	}
	undo := ""
	if !opts.dryRun {
		undo = finishSnapshot()
	}
	logOk("%sSnapshot %s: %d files restored", pick(opts.dryRun, "[dry-run] ", ""), target, changed)
	if undo != "" {
		logDim("Previous state saved in snapshot %s.", undo)
	}
	logDim("restore gives back your files (settings.json, CLAUDE.md, AGENTS.md, .gitignore...). The package's own skills and subagents are put back with: %s sync (or %s install, if you had uninstalled)", pkgName, pkgName)
}

// Turns the plan usage mod on or off. It reinstalls nothing else: it keeps the state's version
func usage() {
	action := firstWord()
	if action == "" {
		action = "status"
	}
	if !contains([]string{"on", "off", "status"}, action) {
		fail(`usage: unknown option "%s". Use on | off | status`, action)
	}
	prev := readState()
	if action == "status" {
		say("Plan usage in Claude Code: %s. Change it: %s usage on | off", pick(prev != nil && prev.settings.Bool("usageMod"), "on", "off"), pkgName)
		return
	}
	if prev == nil {
		fail("There is no %s installation registered. Run first: %s install", pkgName, pkgName)
	}
	settingsPath := claudeSettingsPath()
	settings := readJSONObject(settingsPath)
	if settings == nil {
		fail("%s is not valid JSON: nothing was changed.", settingsPath)
	}
	if !exists(filepath.Dir(settingsPath)) {
		fail("Claude Code is not installed (~/.claude is missing).")
	}

	isOn := action == "on"
	if isOn {
		enableUsageMod(settings)
	} else {
		disableUsageMod(settings)
	}
	writeJSON(settingsPath, settings)
	prev.settings.Set("usageMod", isOn)
	prev.raw.Set("settings", prev.settings)
	writeStateObject(prev.raw)
	if !opts.dryRun {
		finishSnapshot()
	}
	logOk("%sPlan usage %s. Applies to new Claude Code sessions", pick(opts.dryRun, "[dry-run] ", ""), pick(isOn, "on", "off"))
}
