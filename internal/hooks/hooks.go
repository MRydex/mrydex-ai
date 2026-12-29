// Package hooks has the Claude Code hooks that mrydex-ai installs, as subcommands of the binary:
// `mrydex-ai hook <name>`. Each one reads the event from stdin and answers on stdout with the Claude Code
// contract. On an error of its own none blocks: a broken hook must not stop the work.
package hooks

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
)

// Command is the command that invokes a hook; what a hook prints about itself comes from here.
var Command = "mrydex-ai hook"

// Names are the hooks that exist.
var Names = []string{"guard-secrets", "guard-rules", "guard-spec", "format-dotnet", "format-prettier", "session-start"}

// Main runs the hook and returns the process exit code.
func Main(name string, args []string) int {
	return run(name, args, os.Stdin, os.Stdout, os.Stderr)
}

func run(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) (code int) {
	var hook func(args []string, stdin io.Reader, stdout io.Writer) int
	switch name {
	case "guard-secrets":
		hook = guardSecrets
	case "guard-rules":
		hook = guardRules
	case "guard-spec":
		hook = guardSpec
	case "format-dotnet":
		hook = formatDotnet
	case "format-prettier":
		hook = formatPrettier
	case "session-start":
		hook = sessionStart
	default:
		// Exits with 1 and not 2: for Claude Code a 2 blocks the tool, and a misspelled name in the
		// configuration must not stop every edit
		fmt.Fprintf(stderr, "Unknown hook: %s. Usage: %s <%s>\n", name, Command, strings.Join(Names, " | "))
		return 1
	}
	// Windows looks for an executable first in the current folder, which may be someone else's repo: so only the PATH is used
	os.Setenv("NoDefaultCurrentDirectoryInExePath", "1")
	defer func() {
		if recover() != nil {
			code = 0
		}
	}()
	return hook(args, stdin, stdout)
}

// readEvent returns the event from stdin, or nil if it is not a JSON object.
func readEvent(stdin io.Reader) *jsonx.Object {
	data, err := io.ReadAll(stdin)
	if err != nil {
		return nil
	}
	event, err := jsonx.ParseObject(string(data))
	if err != nil {
		return nil
	}
	return event
}

// toolInput returns the event's `tool_input`; if missing or not an object, an empty one.
func toolInput(event *jsonx.Object) *jsonx.Object {
	if input := event.Object("tool_input"); input != nil {
		return input
	}
	return jsonx.NewObject()
}

// eventCwd returns the event's `cwd`, or the current folder if it is missing. A `cwd` that is not text is no use.
func eventCwd(event *jsonx.Object) (string, bool) {
	switch cwd := event.Value("cwd").(type) {
	case nil:
		dir, err := os.Getwd()
		return dir, err == nil
	case string:
		return cwd, true
	default:
		return "", false
	}
}

// jsText converts a JSON value to text the way JavaScript's String() does; null becomes empty.
func jsText(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	case jsonx.Number:
		number, err := strconv.ParseFloat(string(v), 64)
		if err != nil {
			return string(v)
		}
		if number == float64(int64(number)) {
			return strconv.FormatInt(int64(number), 10)
		}
		return strconv.FormatFloat(number, 'g', -1, 64)
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = jsText(item)
		}
		return strings.Join(parts, ",")
	default:
		return "[object Object]"
	}
}

// truthy says whether a JSON value counts as true in JavaScript.
func truthy(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case bool:
		return v
	case string:
		return v != ""
	case jsonx.Number:
		number, err := strconv.ParseFloat(string(v), 64)
		return err != nil || number != 0
	default:
		return true
	}
}

// resolve returns the absolute path of file, relative to cwd if it is not one.
func resolve(cwd, file string) string {
	if !filepath.IsAbs(file) {
		rooted := runtime.GOOS == "windows" && file != "" && (file[0] == '/' || file[0] == '\\') && filepath.VolumeName(file) == ""
		if base, err := filepath.Abs(cwd); rooted && err == nil {
			// `\folder\file` on Windows: the drive is cwd's
			file = filepath.VolumeName(base) + file
		} else {
			file = filepath.Join(cwd, file)
		}
	}
	absolute, err := filepath.Abs(file)
	if err != nil {
		return filepath.Clean(file)
	}
	return absolute
}

// relative returns target relative to base; if that is not possible (another drive), target.
func relative(base, target string) string {
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return target
	}
	return rel
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// capped keeps a process's output up to a cap; past the cap the output is useless.
type capped struct {
	buf  bytes.Buffer
	max  int
	over bool
}

func (c *capped) Write(p []byte) (int, error) {
	if c.over || c.buf.Len()+len(p) > c.max {
		c.over = true
		return len(p), nil
	}
	return c.buf.Write(p)
}

// noStatus is the status of a process that did not finish on its own: it did not start, time ran out or the output passed the cap.
const noStatus = -1

// spawn runs a PATH program in dir and returns its exit code and, with capture > 0, its standard
// output (up to capture bytes). The rest of the output is discarded. timeout 0 means no limit.
func spawn(dir string, timeout time.Duration, stdin []byte, capture int, name string, args ...string) (int, []byte) {
	program, err := exec.LookPath(name)
	if err != nil {
		return noStatus, nil
	}
	ctx := context.Background()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	cmd := command(ctx, program, args...)
	if cmd == nil {
		return noStatus, nil
	}
	cmd.Dir = dir
	// A grandchild process may leave the output open: it is not waited on longer than this
	cmd.WaitDelay = time.Second
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	out := &capped{max: capture}
	if capture > 0 {
		cmd.Stdout = out
	}
	_ = cmd.Run()
	// On Windows a process cut off by time exits with 1, which cannot be confused with its own answer
	if ctx.Err() != nil || cmd.ProcessState == nil || out.over {
		return noStatus, nil
	}
	return cmd.ProcessState.ExitCode(), out.buf.Bytes()
}
