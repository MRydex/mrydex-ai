package installer

// Estado, snapshots y escrituras seguras.
//
// ~/.mrydex-ai/state.json guarda qué se instaló (stacks, agentes, repos, archivos propios y qué claves de
// settings.json agregó el instalador). `sync` y `uninstall` trabajan sobre ese estado.
//
// Snapshots: antes de cambiar o borrar un archivo que también es del usuario (settings.json, CLAUDE.md,
// AGENTS.md, .gitignore...) se copia como estaba a ~/.mrydex-ai/backups/<id>/. La carpeta se crea recién
// con el primer cambio, así una corrida que no cambia nada no deja snapshot. `restore` los devuelve.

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

// MRYDEX_AI_HOME: otra carpeta de estado (pruebas)
func stateDir() string {
	if dir := os.Getenv("MRYDEX_AI_HOME"); dir != "" {
		return dir
	}
	return filepath.Join(homeDir(), ".mrydex-ai")
}
func statePath() string  { return filepath.Join(stateDir(), "state.json") }
func backupsDir() string { return filepath.Join(stateDir(), "backups") }

const snapshotsKeep = 10

// agentSet son los agentes elegidos: todos, o una lista de claves (claude, codex, antigravity).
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

// installState es lo que guarda state.json.
type installState struct {
	stacks []string
	agents agentSet
	repos  []string
	files  []string
	hashes map[string]string
	// Claves de ~/.claude/settings.json que agregó el instalador (settings_state.go las lee y las escribe)
	settings  *jsonx.Object
	memory    bool
	memoryOff bool
	version   string
	// El archivo tal como estaba, con las claves que esta versión no conoce
	raw *jsonx.Object
}

// readState devuelve nil si no hay instalación registrada.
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

// truthy dice si un valor JSON cuenta como verdadero en JavaScript: el estado lo pudo editar una persona.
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

// writeState guarda el estado de una corrida completa.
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
	// Sin fecha: dos corridas iguales dejan el mismo archivo
	if current, err := os.ReadFile(statePath()); err == nil && bytes.Equal(current, content) {
		return
	}
	check(os.WriteFile(statePath(), content, 0o644))
}

// Sellos de la consulta diaria de versión nueva que dejó una versión hasta la 4.0.37 (`update-check`, `update-check-<agente>`)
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

// removeIfExists borra un archivo; que no exista no es un error.
func removeIfExists(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// --- Snapshot de la corrida ---

type snapshotEntry struct {
	path    string
	existed bool
	file    string // nombre de la copia dentro del snapshot; "" si el archivo no existía
}

type snapshotInfo struct {
	id      string
	version string
	entries []snapshotEntry
}

// Snapshot en curso: carpeta ("" hasta el primer cambio) y sus entradas
var snapshot struct {
	dir     string
	entries []snapshotEntry
}

// Archivos que reescriben herramientas de terceros: contenido al empezar (nil = no existía)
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

// addSnapshotEntry guarda en el snapshot cómo estaba el archivo (content nil = no existía).
func addSnapshotEntry(filePath string, content []byte) {
	if snapshot.dir == "" {
		// Hora local hasta el segundo: ordena por nombre
		id := time.Now().Format("20060102-150405")
		dir := filepath.Join(backupsDir(), id)
		for n := 2; exists(dir); n++ {
			dir = filepath.Join(backupsDir(), fmt.Sprintf("%s-%d", id, n))
		}
		// Las copias pueden tener tokens (settings.json, mcp.json): solo para el usuario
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

// readIfExists devuelve el contenido, o nil si el archivo no existe. Un archivo vacío no es nil.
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

// Copia el archivo al snapshot antes de cambiarlo. Una vez por archivo y por corrida.
func backup(filePath string) {
	if before, ok := watched[filePath]; ok {
		addSnapshotEntry(filePath, before)
		return
	}
	addSnapshotEntry(filePath, readIfExists(filePath))
}

// `graphify install`, caveman y el CLI de Claude Code reescriben estos archivos por su cuenta: se guarda
// cómo estaban al empezar y, al terminar, van al snapshot los que cambiaron.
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

// finishSnapshot cierra el snapshot de la corrida y devuelve su id, o "" si no cambió ningún archivo.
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
	// La más vieja queda siempre: tiene los archivos como estaban antes de la primera instalación
	if all := listSnapshots(); len(all) > snapshotsKeep+1 {
		for _, old := range all[snapshotsKeep : len(all)-1] {
			check(os.RemoveAll(filepath.Join(backupsDir(), old.id)))
		}
	}
	return filepath.Base(done)
}

// Más nuevo primero
func listSnapshots() []snapshotInfo {
	ids := dirNames(backupsDir())
	sort.Sort(sort.Reverse(sort.StringSlice(ids)))
	var list []snapshotInfo
	for _, id := range ids {
		content, err := os.ReadFile(filepath.Join(backupsDir(), id, "manifest.json"))
		if err != nil {
			continue // carpeta a medio escribir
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

// Devuelve los archivos de un snapshot. Pasa por writeFileSafe / removeFile, así el estado actual queda
// en un snapshot nuevo y el restore se puede deshacer. Devuelve cuántos archivos cambió, o -1 si no existe.
func restoreSnapshot(id string) int {
	for _, found := range listSnapshots() {
		if found.id != id {
			continue
		}
		changed := 0
		for _, entry := range found.entries {
			did := false
			if entry.existed {
				// El nombre sale del manifest: nunca una ruta hacia afuera del snapshot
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

// --- Escrituras ---

// resolveLink sigue un symlink hasta el archivo real.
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

// Escribe un archivo que también es del usuario sin riesgo de dejarlo a medias: la versión previa va al
// snapshot y se reemplaza con rename (atómico), así un corte deja el archivo viejo o el nuevo. Única
// excepción: el destino tomado por otro proceso (ver renameOver), donde lo recupera el snapshot.
// Un symlink (dotfiles) se sigue hasta el archivo real: el rename no lo reemplaza por una copia.
// Devuelve true si cambió algo.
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
		mode = info.Mode().Perm() // un settings.json que la persona dejó en 600 sigue en 600
	}
	tmpPath := fmt.Sprintf("%s.%d.tmp", filePath, os.Getpid())
	check(os.WriteFile(tmpPath, content, mode))
	renameOver(tmpPath, filePath, content, mode)
	return true
}

func writeTextSafe(filePath, content string) bool { return writeFileSafe(filePath, []byte(content)) }

// En Windows el rename falla con acceso denegado mientras otro proceso tiene abierto el destino (un editor
// que mira la carpeta, el antivirus). Suele durar milisegundos: se reintenta, y si sigue tomado se escribe
// sobre el archivo, que ya está en el snapshot.
// renameFile es os.Rename; las pruebas lo cambian para simular un destino tomado.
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

// Borra un archivo dejándolo antes en el snapshot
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

// Tras quitar un archivo propio: borra su carpeta si quedó vacía (`agents`, `hooks`...). No la raíz de un agente.
func removeEmptyParent(filePath string) {
	dir := filepath.Dir(filePath)
	if opts.dryRun || isAgentRoot(dir) || absPath(dir) == absPath(homeDir()) {
		return
	}
	// Un enlace (dotfiles: `~/.claude/agents` apuntando a otro lado) es de la persona: en Windows borrarlo quitaría el enlace
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() || isSymlink(dir) {
		return
	}
	if len(dirNames(dir)) == 0 {
		os.Remove(dir) // con algo adentro (o ya borrada) queda como está
	}
}

// --- Archivos propios (manifest) ---

// Archivos y carpetas que escribió esta corrida. Lo que estaba en el estado anterior y ya no se escribe
// (un subagente que cambió de nombre, un stack desinstalado) se borra al terminar.
var written = map[string]bool{}

func track(target string) { written[absPath(target)] = true }

func trackedFiles() []string { return sortedKeys(written) }

// sortedKeys ordena por unidad de código UTF-16, el orden de `sort()` de JavaScript: es el del estado y el de
// los hashes que dejaron las versiones anteriores, igual en cualquier máquina.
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
	// En UTF-8 el orden por bytes es el de los code points; solo difiere del de UTF-16 con caracteres de 4 bytes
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

// Ledger: SHA-256 de cada archivo propio tal como lo dejó el instalador. Si el archivo en disco ya no
// coincide con su hash, lo editaste vos: no se pisa ni se borra, se avisa.
var (
	ledger    = map[string]string{} // hashes de la corrida anterior
	hashes    = map[string]string{} // hashes de esta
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

// Carpetas propias (la de cada skill): el ledger guarda un hash de todo su contenido. Se reemplazan enteras, así
// que una con cambios de la persona se copia antes a `~/.mrydex-ai/editadas/`.
// folderFiles: archivos y enlaces de una carpeta, con `/` en cualquier sistema. Un enlace no se sigue (puede estar roto).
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
		// De un enlace cuenta a dónde apunta, no el contenido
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

// La carpeta quedó como estaba (no se pudo copiar): su hash anterior sigue, así la próxima corrida ve los cambios
func carryFolder(dir string) {
	key := absPath(dir)
	if known := ledger[key]; known != "" {
		hashes[key] = known
	}
}

// Si la carpeta cambió desde que la dejó el instalador, la copia y devuelve dónde; si no, "". Con error no se
// pudo copiar: quien llama deja la carpeta como está.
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
	// MkdirTemp: la misma skill editada en dos agentes no cae en la misma copia
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return "", err
	}
	copyDir, err := os.MkdirTemp(parent, prefix)
	if err != nil {
		return "", err
	}
	if err := copyTree(dir, copyDir, nil); err != nil {
		os.RemoveAll(copyDir) // una copia a medias no sirve y se acumularía
		return "", err
	}
	return copyDir, nil
}

// copyTree copia una carpeta del disco. Un enlace se copia como enlace. skip, si no es nil, saltea lo que acepta.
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

// Escribe un archivo propio. Devuelve false si se conservó la versión editada por el usuario.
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
