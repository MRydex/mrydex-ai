package hooks

import (
	"io"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// Hook PreToolUse (Edit | Write | MultiEdit | NotebookEdit | Bash | PowerShell | WebFetch | WebSearch),
// compartido por las skills: frena la escritura de secretos en archivos del repo (§15 front, §11 back), en los
// comandos de terminal y en lo que sale a la web.
// Revisa solo el texto nuevo. En Markdown (las referencias traen ejemplos) y en comandos, solo formatos
// inconfundibles. Ignora valores que son placeholders (`${VAR}`, `<valor>`, `#{token}#`, `__VAR__`, `{{var}}`,
// `{0}`, `%VAR%`).

// `{0}` / `{host}` cubren string.Format e interpolación de C#; `%VAR%`, variables de Windows
var placeholder = jsre.Compile(`^(\$\{|\$\(|<|#\{|__|\{\{|\{[\w.:]+\}|%[A-Za-z_]\w*%|\*{3})`, "")

// Tests con datos de ejemplo
var testFiles = jsre.Compile(`(?:\.(?:test|spec)\.[jt]sx?|Tests?\.cs)$|[\\/](?:tests?|__tests__|fixtures?)[\\/]`, "i")

var configFiles = jsre.Compile(`\.(?:ini|cfg|conf|properties|toml)$`, "i")

// envFiles: `.env`, `.env.local` (no `.env.example`) y archivos de configuración.
// En JavaScript: /(?:^|[\\/])\.env(?:\.(?!example|sample|template)[\w.-]+)?$/i más configFiles.
func envFiles(file string) bool {
	if configFiles.MatchString(file) {
		return true
	}
	name := file[strings.LastIndexAny(file, `/\`)+1:]
	if !jsre.FoldPrefix(name, ".env") {
		return false
	}
	rest := name[len(".env"):]
	if rest == "" {
		return true
	}
	if rest[0] != '.' || len(rest) == 1 {
		return false
	}
	rest = rest[1:]
	for _, example := range []string{"example", "sample", "template"} {
		if jsre.FoldPrefix(rest, example) {
			return false
		}
	}
	for i := 0; i < len(rest); i++ {
		if !isWord(rest[i]) && rest[i] != '.' && rest[i] != '-' {
			return false
		}
	}
	return true
}

func isWord(c byte) bool {
	return c == '_' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// Nombre de la variable (grupo 1) y valor sin comillas (grupo 2) de una asignación de un .env
const envVarName = `([A-Z0-9_]*(?:SECRET|TOKEN|API_?KEY|PASSWORD)[A-Z0-9_]*)`

// Variable de configuración (URL, nombre, ruta, duración), no un secreto
var envConfigName = jsre.Compile(`_(?:URL|URI|NAME|FILE|PATH|DIR|TTL|ENDPOINT|ISSUER|AUDIENCE|TYPE|HEADER|EXPIRATION|LIFETIME)$`, "")

// secretRule es una regla: descripción, expresión y grupo con el valor (0 = el match entero no se chequea como
// placeholder).
// code: la regla también matchea código, así que `(` o `[` en el valor indica código o regex, no un secreto.
// text: un valor solo de letras y espacios es un texto de UI (el rótulo de un campo), no un secreto.
// md: formato inconfundible de un secreto real; se revisa también en Markdown (README, docs).
// cmd: se revisa también en comandos de terminal. La clave privada pide el cuerpo además del encabezado:
// buscar el encabezado con grep es un comando legítimo.
// files: la regla aplica solo a esos archivos. notFiles: no aplica a esos (tests con datos de ejemplo).
// envName: el grupo 1 es el nombre de la variable; uno de configuración (URL, nombre, ruta) no es un secreto.
type secretRule struct {
	label     string
	re        *regexp.Regexp
	multiline bool
	group     int
	code      bool
	text      bool
	md        bool
	cmd       bool
	envName   bool
	files     func(string) bool
	notFiles  func(string) bool
}

func secret(label, pattern, flags string, group int, rule secretRule) secretRule {
	rule.label = label
	rule.re = jsre.Compile(pattern, flags)
	rule.multiline = strings.Contains(flags, "m")
	rule.group = group
	return rule
}

const privateKeyHeader = `-----BEGIN (?:RSA |EC |DSA |OPENSSH |ENCRYPTED )?PRIVATE KEY-----`

var secretRules = []secretRule{
	secret("clave privada", privateKeyHeader, "", 0, secretRule{md: true}),
	secret("clave privada", privateKeyHeader+`(?:\s|\\n|\\r)+[A-Za-z0-9+/]{20,}`, "", 0, secretRule{cmd: true}),
	secret("token de npm en .npmrc", `(?:^|:)_(?:authToken|auth|password)\s*=\s*(\S+)`, "m", 1, secretRule{code: true}),
	// Connection strings en cualquier orden: la clave después de un `;`, o al principio y pegada a un `;`
	// (sin espacios). No matchea código: una asignación entre propiedades ni una llamada a signal().
	secret("contraseña en connection string", `;[ \t]*(?:Password|Pwd)[ \t]*=[ \t]*([^;"'\s]+)`, "i", 1, secretRule{}),
	secret("contraseña en connection string", `(?:^|["'])(?:Password|Pwd)=([^;"'\s]+);`, "im", 1, secretRule{}),
	secret("contraseña en JSON", `"(?:Password|Pwd)"\s*:\s*"([^"]+)"`, "i", 1, secretRule{text: true}),
	// Literal en código: asignación de C#, propiedad de TS, con el valor entre comillas
	secret("contraseña o API key literal", `\b(?:Password|Pwd|ApiKey|Api_Key)\s*[:=]\s*["']([^"'\s]{8,})["']`, "i", 1,
		secretRule{code: true, notFiles: testFiles.MatchString}),
	secret("clave de Azure Storage", `AccountKey\s*=\s*([A-Za-z0-9+/=]{20,})`, "", 1, secretRule{cmd: true}),
	secret("clave de Service Bus / Event Hubs", `SharedAccessKey\s*=\s*([A-Za-z0-9+/=]{20,})`, "", 1, secretRule{cmd: true}),
	secret("client secret", `(?:client_?secret|clientsecret)["']?\s*[:=]\s*["']([^"']{8,})["']`, "i", 1, secretRule{code: true}),
	secret("access key de AWS", `\bAKIA[0-9A-Z]{16}\b`, "", 0, secretRule{md: true, cmd: true}),
	secret("token de GitHub", `\b(?:gh[pousr]_[A-Za-z0-9]{36,}|github_pat_\w{50,})`, "", 0, secretRule{md: true, cmd: true}),
	secret("token de Slack", `\bxox[abprs]-[A-Za-z0-9-]{10,}`, "", 0, secretRule{md: true, cmd: true}),
	secret("API key de Anthropic", `\bsk-ant-[A-Za-z0-9_-]{20,}`, "", 0, secretRule{md: true, cmd: true}),
	secret("clave de Stripe", `\b[sr]k_live_[A-Za-z0-9]{20,}`, "", 0, secretRule{md: true, cmd: true}),
	secret("API key de Google", `\bAIza[0-9A-Za-z_-]{35}\b`, "", 0, secretRule{md: true, cmd: true}),
	secret("firma SAS de Azure", `[?&]sig=([A-Za-z0-9%+/=]{30,})`, "", 1, secretRule{cmd: true}),
	secret("JWT literal", `\beyJ[\w-]{10,}\.eyJ[\w-]{10,}\.[\w-]{10,}`, "", 0, secretRule{notFiles: testFiles.MatchString, cmd: true}),
	// .env y similares: asignación sin comillas
	secret("secreto en archivo de entorno", `^[ \t]*(?:export[ \t]+)?`+envVarName+`[ \t]*=[ \t]*["']?([^\s#"']{8,})`, "m", 2,
		secretRule{envName: true, files: envFiles}),
}

// Clave fija y pública del emulador de Azure Storage (Azurite): no es un secreto
const azuriteKey = "Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw=="

var (
	markdownFile   = jsre.Compile(`\.(md|mdx)$`, "i")
	exampleValue   = jsre.Compile(`^(?:EXAMPLE|X)+$`, "i")
	exampleEnding  = jsre.Compile(`(?:EXAMPLE|X{8})$`, "i")
	urlOrPath      = jsre.Compile(`^(?:https?:\/\/|\/|[A-Za-z]:\\)`, "")
	lettersOnly    = jsre.Compile(`^[\p{L}\s.]+$`, "")
	bracketAtStart = jsre.Compile(`^[(\[]`, "")
)

func looksLikeSecret(value string, rule *secretRule) bool {
	// Un valor hecho solo de EXAMPLE o X es de documentación, igual que en las reglas sin grupo
	if placeholder.MatchString(value) || value == azuriteKey || exampleValue.MatchString(value) {
		return false
	}
	// En un .env, una URL o una ruta no es un secreto (la URL de un servicio, la carpeta de los secretos)
	if rule.envName && urlOrPath.MatchString(value) {
		return false
	}
	// Valor que empieza con `(` o `[`: un regex, no un secreto. En reglas que también matchean código,
	// cualquier `(` o `[` indica una llamada o un índice.
	if rule.code {
		if strings.ContainsAny(value, "([") {
			return false
		}
	} else if bracketAtStart.MatchString(value) {
		return false
	}
	return !(rule.text && lettersOnly.MatchString(value))
}

// Markdown trae ejemplos: solo las reglas de formato inconfundible. Un comando, solo las marcadas cmd
func skipRule(rule *secretRule, isMarkdown bool, file string, isCommand bool) bool {
	if isCommand {
		return !rule.cmd
	}
	if isMarkdown && !rule.md {
		return true
	}
	if rule.files != nil && !rule.files(file) {
		return true
	}
	return rule.notFiles != nil && rule.notFiles(file)
}

// subject es el texto donde se busca. JavaScript cuenta `{8,}` en unidades UTF-16, donde un carácter fuera
// del plano básico (un emoji) vale dos, y Go en caracteres. Para que una regla con un mínimo de largo detecte
// lo mismo, cada uno de esos caracteres se busca como dos U+FFFD; los valores se leen del texto original.
type subject struct {
	original string
	wide     string
	lines    string // wide con `\n` como único fin de línea, para las reglas con `^` por línea
	offsets  []int  // posición en original de cada byte de wide; nil si son el mismo texto
}

func newSubject(original string) *subject {
	s := &subject{original: original, wide: original}
	astral := false
	for i := 0; i < len(original); i++ {
		if original[i] >= 0xf0 {
			astral = true
			break
		}
	}
	if astral {
		var wide strings.Builder
		s.offsets = make([]int, 0, len(original)+len(original)/2)
		for i := 0; i < len(original); {
			r, size := utf8.DecodeRuneInString(original[i:])
			if r > 0xffff {
				wide.WriteString("\ufffd\ufffd")
				for j := 0; j < 6; j++ {
					s.offsets = append(s.offsets, i)
				}
			} else {
				wide.WriteString(original[i : i+size])
				for j := 0; j < size; j++ {
					s.offsets = append(s.offsets, i+j)
				}
			}
			i += size
		}
		s.offsets = append(s.offsets, len(original))
		s.wide = wide.String()
	}
	s.lines = jsre.LineNorm(s.wide)
	return s
}

// slice devuelve el texto original entre dos posiciones de wide.
func (s *subject) slice(from, to int) string {
	if from < 0 || to < 0 {
		return ""
	}
	if s.offsets == nil {
		return s.original[from:to]
	}
	return s.original[s.offsets[from]:s.offsets[to]]
}

func isSecretMatch(s *subject, match []int, rule *secretRule) bool {
	// Valores de ejemplo de la documentación oficial (terminan en EXAMPLE)
	if rule.group == 0 {
		return !exampleEnding.MatchString(s.slice(match[0], match[1]))
	}
	if rule.envName && envConfigName.MatchString(s.slice(match[2], match[3])) {
		return false
	}
	value := s.slice(match[2*rule.group], match[2*rule.group+1])
	if value != "" && (value[0] == '"' || value[0] == '\'') {
		value = value[1:]
	}
	return looksLikeSecret(value, rule)
}

// Todas las coincidencias: un placeholder antes no tapa un secreto real después
func ruleFindsSecret(s *subject, rule *secretRule) bool {
	where := s.wide
	if rule.multiline {
		where = s.lines
	}
	for _, match := range rule.re.FindAllStringSubmatchIndex(where, -1) {
		if isSecretMatch(s, match, rule) {
			return true
		}
	}
	return false
}

// findSecret devuelve el nombre de la regla que encontró un secreto, o "".
func findSecret(content, file string, isCommand bool) string {
	isMarkdown := markdownFile.MatchString(file)
	var s *subject
	for i := range secretRules {
		rule := &secretRules[i]
		if skipRule(rule, isMarkdown, file, isCommand) {
			continue
		}
		if s == nil {
			s = newSubject(content)
		}
		if ruleFindsSecret(s, rule) {
			return rule.label
		}
	}
	return ""
}

func newText(input *jsonx.Object) string {
	for _, key := range []string{"content", "new_source", "new_string"} { // new_source: NotebookEdit
		if value, ok := input.Value(key).(string); ok {
			return value
		}
	}
	edits, ok := input.Array("edits")
	if !ok {
		return ""
	}
	parts := make([]string, len(edits))
	for i, edit := range edits {
		if object, ok := edit.(*jsonx.Object); ok {
			parts[i] = jsText(object.Value("new_string"))
		}
	}
	return strings.Join(parts, "\n")
}

func guardSecrets(_ []string, stdin io.Reader, stdout io.Writer) int {
	event := readEvent(stdin)
	if event == nil {
		return 0
	}
	input := toolInput(event)
	file := jsText(input.Value("file_path"))
	if input.Value("file_path") == nil {
		file = jsText(input.Value("notebook_path"))
	}
	// Bash y PowerShell traen `command` en vez de un archivo
	command, isCommand := input.Value("command").(string)
	// WebFetch y WebSearch: lo que sale de la máquina es la URL, el prompt o la búsqueda
	web := ""
	if !isCommand && file == "" {
		var parts []string
		for _, key := range []string{"url", "prompt", "query"} {
			if value, ok := input.Value(key).(string); ok {
				parts = append(parts, value)
			}
		}
		web = strings.Join(parts, "\n")
	}
	outbound := web
	if isCommand {
		outbound = command
	}
	var label string
	if outbound != "" {
		label = findSecret(outbound, "", true)
	} else {
		label = findSecret(newText(input), file, false)
	}
	if label == "" {
		return 0
	}
	where, instead := "el cambio en el archivo", "No lo escribas en el repo"
	switch {
	case isCommand:
		where, instead = "el comando", "No lo pases por la terminal"
	case web != "":
		where, instead = "el pedido web", "No lo mandes a un sitio ni a un buscador"
	case file != "":
		where = "el cambio en " + file
	}
	reason := "guard-secrets: " + where + " trae un posible secreto (" + label + "). " +
		instead + ": usá una variable de entorno, user-secrets, Key Vault o la variable secreta del pipeline, " +
		"y dejá un placeholder como ${VARIABLE}. Si es un falso positivo, avisale al usuario."
	io.WriteString(stdout, jsonx.Compact(jsonx.Obj("hookSpecificOutput", jsonx.Obj(
		"hookEventName", "PreToolUse",
		"permissionDecision", "deny",
		"permissionDecisionReason", reason,
	))))
	return 0
}
