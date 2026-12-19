package installer

// Memoria persistente (por defecto en `install`; `--no-memory` la saltea): Engram, un binario local con SQLite que expone
// herramientas MCP (`mem_save`, `mem_search`, `mem_context`...). Sin cuenta ni servicio pago. Licencia MIT;
// su repo es la constante engramRepo.
//
// El instalador baja el binario del último release verificando su SHA-256, lo registra como servidor MCP
// en los agentes instalados y suma al bloque global un protocolo corto. El protocolo que trae Engram son
// 220 líneas en cada sesión: acá va lo mínimo para que el agente guarde y busque.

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

// Sección del bloque global. Corta a propósito: cada línea se paga en todas las sesiones.
const memoryBlock = "## Memory (Engram, always)\n" +
	"\n" +
	"Persistent memory across sessions through the `engram` MCP tools. It is your notebook, not the answer: the user never sees what you save.\n" +
	"\n" +
	"- **Search first**: when the user refers to past work (\"remember\", \"how did we solve\", \"last time\") or you start something that may have been done before, call `mem_context`, then `mem_search` with keywords, then `mem_get_observation` for the full text. Do not pass `project`: Engram detects it from the working directory, and an explicit one fails in a repo with no memories yet. If a result names the wrong project or the error is `ambiguous_project`, call `mem_current_project` and ask.\n" +
	"- **Save without being asked**, before your final answer, after: a design or tool decision with its trade-off, a bug fix (with root cause), a convention agreed, a non-obvious discovery or gotcha, a user preference. Every one of these goes to Engram, also where the agent has its own file memory (as Claude Code does): that one stays on one machine and one agent, Engram is the one that syncs. At most one `mem_save` per request: `title` (verb + what), `type` (bugfix | decision | architecture | discovery | pattern | config | preference), `content` as \"What / Why / Where / Learned\". Same evolving topic: reuse its `topic_key`. The copy of a task document (`topic_key: odd/<feature>/tasks`, team skill §13.2 / §11.2) does not count; the never-save rule below still applies to it (secrets, personal data and internal names go as `[omitido]`).\n" +
	"- **Resume a large task** (team skill §13.2 / §11.2): read `odd/tasks/<feature>.md` and its copy from `mem_search \"odd/\"` (a `[CERRADA]` copy whose file is still here: warn and ask); rebuild a missing file from the copy; never overwrite one version with the other.\n" +
	"- Never save secrets, tokens or personal data. A memory is a lead, not a fact: check it against the code before relying on it.\n" +
	"- If a memory tool fails or is missing, continue the task and say so in one line. Project lessons the team shares still go to `tasks/lessons.md`."

// Carpeta del binario: la misma que usa el instalador oficial de Engram
func engramDir() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(envOr("LOCALAPPDATA", filepath.Join(homeDir(), "AppData", "Local")), "engram", "bin")
	}
	return filepath.Join(homeDir(), ".local", "bin")
}

// Ruta del binario si ya corre (PATH o carpeta de instalación), o ""
func findEngram() string {
	// Siempre por ruta absoluta: por nombre, Windows busca antes en la carpeta actual, que puede ser un
	// repo ajeno; y un agente abierto desde el menú no hereda el PATH de la terminal.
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

// Último release: la redirección de /releases/latest trae el tag, sin pasar por la API (que limita por IP)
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

// ownVersion es la primera versión `1.2.3` o `v1.2.3` del texto que no está pegada a otra palabra ni a otro
// número ("go1.22.1" no cuenta), o "".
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

// compareVersions compara dos versiones `a.b.c` número por número: negativo si a es más vieja.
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

// ¿Hay que bajar el release `latest`? Sí si el binario no dice su versión o es más viejo. `versionOutput` es
// la salida de `engram version`, que puede traer además el aviso "Update available: 2.0.0 -> 3.7.2".
func needsDownload(versionOutput, latest string) bool {
	// Sin la línea del aviso (trae dos versiones) y sin números pegados a otra palabra ("go1.22.1")
	own := strings.Join(filter(splitLines(versionOutput), func(line string) bool { return !strings.Contains(line, "->") }), "\n")
	installed := ownVersion(own)
	return installed == "" || compareVersions(installed, latest) < 0
}

// Deja en `dest` el binario que escribe `write`. Lo escribe al lado, comprueba que pasa `works` y recién
// entonces lo pone en su lugar con un rename: otro proceso que lo corra en ese momento (un hook de otra sesión)
// encuentra el anterior o el nuevo, nunca uno a medias. Uno en uso en Windows no se puede pisar, pero sí
// renombrar: queda como `.old` hasta la próxima corrida. Si algo falla, sigue el que estaba.
func replaceBinary(dest string, write func(dest string) error, works func(dest string) bool) bool {
	// El pid en el nombre: dos corridas a la vez no se pisan el archivo a medias
	old, fresh := dest+".old", dest+".new"+strconv.Itoa(os.Getpid())+filepath.Ext(dest)
	os.Remove(old)
	// Restos de una corrida que no pudo borrar el suyo (cortada, o con el archivo tomado por un antivirus). Uno
	// reciente puede ser de otra corrida que está en eso: no se toca.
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
			return errors.New("el binario nuevo no corre")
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
	logWarn("No se pudo dejar %s (%s): %s", dest, errCode(err), pick(exists(dest), "sigue el anterior", "no se instaló; si está en uso, cerrar los agentes abiertos y repetir"))
	return false
}

// releaseArch y releaseOS son la plataforma como la nombran los releases (windows_amd64, linux_arm64), o "" si
// no se publica para esta.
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

// Deja el último release de esta plataforma en engramDir(), verificado contra el SHA-256 de checksums.txt:
// un archivo que no coincide no se instala. Con `current` (ruta de un binario que ya corre) solo
// baja si ese es más viejo que el último release. Devuelve la ruta, o "" con el motivo ya mostrado.
func installEngram(current string) string {
	goos, goarch := releaseOS(), releaseArch()
	if goos == "" || goarch == "" {
		logWarn("Engram no publica binario para %s-%s", runtime.GOOS, runtime.GOARCH)
		return ""
	}
	version := latestEngram()
	if version == "" {
		logWarn("No se pudo leer el último release de Engram en GitHub (¿sin red o proxy?)")
		return ""
	}
	if current != "" && !needsDownload(runCommand(current, "version").output, version) {
		logOk("Engram %s al día (%s)", version, current)
		return current
	}
	dest := downloadEngram(version, goos, goarch)
	if dest != "" {
		logOk("Engram %s %s en %s", version, pick(current != "", "actualizado", "instalado"), dest)
	}
	// El de otro gestor (brew, scoop) no se toca: el MCP pasa a usar la copia nueva
	if dest != "" && current != "" && absPath(current) != absPath(dest) {
		logDim("  La copia vieja sigue en %s: actualizarla o quitarla con el gestor que la instaló", current)
	}
	return dest
}

// Baja y verifica el release `version` y lo deja en engramDir(). Devuelve la ruta, o "" con el motivo mostrado.
func downloadEngram(version, goos, goarch string) string {
	archive := "engram_" + version + "_" + goos + "_" + goarch + pick(goos == "windows", ".zip", ".tar.gz")
	workDir := must(os.MkdirTemp("", "engram-"))
	defer os.RemoveAll(workDir)
	archivePath := filepath.Join(workDir, archive)
	sumsPath := filepath.Join(workDir, "checksums.txt")
	base := engramReleases + "/download/v" + version
	if !download(base+"/"+archive, archivePath) || !download(base+"/checksums.txt", sumsPath) {
		logWarn("No se pudo descargar Engram %s", version)
		return ""
	}
	if !checksumMatches(archive, archivePath, sumsPath) {
		logWarn("Engram descargado no coincide con su SHA-256 publicado: no se instaló")
		return ""
	}

	dest := filepath.Join(engramDir(), engramExe)
	check(os.MkdirAll(engramDir(), 0o755))
	works := func(file string) bool { return runCommand(file, "version").ok }
	var content []byte
	if goos == "windows" {
		if !extractZip(archivePath, workDir) {
			logWarn("No se pudo descomprimir Engram")
			return ""
		}
		content, _ = os.ReadFile(filepath.Join(workDir, engramExe))
	} else {
		content = extractFromTarGz(archivePath, engramExe)
	}
	if content == nil {
		logWarn("El release de Engram no trae el binario esperado")
		return ""
	}
	if !replaceBinary(dest, func(file string) error { return os.WriteFile(file, content, 0o755) }, works) {
		return ""
	}
	return dest
}

// Agentes que guardan sus servidores MCP en un JSON con la clave `mcpServers`
type mcpJSONTarget struct {
	label, requires string
	file            []string
	// El archivo es solo de servidores MCP, así que sin ninguno se borra
	dedicated bool
}

var mcpJSONTargets = []mcpJSONTarget{
	{label: "Cursor", requires: ".cursor", file: []string{".cursor", "mcp.json"}, dedicated: true},
	{label: "Gemini CLI", requires: ".gemini", file: []string{".gemini", "settings.json"}},
}

// Claude Code y Codex guardan sus MCP en archivos que también cambian ellos: se usa su CLI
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

// Agentes que reciben el MCP: solo en ellos tiene sentido el protocolo del bloque global
var mcpAgents = []string{"Claude Code", "Codex", "Cursor", "Gemini CLI"}

func (target mcpJSONTarget) path() string {
	return filepath.Join(append([]string{homeDir()}, target.file...)...)
}

// Registra o quita (command = "") el servidor en el JSON de un agente. Devuelve si lo cambió.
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
		logWarn("%s no es JSON válido: no se tocó", filePath)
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

// Registra o quita el servidor con el CLI de un agente. Devuelve si lo cambió.
func setCLITarget(cli mcpCLI, command string) bool {
	current := runShell(cli.has, homeDir())
	registered := current.ok
	// Registrado con otro comando (el nombre suelto de una versión anterior): se vuelve a registrar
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
		return false // CLI ausente: ese agente no está
	}
	return true
}

// Registra (o quita, con command = "") el servidor MCP `engram`. Devuelve los agentes que cambió.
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

// `install`: binario + MCP. El protocolo lo escribe el bloque global.
func installMemory() bool {
	title("Memoria", "Engram (local, SQLite)...")
	logDim("  Activa por defecto. Para no instalarla o quitarla: install --no-memory")
	found := findEngram()
	command := found
	if opts.dryRun {
		logDim("[dry-run] Bajar Engram de %s/latest a %s si falta o es más viejo, y verificar su SHA-256", engramReleases, engramDir())
	} else {
		// Si la actualización falla (sin red, binario en uso), sigue el que ya estaba, si sigue en su lugar
		updated := installEngram(found)
		command = updated
		if updated == "" && found != "" && exists(found) {
			command = found
			logDim("  Sigue el Engram instalado: %s", command)
		}
	}
	if command == "" && !opts.dryRun {
		logDim("  Instalar a mano desde %s y volver a correr install", engramReleases)
		return false
	}
	if command == "" {
		command = filepath.Join(engramDir(), engramExe)
	}
	if agents := setMcp(command); len(agents) > 0 {
		logOk("%sMCP engram registrado: %s", pick(opts.dryRun, "[dry-run] ", ""), strings.Join(agents, ", "))
	}
	logDim(`  Ver lo guardado: engram tui · buscar: engram search "<texto>" · compartir con el equipo: engram sync`)
	logDim("  Si `engram` no está en el PATH, por su ruta: %s", command)
	return true
}

func uninstallMemory() {
	if agents := setMcp(""); len(agents) > 0 {
		logOk("%sMCP engram quitado: %s", pick(opts.dryRun, "[dry-run] ", ""), strings.Join(agents, ", "))
	}
	say("  %sEl binario (%s) y las memorias guardadas no se borran.%s", dim, engramDir(), reset)
}
