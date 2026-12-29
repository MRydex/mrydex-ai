package hooks

import (
	"io"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// PreToolUse hook (Edit | Write | MultiEdit | NotebookEdit | Bash | PowerShell | WebFetch | WebSearch),
// shared by the skills: blocks writing secrets to repo files (§15 front, §11 back), to
// terminal commands and to what goes out to the web.
// Checks only the new text. In Markdown (the references carry examples) and in commands, only unmistakable
// formats. Ignores values that are placeholders (`${VAR}`, `<value>`, `#{token}#`, `__VAR__`, `{{var}}`,
// `{0}`, `%VAR%`).

// `{0}` / `{host}` cover string.Format and C# interpolation; `%VAR%`, Windows variables
var placeholder = jsre.Compile(`^(\$\{|\$\(|<|#\{|__|\{\{|\{[\w.:]+\}|%[A-Za-z_]\w*%|\*{3})`, "")

// Tests with sample data
var testFiles = jsre.Compile(`(?:\.(?:test|spec)\.[jt]sx?|Tests?\.cs)$|[\\/](?:tests?|__tests__|fixtures?)[\\/]`, "i")

var configFiles = jsre.Compile(`\.(?:ini|cfg|conf|properties|toml)$`, "i")

// envFiles: `.env`, `.env.local` (not `.env.example`) and configuration files.
// In JavaScript: /(?:^|[\\/])\.env(?:\.(?!example|sample|template)[\w.-]+)?$/i plus configFiles.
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

// Variable name (group 1) and unquoted value (group 2) of a .env assignment
const envVarName = `([A-Z0-9_]*(?:SECRET|TOKEN|API_?KEY|PASSWORD)[A-Z0-9_]*)`

// Configuration variable (URL, name, path, duration), not a secret
var envConfigName = jsre.Compile(`_(?:URL|URI|NAME|FILE|PATH|DIR|TTL|ENDPOINT|ISSUER|AUDIENCE|TYPE|HEADER|EXPIRATION|LIFETIME)$`, "")

// secretRule is a rule: description, expression and group with the value (0 = the whole match is not checked as a
// placeholder).
// code: the rule also matches code, so `(` or `[` in the value indicates code or a regex, not a secret.
// text: a value made only of letters and spaces is UI text (a field's label), not a secret.
// md: unmistakable format of a real secret; also checked in Markdown (README, docs).
// cmd: also checked in terminal commands. The private key requires the body as well as the header:
// searching for the header with grep is a legitimate command.
// files: the rule applies only to those files. notFiles: it does not apply to those (tests with sample data).
// envName: group 1 is the variable name; a configuration one (URL, name, path) is not a secret.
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
	secret("private key", privateKeyHeader, "", 0, secretRule{md: true}),
	secret("private key", privateKeyHeader+`(?:\s|\\n|\\r)+[A-Za-z0-9+/]{20,}`, "", 0, secretRule{cmd: true}),
	secret("npm token in .npmrc", `(?:^|:)_(?:authToken|auth|password)\s*=\s*(\S+)`, "m", 1, secretRule{code: true}),
	// Connection strings in any order: the key after a `;`, or at the start and attached to a `;`
	// (no spaces). It does not match code: an assignment between properties or a call to signal().
	secret("password in connection string", `;[ \t]*(?:Password|Pwd)[ \t]*=[ \t]*([^;"'\s]+)`, "i", 1, secretRule{}),
	secret("password in connection string", `(?:^|["'])(?:Password|Pwd)=([^;"'\s]+);`, "im", 1, secretRule{}),
	secret("password in JSON", `"(?:Password|Pwd)"\s*:\s*"([^"]+)"`, "i", 1, secretRule{text: true}),
	// Literal in code: C# assignment, TS property, with the value in quotes
	secret("literal password or API key", `\b(?:Password|Pwd|ApiKey|Api_Key)\s*[:=]\s*["']([^"'\s]{8,})["']`, "i", 1,
		secretRule{code: true, notFiles: testFiles.MatchString}),
	secret("Azure Storage key", `AccountKey\s*=\s*([A-Za-z0-9+/=]{20,})`, "", 1, secretRule{cmd: true}),
	secret("Service Bus / Event Hubs key", `SharedAccessKey\s*=\s*([A-Za-z0-9+/=]{20,})`, "", 1, secretRule{cmd: true}),
	secret("client secret", `(?:client_?secret|clientsecret)["']?\s*[:=]\s*["']([^"']{8,})["']`, "i", 1, secretRule{code: true}),
	secret("AWS access key", `\bAKIA[0-9A-Z]{16}\b`, "", 0, secretRule{md: true, cmd: true}),
	secret("GitHub token", `\b(?:gh[pousr]_[A-Za-z0-9]{36,}|github_pat_\w{50,})`, "", 0, secretRule{md: true, cmd: true}),
	secret("Slack token", `\bxox[abprs]-[A-Za-z0-9-]{10,}`, "", 0, secretRule{md: true, cmd: true}),
	secret("Anthropic API key", `\bsk-ant-[A-Za-z0-9_-]{20,}`, "", 0, secretRule{md: true, cmd: true}),
	secret("Stripe key", `\b[sr]k_live_[A-Za-z0-9]{20,}`, "", 0, secretRule{md: true, cmd: true}),
	secret("Google API key", `\bAIza[0-9A-Za-z_-]{35}\b`, "", 0, secretRule{md: true, cmd: true}),
	secret("Azure SAS signature", `[?&]sig=([A-Za-z0-9%+/=]{30,})`, "", 1, secretRule{cmd: true}),
	secret("literal JWT", `\beyJ[\w-]{10,}\.eyJ[\w-]{10,}\.[\w-]{10,}`, "", 0, secretRule{notFiles: testFiles.MatchString, cmd: true}),
	// .env and similar: unquoted assignment
	secret("secret in env file", `^[ \t]*(?:export[ \t]+)?`+envVarName+`[ \t]*=[ \t]*["']?([^\s#"']{8,})`, "m", 2,
		secretRule{envName: true, files: envFiles}),
}

// Fixed, public key of the Azure Storage emulator (Azurite): it is not a secret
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
	// A value made only of EXAMPLE or X is documentation, same as in the rules without a group
	if placeholder.MatchString(value) || value == azuriteKey || exampleValue.MatchString(value) {
		return false
	}
	// In a .env, a URL or a path is not a secret (a service's URL, the secrets folder)
	if rule.envName && urlOrPath.MatchString(value) {
		return false
	}
	// Value that starts with `(` or `[`: a regex, not a secret. In rules that also match code,
	// any `(` or `[` indicates a call or an index.
	if rule.code {
		if strings.ContainsAny(value, "([") {
			return false
		}
	} else if bracketAtStart.MatchString(value) {
		return false
	}
	return !(rule.text && lettersOnly.MatchString(value))
}

// Markdown carries examples: only the unmistakable-format rules. A command, only those marked cmd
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

// subject is the text to search. JavaScript counts `{8,}` in UTF-16 units, where a character outside
// the basic plane (an emoji) is worth two, and Go counts characters. So that a rule with a minimum length detects
// the same, each of those characters is searched as two U+FFFD; the values are read from the original text.
type subject struct {
	original string
	wide     string
	lines    string // wide with `\n` as the only line ending, for the rules with `^` per line
	offsets  []int  // position in original of each byte of wide; nil if they are the same text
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

// slice returns the original text between two positions of wide.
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
	// Example values from the official documentation (they end in EXAMPLE)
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

// All the matches: a placeholder before does not hide a real secret after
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

// findSecret returns the name of the rule that found a secret, or "".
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
	// Bash and PowerShell carry `command` instead of a file
	command, isCommand := input.Value("command").(string)
	// WebFetch and WebSearch: what leaves the machine is the URL, the prompt or the search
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
	where, instead := "the change in the file", "Do not write it to the repo"
	switch {
	case isCommand:
		where, instead = "the command", "Do not pass it through the terminal"
	case web != "":
		where, instead = "the web request", "Do not send it to a site or a search engine"
	case file != "":
		where = "the change in " + file
	}
	reason := "guard-secrets: " + where + " contains a possible secret (" + label + "). " +
		instead + ": use an environment variable, user-secrets, Key Vault or the pipeline secret variable, " +
		"and leave a placeholder like ${VARIABLE}. If it is a false positive, tell the user."
	io.WriteString(stdout, jsonx.Compact(jsonx.Obj("hookSpecificOutput", jsonx.Obj(
		"hookEventName", "PreToolUse",
		"permissionDecision", "deny",
		"permissionDecisionReason", reason,
	))))
	return 0
}
