package review

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

const (
	emptyTree = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"
	maxLines  = 400
	refuter   = "refutador"
	// Un archivo sin trackear más grande que esto entra al hash por tamaño y fecha, sin leerlo
	maxRead = 5 * 1024 * 1024
)

// Ítems de alto riesgo que un agente puede citar para subir el riesgo (`--escalate-item`)
var items = []string{"datos o efectos irreversibles", "seguridad", "contratos que consumen otros", "concurrencia", "entrega o entorno", "ningún test lo detectaría"}

func itemHelp() string {
	parts := make([]string, len(items))
	for i, text := range items {
		parts[i] = strconv.Itoa(i+1) + " " + text
	}
	return strings.Join(parts, ", ")
}

// Ruta de solo documentación: no se revisa
var passive = jsre.Compile(`\.(md|mdx|rst|adoc|png|jpe?g|gif|svg|webp)$|(^|\/)(LICENSE|CHANGELOG)[^/]*$`, "i")

// Archivos de entrega o entorno (una alternativa por pieza, para que cada una se lea sola)
var deliveryFiles = []string{
	`\.env[^/]*`,
	`dockerfile[^/]*`,
	`docker-compose[^/]*`,
	`azure-pipelines[^/]*\.ya?ml`,
	`appsettings[^/]*\.json`,
	`environment[^/]*\.ts`,
	`[^/]*\.csproj`,
	`directory\.(build|packages)\.props`,
	`package\.json`,
	`nuget\.config`,
	`angular\.json`,
}

var delivery = jsre.Compile(`(^|\/)(`+strings.Join(deliveryFiles, "|")+`)$|(^|\/)\.github\/workflows\/`, "i")

// Alto riesgo por ruta: `words` (palabras del nombre, separando camelCase) o `path`. `lens`: el especialista que
// lo revisa; `stack`: solo si ese stack está instalado; `notOnly`: con solo ese stack instalado, el especialista
// no está; `skip`: rutas donde la palabra es otra cosa (design tokens). Un interceptor o un guard cuentan por su
// nombre (auth, token), no por serlo: los hay de spinner o de logging, y `Guard.cs` suele ser validación de
// argumentos. Las reglas nombran rutas de todos los stacks en una sola lista.
type rule struct {
	code, lens, stack, notOnly string
	words                      []string
	path, skip                 *regexp.Regexp
}

var rules = []rule{
	{code: "seguridad", lens: "revisor-auth", notOnly: "game", words: []string{"auth", "authentication", "authorization", "authorize", "login", "jwt", "oauth", "oidc", "password", "passwords", "secret", "secrets", "credential", "credentials", "crypto", "cryptography", "permission", "permissions", "cors", "ldap", "identity", "token", "tokens"}, path: jsre.Compile(`\.guard\.ts$`, "i"), skip: jsre.Compile(`\.s?css$|design[-_]?tokens`, "i")},
	{code: "datos", lens: "auditor-sql", stack: "back", words: []string{"migration", "migrations"}, path: jsre.Compile(`\.sql$`, "i")},
	{code: "contrato", lens: "auditor-contrato-api", notOnly: "game", words: []string{"controller", "controllers", "dto", "dtos", "contract", "contracts", "request", "response", "openapi", "swagger"}, path: jsre.Compile(`\.proto$|public-api\.ts$`, "i")},
	{code: "entrega", path: delivery},
}

var concurrency = jsre.Compile(`\block\s*\(|\b(SemaphoreSlim|Interlocked\.|Parallel\.|Task\.WhenAll|Task\.Run|ConcurrentDictionary|Mutex|new Worker)\b`, "")

// Líneas agregadas que abren o cierran una puerta, aunque el archivo no se llame auth
var security = jsre.Compile(`\[AllowAnonymous|\[Authorize|IgnoreAntiforgeryToken|DisableCors|ServerCertificateCustomValidationCallback|bypassSecurityTrust|\binnerHTML\b`, "")

func sha(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func homeDir() string {
	if home := os.Getenv("MRYDEX_AI_HOME"); home != "" {
		return home
	}
	user, _ := os.UserHomeDir()
	return filepath.Join(user, ".mrydex-ai")
}

func reviewsDir() string { return filepath.Join(homeDir(), "reviews") }

// lookPath busca un programa solo en el PATH. Windows (y Go con él) mira primero la carpeta actual, que puede
// ser un repo ajeno. La variable vale solo durante la búsqueda: `run -- gradlew test` usa a propósito un script
// de esa carpeta, y el comando que lanza `run` no tiene que heredarla.
func lookPath(name string) string {
	const key = "NoDefaultCurrentDirectoryInExePath"
	previous, had := os.LookupEnv(key)
	os.Setenv(key, "1")
	found, err := exec.LookPath(name)
	if had {
		os.Setenv(key, previous)
	} else {
		os.Unsetenv(key)
	}
	if err != nil {
		return name
	}
	return found
}

func gitBytes(cwd string, args ...string) ([]byte, bool) {
	cmd := exec.Command(lookPath("git"), append([]string{"-c", "core.quotepath=off"}, args...)...)
	cmd.Dir = cwd
	out, err := cmd.Output()
	if err != nil {
		return nil, false
	}
	return out, true
}

func git(cwd string, args ...string) (string, bool) {
	out, ok := gitBytes(cwd, args...)
	if !ok {
		return "", false
	}
	return decodeUTF8(out), true
}

// gitLine devuelve la salida sin espacios alrededor, o "" si git falló o no dijo nada.
func gitLine(cwd string, args ...string) string {
	out, _ := git(cwd, args...)
	return jsre.TrimSpace(out)
}

func repoRoot(cwd string) string { return gitLine(cwd, "rev-parse", "--show-toplevel") }

func repoDir(root string) string {
	return filepath.Join(reviewsDir(), sha(lower(strings.ReplaceAll(root, `\`, "/")))[:12])
}

func isEnabled() bool {
	mode, _ := readJSON(filepath.Join(reviewsDir(), "mode.json")).(*jsonx.Object)
	enabled, isBool := mode.Value("enabled").(bool)
	return !isBool || enabled
}

type fileChange struct {
	path  string
	lines int
}

// candidate es el cambio a revisar: el working tree contra HEAD (con los archivos sin trackear), o <base>..HEAD.
// `id` es el hash de ese contenido exacto; "" si no hay cambios. `head` es "" en un repo sin commits.
type candidate struct {
	id, head, base string
	files          []fileChange
	added          string
}

func nonEmptyLines(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func readCandidate(root, baseRef string) candidate {
	head := gitLine(root, "rev-parse", "HEAD")
	base := resolveBase(root, baseRef)
	span := []string{emptyTree}
	if base != "" {
		span = []string{base, "HEAD"}
	} else if head != "" {
		span = []string{head}
	}
	diff, ok := gitBytes(root, append([]string{"diff", "--binary", "--no-renames"}, span...)...)
	if !ok {
		refuse("git diff falló: no se pudo leer el cambio")
	}
	hash := sha256.New()
	headText := head
	if head == "" {
		headText = "null" // así lo escribía la versión anterior: el hash de un repo sin commits no cambia
	}
	hash.Write([]byte(headText + "\x00" + base + "\x00"))
	hash.Write(diff)
	files := changedFiles(root, span)
	added := addedCodeLines(diff)
	if base == "" {
		untracked, _ := git(root, "ls-files", "--others", "--exclude-standard")
		for _, file := range nonEmptyLines(untracked) {
			text, lines, ok := readUntracked(root, file, hash)
			if !ok {
				continue
			}
			files = append(files, fileChange{file, lines})
			if !passive.MatchString(file) {
				added = append(added, text)
			}
		}
	}
	out := candidate{head: head, base: base, files: files, added: strings.Join(added, "\n")}
	if len(files) > 0 {
		out.id = hex.EncodeToString(hash.Sum(nil))
	}
	return out
}

func resolveBase(root, baseRef string) string {
	if baseRef == "" {
		return ""
	}
	base := gitLine(root, "rev-parse", "--verify", baseRef+"^{commit}")
	if base == "" {
		refuse("--base-ref: " + baseRef + " no es un commit de este repo")
	}
	return base
}

// count lee una columna de --numstat: un número, o `-` en un binario (cuenta 0).
func count(text string) int {
	n, err := strconv.Atoi(jsre.TrimSpace(text))
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func changedFiles(root string, span []string) []fileChange {
	out, _ := git(root, append([]string{"diff", "--numstat", "--no-renames"}, span...)...)
	var files []fileChange
	for _, line := range nonEmptyLines(out) {
		parts := strings.Split(line, "\t")
		change := fileChange{lines: count(parts[0])}
		if len(parts) > 1 {
			change.lines += count(parts[1])
		}
		if len(parts) > 2 {
			change.path = strings.Join(parts[2:], "\t")
		}
		files = append(files, change)
	}
	return files
}

var diffHeader = jsre.Compile(`^\+\+\+ (?:b\/(.*)|\/dev\/null)$`, "")

// Líneas agregadas en archivos de código (las de documentación no cuentan para el riesgo)
func addedCodeLines(diff []byte) []string {
	var added []string
	inCode := false
	for _, line := range strings.Split(decodeUTF8(diff), "\n") {
		if strings.HasPrefix(line, "+++ ") {
			if header := diffHeader.FindStringSubmatch(line); header != nil {
				inCode = header[1] != "" && !passive.MatchString(header[1])
				continue
			}
		}
		if inCode && strings.HasPrefix(line, "+") {
			added = append(added, line)
		}
	}
	return added
}

// mtimeMs es la fecha de modificación en milisegundos con decimales, el número que da Node.
func mtimeMs(info os.FileInfo) float64 {
	modified := info.ModTime()
	return float64(modified.Unix())*1e3 + float64(modified.Nanosecond())/1e6
}

// Un archivo sin trackear entra al hash, a la lista de archivos y (si es código) a las líneas agregadas.
// Devuelve su texto y cuántas líneas tiene; ok es false si se borró mientras se leía.
func readUntracked(root, file string, hash interface{ Write([]byte) (int, error) }) (text string, lines int, ok bool) {
	full := filepath.Join(root, file)
	info, err := os.Stat(full)
	if err != nil {
		return "", 0, false
	}
	// Un repo anidado (carpeta) o un archivo enorme: cuenta por nombre, tamaño y fecha
	var content []byte
	readable := info.Mode().IsRegular() && info.Size() <= maxRead
	if readable {
		content, err = os.ReadFile(full)
		if err != nil {
			return "", 0, false
		}
	} else {
		content = []byte(fmt.Sprintf("%d:%s", info.Size(), strconv.FormatFloat(mtimeMs(info), 'f', -1, 64)))
	}
	hash.Write([]byte("\x00" + file + "\x00"))
	hash.Write(content)
	if readable && !bytes.Contains(content, []byte{0}) {
		text = decodeUTF8(content)
	}
	lines = strings.Count(text, "\n") + 1
	if text == "" || strings.HasSuffix(text, "\n") {
		lines--
	}
	return text, lines, true
}

var camel = jsre.Compile(`([a-z0-9])([A-Z])`, "")
var notWord = jsre.Compile(`[^a-z0-9]+`, "")

func wordsOf(file string) []string {
	return notWord.Split(lower(camel.ReplaceAllString(file, "${1} ${2}")), -1)
}

func contains(list []string, item string) bool {
	for _, each := range list {
		if each == item {
			return true
		}
	}
	return false
}

// Riesgo del cambio y lentes que le tocan. Determinista: mismas rutas y líneas, mismo resultado.
func (r rule) hits(file string) bool {
	if r.skip != nil && r.skip.MatchString(file) {
		return false
	}
	if r.path != nil && r.path.MatchString(file) {
		return true
	}
	if len(r.words) == 0 {
		return false
	}
	for _, word := range wordsOf(file) {
		if contains(r.words, word) {
			return true
		}
	}
	return false
}

func (r rule) lensFor(stacks []any) string {
	missing := r.stack != "" && !hasStack(stacks, r.stack)
	if r.notOnly != "" && len(stacks) == 1 && stacks[0] == any(r.notOnly) {
		missing = true
	}
	if r.lens != "" && !missing {
		return r.lens
	}
	return "revisor-riesgo"
}

func hasStack(stacks []any, name string) bool {
	for _, stack := range stacks {
		if stack == any(name) {
			return true
		}
	}
	return false
}

// reason es un motivo de alto riesgo. Los que salen de una regla de ruta llevan la ruta (hasPath)
type reason struct {
	code, path, detail string
	hasPath            bool
}

func (r reason) describe() string {
	parts := []string{r.code}
	if r.path != "" {
		parts = append(parts, r.path)
	}
	if r.detail != "" {
		parts = append(parts, r.detail)
	}
	return strings.Join(parts, ": ")
}

func (r reason) json() *jsonx.Object {
	out := jsonx.Obj("code", r.code)
	if r.hasPath {
		out.Set("path", r.path)
	}
	if r.detail != "" {
		out.Set("detail", r.detail)
	}
	return out
}

type escalation struct {
	item   int
	reason string
}

func (e *escalation) json() any {
	if e == nil {
		return nil
	}
	return jsonx.Obj("item", e.item, "reason", e.reason)
}

type assessment struct {
	risk      string
	reasons   []reason
	paths     int
	lines     int
	candidate candidate
	consumed  bool
	due       string
	lenses    []string
}

func (a assessment) reviewDue() bool { return a.due == "high_risk" }

func reasonsJSON(reasons []reason) []any {
	out := make([]any, len(reasons))
	for i, each := range reasons {
		out[i] = each.json()
	}
	return out
}

func orNull(text string) any {
	if text == "" {
		return nil
	}
	return text
}

func (a assessment) json() *jsonx.Object {
	return jsonx.Obj(
		"schema", "mrydex-ai.review-assessment/v1",
		"risk", a.risk,
		"reasons", reasonsJSON(a.reasons),
		"changed_paths", a.paths,
		"changed_lines", a.lines,
		"candidate", jsonx.Obj("id", orNull(a.candidate.id), "base_ref", orNull(a.candidate.base), "head", orNull(a.candidate.head), "consumed", a.consumed),
		"review_due", a.reviewDue(),
		"review_due_reason", a.due,
		"lenses", jsonx.List(a.lenses),
	)
}

func dueReason(change candidate, risk string, consumed bool) string {
	switch {
	case !isEnabled():
		return "disabled"
	case change.id == "":
		return "no_changes"
	case consumed:
		return "already_reviewed"
	case risk == "high":
		return "high_risk"
	case risk == "passive":
		return "passive"
	}
	return "medium_risk_optional"
}

func assess(root string, change candidate, escalated *escalation) assessment {
	var stacks []any
	if state, ok := readJSON(filepath.Join(homeDir(), "state.json")).(*jsonx.Object); ok {
		stacks, _ = state.Array("stacks")
	}
	var code []fileChange
	lines, codeLines := 0, 0
	for _, file := range change.files {
		lines += file.lines
		if !passive.MatchString(file.path) {
			code = append(code, file)
			codeLines += file.lines
		}
	}
	reasons := []reason{}
	var lenses []string
	addLens := func(lens string) {
		if !contains(lenses, lens) {
			lenses = append(lenses, lens)
		}
	}
	// Una razón por regla de ruta, con el lente que le toca
	hasSecurity := false
	for _, each := range rules {
		for _, file := range code {
			if each.hits(file.path) {
				reasons = append(reasons, reason{code: each.code, path: file.path, hasPath: true})
				addLens(each.lensFor(stacks))
				hasSecurity = hasSecurity || each.code == "seguridad"
				break
			}
		}
	}
	// Razones que salen del contenido del diff, del tamaño o del pedido del agente
	general := false
	if !hasSecurity && security.MatchString(change.added) {
		reasons = append(reasons, reason{code: "seguridad", detail: "el diff toca un atributo o una API de seguridad"})
		addLens(rules[0].lensFor(stacks))
	}
	if concurrency.MatchString(change.added) {
		reasons = append(reasons, reason{code: "concurrencia"})
		general = true
	}
	if codeLines > maxLines {
		reasons = append(reasons, reason{code: "tamano", detail: strconv.Itoa(codeLines) + " líneas de código"})
		general = true
	}
	if escalated != nil {
		item := "undefined"
		if escalated.item >= 1 && escalated.item <= len(items) {
			item = items[escalated.item-1]
		}
		reasons = append(reasons, reason{code: "escalado_por_agente", detail: item + ": " + escalated.reason})
		general = true
	}
	if general {
		addLens("revisor-riesgo")
	}

	risk := "medium"
	if len(reasons) > 0 {
		risk = "high"
	} else if len(code) == 0 {
		risk = "passive"
	}
	consumed := false
	if change.id != "" {
		_, err := os.Stat(filepath.Join(repoDir(root), "receipts", change.id+".json"))
		consumed = err == nil
	}
	out := assessment{risk: risk, reasons: reasons, paths: len(change.files), lines: lines, candidate: change, consumed: consumed, due: dueReason(change, risk, consumed), lenses: []string{}}
	if change.id == "" {
		out.risk = "none"
	}
	if risk != "passive" && change.id != "" {
		out.lenses = []string{"revisor-confiabilidad"}
		if risk == "high" {
			out.lenses = append(out.lenses, lenses...)
		}
	}
	return out
}

func nowISO() string { return time.Now().UTC().Format("2006-01-02T15:04:05.000Z") }
