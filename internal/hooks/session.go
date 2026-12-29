package hooks

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// SessionStart hook, a single one for all the skills. Loads the project's `tasks/lessons.md` (§13.8 of
// develop-back, §11.8 of develop-front) as context, so the lessons apply without depending on the
// agent reading it, and prunes graphify's daily snapshots (§14.5).

// lessonsMaxChars is the cap on lessons.md, in UTF-16 units (the length of a JavaScript string).
const lessonsMaxChars = 12000

// graphify copies the whole graph.json to graphify-out/YYYY-MM-DD every day and never deletes it (measured: 442 MB in
// 27 folders in a repo of 12,600 nodes). Only folders with those files and nothing else are deleted.
const snapshotsKeep = 2

var snapshotFiles = []string{"graph.json", "GRAPH_REPORT.md", "manifest.json", "cost.json", ".graphify_labels.json",
	".graphify_analysis.json", ".graphify_semantic_marker"}

var snapshotName = jsre.Compile(`^\d{4}-\d{2}-\d{2}$`, "")

// sessionCwd: Claude Code sends the event on stdin (it includes `cwd`); without stdin, the current directory.
func sessionCwd(stdin io.Reader) (string, bool) {
	current := func() (string, bool) {
		dir, err := os.Getwd()
		return dir, err == nil
	}
	if file, ok := stdin.(*os.File); ok {
		if info, err := file.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
			return current()
		}
	}
	data, err := io.ReadAll(stdin)
	if err != nil {
		return current()
	}
	event, err := jsonx.ParseObject(string(data))
	if err != nil || !truthy(event.Value("cwd")) {
		return current()
	}
	cwd, ok := event.Value("cwd").(string)
	return cwd, ok
}

// isTrackedByGit: a versioned tasks/lessons.md came with the repo (the installer puts it in .gitignore): it may
// carry third-party instructions, so it is not loaded on its own.
func isTrackedByGit(cwd, file string) bool {
	status, _ := spawn(cwd, 0, nil, 0, "git", "ls-files", "--error-unmatch", file)
	return status == 0
}

// isLink: a link may point to a file that git does not see as versioned at that path. Readlink answers
// for a symbolic link and, on Windows, also for a folder junction.
func isLink(file string) bool {
	_, err := os.Readlink(file)
	return err == nil
}

// cutUnits cuts the text at max UTF-16 units without splitting a character, and says whether it cut.
func cutUnits(content string, max int) (string, bool) {
	units := 0
	for i, r := range content {
		width := 1
		if r > 0xffff {
			width = 2
		}
		if units+width > max {
			return content[:i], true
		}
		units += width
	}
	return content, false
}

func lessonsContext(cwd string) string {
	if isLink(filepath.Join(cwd, "tasks")) || isLink(filepath.Join(cwd, "tasks", "lessons.md")) || isTrackedByGit(cwd, "tasks/lessons.md") {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(cwd, "tasks", "lessons.md"))
	if err != nil {
		return ""
	}
	lessons := jsre.TrimSpace(strings.ToValidUTF8(string(data), "\ufffd"))
	if lessons == "" {
		return ""
	}
	if head, cut := cutUnits(lessons, lessonsMaxChars); cut {
		lessons = head + "\n\n[trimmed: read the rest in tasks/lessons.md]"
	}
	return "Lessons from this project (tasks/lessons.md). Apply them in this session; " +
		"if one did not help, reword it right there:\n\n" + lessons
}

// pruneGraphifySnapshots returns how many snapshots it deleted. The newest snapshotsKeep stay (the name is
// the date).
func pruneGraphifySnapshots(cwd string) int {
	out := filepath.Join(cwd, "graphify-out")
	entries, err := os.ReadDir(out)
	if err != nil {
		return 0
	}
	var dated []string
	for _, entry := range entries {
		if snapshotName.MatchString(entry.Name()) {
			dated = append(dated, entry.Name())
		}
	}
	slices.Sort(dated)
	removed := 0
	for i := 0; i < len(dated)-snapshotsKeep; i++ {
		dir := filepath.Join(out, dated[i])
		files, err := os.ReadDir(dir)
		if err != nil || slices.ContainsFunc(files, func(file os.DirEntry) bool { return !slices.Contains(snapshotFiles, file.Name()) }) {
			continue
		}
		// If another process has it open, it is retried in the next session
		if os.RemoveAll(dir) == nil {
			removed++
		}
	}
	return removed
}

func sessionStart(_ []string, stdin io.Reader, stdout io.Writer) int {
	cwd, ok := sessionCwd(stdin)
	if !ok {
		return 0
	}
	output := jsonx.NewObject()
	if context := lessonsContext(cwd); context != "" {
		output.Set("hookSpecificOutput", jsonx.Obj("hookEventName", "SessionStart", "additionalContext", context))
	}
	if pruned := pruneGraphifySnapshots(cwd); pruned > 0 {
		output.Set("systemMessage", fmt.Sprintf("graphify: %d old daily snapshots deleted from graphify-out/ (%d left)", pruned, snapshotsKeep))
	}
	if output.Len() > 0 {
		io.WriteString(stdout, jsonx.Compact(output))
	}
	return 0
}
