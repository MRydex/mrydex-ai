// Package installer is the installer: it copies the skills, writes the subagents and the global block of each
// agent, configures Claude Code and brings the third-party tools. cli.go reads the options and decides the
// command; the state of what is installed lives in ~/.mrydex-ai/state.json (state.go).
package installer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	mrydexai "github.com/MRydex/mrydex-ai"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

const (
	reset   = "\x1b[0m"
	bold    = "\x1b[1m"
	dim     = "\x1b[2m"
	cyan    = "\x1b[36m"
	green   = "\x1b[32m"
	yellow  = "\x1b[33m"
	magenta = "\x1b[35m"
	red     = "\x1b[31m"
)

// Run options. cli.go fills them in before calling any other function.
var opts struct {
	dryRun bool
	// Skips what downloads and runs third-party code: caveman, external skills, plugins and the Claude Code CLI
	noExternal bool
	// Claude Code permission mode the person asked for; modeSet = false: the remembered one
	mode    string // "auto" | "bypassPermissions" | "" (none, with modeSet)
	modeSet bool
	// Claude Code advisor: "" = do not touch
	advisor string
}

var (
	pkgName    = mrydexai.Name
	pkgVersion = mrydexai.Version
	// How the installer is run without having it installed
	installCmd = "npx -y --allow-git=root github:MRydex/" + pkgName

	stdout io.Writer = os.Stdout
	stderr io.Writer = os.Stderr
)

func say(format string, args ...any)     { fmt.Fprintf(stdout, format+"\n", args...) }
func sayErr(format string, args ...any)  { fmt.Fprintf(stderr, format+"\n", args...) }
func logOk(format string, args ...any)   { say("  "+green+"✔"+reset+" "+format, args...) }
func logWarn(format string, args ...any) { say("  "+yellow+"⚠"+reset+" "+format, args...) }
func logDim(format string, args ...any)  { say(dim+format+reset, args...) }
func title(name, rest string)            { say("\n%s%s%s:%s %s", bold, cyan, name, reset, rest) }

// Run progress: one step per phase, counted when it finishes, so the last always reaches 100%.
// They are plain lines (no redrawing or cursor moves): they work the same in pipes, CI and tests.
var progress struct{ total, done int }

const barWidth = 20

func startProgress(total int) {
	progress.total = total
	progress.done = 0
}

func stepDone(label string) {
	progress.done = min(progress.done+1, progress.total)
	ratio := float64(progress.done) / float64(progress.total)
	filled := int(math.Round(ratio * barWidth))
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
	say("\n%s%s%s %s%3d%%%s %s[%d/%d] %s%s", green, bar, reset, bold, int(math.Round(ratio*100)), reset, dim, progress.done, progress.total, label, reset)
}

// Console banner: MRYDEX-AI
const bannerText = `███╗   ███╗██████╗ ██╗   ██╗██████╗ ███████╗██╗  ██╗       █████╗ ██╗
████╗ ████║██╔══██╗╚██╗ ██╔╝██╔══██╗██╔════╝╚██╗██╔╝      ██╔══██╗██║
██╔████╔██║██████╔╝ ╚████╔╝ ██║  ██║█████╗   ╚███╔╝ █████╗███████║██║
██║╚██╔╝██║██╔══██╗  ╚██╔╝  ██║  ██║██╔══╝   ██╔██╗ ╚════╝██╔══██║██║
██║ ╚═╝ ██║██║  ██║   ██║   ██████╔╝███████╗██╔╝ ██╗      ██║  ██║██║
╚═╝     ╚═╝╚═╝  ╚═╝   ╚═╝   ╚═════╝ ╚══════╝╚═╝  ╚═╝      ╚═╝  ╚═╝╚═╝`

func banner() { say("\n%s%s%s%s", bold, cyan, bannerText, reset) }

var lineBreak = regexp.MustCompile(`\r?\n`)

// splitLines splits on `\n` or `\r\n`.
func splitLines(text string) []string { return lineBreak.Split(text, -1) }

// lastLine is the last line of an output, without the spaces at the ends.
func lastLine(output string) string {
	lines := splitLines(jsre.TrimSpace(output))
	return lines[len(lines)-1]
}

// Last lines of an installation error, on a single line
func errorTail(output string) string {
	lines := splitLines(jsre.TrimSpace(output))
	return strings.Join(lines[max(0, len(lines)-3):], " | ")
}

// --- Failures ---

// exitError cuts the command with that code. The message was already shown.
type exitError struct{ code int }

// fail shows the message and cuts the command.
func fail(format string, args ...any) {
	sayErr(red+"✖ "+format+reset, args...)
	panic(exitError{1})
}

// runError is an error of files or of a step that cannot be skipped: it cuts the run, which gives back the
// person's files as they were (see apply in cli.go).
type runError struct{ err error }

// check cuts the run if err is not nil.
func check(err error) {
	if err != nil {
		panic(runError{err})
	}
}

// must returns value, or cuts the run if err is not nil.
func must[T any](value T, err error) T {
	check(err)
	return value
}

// errCode is the short reason of a file error (`EBUSY`, `EPERM`...), as Node showed it; if it is not
// one of the known ones, the whole message.
func errCode(err error) string {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return "ENOENT"
	case errors.Is(err, os.ErrPermission):
		return "EPERM"
	case errors.Is(err, os.ErrExist):
		return "EEXIST"
	case isBusy(err):
		return "EBUSY"
	}
	return err.Error()
}

// --- Files ---

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// isSymlink says whether the path is a link. It also counts a Windows junction, which Lstat does not mark as a symlink.
func isSymlink(path string) bool {
	_, err := os.Readlink(path)
	return err == nil
}

// dirNames are the names of a folder, or nil if it cannot be read.
func dirNames(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

// absPath is the absolute path without `..`, like path.resolve.
func absPath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	return abs
}

// slashed is the path with `/`, to write it in a command or in a configuration file.
func slashed(path string) string { return strings.ReplaceAll(path, `\`, "/") }

var home string

// homeDir is the home folder: HOME or USERPROFILE, as in Node.
func homeDir() string {
	if home == "" {
		dir, err := os.UserHomeDir()
		if err != nil || dir == "" {
			sayErr("%s✖ Could not find your home folder (HOME or USERPROFILE is not set).%s", red, reset)
			panic(exitError{1})
		}
		home = dir
	}
	return home
}

func pathList() []string { return filepath.SplitList(os.Getenv("PATH")) }

// prependPath adds folders to the start of this process's PATH, without repeating the ones already there.
func prependPath(dirs ...string) {
	current := pathList()
	var missing []string
	for _, dir := range dirs {
		if !contains(current, dir) {
			missing = append(missing, dir)
		}
	}
	if len(missing) > 0 {
		os.Setenv("PATH", strings.Join(append(missing, current...), string(os.PathListSeparator)))
	}
}

// --- Lists ---

func contains(list []string, item string) bool {
	for _, each := range list {
		if each == item {
			return true
		}
	}
	return false
}

// unique removes repeats and keeps the order.
func unique(list []string) []string {
	seen := make(map[string]bool, len(list))
	out := make([]string, 0, len(list))
	for _, item := range list {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	return out
}

func filter(list []string, keep func(string) bool) []string {
	out := make([]string, 0, len(list))
	for _, item := range list {
		if keep(item) {
			out = append(out, item)
		}
	}
	return out
}

// formatNumber writes a number the way JavaScript does: 2.5, 40, 7.000000000000001.
func formatNumber(value float64) string { return strconv.FormatFloat(value, 'f', -1, 64) }

// --- Commands ---

// A hung network (npx, pip, winget, claude) does not leave the installer waiting forever
const commandTimeout = 10 * time.Minute

type result struct {
	ok     bool
	output string // output and errors of the command, in that order
	stdout string // stdout only
	// Why the command did not start (it is not on the PATH) or was cut by timeout; "" if it ran
	err string
}

type command struct {
	name    string
	args    []string
	dir     string
	env     []string      // nil: this process's
	timeout time.Duration // 0: commandTimeout; negative: no limit
	live    bool          // shows the output live instead of returning it
}

// run runs an executable without a shell. On Windows only .exe and .com, searched in the PATH and never in the current folder,
// which may be a foreign repo: a .cmd is run with runShell or with node (runNpm).
func (c command) run() result {
	path, err := lookExe(c.name)
	if err != nil {
		return result{err: err.Error()}
	}
	timeout := c.timeout
	if timeout == 0 {
		timeout = commandTimeout
	}
	ctx := context.Background()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	cmd := exec.CommandContext(ctx, path, c.args...)
	return finish(ctx, cmd, c)
}

func finish(ctx context.Context, cmd *exec.Cmd, c command) result {
	cmd.Dir = c.dir
	cmd.Env = c.env
	// A grandchild that inherits the output does not leave Wait hanging after the timeout cut
	cmd.WaitDelay = 5 * time.Second
	var out, errOut bytes.Buffer
	if c.live {
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	} else {
		cmd.Stdout, cmd.Stderr = &out, &errOut
	}
	err := cmd.Run()
	res := result{ok: err == nil, output: out.String() + errOut.String(), stdout: out.String()}
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		res.ok = false
		res.err = "timed out"
	case err != nil && !errors.As(err, &exit):
		res.err = err.Error()
	}
	return res
}

func runCommand(name string, args ...string) result { return command{name: name, args: args}.run() }

func runIn(dir, name string, args ...string) result {
	return command{name: name, args: args, dir: dir}.run()
}

// lookExe looks for an executable. A name with a folder is used as is.
func lookExe(name string) (string, error) {
	if runtime.GOOS != "windows" || strings.ContainsAny(name, `/\`) {
		return exec.LookPath(name)
	}
	names := []string{name + ".exe", name + ".com"}
	if ext := strings.ToLower(filepath.Ext(name)); ext == ".exe" || ext == ".com" {
		names = []string{name}
	}
	for _, dir := range pathList() {
		dir = strings.ReplaceAll(dir, `"`, "")
		if !filepath.IsAbs(dir) {
			continue
		}
		for _, candidate := range names {
			full := filepath.Join(dir, candidate)
			if info, err := os.Stat(full); err == nil && !info.IsDir() {
				return full, nil
			}
		}
	}
	return "", fmt.Errorf("%s is not in the PATH", name)
}

// runShell runs a line with the system shell: needed for the commands npm installs as .cmd
// on Windows (claude, codex). It only receives fixed lines; what varies (a path) goes with shellQuote.
func runShell(line, dir string) result {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	return finish(ctx, shellCommand(ctx, line), command{dir: dir})
}

// --- Node and npm ---

// Minimum that `skills@1.10.1` asks for
const nodeMinMajor, nodeMinMinor = 22, 20

var node struct {
	checked bool
	path    string // "" if there is no Node, or it is older than the minimum
	found   string // version found, for the notice
}

// nodePath is the path of a Node that works for npm and npx, or "".
func nodePath() string {
	if node.checked {
		return node.path
	}
	node.checked = true
	path, err := lookExe("node")
	if err != nil {
		return ""
	}
	version := command{name: path, args: []string{"--version"}, timeout: 30 * time.Second}.run()
	node.found = strings.TrimPrefix(strings.TrimSpace(version.output), "v")
	parts := strings.Split(node.found, ".")
	if !version.ok || len(parts) < 2 {
		return ""
	}
	major, _ := strconv.Atoi(parts[0])
	minor, _ := strconv.Atoi(parts[1])
	if major > nodeMinMajor || (major == nodeMinMajor && minor >= nodeMinMinor) {
		node.path = path
	}
	return node.path
}

// nodeMissing says why npm or npx cannot be used.
func nodeMissing() string {
	nodePath()
	if node.found != "" {
		return fmt.Sprintf("Node %d.%d or higher is required (you have %s)", nodeMinMajor, nodeMinMinor, node.found)
	}
	return fmt.Sprintf("Node %d.%d or higher is required in the PATH (nodejs.org)", nodeMinMajor, nodeMinMinor)
}

// runNpm runs npm or npx. They are .cmd on Windows and cannot be launched without a shell: their script is run with node.
func runNpm(tool string, c command) result {
	nodeExe := nodePath()
	if nodeExe == "" {
		return result{err: nodeMissing()}
	}
	script := tool + "-cli.js"
	for _, candidate := range []string{
		filepath.Join(filepath.Dir(nodeExe), "node_modules", "npm", "bin", script),
		filepath.Join(filepath.Dir(nodeExe), "..", "lib", "node_modules", "npm", "bin", script),
	} {
		if exists(candidate) {
			c.name, c.args = nodeExe, append([]string{candidate}, c.args...)
			return c.run()
		}
	}
	c.name = tool
	return c.run()
}

func runNpx(dir string, args ...string) result {
	return runNpm("npx", command{args: args, dir: dir})
}

// jsTrim trims the spaces at the ends like JavaScript's String.prototype.trim.
func jsTrim(text string) string { return jsre.TrimSpace(text) }
