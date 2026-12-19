package hooks

import (
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// Hook Stop: revisa lo que cambió en el turno contra las reglas de la skill que más se violan. Solo en repos
// Angular (`@angular/core` en el `package.json` de la raíz) y solo sobre líneas agregadas (`git diff HEAD`) y
// archivos nuevos: el código legacy que no se editó no se toca, ni la carpeta de una API NestJS
// (`nest-cli.json`) del mismo repo. Si encuentra algo devuelve `{"decision":"block"}` con la lista, una sola
// vez por turno (`stop_hook_active`). Sin hallazgos no imprime nada ni gasta tokens.
//
// Manual, otros agentes o CI: con `--reporte` imprime los hallazgos y sale con 1.

var ruleExtensions = []string{".ts", ".html", ".scss"}

var ignoredPath = jsre.Compile(`(^|\/)(node_modules|dist|\.angular|\.claude|\.agents|graphify-out)\/`, "")

const (
	limitComponent = 200
	limitHTML      = 200
	limitService   = 250
	limitSCSS      = 150
)

const formsMessage = "usar Signal Forms (06)"

// gitMaxOutput es el tope de salida de git; pasado ese tamaño se toma como sin respuesta.
const gitMaxOutput = 64 << 20

// lineRule es una regla por línea agregada: extensiones, condición, mensaje, versión mínima de Angular y alcance.
// Alcance: "app" no corre en una librería, "lib" corre solo en una librería; sin alcance, siempre.
type lineRule struct {
	exts     []string
	match    func(string) bool
	message  string
	minMajor int
	scope    string
}

func matches(pattern string) func(string) bool { return jsre.Compile(pattern, "").MatchString }

var (
	ts   = []string{".ts"}
	html = []string{".html"}
	scss = []string{".scss"}
)

var lineRules = []lineRule{
	{ts, matches(`(^|[^\w.])effect\s*\(`), "effect(): computed / linkedSignal / resource, salvo las excepciones de 02 §2.7", 0, ""},
	{ts, matches(`new\s+BehaviorSubject\b`), "BehaviorSubject como estado: usar signal (02)", 0, ""},
	{ts, matches(`\b(FormGroup|FormControl|FormBuilder|UntypedForm\w*|ReactiveFormsModule|FormsModule)\b`), "Reactive Forms / FormsModule: " + formsMessage, 22, ""},
	{ts, matches(`\b(ControlValueAccessor|NG_VALUE_ACCESSOR)\b`), "ControlValueAccessor propio: usar FormValueControl / FormCheckboxControl (06 §6.9)", 22, ""},
	{html, matches(`\[\(?ngModel\)?\]|\(ngModelChange\)|formControlName|\[formGroup\]`), "ngModel / Reactive Forms en el template: " + formsMessage, 22, ""},
	{html, matches(`\*ng(If|For|Switch)\b|\[ng(Class|Style)\]`), "Directiva legacy: @if / @for / @switch y [class.x] / [style.x] (03)", 17, ""},
	{ts, matches(`@(Input|Output)\s*\(`), "@Input / @Output: usar input() / output() (02)", 17, ""},
	{html, matches(`\sstyle="`), "style inline: va en el SCSS del componente con BEM (07)", 0, ""},
	// En JavaScript termina en `(?=[\s"])`: acá ese carácter se consume, que para saber si hay coincidencia es lo mismo
	{html, matches(`class="(?:[^"]*\s)?(row|col(-(xs|sm|md|lg|xl))?-\d{1,2})[\s"]`), "Grilla utilitaria (row / col-*): BEM + CSS Grid en el SCSS (07)", 0, ""},
	{scss, matches(`::ng-deep`), "::ng-deep: theming o clases globales con prefijo (07)", 0, ""},
	{scss, matches(`\bfont-size:\s*[\d.]+px\b`), "font-size en px: rem o token clamp() (07 §7.2)", 0, "app"},
	{scss, matches(`(^|[\s:(,])[\d.]+rem\b`), "rem en una librería: px, depende del html de cada app consumidora (07 §7.2)", 0, "lib"},
	{scss, matches(`\bline-height:\s*[\d.]+px\b`), "line-height en px: valor sin unidad (07 §7.2)", 0, ""},
	{ts, matches(`standalone:\s*true`), "standalone: true sobra desde v19", 19, ""},
	{ts, matches(`ChangeDetectionStrategy\.OnPush`), "OnPush es el default desde v22: no declararlo", 22, ""},
	// Naming (02 §2.3)
	{html, handlerWithoutOn, "Handler de evento sin prefijo on: onClickGuardar() (02 §2.3)", 0, ""},
	// En JavaScript lleva `(?!_)` antes del nombre: sobra, el nombre ya no puede empezar con `_`
	{ts, matches(`^\s*private\s+(?:static\s+)?(?:readonly\s+)?[A-Za-z$][\w$]*\s*[=:(<;]`), "Miembro private sin prefijo _ (02 §2.3)", 0, ""},
	{html, privateInTemplate, "Miembro _privado leído en el template: lo que lee el template es protected (02 §2.3)", 0, ""},
}

var (
	handlerStart = jsre.Compile(`\((?:click|dblclick|change|input|submit|keyup|keydown|blur|focus)\)="\s*`, "")
	handlerCall  = jsre.Compile(`^[A-Za-z_$][\w$]*\(`, "")
)

// handlerWithoutOn es la regla
// /\((?:click|…|focus)\)="\s*(?!on[A-Z])[A-Za-z_$][\w$]*\(/: un handler que no empieza con `on` y mayúscula.
func handlerWithoutOn(line string) bool {
	for _, start := range handlerStart.FindAllStringIndex(line, -1) {
		rest := line[start[1]:]
		if len(rest) >= 3 && rest[0] == 'o' && rest[1] == 'n' && rest[2] >= 'A' && rest[2] <= 'Z' {
			continue
		}
		if handlerCall.MatchString(rest) {
			return true
		}
	}
	return false
}

func isLetter(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }

// bindingEndsAt dice si en line[:at] termina el comienzo de un binding del template: `{{`, `]="`, `)="` o un
// bloque `@if`, `@for`, `@switch`, `@let`.
func bindingEndsAt(line string, at int) bool {
	head := line[:at]
	if strings.HasSuffix(head, "{{") || strings.HasSuffix(head, `]="`) || strings.HasSuffix(head, `)="`) {
		return true
	}
	if at < len(line) && isWord(line[at]) {
		return false
	}
	for _, block := range []string{"@if", "@for", "@switch", "@let"} {
		if strings.HasSuffix(head, block) {
			return true
		}
	}
	return false
}

// privateInTemplate es la regla
// /(?:\{\{|[\])]="|@(?:if|for|switch|let)\b)(?:_|[^\n]*?(?<![\w$.'"-])_)[A-Za-z][\w$]*/: después de un binding,
// en la misma línea, un nombre que empieza con `_` y no es parte de otro nombre, de un texto ni de una propiedad.
func privateInTemplate(line string) bool {
	afterBinding := false
	for at := 0; at < len(line); at++ {
		here := bindingEndsAt(line, at)
		afterBinding = afterBinding || here
		switch line[at] {
		case '_':
			if at+1 < len(line) && isLetter(line[at+1]) && (here || (afterBinding && !joinsName(line[at-1]))) {
				return true
			}
		case '\n':
			afterBinding = false
		}
	}
	return false
}

// joinsName dice si el carácter anterior a un `_` lo hace parte de otra cosa: [\w$.'"-]
func joinsName(c byte) bool {
	return isWord(c) || c == '$' || c == '.' || c == '\'' || c == '"' || c == '-'
}

func git(dir string, args ...string) string {
	status, out := spawn(dir, 0, nil, gitMaxOutput, "git", args...)
	if status != 0 {
		return ""
	}
	return string(out)
}

var firstNumber = regexp.MustCompile(`[0-9]+`)

// angularMajor devuelve la versión mayor de `@angular/core` del package.json de la raíz, y si la hay.
func angularMajor(root string) (int, bool) {
	data, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return 0, false
	}
	pkg, err := jsonx.ParseObject(string(data))
	if err != nil {
		return 0, false
	}
	version := pkg.Object("dependencies").Value("@angular/core")
	if version == nil {
		version = pkg.Object("devDependencies").Value("@angular/core")
	}
	digits := firstNumber.FindString(jsText(version))
	if digits == "" {
		return 0, false
	}
	major, err := strconv.Atoi(digits)
	if err != nil {
		return int(^uint(0) >> 1), true
	}
	return major, true
}

type addedLine struct {
	line int
	text string
}

// changeSet son las líneas agregadas por archivo, en el orden en que aparecieron los archivos.
type changeSet struct {
	files []string
	lines map[string][]addedLine
}

func (c *changeSet) add(file string, line addedLine) {
	if _, ok := c.lines[file]; !ok {
		c.files = append(c.files, file)
	}
	c.lines[file] = append(c.lines[file], line)
}

func (c *changeSet) set(file string, lines []addedLine) {
	if _, ok := c.lines[file]; !ok {
		c.files = append(c.files, file)
	}
	c.lines[file] = lines
}

var hunkHeader = jsre.Compile(`^@@ -\d+(?:,\d+)? \+(\d+)`, "")

// diffChanges devuelve las líneas agregadas respecto de HEAD.
func diffChanges(root string) *changeSet {
	changes := &changeSet{lines: map[string][]addedLine{}}
	file := ""
	line := 0
	for _, row := range strings.Split(git(root, "diff", "HEAD", "-U0", "--no-color", "--no-ext-diff"), "\n") {
		if strings.HasPrefix(row, "+++ ") {
			file = ""
			if strings.HasPrefix(row, "+++ b/") {
				file = row[len("+++ b/"):]
			}
			continue
		}
		if hunk := hunkHeader.FindStringSubmatch(row); hunk != nil {
			line, _ = strconv.Atoi(hunk[1])
			continue
		}
		if file != "" && strings.HasPrefix(row, "+") {
			changes.add(file, addedLine{line, row[1:]})
			line++
		}
	}
	return changes
}

func splitLines(content string) []string {
	return strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
}

// addedLines devuelve las líneas agregadas más los archivos nuevos enteros, y cuáles son los nuevos.
func addedLines(root string) (*changeSet, map[string]bool) {
	changes := diffChanges(root)
	untracked := map[string]bool{}
	for _, name := range strings.Split(git(root, "ls-files", "--others", "--exclude-standard"), "\n") {
		if name == "" {
			continue
		}
		untracked[name] = true
		if !slices.Contains(ruleExtensions, extname(name)) || ignoredPath.MatchString(name) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			continue
		}
		rows := splitLines(string(data))
		lines := make([]addedLine, len(rows))
		for i, row := range rows {
			lines[i] = addedLine{i + 1, row}
		}
		changes.set(name, lines)
	}
	return changes, untracked
}

// libraryRoots devuelve las carpetas de las librerías del workspace (`projectType: "library"` en angular.json).
// Una librería se renderiza dentro de apps cuyo html no controla: sus tamaños van en px y no en rem.
// Un angular.json con una forma inesperada no da ninguna.
func libraryRoots(root string) []string {
	data, err := os.ReadFile(filepath.Join(root, "angular.json"))
	if err != nil {
		return nil
	}
	workspace, err := jsonx.ParseObject(string(data))
	if err != nil {
		return nil
	}
	var projects []any
	switch value := workspace.Value("projects").(type) {
	case *jsonx.Object:
		for _, key := range value.Keys() {
			projects = append(projects, value.Value(key))
		}
	case []any:
		projects = value
	case nil:
		if workspace.Has("projects") {
			return nil
		}
	}
	var roots []string
	for _, item := range projects {
		if item == nil {
			return nil
		}
		project, ok := item.(*jsonx.Object)
		if !ok || project.String("projectType") != "library" || !truthy(project.Value("root")) {
			continue
		}
		dir, ok := project.Value("root").(string)
		if !ok {
			return nil
		}
		dir = strings.ReplaceAll(dir, `\`, "/")
		if !strings.HasSuffix(dir, "/") {
			dir += "/"
		}
		roots = append(roots, dir)
	}
	return roots
}

// inNestProject dice si el archivo es de una API NestJS dentro del workspace: entre su carpeta y la raíz
// aparece `nest-cli.json` antes que `angular.json`. Las reglas de Angular no le aplican (su `.ts` es backend).
func inNestProject(root, file string) bool {
	for dir := path.Dir(file); ; {
		if exists(filepath.Join(root, filepath.FromSlash(dir), "angular.json")) {
			return false
		}
		if exists(filepath.Join(root, filepath.FromSlash(dir), "nest-cli.json")) {
			return true
		}
		parent := path.Dir(dir)
		if dir == "." || parent == dir {
			return false
		}
		dir = parent
	}
}

func finding(file string, line int, message string) string {
	return fmt.Sprintf("%s:%d: %s", file, line, message)
}

var (
	suffixedName      = jsre.Compile(`\.(component|service|directive)\.ts$`, "")
	componentsFolder  = jsre.Compile(`\/components\/`, "")
	sharedComponents  = jsre.Compile(`(^|\/)shared\/components\/`, "")
	suffixedInRepo    = jsre.Compile(`\.(component|service)\.ts$`, "m")
	componentClass    = jsre.Compile(`@Component\(`, "")
	serviceClass      = jsre.Compile(`@(Injectable|Service)\(`, "")
	reportFlag        = "--reporte"
	blockIntroduction = "guard-rules (develop-front): el cambio rompe reglas de la skill."
	blockClosing      = "Corregí cada uno. Si alguno es una excepción que pidió el usuario o una convención que el repo ya tenía, decilo en la respuesta final."
)

func newFileFindings(file string, repoUsesSuffixes bool) []string {
	var found []string
	if !repoUsesSuffixes && suffixedName.MatchString(file) {
		found = append(found, finding(file, 1, "Sufijo en el nombre: user-list.ts exporta UserList (01)"))
	}
	if componentsFolder.MatchString(file) && !sharedComponents.MatchString(file) {
		found = append(found, finding(file, 1, "Carpeta components/ fuera de shared/: anidar en la carpeta del padre (01)"))
	}
	return found
}

// lineContext es dónde está la línea: extensión del archivo, versión de Angular y alcance ("app" o "lib").
type lineContext struct {
	ext     string
	angular int
	scope   string
}

func lineFindings(file string, lines []addedLine, context lineContext) []string {
	var found []string
	for _, added := range lines {
		for i := range lineRules {
			rule := &lineRules[i]
			if slices.Contains(rule.exts, context.ext) && context.angular >= rule.minMajor &&
				(rule.scope == "" || rule.scope == context.scope) && rule.match(added.text) {
				found = append(found, finding(file, added.line, rule.message))
			}
		}
	}
	return found
}

// sizeLimit devuelve el máximo de líneas del archivo, o 0 si no tiene.
func sizeLimit(ext, content string) int {
	switch {
	case ext == ".html":
		return limitHTML
	case ext == ".scss":
		return limitSCSS
	case componentClass.MatchString(content):
		return limitComponent
	case serviceClass.MatchString(content):
		return limitService
	}
	return 0
}

// sizeFindings mira el tamaño del archivo completo, solo si se tocó.
func sizeFindings(root, file, ext string) []string {
	data, err := os.ReadFile(filepath.Join(root, file))
	if err != nil {
		return nil
	}
	content := string(data)
	total := len(splitLines(content))
	limit := sizeLimit(ext, content)
	if limit == 0 || total <= limit {
		return nil
	}
	return []string{finding(file, total, fmt.Sprintf("%d líneas, máximo %d: dividir por responsabilidad (01 §1.4)", total, limit))}
}

func reviewRules(root string, angular int) []string {
	libraries := libraryRoots(root)
	changes, untracked := addedLines(root)
	// Repo que ya usa sufijos: se respeta su convención (SKILL.md, "Versión y forma del repo")
	repoUsesSuffixes := suffixedInRepo.MatchString(jsre.LineNorm(git(root, "ls-files", "*.component.ts", "*.service.ts")))

	var found []string
	for _, file := range changes.files {
		ext := extname(file)
		if !slices.Contains(ruleExtensions, ext) || ignoredPath.MatchString(file) || inNestProject(root, file) {
			continue
		}
		scope := "app"
		if slices.ContainsFunc(libraries, func(library string) bool { return strings.HasPrefix(file, library) }) {
			scope = "lib"
		}
		if untracked[file] {
			found = append(found, newFileFindings(file, repoUsesSuffixes)...)
		}
		found = append(found, lineFindings(file, changes.lines[file], lineContext{ext, angular, scope})...)
		found = append(found, sizeFindings(root, file, ext)...)
	}
	return found
}

func guardRules(args []string, stdin io.Reader, stdout io.Writer) int {
	reportMode := slices.Contains(args, reportFlag)
	event := jsonx.NewObject()
	if !reportMode {
		if data, err := io.ReadAll(stdin); err == nil {
			if parsed, err := jsonx.ParseObject(string(data)); err == nil {
				event = parsed
			}
		}
	}
	dir := event.String("cwd")
	if dir == "" {
		dir, _ = os.Getwd()
	}
	root := jsre.TrimSpace(git(dir, "rev-parse", "--show-toplevel"))
	if root == "" {
		return 0
	}
	angular, ok := angularMajor(root)
	if !ok {
		return 0
	}
	findings := reviewRules(root, angular)

	if reportMode {
		if len(findings) == 0 {
			fmt.Fprintln(stdout, "Sin hallazgos.")
			return 0
		}
		fmt.Fprintln(stdout, strings.Join(findings, "\n"))
		return 1
	}
	if len(findings) > 0 && !truthy(event.Value("stop_hook_active")) {
		reason := blockIntroduction + "\n" + strings.Join(findings, "\n") + "\n" + blockClosing
		io.WriteString(stdout, jsonx.Compact(jsonx.Obj("decision", "block", "reason", strings.ToValidUTF8(reason, "\ufffd"))))
	}
	return 0
}

// extname es path.extname de Node: la extensión del último tramo de la ruta, sin contar un punto inicial
// (`.gitignore` no tiene extensión). filepath.Ext no sirve: para `.ts` devuelve `.ts`.
func extname(name string) string {
	start := 0
	windows := runtime.GOOS == "windows"
	if windows && len(name) >= 2 && name[1] == ':' && isLetter(name[0]) {
		start = 2
	}
	startDot, startPart, end := -1, start, -1
	matchedSlash := true
	// 0: todavía sin caracteres; 1: solo puntos; -1: hay algo más que puntos antes del último punto
	preDotState := 0
	for i := len(name) - 1; i >= start; i-- {
		c := name[i]
		if c == '/' || (windows && c == '\\') {
			if !matchedSlash {
				startPart = i + 1
				break
			}
			continue
		}
		if end == -1 {
			matchedSlash = false
			end = i + 1
		}
		if c == '.' {
			if startDot == -1 {
				startDot = i
			} else if preDotState != 1 {
				preDotState = 1
			}
		} else if startDot != -1 {
			preDotState = -1
		}
	}
	if startDot == -1 || end == -1 || preDotState == 0 || (preDotState == 1 && startDot == end-1 && startDot == startPart+1) {
		return ""
	}
	return name[startDot:end]
}
