package review

import (
	"math"
	"regexp"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// The receipt keeps the command that verified the change, without the values shaped like secrets: arguments
// (--api-key v, /p:Password=v), assignments (TOKEN=v, Password = v;), headers (Authorization, X-Api-Key),
// user:password and tokens of a known format. The name must close the argument: --password-stdin or
// --secret-file do not carry a secret. A quoted value is covered up to the closing quote, or to the
// end if it does not close; an unquoted one ends at the first space.
// Also the password of -p in docker login and az login, of -p attached in mysql, mysqldump and mysqladmin, of
// -P in sqlcmd, osql and bcp, and the key and value of dotnet user-secrets set (redactByProgram).
// It is a reduction, not a guarantee: -p value in another program, or a positional secret of another command, are not
// recognized (there -p is usually a port or a project). Two commands that differ only in the value end up
// with the same text and count as the same verification: the last run applies. Telling them apart would require
// storing something derived from the secret.
//
// The rules are written with JavaScript syntax (jsre). Go's engine has no lookahead or
// lookbehind: where the original rule used them, here a function walks the text by hand.
const (
	secretName = `(?:api[-_]?key|password|pwd|token|secret)`
	// A value in quotes (double, also escaped, or single) or without quotes
	quotedValue = `\\?"(?:\\.|[^"\\])*(?:"|$)|'[^']*(?:'|$)`
	secretValue = `(?:` + quotedValue + `|[^\s;&]*[^\s;&"'])`
	// The same value when attached to the `=`: it does not start with another `=` (`==` is a comparison)
	valueAfterEqual = `(?:` + quotedValue + `|[^\s;&=][^\s;&]*[^\s;&"']|[^\s;&"'=])`
	assigned        = `(\b\w*` + secretName + `\s*=)`
)

// Inside a double-quoted string ("Server=a;Password=v 1;") the value may carry spaces: it is
// covered up to the ; or the quote. Quotes are counted only once, left to right.
var quotedAssignment = jsre.Compile(assigned+`(?:(\s+)[^;&"'\\\s]|[^;&"'\\\s=])[^;"\\]*`, "i")

// unescapedQuotes counts the double quotes that have no backslash in front.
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
		name := match[3] // up to the `=`, or up to the spaces that follow it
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

// Secrets that depend on the program. The flag is searched in the whole command, from where the
// program appears, without looking at quotes or separators: so it is not hidden by a `;` in quotes, a Windows path
// ending in \" ("C:\dir\"), a continued line or another program in front (docker exec db sqlcmd -P v).
// The cost is covering too much (docker login ... && docker run -p 80:80 keeps -p ***); leaving it in view, no.
// A value: text without spaces, with its quoted stretches and its escaped characters (\ or backtick,
// also the newline of a continued line). \" always counts as an escaped quote and an unclosed quote
// runs to the end: it is the longest reading. A stretch between two \" (bash -c "sqlcmd -P \"a b\"") is also
// part of the value. Outside quotes, ^ also escapes (cmd: ^&, ^ + newline). It ends at & or |; a ; stuck in
// the middle (value;other) does not cut it.
const escaped = `[\\\x60](?:\r\n|[\s\S]|$)`

var token = jsre.Compile(`^(?:\\"[^"\r\n]*\\"|`+escaped+`|"(?:`+escaped+`|[^"\\\x60])*(?:"|$)|'[^']*(?:'|$)|\^(?:\r\n|[\s\S]|$)|[^\s"'\\\x60&|^])+`, "")

// What is left of a value that started inside double quotes ("-pvalue with spaces"), up to the closing one
var insideDouble = jsre.Compile(`^(?:`+escaped+`|[^"\\\x60])*`, "")

// tokenAt returns where the value that starts at at ends, or -1 if none starts there.
func tokenAt(text string, at int) int {
	found := token.FindStringIndex(text[at:])
	if found == nil {
		return -1
	}
	return at + found[1]
}

// insideAt returns where what is left of a value that started inside that quote ends.
func insideAt(text string, at int, quote string) int {
	if quote == `"` {
		return at + insideDouble.FindStringIndex(text[at:])[1]
	}
	if end := strings.IndexByte(text[at:], '\''); end >= 0 {
		return at + end
	}
	return len(text)
}

// gapAt skips the spaces inside a single command: a continued line (\, backtick or cmd's ^)
// counts, a lone newline does not.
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

// The ; that ends an unquoted value is kept: it separates the next command
func ending(value string) string {
	return value[len(strings.TrimRight(value, ";")):]
}

// What follows the flag is another option (-Q, --server), not the password
var isOption = jsre.Compile(`^(?:-[A-Za-z]|--[A-Za-z][\w-]*)$`, "")

// wordEnd says whether a command word ends at at: a space, \, backtick, ) or }, or the end.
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

// -P in sqlcmd, osql and bcp, and -p after `login` in docker and az: the value is attached or separate. In mysql
// only attached: a bare -p asks for the password at the keyboard (what follows is the database) and -P is the port.
// The program: it is not part of another word (my-sqlcmd, mysql:8) and may carry a path, .exe or quotes
func program(names string) *regexp.Regexp {
	return jsre.Compile(`(?:`+names+`)(?:\.(?:exe|cmd|bat))?["']?(?:[\s\\\x60)}]|$)`, "i")
}

var (
	sqlProgram    = program("sqlcmd|osql|bcp")
	mysqlProgram  = program("mysql|mysqldump|mysqladmin")
	loginProgram  = program("docker|az")
	dotnetProgram = program("dotnet")
	loginWord     = jsre.Compile(`[\s"']login["']?(?:[\s\\\x60)}]|$)`, "i")
	// The flag, or <<< (docker login --password-stdin <<< value). A flag at the start of the text is looked at separately
	flag = jsre.Compile(`([\s"'])-([pP])|<<<[ \t]*`, "")
)

// never is the index of something that does not appear: no position in the text exceeds it.
const never = math.MaxInt

// programIndex returns where the program first appears, or never.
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

// nextFlag looks for the flag from from: where the match starts and ends, the character that precedes it
// (empty at the start of the text) and its letter (empty if it is <<<).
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
		quote := "" // the value started inside this quote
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
			// The flag may come in quotes, alone ('-p') or with the value ("-pvalue with spaces")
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

// dotnet user-secrets [options] set [options] <key> <value>: the key and the value are covered (they are
// positional); what remains are the command's options, the value of those that carry one and the redirections with their
// target. Any other argument is covered, also one that starts with a dash. After `--` everything is
// positional. It walks up to the newline, & or | (or a loose ; or one at the end of an argument). If the
// value comes in through a heredoc (<<EOF), its body is covered. It applies from where dotnet appears in the command.
var (
	userSecretsWord = jsre.Compile(`user-secrets`, "i")
	optionWithValue = jsre.Compile(`^(?:-p|--project|-c|--configuration|--id)$`, "")
	knownOption     = jsre.Compile(`^(?:(?:-p|--project|-c|--configuration|--id)(?:[=:].*)?|-v|--verbose|-\?|-h|--help)$`, "")
)

// userSecretsAt looks for `user-secrets` as a word from from and returns where it ends, or -1.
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

// redirectionAt recognizes a redirection (>, >>, 2>&1, <, <<, &>) at at and returns where it ends, or -1.
// <<< is not a redirection to a file: what follows may be the value.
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

// unquoted removes the quote that opens and the one that closes the argument.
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

// heredocEnd returns where the body of a heredoc that starts at body ends: right before the newline of the
// line that is only the label (with tabs in front if it is <<-). Without a closing, the end of the text.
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
			// The value of an option (--project set) is not the subcommand, nor the key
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

// JSON or header key: with quotes, also without a space after the colon ({"token":"v"}). The
// name starts where the word starts (letters, digits, _ and -), not in the middle.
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
