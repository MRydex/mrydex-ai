package installer

// Persistent memory (on by default in `install`; `--no-memory` skips it): Engram, a local binary with SQLite that exposes
// MCP tools (`mem_save`, `mem_search`, `mem_context`...). No account or paid service. MIT license;
// its repo is the engramRepo constant.
//
// The installer downloads the latest release binary verifying its SHA-256, registers it as an MCP server
// in the installed agents and adds a short protocol to the global block. The protocol Engram brings is
// 220 lines in every session: here goes the minimum for the agent to save and search.

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
)

const (
	engramRepo     = "Gentleman-Programming/engram"
	engramReleases = "https://github.com/" + engramRepo + "/releases"
)

var engramExe = pick(runtime.GOOS == "windows", "engram.exe", "engram")

// Section of the global block. Short on purpose: each line is paid in every session.
const memoryBlock = "## Memory (Engram, always)\n" +
	"\n" +
	"Persistent memory across sessions through the `engram` MCP tools. It is your notebook, not the answer: the user never sees what you save.\n" +
	"\n" +
	"- **Search first**: when the user refers to past work (\"remember\", \"how did we solve\", \"last time\") or you start something that may have been done before, call `mem_context`, then `mem_search` with keywords, then `mem_get_observation` for the full text. Do not pass `project`: Engram detects it from the working directory, and an explicit one fails in a repo with no memories yet. If a result names the wrong project or the error is `ambiguous_project`, call `mem_current_project` and ask.\n" +
	"- **Save without being asked**, before your final answer, after: a design or tool decision with its trade-off, a bug fix (with root cause), a convention agreed, a non-obvious discovery or gotcha, a user preference. Every one of these goes to Engram, also where the agent has its own file memory (as Claude Code does): that one stays on one machine and one agent, Engram is the one that syncs. At most one `mem_save` per request: `title` (verb + what), `type` (bugfix | decision | architecture | discovery | pattern | config | preference), `content` as \"What / Why / Where / Learned\". Same evolving topic: reuse its `topic_key`. The copy of a task document (`topic_key: odd/<feature>/tasks`, team skill §13.2 / §11.2) does not count; the never-save rule below still applies to it (secrets, personal data and internal names go as `[omitted]`).\n" +
	"- **Resume a large task** (team skill §13.2 / §11.2): read `odd/tasks/<feature>.md` and its copy from `mem_search \"odd/\"` (a `[CLOSED]` copy, or `[CERRADA]` from an earlier version, whose file is still here: warn and ask); rebuild a missing file from the copy; never overwrite one version with the other.\n" +
	"- Never save secrets, tokens or personal data. A memory is a lead, not a fact: check it against the code before relying on it.\n" +
	"- If a memory tool fails or is missing, continue the task and say so in one line. Project lessons the team shares still go to `tasks/lessons.md`."

// Binary folder: the same one the official Engram installer uses
func engramDir() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(envOr("LOCALAPPDATA", filepath.Join(homeDir(), "AppData", "Local")), "engram", "bin")
	}
	return filepath.Join(homeDir(), ".local", "bin")
}

// Path of the binary if it already runs (PATH or install folder), or ""
func findEngram() string {
	// Always by absolute path: by name, Windows looks first in the current folder, which may be a
	// foreign repo; and an agent opened from the menu does not inherit the terminal's PATH.
	dirs := []string{engramDir()}
	for _, dir := range pathList() {
		if dir = strings.ReplaceAll(dir, `"`, ""); filepath.IsAbs(dir) {
			dirs = append(dirs, dir)
		}
	}
	for _, dir := range dirs {
		if file := filepath.Join(dir, engramExe); exists(file) && runCommand(file, "version").ok {
			return file
		}
	}
	return ""
}

var releaseTag = regexp.MustCompile(`/tag/v(\d+\.\d+\.\d+)$`)

// Latest release: the /releases/latest redirect brings the tag, without going through the API (which limits by IP)
func latestEngram() string {
	client := &http.Client{
		Timeout:       15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	response, err := client.Get(engramReleases + "/latest")
	if err != nil {
		return ""
	}
	response.Body.Close()
	if match := releaseTag.FindStringSubmatch(response.Header.Get("Location")); match != nil {
		return match[1]
	}
	return ""
}

var semver = regexp.MustCompile(`^v?(\d{1,9}\.\d{1,9}\.\d{1,9})`)

func isWordByte(c byte) bool {
	return c == '_' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// ownVersion is the first `1.2.3` or `v1.2.3` version in the text that is not attached to another word or another
// number ("go1.22.1" does not count), or "".
func ownVersion(text string) string {
	for i := 0; i < len(text); i++ {
		if i > 0 && (isWordByte(text[i-1]) || text[i-1] == '.') {
			continue
		}
		if match := semver.FindStringSubmatch(text[i:]); match != nil {
			return match[1]
		}
	}
	return ""
}

// compareVersions compares two `a.b.c` versions number by number: negative if a is older.
func compareVersions(a, b string) int {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(x) && i < len(y); i++ {
		m, _ := strconv.Atoi(x[i])
		n, _ := strconv.Atoi(y[i])
		if m != n {
			return m - n
		}
	}
	return len(x) - len(y)
}

// Does the `latest` release need downloading? Yes if the binary does not state its version or is older. `versionOutput` is
// the output of `engram version`, which may also bring the notice "Update available: 2.0.0 -> 3.7.2".
func needsDownload(versionOutput, latest string) bool {
	// Without the notice line (it brings two versions) and without numbers attached to another word ("go1.22.1")
	own := strings.Join(filter(splitLines(versionOutput), func(line string) bool { return !strings.Contains(line, "->") }), "\n")
	installed := ownVersion(own)
	return installed == "" || compareVersions(installed, latest) < 0
}

// Leaves in `dest` the binary that `write` writes. It writes it alongside, checks that it passes `works` and only
// then puts it in place with a rename: another process running it at that moment (a hook of another session)
// finds the old or the new one, never a half-written one. One in use on Windows cannot be overwritten, but can be
// renamed: it stays as `.old` until the next run. If anything fails, the previous one stays.
func replaceBinary(dest string, write func(dest string) error, works func(dest string) bool) bool {
	// The pid in the name: two simultaneous runs do not trample each other's half-written file
	old, fresh := dest+".old", dest+".new"+strconv.Itoa(os.Getpid())+filepath.Ext(dest)
	os.Remove(old)
	// Leftovers of a run that could not delete its own (cut off, or with the file held by an antivirus). A recent
	// one may belong to another run that is doing that: it is not touched.
	entries, _ := os.ReadDir(filepath.Dir(dest))
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), filepath.Base(dest)+".new") {
			continue
		}
		if info, err := entry.Info(); err == nil && time.Since(info.ModTime()) > 10*time.Minute {
			os.Remove(filepath.Join(filepath.Dir(dest), entry.Name()))
		}
	}
	err := func() error {
		if err := write(fresh); err != nil {
			return err
		}
		if works != nil && !works(fresh) {
			return errors.New("the new binary does not run")
		}
		if renameFile(fresh, dest) == nil {
			return nil
		}
		if err := renameFile(dest, old); err != nil {
			return err
		}
		if err := renameFile(fresh, dest); err != nil {
			renameFile(old, dest)
			return err
		}
		return nil
	}()
	if err == nil {
		return true
	}
	os.Remove(fresh)
	logWarn("Could not place %s (%s): %s", dest, errCode(err), pick(exists(dest), "the previous one stays", "not installed; if it is in use, close the open agents and repeat"))
	return false
}

// releaseArch and releaseOS are the platform as the releases name it (windows_amd64, linux_arm64), or "" if
// none is published for this one.
func releaseArch() string {
	if runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64" {
		return runtime.GOARCH
	}
	return ""
}

func releaseOS() string {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" || runtime.GOOS == "linux" {
		return runtime.GOOS
	}
	return ""
}

// Leaves the latest release for this platform in engramDir(), verified against the SHA-256 of checksums.txt:
// a file that does not match is not installed. With `current` (path of a binary that already runs) it only
// downloads if that one is older than the latest release. Returns the path, or "" with the reason already shown.
func installEngram(current string) string {
	goos, goarch := releaseOS(), releaseArch()
	if goos == "" || goarch == "" {
		logWarn("Engram does not publish a binary for %s-%s", runtime.GOOS, runtime.GOARCH)
		return ""
	}
	version := latestEngram()
	if version == "" {
		logWarn("Could not read the latest Engram release on GitHub (no network or proxy?)")
		return ""
	}
	if current != "" && !needsDownload(runCommand(current, "version").output, version) {
		logOk("Engram %s up to date (%s)", version, current)
		return current
	}
	dest := downloadEngram(version, goos, goarch)
	if dest != "" {
		logOk("Engram %s %s in %s", version, pick(current != "", "updated", "installed"), dest)
	}
	// The one from another manager (brew, scoop) is not touched: the MCP switches to the new copy
	if dest != "" && current != "" && absPath(current) != absPath(dest) {
		logDim("  The old copy is still in %s: update or remove it with the manager that installed it", current)
	}
	return dest
}

// Downloads and verifies release `version` and leaves it in engramDir(). Returns the path, or "" with the reason shown.
func downloadEngram(version, goos, goarch string) string {
	archive := "engram_" + version + "_" + goos + "_" + goarch + pick(goos == "windows", ".zip", ".tar.gz")
	workDir := must(os.MkdirTemp("", "engram-"))
	defer os.RemoveAll(workDir)
	archivePath := filepath.Join(workDir, archive)
	sumsPath := filepath.Join(workDir, "checksums.txt")
	base := engramReleases + "/download/v" + version
	if !download(base+"/"+archive, archivePath) || !download(base+"/checksums.txt", sumsPath) {
		logWarn("Could not download Engram %s", version)
		return ""
	}
	if !checksumMatches(archive, archivePath, sumsPath) {
		logWarn("The downloaded Engram does not match its published SHA-256: not installed")
		return ""
	}

	dest := filepath.Join(engramDir(), engramExe)
	check(os.MkdirAll(engramDir(), 0o755))
	works := func(file string) bool { return runCommand(file, "version").ok }
	var content []byte
	if goos == "windows" {
		if !extractZip(archivePath, workDir) {
			logWarn("Could not unpack Engram")
			return ""
		}
		content, _ = os.ReadFile(filepath.Join(workDir, engramExe))
	} else {
		content = extractFromTarGz(archivePath, engramExe)
	}
	if content == nil {
		logWarn("The Engram release does not contain the expected binary")
		return ""
	}
	if !replaceBinary(dest, func(file string) error { return os.WriteFile(file, content, 0o755) }, works) {
		return ""
	}
	return dest
}

// Agents that keep their MCP servers in a JSON with the `mcpServers` key
type mcpJSONTarget struct {
	label, requires string
	file            []string
	// The file is MCP-servers-only, so it is deleted when none remain
	dedicated bool
}

var mcpJSONTargets = []mcpJSONTarget{
	{label: "Cursor", requires: ".cursor", file: []string{".cursor", "mcp.json"}, dedicated: true},
	{label: "Gemini CLI", requires: ".gemini", file: []string{".gemini", "settings.json"}},
}

// Claude Code and Codex keep their MCP in files that they also change: their CLI is used
type mcpCLI struct {
	label, has, remove string
	add                func(command string) string
}

var mcpCLIs = []mcpCLI{
	{label: "Claude Code", has: "claude mcp get engram", remove: "claude mcp remove engram --scope user",
		add: func(command string) string {
			return "claude mcp add --scope user engram -- " + shellQuote(command) + " mcp --tools=agent"
		}},
	{label: "Codex", has: "codex mcp get engram", remove: "codex mcp remove engram",
		add: func(command string) string {
			return "codex mcp add engram -- " + shellQuote(command) + " mcp --tools=agent"
		}},
}

// Agents that receive the MCP: only in them does the global block protocol make sense
var mcpAgents = []string{"Claude Code", "Codex", "Cursor", "Gemini CLI"}

func (target mcpJSONTarget) path() string {
	return filepath.Join(append([]string{homeDir()}, target.file...)...)
}

// Registers or removes (command = "") the server in an agent's JSON. Returns whether it changed.
func setJSONTarget(target mcpJSONTarget, command string) bool {
	if !existsIn(homeDir(), target.requires) {
		return false
	}
	filePath := target.path()
	if command == "" && !exists(filePath) {
		return false
	}
	config := readJSONObject(filePath)
	if config == nil {
		logWarn("%s is not valid JSON: left untouched", filePath)
		return false
	}
	if command != "" {
		childObject(config, "mcpServers").Set("engram", jsonx.Obj("command", command, "args", []any{"mcp", "--tools=agent"}))
		return writeJSON(filePath, config)
	}
	servers := config.Object("mcpServers")
	if !servers.Has("engram") {
		return false
	}
	servers.Delete("engram")
	dropIfEmpty(config, "mcpServers")
	if target.dedicated && config.Len() == 0 {
		return removeFile(filePath)
	}
	return writeJSON(filePath, config)
}

// Registers or removes the server with an agent's CLI. Returns whether it changed.
func setCLITarget(cli mcpCLI, command string) bool {
	current := runShell(cli.has, homeDir())
	registered := current.ok
	// Registered with another command (the bare name of a previous version): it is registered again
	stale := registered && command != "" && !strings.Contains(current.output, command)
	if (command != "") == registered && !stale {
		return false
	}
	line := cli.remove
	if command != "" {
		line = cli.add(command)
	}
	switch {
	case opts.dryRun:
		logDim("[dry-run] %s", line)
	case stale && !runShell(cli.remove, homeDir()).ok:
		return false
	case !runShell(line, homeDir()).ok:
		return false // CLI missing: that agent is not there
	}
	return true
}

// Registers (or removes, with command = "") the `engram` MCP server. Returns the agents it changed.
func setMcp(command string) []string {
	var done []string
	for _, target := range mcpJSONTargets {
		if setJSONTarget(target, command) {
			done = append(done, target.label)
		}
	}
	for _, cli := range mcpCLIs {
		if setCLITarget(cli, command) {
			done = append(done, cli.label)
		}
	}
	return done
}

// `install`: binary + MCP. The protocol is written by the global block.
func installMemory() bool {
	title("Memory", "Engram (local, SQLite)...")
	logDim("  On by default. To not install it or to remove it: install --no-memory")
	found := findEngram()
	command := found
	if opts.dryRun {
		logDim("[dry-run] Download Engram from %s/latest to %s if it is missing or older, and verify its SHA-256", engramReleases, engramDir())
	} else {
		// If the update fails (no network, binary in use), the one that was already there stays, if it is still in place
		updated := installEngram(found)
		command = updated
		if updated == "" && found != "" && exists(found) {
			command = found
			logDim("  The installed Engram stays: %s", command)
		}
	}
	if command == "" && !opts.dryRun {
		logDim("  Install by hand from %s and run install again", engramReleases)
		return false
	}
	if command == "" {
		command = filepath.Join(engramDir(), engramExe)
	}
	if agents := setMcp(command); len(agents) > 0 {
		logOk("%sengram MCP registered: %s", pick(opts.dryRun, "[dry-run] ", ""), strings.Join(agents, ", "))
	}
	logDim(`  See what is saved: engram tui · search: engram search "<text>" · share with the team: engram sync`)
	logDim("  If `engram` is not in the PATH, by its path: %s", command)
	return true
}

func uninstallMemory() {
	if agents := setMcp(""); len(agents) > 0 {
		logOk("%sengram MCP removed: %s", pick(opts.dryRun, "[dry-run] ", ""), strings.Join(agents, ", "))
	}
	say("  %sThe binary (%s) and the saved memories are not deleted.%s", dim, engramDir(), reset)
}
