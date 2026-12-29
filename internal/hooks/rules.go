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

// Stop hook: checks what changed in the turn against the most violated rules of the skill. Only in Angular
// repos (`@angular/core` in the root `package.json`) and only on added lines (`git diff HEAD`) and
// new files: legacy code that was not edited is left alone, as is the folder of a NestJS API
// (`nest-cli.json`) in the same repo. If it finds something it returns `{"decision":"block"}` with the list, only once
// per turn (`stop_hook_active`). Without findings it prints nothing and spends no tokens.
//
// Manual, other agents or CI: with `--reporte` it prints the findings and exits with 1.

var ruleExtensions = []string{".ts", ".html", ".scss"}

var ignoredPath = jsre.Compile(`(^|\/)(node_modules|dist|\.angular|\.claude|\.agents|graphify-out)\/`, "")

const (
	limitComponent = 200
	limitHTML      = 200
	limitService   = 250
	limitSCSS      = 150
)

const formsMessage = "use Signal Forms (06)"

// gitMaxOutput is the cap on git's output; past that size it is treated as no answer.
const gitMaxOutput = 64 << 20

// lineRule is a rule per added line: extensions, condition, message, minimum Angular version and scope.
// Scope: "app" does not run in a library, "lib" runs only in a library; without scope, always.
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
	{ts, matches(`(^|[^\w.])effect\s*\(`), "effect(): computed / linkedSignal / resource, except the exceptions in 02 §2.7", 0, ""},
	{ts, matches(`new\s+BehaviorSubject\b`), "BehaviorSubject as state: use signal (02)", 0, ""},
	{ts, matches(`\b(FormGroup|FormControl|FormBuilder|UntypedForm\w*|ReactiveFormsModule|FormsModule)\b`), "Reactive Forms / FormsModule: " + formsMessage, 22, ""},
	{ts, matches(`\b(ControlValueAccessor|NG_VALUE_ACCESSOR)\b`), "Own ControlValueAccessor: use FormValueControl / FormCheckboxControl (06 §6.9)", 22, ""},
	{html, matches(`\[\(?ngModel\)?\]|\(ngModelChange\)|formControlName|\[formGroup\]`), "ngModel / Reactive Forms in the template: " + formsMessage, 22, ""},
	{html, matches(`\*ng(If|For|Switch)\b|\[ng(Class|Style)\]`), "Legacy directive: @if / @for / @switch and [class.x] / [style.x] (03)", 17, ""},
	{ts, matches(`@(Input|Output)\s*\(`), "@Input / @Output: use input() / output() (02)", 17, ""},
	{html, matches(`\sstyle="`), "Inline style: goes in the component's SCSS with BEM (07)", 0, ""},
	// In JavaScript it ends in `(?=[\s"])`: here that character is consumed, which is the same for knowing whether there is a match
	{html, matches(`class="(?:[^"]*\s)?(row|col(-(xs|sm|md|lg|xl))?-\d{1,2})[\s"]`), "Utility grid (row / col-*): BEM + CSS Grid in the SCSS (07)", 0, ""},
	{scss, matches(`::ng-deep`), "::ng-deep: theming or prefixed global classes (07)", 0, ""},
	{scss, matches(`\bfont-size:\s*[\d.]+px\b`), "font-size in px: use rem or a clamp() token (07 §7.2)", 0, "app"},
	{scss, matches(`(^|[\s:(,])[\d.]+rem\b`), "rem in a library: use px, it depends on the html of each consuming app (07 §7.2)", 0, "lib"},
	{scss, matches(`\bline-height:\s*[\d.]+px\b`), "line-height in px: use a unitless value (07 §7.2)", 0, ""},
	{ts, matches(`standalone:\s*true`), "standalone: true is redundant since v19", 19, ""},
	{ts, matches(`ChangeDetectionStrategy\.OnPush`), "OnPush is the default since v22: do not declare it", 22, ""},
	// Naming (02 §2.3)
	{html, handlerWithoutOn, "Event handler without the on prefix: onClickSave() (02 §2.3)", 0, ""},
	// In JavaScript it has `(?!_)` before the name: it is redundant, the name can no longer start with `_`
	{ts, matches(`^\s*private\s+(?:static\s+)?(?:readonly\s+)?[A-Za-z$][\w$]*\s*[=:(<;]`), "private member without _ prefix (02 §2.3)", 0, ""},
	{html, privateInTemplate, "_private member read in the template: what the template reads is protected (02 §2.3)", 0, ""},
}

var (
	handlerStart = jsre.Compile(`\((?:click|dblclick|change|input|submit|keyup|keydown|blur|focus)\)="\s*`, "")
	handlerCall  = jsre.Compile(`^[A-Za-z_$][\w$]*\(`, "")
)

// handlerWithoutOn is the rule
// /\((?:click|…|focus)\)="\s*(?!on[A-Z])[A-Za-z_$][\w$]*\(/: a handler that does not start with `on` and an uppercase letter.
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

// bindingEndsAt says whether the start of a template binding ends in line[:at]: `{{`, `]="`, `)="` or an
// `@if`, `@for`, `@switch`, `@let` block.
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

// privateInTemplate is the rule
// /(?:\{\{|[\])]="|@(?:if|for|switch|let)\b)(?:_|[^\n]*?(?<![\w$.'"-])_)[A-Za-z][\w$]*/: after a binding,
// on the same line, a name that starts with `_` and is not part of another name, of a text or of a property.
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

// joinsName says whether the character before a `_` makes it part of something else: [\w$.'"-]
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

// angularMajor returns the major version of `@angular/core` from the root package.json, and whether there is one.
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

// changeSet is the lines added per file, in the order the files appeared.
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

// diffChanges returns the lines added with respect to HEAD.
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

// addedLines returns the added lines plus entire new files, and which ones are new.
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

// libraryRoots returns the folders of the workspace's libraries (`projectType: "library"` in angular.json).
// A library is rendered inside apps whose html it does not control: its sizes go in px and not in rem.
// An angular.json with an unexpected shape gives none.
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

// inNestProject says whether the file belongs to a NestJS API inside the workspace: between its folder and the root
// `nest-cli.json` appears before `angular.json`. The Angular rules do not apply to it (its `.ts` is backend).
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
	blockIntroduction = "guard-rules (develop-front): the change breaks skill rules."
	blockClosing      = "Fix each one. If one is an exception the user asked for or a convention the repo already had, say so in the final answer."
)

func newFileFindings(file string, repoUsesSuffixes bool) []string {
	var found []string
	if !repoUsesSuffixes && suffixedName.MatchString(file) {
		found = append(found, finding(file, 1, "Suffix in the name: user-list.ts exports UserList (01)"))
	}
	if componentsFolder.MatchString(file) && !sharedComponents.MatchString(file) {
		found = append(found, finding(file, 1, "components/ folder outside shared/: nest it in the parent's folder (01)"))
	}
	return found
}

// lineContext is where the line is: file extension, Angular version and scope ("app" or "lib").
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

// sizeLimit returns the file's maximum number of lines, or 0 if it has none.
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

// sizeFindings looks at the size of the whole file, only if it was touched.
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
	return []string{finding(file, total, fmt.Sprintf("%d lines, maximum %d: split by responsibility (01 §1.4)", total, limit))}
}

func reviewRules(root string, angular int) []string {
	libraries := libraryRoots(root)
	changes, untracked := addedLines(root)
	// Repo that already uses suffixes: its convention is respected (SKILL.md, "Version and form of the repo")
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
			fmt.Fprintln(stdout, "No findings.")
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

// extname is Node's path.extname: the extension of the last segment of the path, not counting a leading dot
// (`.gitignore` has no extension). filepath.Ext does not work: for `.ts` it returns `.ts`.
func extname(name string) string {
	start := 0
	windows := runtime.GOOS == "windows"
	if windows && len(name) >= 2 && name[1] == ':' && isLetter(name[0]) {
		start = 2
	}
	startDot, startPart, end := -1, start, -1
	matchedSlash := true
	// 0: no characters yet; 1: only dots; -1: there is something besides dots before the last dot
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
