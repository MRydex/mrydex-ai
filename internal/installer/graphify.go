package installer

// Graphify: installs the CLI (PyPI package "graphifyy") with the first Python installer that works
// and builds the repo graph. It brings uv or the official Python if the machine has neither.

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"

	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// Python installers in order of preference for a PyPI package
// pip only with prebuilt wheels: with a Python newer than the published wheels (e.g. 3.15),
// pip tries to compile tree-sitter / pyyaml and fails without Visual C++ Build Tools. This way it fails fast and
// moves on to uv, which uses its own Python 3.13.
var pipArgs = []string{"install", "--upgrade", "--only-binary=:all:"}

func pipInstallArgs(pkg string, prefix ...string) []string {
	return append(append(prefix, pipArgs...), pkg)
}

func uvCandidate(pkg string) command {
	// uv's own Python 3.13: the system Python may be one the dependencies do not support yet
	return command{name: "uv", args: []string{"tool", "install", "--upgrade", "--python", "3.13", pkg}}
}

func pipCandidates(pkg string) []command {
	return []command{
		// Bare `pip` goes last: on Windows with Smart App Control, `pip.exe` is not signed and each attempt
		// shows a Windows Security notice, even though it later installs fine through `python -m pip`.
		{name: "python", args: pipInstallArgs(pkg, "-m", "pip")},
		{name: "py", args: pipInstallArgs(pkg, "-m", "pip")},
		{name: "python3", args: pipInstallArgs(pkg, "-m", "pip")},
		{name: "pip", args: pipInstallArgs(pkg)},
		uvCandidate(pkg),
	}
}

func uvBinDir() string { return filepath.Join(homeDir(), ".local", "bin") }

// Folder where uv leaves its executables. It is added to this process's PATH: on a freshly
// prepared PC it is not there yet and `graphify` would not be found even if installed.
func addUvBinToPath() { prependPath(uvBinDir()) }

// uv of the latest published version, verified with the `sha256.sum` of the same release: a corrupt
// or changed file along the way is not installed. Without the system's curl, wget or tar,
// static binary (musl) on Linux and without admin. Key: Go's system and architecture.
const uvRelease = "https://github.com/astral-sh/uv/releases/latest/download"

var uvTargets = map[string]string{
	"windows-amd64": "x86_64-pc-windows-msvc", "windows-arm64": "aarch64-pc-windows-msvc", "windows-386": "i686-pc-windows-msvc",
	"darwin-amd64": "x86_64-apple-darwin", "darwin-arm64": "aarch64-apple-darwin",
	"linux-amd64": "x86_64-unknown-linux-musl", "linux-arm64": "aarch64-unknown-linux-musl",
	"linux-386": "i686-unknown-linux-musl", "linux-arm": "arm-unknown-linux-musleabihf",
	"linux-riscv64": "riscv64gc-unknown-linux-musl", "linux-ppc64le": "powerpc64le-unknown-linux-gnu",
	"linux-s390x": "s390x-unknown-linux-gnu",
}

// Copies uv and uvx from the downloaded archive to binDir; false if they could not be extracted
func copyUvBinaries(archivePath, workDir, binDir string) bool {
	if runtime.GOOS == "windows" {
		if !extractZip(archivePath, workDir) {
			return false
		}
		for _, name := range []string{"uv.exe", "uvx.exe"} {
			content, err := os.ReadFile(filepath.Join(workDir, name))
			if err != nil || os.WriteFile(filepath.Join(binDir, name), content, 0o755) != nil {
				return false
			}
		}
		return true
	}
	for _, name := range []string{"uv", "uvx"} {
		content := extractFromTarGz(archivePath, name)
		if content == nil || os.WriteFile(filepath.Join(binDir, name), content, 0o755) != nil {
			return false
		}
	}
	return true
}

// Without Python or uv: installs uv in ~/.local/bin (same place as its official installer), which brings its
// own Python 3.13.
func bootstrapUv() bool {
	platform := runtime.GOOS + "-" + runtime.GOARCH
	target := uvTargets[platform]
	if target == "" {
		logWarn("uv does not publish a binary for %s: install Python 3.11.5 to 3.14 with pip", platform)
		return false
	}
	archive := "uv-" + target + pick(runtime.GOOS == "windows", ".zip", ".tar.gz")
	workDir := must(os.MkdirTemp("", "uv-"))
	defer os.RemoveAll(workDir)
	archivePath := filepath.Join(workDir, archive)
	sumsPath := filepath.Join(workDir, "sha256.sum")
	if !download(uvRelease+"/"+archive, archivePath) || !download(uvRelease+"/sha256.sum", sumsPath) {
		logWarn("Could not download uv from GitHub (no network or proxy?)")
		return false
	}
	if !checksumMatches(archive, archivePath, sumsPath) {
		logWarn("The downloaded uv does not match its published SHA-256: not installed")
		return false
	}
	check(os.MkdirAll(uvBinDir(), 0o755))
	if !copyUvBinaries(archivePath, workDir, uvBinDir()) {
		return false
	}
	addUvBinToPath()
	ok := runCommand("uv", "--version").ok
	if ok {
		logOk("uv installed")
	}
	return ok
}

var uvUpdated bool

// Installs a PyPI package with the first installer that works; if there is no uv, it brings it and retries.
// Returns the output of the last failed attempt to show the real cause.
func pipInstall(pkg string) (ok bool, lastError string) {
	addUvBinToPath()
	// uv is installed only if missing: if already there, it is updated once per run (fails if it came from another manager)
	if !uvUpdated && runCommand("uv", "--version").ok {
		runCommand("uv", "self", "update")
	}
	uvUpdated = true
	attempt := func(candidate command) bool {
		result := candidate.run()
		if !result.ok && jsTrim(result.output) != "" {
			lastError = result.output
		}
		return result.ok
	}
	for _, candidate := range pipCandidates(pkg) {
		if attempt(candidate) {
			return true, lastError
		}
	}
	if !runCommand("uv", "--version").ok && bootstrapUv() && attempt(uvCandidate(pkg)) {
		return true, lastError
	}
	// By absolute path: bare `python` may keep resolving to the Store alias (WindowsApps)
	if pythonDir := installSignedPython(pkg); pythonDir != "" {
		lastError = ""
		if attempt(command{name: filepath.Join(pythonDir, "python.exe"), args: pipInstallArgs(pkg, "-m", "pip")}) {
			return true, lastError
		}
	}
	return false, lastError
}

var officialPythonDir = regexp.MustCompile(`^Python3(\d+)$`)

// Folder of the official Python (per user or for all), or "". First the 3.13 that winget installs:
// a newer one may not have published wheels yet and pip would fail with `--only-binary`.
func findOfficialPython() string {
	rank := func(name string) int {
		if name == "Python313" {
			return 1 << 30
		}
		minor, _ := strconv.Atoi(officialPythonDir.FindStringSubmatch(name)[1])
		return minor
	}
	roots := []string{filepath.Join(envOr("LOCALAPPDATA", filepath.Join(homeDir(), "AppData", "Local")), "Programs", "Python")}
	if programFiles := os.Getenv("ProgramFiles"); programFiles != "" {
		roots = append(roots, programFiles)
	}
	for _, root := range roots {
		names := filter(dirNames(root), officialPythonDir.MatchString)
		sort.SliceStable(names, func(i, j int) bool { return rank(names[i]) > rank(names[j]) })
		for _, name := range names {
			if existsIn(root, name, "python.exe") {
				return filepath.Join(root, name)
			}
		}
	}
	return ""
}

var wingetAlreadyThere = jsre.Compile(`already installed|upgrade found|ya está instalado|actualización aplicable`, "i")

// Windows with Smart App Control blocks the Python that uv brings (it is not signed; "Una directiva de Control de
// aplicaciones bloqueó este archivo", os error 4551). Plan B: the official Python (signed by the PSF) through
// winget, per user and without admin, and the broken uv shim is removed so it does not cover pip's `graphify`.
func installSignedPython(pkg string) string {
	if runtime.GOOS != "windows" || !runCommand("winget", "--version").ok {
		return ""
	}
	say("  %sInstalling official Python 3.13 with winget (the one from uv is blocked or there is no Python)...%s", dim, reset)
	result := runCommand("winget", "install", "--id", "Python.Python.3.13", "-e", "--scope", "user", "--silent",
		"--accept-package-agreements", "--accept-source-agreements", "--disable-interactivity")
	if !result.ok && !wingetAlreadyThere.MatchString(result.output) {
		logWarn("winget could not install Python: %s", errorTail(result.output))
		return ""
	}
	pythonDir := findOfficialPython()
	if pythonDir == "" {
		logWarn(`winget finished, but there is no Python in %%LOCALAPPDATA%%\Programs\Python or in %%ProgramFiles%% (was it installed in another user's profile?)`)
		return ""
	}
	// The current terminal does not see the new PATH: the folders of that Python are added to this process
	prependPath(pythonDir, filepath.Join(pythonDir, "Scripts"))
	runCommand("uv", "tool", "uninstall", pkg)
	logOk("Official Python installed in %s", pythonDir)
	return pythonDir
}

// 0 = not tried yet in this run
var graphifyReady int

// Why graphify was not left installed
func installFailureCause(pipOk bool, lastError string, graphifyCheck result) string {
	if pipOk {
		cause := errorTail(graphifyCheck.output)
		if cause == "" {
			cause = "not in the PATH"
		}
		return "pip installed the package, but `graphify` does not run: " + cause
	}
	if lastError != "" {
		return errorTail(lastError)
	}
	return "no pip/python/uv and the uv installation failed"
}

// Global copies of the graphify skill that `graphify install --platform <key>` refreshes. Claude
// Code's is written by a bare `graphify install`.
var graphifyPlatforms = []struct {
	platform string
	dir      []string
}{
	{"agents", []string{".agents", "skills", "graphify"}},
	{"antigravity", []string{".gemini", "config", "skills", "graphify"}},
	{"gemini", []string{".gemini", "skills", "graphify"}},
}

func graphifySkillDirs() []string {
	dirs := []string{filepath.Join(homeDir(), ".claude", "skills", "graphify")}
	for _, each := range graphifyPlatforms {
		dirs = append(dirs, filepath.Join(append([]string{homeDir()}, each.dir...)...))
	}
	return dirs
}

// What `graphify install` writes in its SKILL.md and contradicts the global block (§14.5): the description
// sends to the graph before grep, and an extraction step shouts its rule. If graphify changes that text,
// the pattern finds nothing and the file is left as it came.
var graphifySkillPatches = []struct {
	from *regexp.Regexp
	to   string
}{
	{
		jsre.Compile(`^description: .*before any raw file search.*$`, "m"),
		`description: "Turns any input (code, docs, papers, images, videos) into a persistent knowledge graph with god nodes, community detection, and query/path/explain tools. Use when the user asks for a graph or types /graphify, and for flow or structure questions with no known name to search for; a lookup by name goes to a plain text search first."`,
	},
	{
		jsre.Compile(`^\*\*MANDATORY: You MUST use the Agent tool here\..*\*\*$`, "m"),
		"Use the Agent tool here: reading the files yourself one by one is 5-10x slower.",
	},
}

func patchGraphifySkill(text string) string {
	for _, patch := range graphifySkillPatches {
		// The positions are searched with normalized line endings and hold for the original text
		if match := patch.from.FindStringIndex(lineEnds(text)); match != nil {
			text = text[:match[0]] + patch.to + text[match[1]:]
		}
	}
	return text
}

// `graphify install` rewrites its whole SKILL.md: the patch goes after each install.
func patchGraphifySkills() {
	for _, dir := range graphifySkillDirs() {
		if file := filepath.Join(dir, "SKILL.md"); exists(file) {
			writeTextSafe(file, patchGraphifySkill(string(must(os.ReadFile(file)))))
		}
	}
}

// Installs or updates the graphify CLI (PyPI package "graphifyy") and its global skill.
func ensureGraphifyCli() bool {
	if graphifyReady != 0 {
		return graphifyReady > 0
	}
	graphifyReady = -1

	say("\n%s%sGraphify:%s installing/updating the CLI...", bold, cyan, reset)
	if opts.dryRun {
		say("%s[dry-run] pip install --upgrade graphifyy && graphify install%s", dim, reset)
		graphifyReady = 1
		return true
	}

	pipOk, lastError := pipInstall("graphifyy")
	graphifyCheck := runCommand("graphify", "--help")
	if !graphifyCheck.ok {
		// With pip green, the old error of another attempt is confusing: it shows why `graphify` does not run
		say("  %s⚠ Could not install graphify%s: %s", yellow, reset, installFailureCause(pipOk, lastError, graphifyCheck))
		say("  %sInstall by hand: official Python 3.13 (python.org or winget install Python.Python.3.13) and run: pip install graphifyy && graphify install%s", dim, reset)
		return false
	}

	runCommand("graphify", "install")
	// `graphify install` only refreshes the detected agent: the other global copies are left stale.
	for _, each := range graphifyPlatforms {
		if existsIn(homeDir(), each.dir...) {
			runCommand("graphify", "install", "--platform", each.platform)
		}
	}
	patchGraphifySkills()
	say("  %s✔%s graphify ready", green, reset)
	graphifyReady = 1
	return true
}

var rebuiltNodes = regexp.MustCompile(`Rebuilt: (\d+) nodes`)

// Graphify infrastructure of the skill (§14.5): git hooks and initial graph. No per-agent integration.
func setupGraphifyProject(projectRoot string) {
	if !ensureGraphifyCli() {
		return
	}

	hadGitattributes := existsIn(projectRoot, ".gitattributes")
	say("\n%s%sGraphify in the project:%s %s%s%s", bold, cyan, reset, dim, projectRoot, reset)
	// Git hooks only (they rebuild the graph without an LLM). Without `graphify <agent> install` or `--strict`: the rule is
	// brought by the skill and the templates; the `hook-guard` hook added 130-180 tokens to every tool call (§14.5).
	if opts.dryRun {
		say("%s[dry-run] graphify hook install%s", dim, reset)
		say("%s[dry-run] graphify update .%s", dim, reset)
		return
	}
	hooksOk := runIn(projectRoot, "graphify", "hook", "install").ok
	say("  %s%s git hooks", pick(hooksOk, green+"✔", yellow+"⚠"), reset)

	// Ignore the generated files before building the graph, so it does not index the agents' files
	if !hadGitattributes && existsIn(projectRoot, ".gitattributes") {
		ensureAiGitignore(projectRoot, ".gitattributes")
	} else {
		ensureAiGitignore(projectRoot)
	}

	build := runIn(projectRoot, "graphify", "update", ".")
	if nodes := rebuiltNodes.FindStringSubmatch(build.output); build.ok && nodes != nil {
		say("  %s✔%s graph built: %s nodes (no LLM)", green, reset, nodes[1])
	} else {
		say("  %s⚠%s Could not build the graph. Run by hand: graphify update .", yellow, reset)
	}
}
