package hooks

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// PostToolUse formatting hooks (Edit | Write | MultiEdit). Both format only the edited file, only if
// the repo already defines its style, and keep the diff clean: if the file is versioned and in HEAD it was not
// formatted, they leave it alone (formatting it would change lines nobody edited, §13.5). If anything fails, they do nothing.

const (
	gitShowTimeout   = 5 * time.Second
	gitShowMaxOutput = 20 << 20
	dotnetTimeout    = 27 * time.Second
	prettierTimeout  = 12 * time.Second
)

// editedFile returns the absolute path of the event's file if its name matches names.
func editedFile(stdin io.Reader, names func(string) bool) (string, bool) {
	event := readEvent(stdin)
	if event == nil {
		return "", false
	}
	file := jsText(toolInput(event).Value("file_path"))
	if !names(file) {
		return "", false
	}
	cwd, ok := eventCwd(event)
	if !ok {
		return "", false
	}
	return resolve(cwd, file), true
}

// headVersion returns the file as it is in HEAD, and whether it is versioned.
func headVersion(file string) ([]byte, bool) {
	status, out := spawn(filepath.Dir(file), gitShowTimeout, nil, gitShowMaxOutput, "git", "show", "HEAD:./"+filepath.Base(file))
	return out, status == 0
}

// ---------- format-dotnet ----------
// Runs `dotnet format whitespace --folder` and only if there is an `.editorconfig` (in the file's folder or
// above, up to the repo root). `--folder` does not load the solution: it is fast and needs no restore.

var csFile = jsre.Compile(`\.cs$`, "i")

// editorconfigRoot returns the closest folder with `.editorconfig`, without going past the repo root (.git).
func editorconfigRoot(file string) string {
	for dir := filepath.Dir(file); ; {
		if exists(filepath.Join(dir, ".editorconfig")) {
			return dir
		}
		if exists(filepath.Join(dir, ".git")) {
			return ""
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func dotnetFormat(root, file string, extra ...string) int {
	args := append([]string{"format", "whitespace", root, "--folder", "--include", file}, extra...)
	status, _ := spawn(root, dotnetTimeout, nil, 0, "dotnet", args...)
	return status
}

// dotnetWasFormatted is false only if the file is in HEAD and that version was not formatted (or if it could not
// be checked). The HEAD version is checked in a temporary copy in a hidden subfolder, so the same
// `.editorconfig` applies to it and a parallel `dotnet build` does not compile it (MSBuild ignores folders that
// start with a dot; a loose copy next to the file gave CS0101, duplicate class).
func dotnetWasFormatted(root, file string) bool {
	head, tracked := headVersion(file)
	if !tracked {
		return true
	}
	tempDir := filepath.Join(filepath.Dir(file), ".format-head-"+strconv.Itoa(os.Getpid()))
	temp := filepath.Join(tempDir, filepath.Base(file))
	defer os.RemoveAll(tempDir)
	if err := os.Mkdir(tempDir, 0o777); err != nil {
		return false
	}
	current, err := os.ReadFile(file)
	if err != nil {
		return false
	}
	// git stores LF; with autocrlf the working copy is CRLF and `end_of_line` would validate it falsely
	if bytes.Contains(current, []byte("\r\n")) {
		head = bytes.ReplaceAll(bytes.ReplaceAll(head, []byte("\r\n"), []byte("\n")), []byte("\n"), []byte("\r\n"))
	}
	if err := os.WriteFile(temp, head, 0o666); err != nil {
		return false
	}
	return dotnetFormat(root, relative(root, temp), "--verify-no-changes") == 0
}

func formatDotnet(_ []string, stdin io.Reader, _ io.Writer) int {
	absolute, ok := editedFile(stdin, csFile.MatchString)
	if !ok {
		return 0
	}
	root := editorconfigRoot(absolute)
	if root == "" || !dotnetWasFormatted(root, absolute) {
		return 0
	}
	dotnetFormat(root, relative(root, absolute))
	return 0
}

// ---------- format-prettier ----------
// Formats with Prettier only if the project already uses it: a Prettier config between the file and the repo root, and
// `prettier` installed in a node_modules on that path (also works for libraries in `projects/<lib>/`).
// Never downloads anything (no npx). Prettier runs with the `node` on the PATH: without Node, the hook does nothing.

var prettierFile = jsre.Compile(`\.(ts|mts|cts|js|mjs|cjs|html|scss|css|json)$`, "i")

var prettierConfigs = []string{".prettierrc", ".prettierrc.json", ".prettierrc.yaml", ".prettierrc.yml", ".prettierrc.json5",
	".prettierrc.js", ".prettierrc.cjs", ".prettierrc.mjs", ".prettierrc.toml",
	"prettier.config.js", "prettier.config.cjs", "prettier.config.mjs", "prettier.config.ts"}

func hasPrettierConfig(dir string) bool {
	for _, name := range prettierConfigs {
		if exists(filepath.Join(dir, name)) {
			return true
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return false
	}
	pkg, err := jsonx.ParseObject(string(data))
	return err == nil && pkg.Has("prettier")
}

// prettierBin returns the Prettier 3 (bin/prettier.cjs) or 2 (bin-prettier.js) executable installed in dir, or "".
func prettierBin(dir string) string {
	for _, rel := range []string{filepath.Join("bin", "prettier.cjs"), "bin-prettier.js"} {
		if candidate := filepath.Join(dir, "node_modules", "prettier", rel); exists(candidate) {
			return candidate
		}
	}
	return ""
}

// findPrettier goes up from the file's folder to the repo root (.git) or the disk root. It returns the
// executable and the folder where it is installed, or "" if there is none, or if there is no config on the path.
func findPrettier(file string) (bin, root string) {
	config := false
	for dir := filepath.Dir(file); ; {
		config = config || hasPrettierConfig(dir)
		if bin := prettierBin(dir); bin != "" {
			if !config {
				return "", ""
			}
			return bin, dir
		}
		if exists(filepath.Join(dir, ".git")) {
			return "", ""
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ""
		}
		dir = parent
	}
}

// isInstalledByUser: only the prettier left by `npm install` is run: inside a git repo and not versioned
// (`ls-files --error-unmatch` exits with 1). A versioned one came with the clone and is third-party code; without a git
// repo, or if git fails, it cannot be known and it is not run either.
func isInstalledByUser(file string) bool {
	status, _ := spawn(filepath.Dir(file), gitShowTimeout, nil, 0, "git", "ls-files", "--error-unmatch", filepath.Base(file))
	return status == 1
}

// prettierWasFormatted is false only if the file is in HEAD and that version was not formatted.
func prettierWasFormatted(node, bin, root, file string) bool {
	head, tracked := headVersion(file)
	if !tracked {
		return true
	}
	if head == nil {
		head = []byte{}
	}
	status, _ := spawn(root, prettierTimeout, head, 0, node, bin, "--check", "--stdin-filepath", file)
	return status == 0
}

func formatPrettier(_ []string, stdin io.Reader, _ io.Writer) int {
	absolute, ok := editedFile(stdin, prettierFile.MatchString)
	if !ok {
		return 0
	}
	bin, root := findPrettier(absolute)
	if bin == "" {
		return 0
	}
	node, err := exec.LookPath("node")
	if err != nil || !isInstalledByUser(bin) || !prettierWasFormatted(node, bin, root, absolute) {
		return 0
	}
	spawn(root, prettierTimeout, nil, 0, node, bin, "--write", absolute)
	return 0
}
