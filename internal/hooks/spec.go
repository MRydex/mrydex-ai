package hooks

import (
	"io"
	"path/filepath"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// PreToolUse hook (Write): the skill does not create test files unless the user asks (§08). Before creating
// `*.spec.ts` / `*.test.ts` in an Angular repo (there is an `angular.json` above the file) it asks the
// user for confirmation instead of blocking, so an explicit request for tests remains possible. In other repos it does
// nothing, nor in the folder of a NestJS API (`nest-cli.json`) inside an Angular workspace.

var specFile = jsre.Compile(`\.(spec|test)\.ts$`, "i")

// inAngularRepo goes up from the file's folder to the repo root (.git) or the disk root. In a monorepo with
// a NestJS API inside an Angular workspace the closest marker wins: in NestJS tests are part
// of the work.
func inAngularRepo(file string) bool {
	for dir := filepath.Dir(file); ; {
		if exists(filepath.Join(dir, "angular.json")) {
			return true
		}
		if exists(filepath.Join(dir, "nest-cli.json")) || exists(filepath.Join(dir, ".git")) {
			return false
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
}

func guardSpec(_ []string, stdin io.Reader, stdout io.Writer) int {
	event := readEvent(stdin)
	if event == nil {
		return 0
	}
	file := jsText(toolInput(event).Value("file_path"))
	if !specFile.MatchString(file) {
		return 0
	}
	cwd, ok := eventCwd(event)
	if !ok {
		return 0
	}
	absolute := resolve(cwd, file)
	// Editing a spec that already exists is not creating a new one (§08: existing ones are kept)
	if exists(absolute) || !inAngularRepo(absolute) {
		return 0
	}
	io.WriteString(stdout, jsonx.Compact(jsonx.Obj("hookSpecificOutput", jsonx.Obj(
		"hookEventName", "PreToolUse",
		"permissionDecision", "ask",
		"permissionDecisionReason", "guard-spec: the develop-front skill does not create test files (§08). "+
			"Approve only if you explicitly asked for tests.",
	))))
	return 0
}
