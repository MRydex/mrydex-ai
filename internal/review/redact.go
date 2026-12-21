package review

import (
	"math"
	"regexp"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// El recibo guarda el comando que verificó el cambio, sin los valores con forma de secreto: argumentos
// (--api-key v, /p:Password=v), asignaciones (TOKEN=v, Password = v;), cabeceras (Authorization, X-Api-Key),
// usuario:clave y tokens de formato conocido. El nombre tiene que cerrar el argumento: --password-stdin o
// --secret-file no llevan un secreto. Un valor entre comillas se tapa hasta la comilla de cierre, o hasta el
// final si no cierra; uno sin comillas termina en el primer espacio.
// También la contraseña de -p en docker login y az login, de -p pegada en mysql, mysqldump y mysqladmin, de
// -P en sqlcmd, osql y bcp, y la clave y el valor de dotnet user-secrets set (redactByProgram).
// Es una reducción, no una garantía: -p valor en otro programa, o un secreto posicional de otro comando, no
// se reconocen (ahí -p suele ser un puerto o un proyecto). Dos comandos que solo difieren en el valor quedan
// con el mismo texto y cuentan como la misma verificación: vale la última corrida. Distinguirlos pediría
// guardar algo derivado del secreto.
//
// Las reglas se escriben con la sintaxis de JavaScript (jsre). El motor de Go no tiene lookahead ni
// lookbehind: donde la regla original los usaba, acá hay una función que recorre el texto a mano.
const (
	secretName = `(?:api[-_]?key|password|pwd|token|secret)`
	// Un valor entre comillas (dobles, también escapadas, o simples) o sin comillas
	quotedValue = `\\?"(?:\\.|[^"\\])*(?:"|$)|'[^']*(?:'|$)`
	secretValue = `(?:` + quotedValue + `|[^\s;&]*[^\s;&"'])`
	// El mismo valor cuando va pegado al `=`: no empieza con otro `=` (`==` es una comparación)
	valueAfterEqual = `(?:` + quotedValue + `|[^\s;&=][^\s;&]*[^\s;&"']|[^\s;&"'=])`
	assigned        = `(\b\w*` + secretName + `\s*=)`
)

// Dentro de una cadena entre comillas dobles ("Server=a;Password=v 1;") el valor puede traer espacios: se
// tapa hasta el ; o la comilla. Las comillas se cuentan una sola vez, de izquierda a derecha.
var quotedAssignment = jsre.Compile(assigned+`(?:(\s+)[^;&"'\\\s]|[^;&"'\\\s=])[^;"\\]*`, "i")

// unescapedQuotes cuenta las comillas dobles que no tienen una barra invertida delante.
func unescapedQuotes(text string) int {
	count := 0
	for i := 0; i < len(text); i++ {
		if text[i] == '"' && (i == 0 || text[i-1] != '\\') {
			count++
		}
	}
	return count
}

func redactQuotedAssignments(text string) string {
	matches := quotedAssignment.FindAllStringSubmatchIndex(text, -1)
	if matches == nil {
		return text
	}
	var out strings.Builder
	from, pos := 0, 0
	inside := false
	for _, match := range matches {
		if unescapedQuotes(text[from:match[0]])%2 == 1 {
			inside = !inside
		}
		from = match[0]
		if !inside {
			continue
		}
		name := match[3] // hasta el `=`, o hasta los espacios que lo siguen
		if match[5] >= 0 {
			name = match[5]
		}
		out.WriteString(text[pos:name])
		out.WriteString("***")
		pos = match[1]
	}
	out.WriteString(text[pos:])
	return out.String()
}

// Secretos que dependen del programa. La bandera se busca en todo el comando, desde donde aparece el
// programa, sin mirar comillas ni separadores: así no la esconden un `;` entre comillas, una ruta de Windows
// que termina en \" ("C:\dir\"), una línea continuada ni otro programa delante (docker exec db sqlcmd -P v).
// El costo es tapar de más (docker login ... && docker run -p 80:80 guarda -p ***); dejar a la vista, no.
// Un valor: texto sin espacios, con sus tramos entre comillas y sus caracteres escapados (\ o acento grave,
// también el salto de una línea continuada). \" siempre cuenta como comilla escapada y una comilla sin cerrar
// llega al final: es la lectura más larga. Un tramo entre dos \" (bash -c "sqlcmd -P \"a b\"") también es
// parte del valor. Fuera de comillas, ^ también escapa (cmd: ^&, ^ + salto). Termina en & o |; un ; pegado en
// medio (valor;otro) no lo corta.
const escaped = `[\\\x60](?:\r\n|[\s\S]|$)`

var token = jsre.Compile(`^(?:\\"[^"\r\n]*\\"|`+escaped+`|"(?:`+escaped+`|[^"\\\x60])*(?:"|$)|'[^']*(?:'|$)|\^(?:\r\n|[\s\S]|$)|[^\s"'\\\x60&|^])+`, "")

// Lo que queda de un valor que empezó dentro de comillas dobles ("-pvalor con espacios"), hasta la de cierre
var insideDouble = jsre.Compile(`^(?:`+escaped+`|[^"\\\x60])*`, "")

// tokenAt devuelve dónde termina el valor que empieza en at, o -1 si ahí no empieza ninguno.
func tokenAt(text string, at int) int {
	found := token.FindStringIndex(text[at:])
	if found == nil {
		return -1
	}
	return at + found[1]
}

// insideAt devuelve dónde termina lo que queda de un valor que empezó dentro de esa comilla.
func insideAt(text string, at int, quote string) int {
	if quote == `"` {
		return at + insideDouble.FindStringIndex(text[at:])[1]
	}
	if end := strings.IndexByte(text[at:], '\''); end >= 0 {
		return at + end
	}
	return len(text)
}

// gapAt saltea los espacios dentro de un mismo comando: una línea continuada (\, acento grave o ^ de cmd)
// cuenta, un salto de línea solo no.
func gapAt(text string, at int) int {
	for at < len(text) {
		c := text[at]
		if c == ' ' || c == '\t' {
			at++
			continue
		}
		if c != '\\' && c != '`' && c != '^' {
			break
		}
		rest := text[at+1:]
		if strings.HasPrefix(rest, "\n") {
			at += 2
		} else if strings.HasPrefix(rest, "\r\n") {
			at += 3
		} else {
			break
		}
	}
	return at
}

// El ; con que termina un valor sin comillas se conserva: separa el comando siguiente
func ending(value string) string {
	return value[len(strings.TrimRight(value, ";")):]
}

// Lo que sigue a la bandera es otra opción (-Q, --server), no la contraseña
var isOption = jsre.Compile(`^(?:-[A-Za-z]|--[A-Za-z][\w-]*)$`, "")

// wordEnd dice si en at termina una palabra del comando: un espacio, \, acento grave, ) o }, o el final.
func wordEnd(text string, at int) bool {
	if at >= len(text) {
		return true
	}
	switch text[at] {
	case '\\', '`', ')', '}':
		return true
	}
	return jsre.SpaceAt(text, at)
}

// -P en sqlcmd, osql y bcp, y -p después de `login` en docker y az: el valor va pegado o separado. En mysql
// solo pegado: -p suelto pide la clave por teclado (lo que sigue es la base) y -P es el puerto.
// El programa: no es parte de otra palabra (mi-sqlcmd, mysql:8) y puede traer ruta, .exe o comillas
func program(names string) *regexp.Regexp {
	return jsre.Compile(`(?:`+names+`)(?:\.(?:exe|cmd|bat))?["']?(?:[\s\\\x60)}]|$)`, "i")
}

var (
	sqlProgram    = program("sqlcmd|osql|bcp")
	mysqlProgram  = program("mysql|mysqldump|mysqladmin")
	loginProgram  = program("docker|az")
	dotnetProgram = program("dotnet")
	loginWord     = jsre.Compile(`[\s"']login["']?(?:[\s\\\x60)}]|$)`, "i")
	// La bandera, o <<< (docker login --password-stdin <<< valor). La bandera al principio del texto se mira aparte
	flag = jsre.Compile(`([\s"'])-([pP])|<<<[ \t]*`, "")
)

// never es el índice de algo que no aparece: ninguna posición del texto lo supera.
const never = math.MaxInt

// programIndex devuelve dónde aparece el programa por primera vez, o never.
func programIndex(names *regexp.Regexp, text string) int {
	for from := 0; from < len(text); {
		found := names.FindStringIndex(text[from:])
		if found == nil {
			break
		}
		start := from + found[0]
		if start == 0 || !(isWordByte(text[start-1]) || text[start-1] == '.' || text[start-1] == '-') {
			return start
		}
		from = start + 1
	}
	return never
}

func loginIndex(text string) int {
	from := programIndex(loginProgram, text)
	if from == never {
		return never
	}
	found := loginWord.FindStringIndex(text[from:])
	if found == nil {
		return never
	}
	return from + found[0]
}

// nextFlag busca la bandera desde from: dónde empieza y termina la coincidencia, el carácter que la precede
// (vacío al principio del texto) y su letra (vacía si es <<<).
func nextFlag(text string, from int) (start, end int, before, letter string, ok bool) {
	if from == 0 && len(text) >= 2 && text[0] == '-' && (text[1] == 'p' || text[1] == 'P') {
		return 0, 2, "", text[1:2], true
	}
	found := flag.FindStringSubmatchIndex(text[from:])
	if found == nil {
		return 0, 0, "", "", false
	}
	if found[4] >= 0 {
		before, letter = text[from+found[2]:from+found[3]], text[from+found[4]:from+found[5]]
	}
	return from + found[0], from + found[1], before, letter, true
}

func redactPasswordFlags(text string) string {
	sql := programIndex(sqlProgram, text)
	mysql := programIndex(mysqlProgram, text)
	login := loginIndex(text)
	if sql == never && mysql == never && login == never {
		return text
	}
	var out strings.Builder
	pos, next := 0, 0
	for {
		index, start, before, letter, ok := nextFlag(text, next)
		if !ok {
			break
		}
		next = start
		quote := "" // el valor empezó dentro de esta comilla
		if letter == "" {
			if index < login {
				continue
			}
		} else {
			program := login
			if letter == "P" {
				program = sql
			}
			spaced := index > program
			if !spaced && !(letter == "p" && index > mysql) {
				continue
			}
			// La bandera puede venir entre comillas, sola ('-p') o con el valor ("-pvalor con espacios")
			if before == `"` || before == `'` {
				quote = before
			}
			alone := quote != "" && strings.HasPrefix(text[start:], quote)
			if alone {
				start++
			}
			if start >= len(text) || jsre.SpaceAt(text, start) {
				gap := gapAt(text, start)
				if !spaced || gap == start {
					continue
				}
				start = gap
				quote = ""
			} else if alone {
				quote = ""
			}
		}
		end := 0
		if quote != "" {
			end = insideAt(text, start, quote)
		} else {
			end = tokenAt(text, start)
		}
		if end <= start || (letter != "" && quote == "" && isOption.MatchString(text[start:end])) {
			continue
		}
		out.WriteString(text[pos:start])
		out.WriteString("***")
		if quote == "" {
			out.WriteString(ending(text[start:end]))
		}
		pos, next = end, end
	}
	out.WriteString(text[pos:])
	return out.String()
}

// dotnet user-secrets [opciones] set [opciones] <clave> <valor>: se tapan la clave y el valor (son
// posicionales); quedan las opciones del comando, el valor de las que lo llevan y las redirecciones con su
// destino. Cualquier otro argumento se tapa, también uno que empieza con guion. Después de `--` todo es
// posicional. Se recorre hasta el salto de línea, & o | (o un ; suelto o al final de un argumento). Si el
// valor entra por un heredoc (<<EOF), se tapa su cuerpo. Vale desde donde aparece dotnet en el comando.
var (
	userSecretsWord = jsre.Compile(`user-secrets`, "i")
	optionWithValue = jsre.Compile(`^(?:-p|--project|-c|--configuration|--id)$`, "")
	knownOption     = jsre.Compile(`^(?:(?:-p|--project|-c|--configuration|--id)(?:[=:].*)?|-v|--verbose|-\?|-h|--help)$`, "")
)

// userSecretsAt busca `user-secrets` como palabra desde from y devuelve dónde termina, o -1.
func userSecretsAt(text string, from int) int {
	for from < len(text) {
		found := userSecretsWord.FindStringIndex(text[from:])
		if found == nil {
			break
		}
		start, end := from+found[0], from+found[1]
		if start == 0 || !(isWordByte(text[start-1]) || text[start-1] == '.') {
			if end < len(text) && (text[end] == '"' || text[end] == '\'') && wordEnd(text, end+1) {
				return end + 1
			}
			if wordEnd(text, end) {
				return end
			}
		}
		from = start + 1
	}
	return -1
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// redirectionAt reconoce una redirección (>, >>, 2>&1, <, <<, &>) en at y devuelve dónde termina, o -1.
// <<< no es una redirección a un archivo: lo que sigue puede ser el valor.
func redirectionAt(text string, at int) int {
	i := at
	for i < len(text) && isDigit(text[i]) {
		i++
	}
	rest := text[i:]
	switch {
	case strings.HasPrefix(rest, ">"):
		i++
		if strings.HasPrefix(text[i:], ">") {
			i++
		}
	case strings.HasPrefix(rest, "<") && !strings.HasPrefix(rest, "<<<"):
		i++
		if strings.HasPrefix(text[i:], "<") {
			i++
		}
	default:
		rest = text[at:]
		if strings.HasPrefix(rest, "&>>") {
			return at + 3
		}
		if strings.HasPrefix(rest, "&>") {
			return at + 2
		}
		return -1
	}
	if strings.HasPrefix(text[i:], "&") {
		i++
		for i < len(text) && isDigit(text[i]) {
			i++
		}
	}
	return i
}

func asciiLower(text string) string {
	out := []byte(text)
	for i, c := range out {
		if c >= 'A' && c <= 'Z' {
			out[i] = c + 'a' - 'A'
		}
	}
	return string(out)
}

func isQuote(c byte) bool { return c == '"' || c == '\'' }

// unquoted quita la comilla que abre y la que cierra el argumento.
func unquoted(argument string) string {
	if argument != "" && isQuote(argument[0]) {
		argument = argument[1:]
	}
	if argument != "" && isQuote(argument[len(argument)-1]) {
		argument = argument[:len(argument)-1]
	}
	return argument
}

var heredocMarks = strings.NewReplacer(`"`, "", `'`, "", `;`, "")

// heredocEnd devuelve dónde termina el cuerpo de un heredoc que empieza en body: justo antes del salto de la
// línea que es solo la etiqueta (con tabuladores delante si es <<-). Sin cierre, el final del texto.
func heredocEnd(text string, body int, tag string, tabs bool) int {
	for line := body; line < len(text); {
		next := strings.IndexByte(text[line:], '\n')
		end := len(text)
		if next >= 0 {
			end = line + next
		}
		content := strings.TrimSuffix(text[line:end], "\r")
		if tabs {
			content = strings.TrimLeft(content, "\t")
		}
		if content == tag {
			if line >= 2 && text[line-2] == '\r' {
				return line - 2
			}
			return line - 1
		}
		if next < 0 {
			break
		}
		line = end + 1
	}
	return len(text)
}

func redactUserSecrets(text string) string {
	next := programIndex(dotnetProgram, text)
	if next == never {
		return text
	}
	var out strings.Builder
	pos := 0
	for {
		at := userSecretsAt(text, next)
		if at < 0 {
			break
		}
		isSet, keep, positional, heredoc, tabs := false, false, false, false, false
		tag := ""
		for {
			at = gapAt(text, at)
			if end := redirectionAt(text, at); end >= 0 {
				last := text[end-1]
				keep = last == '<' || last == '>'
				heredoc = strings.HasSuffix(text[at:end], "<<")
				at = end
				continue
			}
			end := tokenAt(text, at)
			if end < 0 || text[at:end] == ";" {
				break
			}
			start, argument := at, text[at:end]
			at = end
			// El valor de una opción (--project set) no es el subcomando, ni la clave
			switch {
			case keep:
				keep = false
				if heredoc {
					tabs = strings.HasPrefix(argument, "-")
					tag = heredocMarks.Replace(strings.TrimPrefix(argument, "-"))
				}
				heredoc = false
			case !isSet:
				isSet = asciiLower(unquoted(argument)) == "set"
				keep = optionWithValue.MatchString(argument)
			case !positional && argument == "--":
				positional = true
			case !positional && knownOption.MatchString(argument):
				keep = optionWithValue.MatchString(argument)
			default:
				out.WriteString(text[pos:start])
				out.WriteString("***")
				out.WriteString(ending(argument))
				pos = at
			}
			if strings.HasSuffix(argument, ";") {
				break
			}
		}
		if tag != "" {
			if newline := strings.IndexByte(text[at:], '\n'); newline >= 0 {
				body := at + newline + 1
				at = heredocEnd(text, body, tag, tabs)
				if at > body {
					out.WriteString(text[pos:body])
					out.WriteString("***")
					pos = at
				}
			}
		}
		next = at
	}
	out.WriteString(text[pos:])
	return out.String()
}

type redaction struct {
	pattern *regexp.Regexp
	to      string
}

var redactions = []redaction{
	{jsre.Compile(`((?:^|\s)(?:--?|/)[\w:.-]*`+secretName+`(?:[ =]+|:\s*))`+secretValue, "i"), "${1}***"},
	{jsre.Compile(assigned+`(?:(\s+)`+secretValue+`|`+valueAfterEqual+`)`, "i"), "${1}${2}***"},
	{jsre.Compile(`(\bAuthorization\\?["']?\s*[:=]\s*(?:\\?["'])?(?:[A-Za-z]+\s+)?)[^\s"'\\]+`, "i"), "${1}***"},
	{jsre.Compile(`\b(Bearer|Basic)\s+[\w.~+/=-]+`, "i"), "${1} ***"},
	{jsre.Compile(`(:\/\/[^/\s:@]+:)[^@\s]+@`, ""), "${1}***@"},
	{jsre.Compile(`(\s-u\s+[^\s:]+:)\S+`, ""), "${1}***"},
	{jsre.Compile(`\b(?:gh[pousr]_[A-Za-z0-9]{36,}|github_pat_\w{50,}|sk-ant-[\w-]{20,}|AKIA[0-9A-Z]{16}|xox[abprs]-[A-Za-z0-9-]{10,}|[sr]k_live_[A-Za-z0-9]{20,}|AIza[\w-]{35}|eyJ[\w-]{10,}\.eyJ[\w-]{10,}\.[\w-]{10,})`, ""), "***"},
}

// Clave de JSON o de cabecera: con comillas, también sin espacio tras los dos puntos ({"token":"v"}). El
// nombre empieza donde empieza la palabra (letras, dígitos, _ y -), no en el medio.
var keyed = jsre.Compile(`^([\w-]*`+secretName+`(?:\\?["']\s*:\s*|:\s+))`+secretValue, "i")

func isKeyByte(c byte) bool { return isWordByte(c) || c == '-' }

func redactKeyed(text string) string {
	var out strings.Builder
	pos := 0
	for i := 0; i < len(text); {
		if !isKeyByte(text[i]) {
			i++
			continue
		}
		if i == 0 || !isKeyByte(text[i-1]) {
			if found := keyed.FindStringSubmatchIndex(text[i:]); found != nil {
				out.WriteString(text[pos : i+found[3]])
				out.WriteString("***")
				pos = i + found[1]
				i = pos
				continue
			}
		}
		for i < len(text) && isKeyByte(text[i]) {
			i++
		}
	}
	if pos == 0 {
		return text
	}
	out.WriteString(text[pos:])
	return out.String()
}

func redact(command string) string {
	text := redactQuotedAssignments(redactPasswordFlags(redactUserSecrets(command)))
	for i, each := range redactions {
		if i == 2 {
			text = redactKeyed(text)
		}
		text = each.pattern.ReplaceAllString(text, each.to)
	}
	return text
}
