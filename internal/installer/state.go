package installer

// State, snapshots and safe writes.
//
// ~/.mrydex-ai/state.json records what was installed (stacks, agents, repos, own files and which settings.json
// keys the installer added). `sync` and `uninstall` work on that state.
//
// Snapshots: before changing or deleting a file that also belongs to the user (settings.json, CLAUDE.md,
// AGENTS.md, .gitignore...) it is copied as it was to ~/.mrydex-ai/backups/<id>/. The folder is created only
// with the first change, so a run that changes nothing leaves no snapshot. `restore` gives them back.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
)

// MRYDEX_AI_HOME: another state folder (tests)
func stateDir() string {
	if dir := os.Getenv("MRYDEX_AI_HOME"); dir != "" {
		return dir
	}
	return filepath.Join(homeDir(), ".mrydex-ai")
}
func statePath() string  { return filepath.Join(stateDir(), "state.json") }
func backupsDir() string { return filepath.Join(stateDir(), "backups") }

const snapshotsKeep = 10

// agentSet are the chosen agents: all, or a list of keys (claude, codex, antigravity).
type agentSet struct {
	all  bool
	list []string
}

func (a agentSet) has(agent string) bool { return a.all || contains(a.list, agent) }

func (a agentSet) json() any {
	if a.all {
		return "all"
	}
	return jsonx.List(a.list)
}

// installState is what state.json stores.
type installState struct {
	stacks []string
	agents agentSet
	repos  []string
	files  []string
	hashes map[string]string
	// Keys of ~/.claude/settings.json that the installer added (settings_state.go reads and writes them)
	settings  *jsonx.Object
	memory    bool
	memoryOff bool
	version   string
	// The file as it was, with the keys this version does not know
	raw *jsonx.Object
}

// readState returns nil if there is no registered installation.
func readState() *installState {
	content, err := os.ReadFile(statePath())
	if err != nil {
		return nil
	}
	parsed, err := jsonx.Parse(string(content))
	if err != nil {
		return nil
	}
	raw := jsonx.Obj("stacks", []any{}, "agents", []any{}, "repos", []any{}, "files", []any{},
		"hashes", jsonx.NewObject(), "settings", jsonx.NewObject(), "memory", false, "memoryOff", false)
	if object, ok := parsed.(*jsonx.Object); ok {
		for _, key := range object.Keys() {
			raw.Set(key, object.Value(key))
		}
	}
	state := &installState{
		stacks:    raw.Strings("stacks"),
		repos:     raw.Strings("repos"),
		files:     raw.Strings("files"),
		hashes:    map[string]string{},
		settings:  raw.Object("settings"),
		memory:    truthy(raw.Value("memory")),
		memoryOff: truthy(raw.Value("memoryOff")),
		version:   raw.String("version"),
		raw:       raw,
	}
	if raw.String("agents") == "all" {
		state.agents.all = true
	} else {
		state.agents.list = raw.Strings("agents")
	}
	if hashes := raw.Object("hashes"); hashes != nil {
		for _, key := range hashes.Keys() {
			state.hashes[key] = hashes.String(key)
		}
	}
	if state.settings == nil {
		state.settings = jsonx.NewObject()
	}
	return state
}

// truthy says whether a JSON value counts as true in JavaScript: the state may have been edited by a person.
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
	}
	return true
}

// writeState saves the state of a completed run.
func writeState(state installState) {
	hashes := jsonx.NewObject()
	for _, key := range sortedKeys(state.hashes) {
		hashes.Set(key, state.hashes[key])
	}
	writeStateObject(jsonx.Obj("stacks", jsonx.List(state.stacks), "agents", state.agents.json(), "repos", jsonx.List(state.repos),
		"files", jsonx.List(state.files), "hashes", hashes, "settings", state.settings,
		"memory", state.memory, "memoryOff", state.memoryOff, "version", pkgVersion))
}

func writeStateObject(state *jsonx.Object) {
	if opts.dryRun {
		return
	}
	content := []byte(jsonx.Pretty(state) + "\n")
	check(os.MkdirAll(stateDir(), 0o755))
	// Without a date: two identical runs leave the same file
	if current, err := os.ReadFile(statePath()); err == nil && bytes.Equal(current, content) {
		return
	}
	check(os.WriteFile(statePath(), content, 0o644))
}

// Stamps of the daily new-version check that a version up to 4.0.37 left (`update-check`, `update-check-<agent>`)
func removeUpdateStamps() {
	if opts.dryRun {
		return
	}
	for _, name := range dirNames(stateDir()) {
		if strings.HasPrefix(name, "update-check") {
			check(removeIfExists(filepath.Join(stateDir(), name)))
		}
	}
}

func removeState() {
	if opts.dryRun {
		return
	}
	check(removeIfExists(statePath()))
	removeUpdateStamps()
}

// removeIfExists deletes a file; it not existing is not an error.
func removeIfExists(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// --- Run snapshot ---

type snapshotEntry struct {
	path    string
	existed bool
	file    string // name of the copy inside the snapshot; "" if the file did not exist
}

type snapshotInfo struct {
	id      string
	version string
	entries []snapshotEntry
}

// Snapshot in progress: folder ("" until the first change) and its entries
var snapshot struct {
	dir     string
	entries []snapshotEntry
}

// Files that third-party tools rewrite: content at the start (nil = did not exist)
var (
	watched      = map[string][]byte{}
	watchedOrder []string
)

func manifestJSON(entries []snapshotEntry) string {
	list := make([]any, len(entries))
	for i, entry := range entries {
		var file any
		if entry.existed {
			file = entry.file
		}
		list[i] = jsonx.Obj("path", entry.path, "existed", entry.existed, "file", file)
	}
	return jsonx.Pretty(jsonx.Obj("version", pkgVersion, "entries", list)) + "\n"
}

// addSnapshotEntry stores in the snapshot how the file was (content nil = did not exist).
func addSnapshotEntry(filePath string, content []byte) {
	if snapshot.dir == "" {
		// Local time to the second: sorts by name
		id := time.Now().Format("20060102-150405")
		dir := filepath.Join(backupsDir(), id)
		for n := 2; exists(dir); n++ {
			dir = filepath.Join(backupsDir(), fmt.Sprintf("%s-%d", id, n))
		}
		// The copies may hold tokens (settings.json, mcp.json): for the user only
		check(os.MkdirAll(dir, 0o700))
		snapshot.dir = dir
	}
	for _, entry := range snapshot.entries {
		if entry.path == filePath {
			return
		}
	}
	entry := snapshotEntry{path: filePath, existed: content != nil}
	if entry.existed {
		entry.file = fmt.Sprintf("%d-%s", len(snapshot.entries), filepath.Base(filePath))
		check(os.WriteFile(filepath.Join(snapshot.dir, entry.file), content, 0o600))
	}
	snapshot.entries = append(snapshot.entries, entry)
	check(os.WriteFile(filepath.Join(snapshot.dir, "manifest.json"), []byte(manifestJSON(snapshot.entries)), 0o644))
}

// readIfExists returns the content, or nil if the file does not exist. An empty file is not nil.
func readIfExists(filePath string) []byte {
	if !exists(filePath) {
		return nil
	}
	content := must(os.ReadFile(filePath))
	if content == nil {
		content = []byte{}
	}
	return content
}

// Copies the file to the snapshot before changing it. Once per file and per run.
func backup(filePath string) {
	if before, ok := watched[filePath]; ok {
		addSnapshotEntry(filePath, before)
		return
	}
	addSnapshotEntry(filePath, readIfExists(filePath))
}

// `graphify install`, caveman and the Claude Code CLI rewrite these files on their own: how they were
// at the start is saved and, at the end, the ones that changed go to the snapshot.
func watch(filePaths []string) {
	if opts.dryRun {
		return
	}
	for _, filePath := range filePaths {
		if _, ok := watched[filePath]; !ok {
			watched[filePath] = readIfExists(filePath)
			watchedOrder = append(watchedOrder, filePath)
		}
	}
}

// finishSnapshot closes the run's snapshot and returns its id, or "" if no file changed.
func finishSnapshot() string {
	for _, filePath := range watchedOrder {
		before, after := watched[filePath], readIfExists(filePath)
		if (before == nil) != (after == nil) || !bytes.Equal(before, after) {
			addSnapshotEntry(filePath, before)
		}
	}
	watched, watchedOrder = map[string][]byte{}, nil
	done := snapshot.dir
	snapshot.dir, snapshot.entries = "", nil
	if done == "" {
		return ""
	}
	// The oldest always stays: it has the files as they were before the first installation
	if all := listSnapshots(); len(all) > snapshotsKeep+1 {
		for _, old := range all[snapshotsKeep : len(all)-1] {
			check(os.RemoveAll(filepath.Join(backupsDir(), old.id)))
		}
	}
	return filepath.Base(done)
}

// Newest first
func listSnapshots() []snapshotInfo {
	ids := dirNames(backupsDir())
	sort.Sort(sort.Reverse(sort.StringSlice(ids)))
	var list []snapshotInfo
	for _, id := range ids {
		content, err := os.ReadFile(filepath.Join(backupsDir(), id, "manifest.json"))
		if err != nil {
			continue // half-written folder
		}
		manifest, err := jsonx.ParseObject(string(content))
		if err != nil {
			continue
		}
		info := snapshotInfo{id: id, version: manifest.String("version")}
		entries, _ := manifest.Array("entries")
		for _, item := range entries {
			if entry, ok := item.(*jsonx.Object); ok {
				info.entries = append(info.entries, snapshotEntry{path: entry.String("path"), existed: entry.Bool("existed"), file: entry.String("file")})
			}
		}
		list = append(list, info)
	}
	return list
}

// Gives a snapshot's files back. It goes through writeFileSafe / removeFile, so the current state is left
// in a new snapshot and the restore can be undone. Returns how many files it changed, or -1 if it does not exist.
func restoreSnapshot(id string) int {
	for _, found := range listSnapshots() {
		if found.id != id {
			continue
		}
		changed := 0
		for _, entry := range found.entries {
			did := false
			if entry.existed {
				// The name comes from the manifest: never a path out of the snapshot
				did = writeFileSafe(entry.path, must(os.ReadFile(filepath.Join(backupsDir(), id, filepath.Base(entry.file)))))
			} else {
				did = removeFile(entry.path)
			}
			if did {
				changed++
			}
		}
		return changed
	}
	return -1
}

// --- Writes ---

// resolveLink follows a symlink to the real file.
func resolveLink(path string) string {
	for range 40 {
		if !isSymlink(path) {
			return path
		}
		target, err := os.Readlink(path)
		if err != nil {
			return path
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(filepath.Dir(path), target)
		}
		path = target
	}
	return path
}

// Writes a file that also belongs to the user without the risk of leaving it half-written: the previous version goes to the
// snapshot and it is replaced with rename (atomic), so a cut leaves the old file or the new one. Only
// exception: a destination held by another process (see renameOver), where the snapshot recovers it.
// A symlink (dotfiles) is followed to the real file: the rename does not replace it with a copy.
// Returns true if anything changed.
func writeFileSafe(linkPath string, content []byte) bool {
	filePath := linkPath
	if exists(linkPath) {
		filePath = resolveLink(linkPath)
	}
	if exists(filePath) && bytes.Equal(must(os.ReadFile(filePath)), content) {
		return false
	}
	if opts.dryRun {
		return true
	}
	backup(filePath)
	check(os.MkdirAll(filepath.Dir(filePath), 0o755))
	mode := os.FileMode(0o644)
	if info, err := os.Stat(filePath); err == nil {
		mode = info.Mode().Perm() // a settings.json the person left at 600 stays at 600
	}
	tmpPath := fmt.Sprintf("%s.%d.tmp", filePath, os.Getpid())
	check(os.WriteFile(tmpPath, content, mode))
	renameOver(tmpPath, filePath, content, mode)
	return true
}

func writeTextSafe(filePath, content string) bool { return writeFileSafe(filePath, []byte(content)) }

// On Windows the rename fails with access denied while another process has the destination open (an editor
// watching the folder, the antivirus). It usually lasts milliseconds: it is retried, and if it is still held it is written
// over the file, which is already in the snapshot.
// renameFile is os.Rename; the tests change it to simulate a held destination.
var renameFile = os.Rename

func renameOver(tmpPath, filePath string, content []byte, mode os.FileMode) {
	for attempt := 0; ; attempt++ {
		err := renameFile(tmpPath, filePath)
		if err == nil {
			return
		}
		if !errors.Is(err, fs.ErrPermission) && !isBusy(err) {
			os.Remove(tmpPath)
			check(err)
		}
		if attempt == 5 {
			break
		}
		time.Sleep(time.Duration(50*(attempt+1)) * time.Millisecond)
	}
	os.Remove(tmpPath)
	check(os.WriteFile(filePath, content, mode))
}

// Deletes a file leaving it first in the snapshot
func removeFile(filePath string) bool {
	if !exists(filePath) {
		return false
	}
	if opts.dryRun {
		return true
	}
	backup(filePath)
	check(removeIfExists(filePath))
	return true
}

// After removing an own file: deletes its folder if left empty (`agents`, `hooks`...). Not an agent's root.
func removeEmptyParent(filePath string) {
	dir := filepath.Dir(filePath)
	if opts.dryRun || isAgentRoot(dir) || absPath(dir) == absPath(homeDir()) {
		return
	}
	// A link (dotfiles: `~/.claude/agents` pointing elsewhere) belongs to the person: on Windows deleting it would remove the link
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() || isSymlink(dir) {
		return
	}
	if len(dirNames(dir)) == 0 {
		os.Remove(dir) // with something inside (or already deleted) it stays as is
	}
}

// --- Own files (manifest) ---

// Files and folders this run wrote. What was in the previous state and is no longer written
// (a renamed subagent, an uninstalled stack) is deleted at the end.
var written = map[string]bool{}

func track(target string) { written[absPath(target)] = true }

func trackedFiles() []string { return sortedKeys(written) }

// sortedKeys sorts by UTF-16 code unit, the order of JavaScript's `sort()`: it is the order of the state and of
// the hashes that previous versions left, the same on any machine.
func sortedKeys[V any](set map[string]V) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sortCodeUnits(keys)
	return keys
}

func sortCodeUnits(list []string) {
	sort.Slice(list, func(i, j int) bool { return lessCodeUnits(list[i], list[j]) })
}

func lessCodeUnits(a, b string) bool {
	// In UTF-8 the byte order is the code point order; it only differs from UTF-16 with 4-byte characters
	if !hasAstral(a) && !hasAstral(b) {
		return a < b
	}
	x, y := utf16.Encode([]rune(a)), utf16.Encode([]rune(b))
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}
	return len(x) < len(y)
}

func hasAstral(text string) bool {
	for i := 0; i < len(text); i++ {
		if text[i] >= 0xf0 {
			return true
		}
	}
	return false
}

// Ledger: SHA-256 of each own file as the installer left it. If the file on disk no longer
// matches its hash, you edited it: it is neither overwritten nor deleted, and a notice is given.
var (
	ledger    = map[string]string{} // hashes of the previous run
	hashes    = map[string]string{} // hashes of this one
	preserved []string
)

func hashOf(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func useLedger(prev *installState) {
	ledger = map[string]string{}
	if prev != nil {
		ledger = prev.hashes
	}
}

func isUserEdited(filePath string) bool {
	known := ledger[absPath(filePath)]
	return known != "" && exists(filePath) && hashOf(must(os.ReadFile(filePath))) != known
}

// Own folders (each skill's): the ledger keeps a hash of all its content. They are replaced whole, so
// one with the person's changes is copied first to `~/.mrydex-ai/editadas/`.
// folderFiles: files and links of a folder, with `/` on any system. A link is not followed (it may be broken).
func folderFiles(dir, base string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, entry := range entries {
		switch {
		case isSymlink(filepath.Join(dir, entry.Name())):
			files = append(files, base+entry.Name())
		case entry.IsDir():
			inner, err := folderFiles(filepath.Join(dir, entry.Name()), base+entry.Name()+"/")
			if err != nil {
				return nil, err
			}
			files = append(files, inner...)
		case entry.Type().IsRegular():
			files = append(files, base+entry.Name())
		}
	}
	return files, nil
}

func folderHash(dir string) (string, error) {
	names, err := folderFiles(dir, "")
	if err != nil {
		return "", err
	}
	sortCodeUnits(names)
	hash := sha256.New()
	for _, name := range names {
		file := filepath.Join(dir, filepath.FromSlash(name))
		hash.Write([]byte(name + "\x00"))
		// For a link what counts is where it points, not the content
		if isSymlink(file) {
			target, err := os.Readlink(file)
			if err != nil {
				return "", err
			}
			hash.Write([]byte("-> " + target))
			continue
		}
		content, err := os.ReadFile(file)
		if err != nil {
			return "", err
		}
		hash.Write(content)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func recordFolder(dir string) { hashes[absPath(dir)] = must(folderHash(dir)) }

// The folder was left as it was (could not be copied): its previous hash stays, so the next run sees the changes
func carryFolder(dir string) {
	key := absPath(dir)
	if known := ledger[key]; known != "" {
		hashes[key] = known
	}
}

// If the folder changed since the installer left it, copies it and returns where; if not, "". With an error it could not
// be copied: the caller leaves the folder as is.
func keepEditedFolder(dir string) (string, error) {
	known := ledger[absPath(dir)]
	if known == "" || !exists(dir) {
		return "", nil
	}
	current, err := folderHash(dir)
	if err != nil {
		return "", err
	}
	if current == known {
		return "", nil
	}
	parent := filepath.Join(stateDir(), "editadas")
	prefix := filepath.Base(dir) + "-"
	if opts.dryRun {
		return filepath.Join(parent, prefix+"…"), nil
	}
	// MkdirTemp: the same skill edited in two agents does not land in the same copy
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return "", err
	}
	copyDir, err := os.MkdirTemp(parent, prefix)
	if err != nil {
		return "", err
	}
	if err := copyTree(dir, copyDir, nil); err != nil {
		os.RemoveAll(copyDir) // a half-made copy is useless and would pile up
		return "", err
	}
	return copyDir, nil
}

// copyTree copies a folder from disk. A link is copied as a link. skip, if not nil, skips what it accepts.
func copyTree(source, dest string, skip func(path string, entry fs.DirEntry) bool) error {
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, rel)
		if rel != "." && skip != nil && skip(path, entry) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		switch {
		case rel != "." && isSymlink(path):
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			if err := os.Symlink(link, target); err != nil {
				return err
			}
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		case entry.IsDir():
			return os.MkdirAll(target, 0o755)
		case entry.Type().IsRegular():
			info, err := entry.Info()
			if err != nil {
				return err
			}
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			return os.WriteFile(target, content, info.Mode().Perm())
		}
		return nil
	})
}

// Writes an own file. Returns false if the user-edited version was kept.
func writeOwned(filePath, content string) bool {
	key := absPath(filePath)
	track(key)
	next := hashOf([]byte(content))
	if isUserEdited(key) && hashOf(must(os.ReadFile(key))) != next {
		hashes[key] = ledger[key]
		preserved = append(preserved, key)
		return false
	}
	writeTextSafe(key, content)
	hashes[key] = next
	return true
}
