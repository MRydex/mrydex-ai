package installer

// Copy of the skills (global and in the repo), bridge files and the project's .gitignore.

import (
	"bytes"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	mrydexai "github.com/MRydex/mrydex-ai"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// assets are the skills, templates and mod that the binary carries. Paths use `/`.
var assets fs.FS = mrydexai.Files

// assetFiles are the files of an assets folder, relative to it and with `/`.
func assetFiles(root string) []string {
	var files []string
	check(fs.WalkDir(assets, root, func(file string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			files = append(files, strings.TrimPrefix(file, root+"/"))
		}
		return err
	}))
	return files
}

// copyAssets copies an assets folder to disk. skip, if not nil, skips the files it accepts.
func copyAssets(root, target string, skip func(rel string) bool) {
	for _, rel := range assetFiles(root) {
		if skip != nil && skip(rel) {
			continue
		}
		dest := filepath.Join(target, filepath.FromSlash(rel))
		check(os.MkdirAll(filepath.Dir(dest), 0o755))
		check(os.WriteFile(dest, must(fs.ReadFile(assets, root+"/"+rel)), 0o644))
	}
	check(os.MkdirAll(target, 0o755))
}

// Same files with the same content: reinstalling the same version rewrites nothing
func sameFolder(root, target string) bool {
	source := assetFiles(root)
	var installed []string
	err := filepath.WalkDir(target, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// A link to a folder counts as a file, and reading it fails: the folder is not the same
		if !entry.IsDir() {
			rel, err := filepath.Rel(target, file)
			if err != nil {
				return err
			}
			installed = append(installed, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil || len(source) != len(installed) {
		return false
	}
	sort.Strings(source)
	sort.Strings(installed)
	for i, rel := range source {
		if rel != installed[i] {
			return false
		}
		content, err := os.ReadFile(filepath.Join(target, filepath.FromSlash(rel)))
		if err != nil || !bytes.Equal(content, must(fs.ReadFile(assets, root+"/"+rel))) {
			return false
		}
	}
	return true
}

// A foreign repo may bring `CLAUDE.md`, `.gitignore` or `skills/` as a symlink to a file of the
// user: writing there would overwrite it outside the repo. Inside the repo no link is followed.
func isLinkedRepoPath(repoRoot, target string) bool {
	rel, err := filepath.Rel(repoRoot, target)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return false
	}
	current := repoRoot
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		current = filepath.Join(current, part)
		if _, err := os.Lstat(current); err != nil {
			return false // does not exist: it is created as a real file/folder
		}
		if isSymlink(current) {
			logWarn("%s is a symlink: skipped so nothing is written outside the repo.", current)
			return true
		}
	}
	return false
}

// Root of the git repo that contains `dir`, or "". The home never counts as a project.
func getRepoRoot(dir string) string {
	result := runIn(dir, "git", "rev-parse", "--show-toplevel") // uses the git on the user's PATH on purpose
	if !result.ok {
		return ""
	}
	root := absPath(filepath.FromSlash(jsTrim(result.stdout)))
	if root == absPath(homeDir()) {
		return ""
	}
	return root
}

// Own installation: SKILL.md with `name: <some team skill>` (or its previous name). Another skill
// (which also has SKILL.md) is not touched.
var ownSkillNames = func() []string {
	var names []string
	for _, key := range stackKeys {
		names = append(names, stacks[key].skill)
		if stacks[key].oldSkill != "" {
			names = append(names, stacks[key].oldSkill)
		}
	}
	return names
}()

var ownSkillName = jsre.Compile(`^name:\s*(`+strings.Join(ownSkillNames, "|")+`)\s*$`, "m")

func isOwnInstall(dir string) bool {
	content, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
	return err == nil && ownSkillName.MatchString(lineEnds(string(content)))
}

// lineEnds leaves `\n` as the only line ending, without changing the text length: so `^` and `$` of a rule with the
// `m` flag hold in the same places as in JavaScript, which also cuts at `\r`, U+2028 and U+2029. Only
// for rules that name neither `\r` nor `\n`.
func lineEnds(text string) string {
	return strings.ReplaceAll(jsre.LineNorm(text), "\r", "\n")
}

// The skills folder of the mrydex-ai repo: copying there would overwrite the source with what the binary brings. The go.mod
// of a checkout with core.autocrlf brings CRLF.
func isSourceRepo(skillsDir string) bool {
	content, err := os.ReadFile(filepath.Join(filepath.Dir(skillsDir), "go.mod"))
	return err == nil && filepath.Base(skillsDir) == "skills" && splitLines(string(content))[0] == "module github.com/MRydex/"+pkgName
}

// Copies a stack's skill to `<skillsDir>/<name>`. Returns false if the destination belongs to someone else.
func installSkill(st *stack, skillsDir, label string) bool {
	source := path.Join("skills", st.skill)
	destDir := filepath.Join(skillsDir, st.skill)
	// Destination = source folder (`-w` or `-t` inside this repo): replacing it would leave the repo with the binary's skill
	if isSourceRepo(skillsDir) {
		say("  %s%s is the skill's source folder: left untouched.%s", dim, destDir, reset)
		return true
	}
	isUpdate := exists(destDir)
	// Only a previous installation of the skill is deleted, never another folder
	if isUpdate && len(dirNames(destDir)) > 0 && !isOwnInstall(destDir) {
		sayErr("%s✖ %s is not empty and is not an installation of the skill: left untouched.%s", red, destDir, reset)
		return false
	}
	track(destDir)

	// The skill changed its name: the folder with the previous name would stay duplicated alongside
	if oldDir := filepath.Join(skillsDir, st.oldSkill); st.oldSkill != "" && isOwnInstall(oldDir) {
		if !opts.dryRun {
			check(os.RemoveAll(oldDir))
		}
		say("  %s%s the folder with the old name: %s%s", dim, pick(opts.dryRun, "[dry-run] Remove", "Removed"), oldDir, reset)
	}

	if sameFolder(source, destDir) {
		recordFolder(destDir)
		say("  %s%s unchanged: %s%s", dim, st.skill, label, reset)
		return true
	}
	if opts.dryRun {
		say("%s[dry-run] %s %s in %s%s", dim, pick(isUpdate, "Update", "Install"), st.skill, destDir, reset)
		return true
	}
	// Cleans the previous folder to avoid orphan files if a reference is renamed
	if isUpdate {
		kept, err := keepEditedFolder(destDir)
		if err != nil {
			logWarn("%s has your changes and they could not be copied (%s): not updated", destDir, errCode(err))
			carryFolder(destDir)
			return true
		}
		if kept != "" {
			logWarn("%s had your changes: a copy was left in %s", destDir, kept)
		}
		check(os.RemoveAll(destDir))
	}
	copyAssets(source, destDir, nil)
	recordFolder(destDir)
	logOk("%s v%s %s: %s %s%s%s", st.skill, pkgVersion, pick(isUpdate, "updated", "installed"), label, dim, destDir, reset)
	return true
}

var bridges = []struct{ file, desc string }{
	{"AGENTS.md", "Codex / Copilot / Universal"},
	{"CLAUDE.md", "Claude Code"},
	{".cursorrules", "Cursor / Windsurf"},
}

func containsAny(text string, parts []string) bool {
	for _, part := range parts {
		if strings.Contains(text, part) {
			return true
		}
	}
	return false
}

// Bridge files of the repo. With more than one stack in the same repo, they go one below the other.
func copyBridgeFiles(projectRoot string, keys []string) {
	say("\n%s%sBridge files in the project:%s %s%s%s", bold, cyan, reset, dim, projectRoot, reset)
	for _, bridge := range bridges {
		destFile := filepath.Join(projectRoot, bridge.file)
		if isLinkedRepoPath(projectRoot, destFile) {
			continue
		}
		before, had := "", exists(destFile)
		if had {
			before = string(must(os.ReadFile(destFile)))
		}
		// A file of the project's own (without the skill name) is not overwritten
		if had && !containsAny(before, ownSkillNames) {
			logWarn("%s already exists and is not the skill's: not replaced", bridge.file)
			continue
		}
		parts := make([]string, len(keys))
		for i, key := range keys {
			parts[i] = jsre.TrimRight(string(must(fs.ReadFile(assets, path.Join("templates", key, bridge.file)))))
		}
		content := strings.Join(parts, "\n\n---\n\n") + "\n"
		if !writeOwned(destFile, content) || (had && before == content) {
			continue
		}
		if opts.dryRun {
			say("%s[dry-run] Write %s (%s)%s", dim, bridge.file, bridge.desc, reset)
		} else {
			logOk("%s%s%s (%s%s%s)", bold, bridge.file, reset, dim, bridge.desc, reset)
		}
	}
}

// AI/agent files and folders that are never committed in projects (§13.9 of develop-back,
// §10.9 of develop-front)
var aiGitignoreEntries = func() []string {
	entries := []string{".claude/", ".agents/", ".cursor/", ".gemini/", ".codex/", ".windsurf/", ".clinerules/", ".opencode/", ".aider*"}
	for _, key := range stackKeys {
		entries = append(entries, "skills/"+stacks[key].skill+"/")
	}
	return append(entries,
		"CLAUDE.md", "CLAUDE.local.md", "AGENTS.md", "GEMINI.md", ".cursorrules", ".windsurfrules",
		".github/copilot-instructions.md", ".mcp.json", "graphify-out/",
		// Task documents (ODD, same as gentle-ai). Lessons and briefs by name: other .md files in `tasks/` belong
		// to the repo and are not hidden
		"odd/tasks/",
		"tasks/todo.md", // previous format (4.0.33 and earlier): a plan in progress is not committed by mistake
		"tasks/lessons.md",
		"tasks/brief-*.md",
	)
}()

var aiGitignoreHeader = "# IA / agentes (" + pkgName + ")"

var edgeSlash = regexp.MustCompile(`^/|/$`)

func ensureAiGitignore(projectRoot string, extraEntries ...string) {
	gitignorePath := filepath.Join(projectRoot, ".gitignore")
	if isLinkedRepoPath(projectRoot, gitignorePath) {
		return
	}
	hasGitignore := exists(gitignorePath)
	if !hasGitignore && !existsIn(projectRoot, ".git") {
		return
	}

	current := ""
	if hasGitignore {
		current = string(must(os.ReadFile(gitignorePath)))
	}
	existing := map[string]bool{}
	// An entry the repo negates (`!odd/tasks/`, `!/odd/tasks`) is not added: below the negation it would ignore it
	// again. It is compared without the leading or trailing slash.
	bare := func(entry string) string { return edgeSlash.ReplaceAllString(entry, "") }
	negated := map[string]bool{}
	for _, line := range splitLines(current) {
		line = jsTrim(line)
		existing[line] = true
		if strings.HasPrefix(line, "!") {
			negated[bare(line[1:])] = true
		}
	}
	// `odd/tasks/` that the repo already versions (teams with gentle-ai): ignoring it would hide the new documents
	versioned := func(entry string) bool {
		return entry == "odd/tasks/" && jsTrim(runIn(projectRoot, "git", "ls-files", "--", entry).stdout) != ""
	}
	missing := filter(append(append([]string{}, aiGitignoreEntries...), extraEntries...), func(entry string) bool {
		return !existing[entry] && !negated[bare(entry)] && !versioned(entry)
	})
	if len(missing) == 0 {
		return
	}

	if opts.dryRun {
		say("%s[dry-run] Add to .gitignore: %s%s", dim, strings.Join(missing, ", "), reset)
		return
	}

	lines, gap := missing, ""
	// New block: separated by a blank line. Existing block: continued below.
	if !existing[aiGitignoreHeader] {
		lines, gap = append([]string{aiGitignoreHeader}, missing...), "\n"
	}
	prefix := ""
	if current != "" {
		prefix = pick(strings.HasSuffix(current, "\n"), gap, "\n"+gap)
	}
	writeTextSafe(gitignorePath, current+prefix+strings.Join(lines, "\n")+"\n")
	say("\n  %s✔%s .gitignore: %d AI entries added", green, reset, len(missing))
	say("  %sIf any was already committed, remove it from the index with: git rm --cached <file>%s", dim, reset)
}

// Skill + bridges at the repo root, only for the stacks the repo uses.
func installWorkspace(repoRoot string, keys []string) {
	keys = stacksForRepo(repoRoot, keys)
	if len(keys) == 0 {
		// Repo of a stack that is not installed (a game that was previously taken for backend): it is not left without a skill silently
		missing := stacksForRepo(repoRoot, stackKeys)
		say("  %s%s: %s repo, not installed. Add it: install --stack %s%s", dim, repoRoot, strings.Join(labelsOf(missing), " + "), strings.Join(missing, ","), reset)
		return
	}
	for _, key := range keys {
		for _, target := range []skillDir{
			{filepath.Join(repoRoot, ".agents", "skills"), "repo (.agents/skills)"},
			{filepath.Join(repoRoot, "skills"), "repo (skills/)"},
		} {
			if !isLinkedRepoPath(repoRoot, filepath.Join(target.dir, stacks[key].skill)) {
				installSkill(stacks[key], target.dir, target.label)
			}
		}
	}
	copyBridgeFiles(repoRoot, keys)
}
