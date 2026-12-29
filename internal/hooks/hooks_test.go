package hooks

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
)

// hook runs a hook with that event on stdin and returns what it printed and its exit code.
func hook(t *testing.T, name string, args []string, input string) (string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(name, args, strings.NewReader(input), &stdout, &stderr)
	if stderr.Len() > 0 {
		t.Errorf("%s wrote to stderr: %s", name, stderr.String())
	}
	return stdout.String(), code
}

// event builds the JSON of an event from key, value pairs.
func event(pairs ...any) string { return jsonx.Compact(jsonx.Obj(pairs...)) }

// isolateGit leaves git without the machine's configuration and without repos above the temporary folders.
func isolateGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git on the PATH")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(home))
}

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t.t", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

func put(t *testing.T, root, name, content string) string {
	t.Helper()
	file := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0o666); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestUnknownHook(t *testing.T) {
	var stdout, stderr bytes.Buffer
	// 1 and not 2: a 2 would block the tool for the agent
	if code := run("guard-nada", nil, strings.NewReader("{}"), &stdout, &stderr); code != 1 {
		t.Errorf("code %d, expected 1", code)
	}
	if !strings.Contains(stderr.String(), "Unknown hook: guard-nada") || !strings.Contains(stderr.String(), Command+" <guard-secrets | ") || stdout.Len() > 0 {
		t.Errorf("stderr %q, stdout %q", stderr.String(), stdout.String())
	}
}

// A broken event or one with another shape stops nothing: no output and code 0
func TestBrokenEventNeverBlocks(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(t.TempDir()))
	for _, name := range Names {
		for _, input := range []string{"", "no es json", "null", "[]", "5", `{"tool_input":null}`, `{"tool_input":"x","cwd":7}`, `{"cwd":{}}`} {
			if out, code := hook(t, name, nil, input); out != "" || code != 0 {
				t.Errorf("%s with %q: output %q, code %d", name, input, out, code)
			}
		}
	}
}

// guard-secrets: in a terminal command, only unmistakable formats. The values are built here so as not to
// leave one with a real shape in the repo
func TestGuardSecretsHook(t *testing.T) {
	guard := func(pairs ...any) string {
		out, code := hook(t, "guard-secrets", nil, event("tool_input", jsonx.Obj(pairs...)))
		if code != 0 {
			t.Errorf("code %d", code)
		}
		return out
	}
	pw := "Pass" + "word"
	accountKey := "Account" + "Key="
	fakeToken := "ghp_" + rep("a", 36)
	keyHeader := "-----BEGIN " + "PRIVATE" + " KEY-----"
	fakeJwt := strings.Join([]string{"eyJ" + rep("a", 12), "eyJ" + rep("b", 12), rep("c", 12)}, ".")
	azurite := strings.Join([]string{"Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq", "K1SZFPTOtr", "KBHBeksoGMGw=="}, "/")

	stops := func(what, out, want string) {
		t.Helper()
		if !strings.Contains(out, want) {
			t.Errorf("%s: missing %q in %q", what, want, out)
		}
	}
	passes := func(what, out string) {
		t.Helper()
		if out != "" {
			t.Errorf("%s: %q", what, out)
		}
	}
	stops("guard-secrets stops a token in a command", guard("command", `curl -H "Authorization: Bearer `+fakeToken+`" https://example.test`), "the command contains a possible secret")
	stops("guard-secrets stops a private key in a command", guard("command", `echo "`+keyHeader+`\n`+rep("A", 40)+`" > clave.pem`), "private key")
	passes("searching for a key header is not stopped", guard("command", `grep -rl -- "`+keyHeader+`" .`))
	passes("rules that match code do not run on a command", guard("command", `sqlcmd -S srv -Q "select 1" ;`+pw+`=algo123;`))
	stops("guard-secrets still stops in files", guard("file_path", "a.cs", "content", `var t = "`+fakeToken+`";`), "the change in a.cs")
	stops("guard-secrets stops a JWT in a command", guard("command", `curl -H "X-Auth: `+fakeJwt+`" https://example.test`), "JWT")
	// WebFetch and WebSearch: same criterion as a command (only unmistakable formats)
	stops("guard-secrets stops a token in the WebFetch URL", guard("url", "https://example.test/?t="+fakeToken, "prompt", "resumí"), "the web request contains a possible secret")
	stops("guard-secrets stops a token in a search", guard("query", "qué es "+fakeToken), "Do not send it to a site")
	stops("guard-secrets stops a token in the WebFetch prompt", guard("url", "https://example.test/docs", "prompt", "usá "+fakeToken), "the web request")
	passes("a web request with no token of a known format passes", guard("url", "https://example.test/docs?"+strings.ToLower(pw)+"=hunter2hunter2", "prompt", "qué dice de "+pw+`="hunter2hunter2"`))
	passes("an ordinary search passes", guard("query", "angular signals"))
	stops("guard-secrets stops a Storage key in a command", guard("command", `az storage blob list --connection-string "AccountName=a;`+accountKey+rep("Ab1+", 8)+`"`), "Azure Storage")
	passes("Azurite's public key is not stopped", guard("command", `az storage blob list --connection-string "AccountName=devstoreaccount1;`+accountKey+azurite+`;"`))
	stops("a token with XXXXXXXX in the middle is still stopped", guard("command", "echo ghp_"+rep("a", 14)+rep("X", 8)+rep("b", 14)), "GitHub")
	passes("an example token (ends in X) is not stopped", guard("command", "echo ghp_"+rep("X", 36)))
	passes("an example value is not stopped", guard("command", `echo "`+accountKey+rep("EXAMPLE", 4)+`"`))

	// The whole response, in the shape Claude Code expects
	want := `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"guard-secrets: the change in the file contains a possible secret (GitHub token). Do not write it to the repo: use an environment variable, user-secrets, Key Vault or the pipeline secret variable, and leave a placeholder like ${VARIABLE}. If it is a false positive, tell the user."}}`
	if got := guard("new_string", fakeToken); got != want {
		t.Errorf("response:\n%s\nexpected:\n%s", got, want)
	}
	// MultiEdit and NotebookEdit
	stops("MultiEdit", guard("file_path", "a.ts", "edits", []any{jsonx.Obj("new_string", "x"), nil, jsonx.Obj("new_string", fakeToken)}), "the change in a.ts")
	stops("NotebookEdit", guard("notebook_path", "n.ipynb", "new_source", fakeToken), "the change in n.ipynb")
	// An empty command falls back to the new text, which does not exist
	passes("empty command", guard("command", ""))
}

// A minimum length is counted as in JavaScript: an emoji is worth two
func TestGuardSecretsCountsLikeJavaScript(t *testing.T) {
	assignment := "Pass" + "word" + ` = "`
	if got := findSecret(assignment+rep("😀", 4)+`"`, "a.cs", false); got != "literal password or API key" {
		t.Errorf("four emojis (8 units): %q", got)
	}
	if got := findSecret(assignment+rep("😀", 3)+`a"`, "a.cs", false); got != "" {
		t.Errorf("three emojis and a letter (7 units): %q", got)
	}
	// The value is read from the original text: a placeholder after an emoji is still a placeholder
	if got := findSecret("😀 "+assignment+`${CLAVE}xx"`, "a.cs", false); got != "" {
		t.Errorf("placeholder after an emoji: %q", got)
	}
	if got := findSecret(`😀 "`+"Pass"+`word": "Contraseña 𝐀"`, "a.json", false); got != "" {
		t.Errorf("UI text with a letter outside the basic plane: %q", got)
	}
}

func TestEnvFiles(t *testing.T) {
	for file, want := range map[string]bool{
		".env": true, ".ENV": true, "x/.env": true, `x\.env.prod`: true, ".env.local": true, ".env.a-b.c": true,
		".env.example": false, ".env.EXAMPLE.local": false, ".env.sample": false, ".env.templates": false, ".env.": false,
		".envrc": false, "my.env": false, ".env/x": false, ".env.a b": false, ".env.ñ": false,
		"a.ini": true, "a.TOML": true, "a.conf.bak": false, "": false,
	} {
		if got := envFiles(file); got != want {
			t.Errorf("envFiles(%q) = %v", file, got)
		}
	}
}

func TestExtname(t *testing.T) {
	cases := map[string]string{
		"a.ts": ".ts", "src/a.component.html": ".html", ".ts": "", "src/.scss": "", "a.": ".", "a": "", "": "", "..": "", "...": ".",
		"a.ts/": ".ts", "dir.x/a": "", "a.b.scss": ".scss", "a.ts\t": ".ts\t", `"a.ts"`: `.ts"`,
	}
	if runtime.GOOS == "windows" {
		cases[`dir.x\a`] = ""
		cases[`C:.ts`] = ""
	} else {
		cases[`dir.x\a`] = `.x\a`
	}
	for name, want := range cases {
		if got := extname(name); got != want {
			t.Errorf("extname(%q) = %q, expected %q", name, got, want)
		}
	}
}

func TestCutUnits(t *testing.T) {
	for _, c := range []struct {
		content string
		max     int
		want    string
		cut     bool
	}{
		{"hola", 4, "hola", false}, {"hola", 3, "hol", true}, {"", 0, "", false}, {"ñandú", 2, "ña", true},
		{"a😀b", 3, "a😀", true}, {"a😀b", 4, "a😀b", false}, {"a😀b", 2, "a", true},
	} {
		if got, cut := cutUnits(c.content, c.max); got != c.want || cut != c.cut {
			t.Errorf("cutUnits(%q, %d) = %q, %v", c.content, c.max, got, cut)
		}
	}
}

func TestSessionStart(t *testing.T) {
	isolateGit(t)
	home := t.TempDir()
	t.Chdir(home)
	if out, code := hook(t, "session-start", nil, "{}"); code != 0 || out != "" {
		t.Errorf("no lessons or snapshots: %q, code %d", out, code)
	}

	// tasks/lessons.md loads on its own; with `tasks` as a link it does not, because it may point to third-party text
	lessonsOf := func(dir string) string {
		out, _ := hook(t, "session-start", nil, event("cwd", filepath.Join(home, dir)))
		return out
	}
	put(t, home, "propio/tasks/lessons.md", "\ufeff\n LECCION-DE-PRUEBA \"x\"\n\n")
	want := `{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"Lessons from this project (tasks/lessons.md). Apply them in this session; if one did not help, reword it right there:\n\nLECCION-DE-PRUEBA \"x\""}}`
	if got := lessonsOf("propio"); got != want {
		t.Errorf("tasks/lessons.md loads when the session opens:\n%s\nexpected:\n%s", got, want)
	}
	if err := os.Mkdir(filepath.Join(home, "enlazado"), 0o777); err != nil {
		t.Fatal(err)
	}
	target, link := filepath.Join(home, "propio", "tasks"), filepath.Join(home, "enlazado", "tasks")
	var err error
	if runtime.GOOS == "windows" {
		// A folder junction asks for no permissions, like the one Node creates with 'junction'
		err = exec.Command("cmd", "/c", "mklink", "/J", link, target).Run()
	} else {
		err = os.Symlink(target, link)
	}
	if err != nil {
		t.Logf("could not create the link: %v", err)
	} else if got := lessonsOf("enlazado"); got != "" {
		t.Errorf("with tasks as a link it does not load: %q", got)
	}

	// Empty does not load; long is trimmed to 12000 units
	put(t, home, "vacio/tasks/lessons.md", " \n\t")
	if got := lessonsOf("vacio"); got != "" {
		t.Errorf("empty lessons.md: %q", got)
	}
	put(t, home, "largo/tasks/lessons.md", rep("a", lessonsMaxChars)+"b")
	if got := lessonsOf("largo"); !strings.Contains(got, `\n\n`+rep("a", lessonsMaxChars)+`\n\n[trimmed: read the rest in tasks/lessons.md]"`) {
		t.Errorf("long lessons.md was not trimmed: …%s", got[max(0, len(got)-80):])
	}

	// Versioned: it came with the repo, it does not load on its own
	put(t, home, "versionado/tasks/lessons.md", "LECCION-AJENA")
	versioned := filepath.Join(home, "versionado")
	gitRun(t, versioned, "init", "-q")
	if got := lessonsOf("versionado"); !strings.Contains(got, "LECCION-AJENA") {
		t.Errorf("unversioned it loads: %q", got)
	}
	gitRun(t, versioned, "add", "-A")
	if got := lessonsOf("versionado"); got != "" {
		t.Errorf("a versioned lessons.md does not load: %q", got)
	}
}

func TestSessionStartPrunesGraphifySnapshots(t *testing.T) {
	isolateGit(t)
	root := t.TempDir()
	for _, day := range []string{"2026-01-01", "2026-01-02", "2026-01-03", "2026-01-04", "2026-01-05"} {
		put(t, root, "graphify-out/"+day+"/graph.json", "{}")
		put(t, root, "graphify-out/"+day+"/.graphify_labels.json", "{}")
	}
	put(t, root, "graphify-out/2026-01-02/notas.txt", "de la persona") // with another file it is not deleted
	put(t, root, "graphify-out/graph.json", "{}")
	put(t, root, "graphify-out/2026-1-1/graph.json", "{}")

	out, code := hook(t, "session-start", nil, event("cwd", root))
	if want := `{"systemMessage":"graphify: 2 old daily snapshots deleted from graphify-out/ (2 left)"}`; out != want || code != 0 {
		t.Errorf("output %q, code %d", out, code)
	}
	for name, want := range map[string]bool{"2026-01-01": false, "2026-01-02": true, "2026-01-03": false, "2026-01-04": true, "2026-01-05": true, "2026-1-1": true, "graph.json": true} {
		if got := exists(filepath.Join(root, "graphify-out", name)); got != want {
			t.Errorf("graphify-out/%s exists = %v", name, got)
		}
	}
	if out, _ := hook(t, "session-start", nil, event("cwd", root)); out != "" {
		t.Errorf("second run: %q", out)
	}
}

// The format hook runs the prettier left by `npm install`, not one versioned in the repo (it came with the clone)
func TestFormatPrettier(t *testing.T) {
	isolateGit(t)
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node on the PATH")
	}
	repo := t.TempDir()
	ranMark := filepath.Join(repo, "node_modules", "prettier", "bin", "CORRIO")
	put(t, repo, "node_modules/prettier/bin/prettier.cjs", "require('node:fs').writeFileSync(require('node:path').join(__dirname, 'CORRIO'), process.argv.slice(2).join(' '));\n")
	put(t, repo, "package.json", `{"prettier":{}}`)
	put(t, repo, "a.ts", "const a = 1;\n")
	formatHook := func() {
		t.Helper()
		if out, code := hook(t, "format-prettier", nil, event("cwd", repo, "tool_input", jsonx.Obj("file_path", "a.ts"))); out != "" || code != 0 {
			t.Errorf("output %q, code %d", out, code)
		}
	}
	formatHook()
	if exists(ranMark) {
		t.Fatal("with no git repo it is unknown where that prettier came from: the hook does not run it")
	}
	gitRun(t, repo, "init", "-q")
	formatHook()
	ran, err := os.ReadFile(ranMark)
	if err != nil {
		t.Fatal("unversioned prettier: the hook runs it")
	}
	if want := "--write " + filepath.Join(repo, "a.ts"); string(ran) != want {
		t.Errorf("prettier ran with %q, expected %q", ran, want)
	}
	os.Remove(ranMark)

	// Without a Prettier config on the path, the project does not use it
	os.Remove(filepath.Join(repo, "package.json"))
	formatHook()
	if exists(ranMark) {
		t.Error("with no Prettier config the hook does not format")
	}
	put(t, repo, ".prettierrc", "{}")
	// Another extension is not formatted
	if hook(t, "format-prettier", nil, event("cwd", repo, "tool_input", jsonx.Obj("file_path", "a.cs"))); exists(ranMark) {
		t.Error("a .cs does not go through prettier")
	}

	gitRun(t, repo, "add", "-A")
	gitRun(t, repo, "commit", "-q", "-m", "todo versionado")
	formatHook()
	if exists(ranMark) {
		t.Error("prettier versioned in the repo: the hook does not run it")
	}
}

// fakeDotnet puts on the PATH a `dotnet` that records its arguments in mark and fails with --verify-no-changes.
// On Windows it is a .cmd: it goes through cmd.exe, like a shim.
func fakeDotnet(t *testing.T, mark string) {
	t.Helper()
	bin := t.TempDir()
	if runtime.GOOS == "windows" {
		put(t, bin, "dotnet.cmd", "@echo off\r\necho %* | findstr /c:\"--verify-no-changes\" >nul && exit /b 1\r\necho %*> \"%DOTNET_MARK%\"\r\n")
	} else {
		file := put(t, bin, "dotnet", "#!/bin/sh\ncase \"$*\" in *--verify-no-changes*) exit 1;; esac\necho \"$*\" > \"$DOTNET_MARK\"\n")
		if err := os.Chmod(file, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("DOTNET_MARK", mark)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestFormatDotnet(t *testing.T) {
	isolateGit(t)
	repo := t.TempDir()
	mark := filepath.Join(t.TempDir(), "CORRIO")
	fakeDotnet(t, mark)
	put(t, repo, "src/A.cs", "class A {}\r\n")
	formatHook := func() {
		t.Helper()
		if out, code := hook(t, "format-dotnet", nil, event("cwd", repo, "tool_input", jsonx.Obj("file_path", "src/A.cs"))); out != "" || code != 0 {
			t.Errorf("output %q, code %d", out, code)
		}
	}
	gitRun(t, repo, "init", "-q")
	formatHook()
	if exists(mark) {
		t.Fatal("with no .editorconfig the repo does not define its style: not formatted")
	}
	put(t, repo, ".editorconfig", "root = true\n")
	formatHook()
	ran, err := os.ReadFile(mark)
	if err != nil {
		t.Fatal("new file with .editorconfig: formatted")
	}
	for _, want := range []string{"format", "whitespace", "--folder", "--include", filepath.Join("src", "A.cs")} {
		if !strings.Contains(string(ran), want) {
			t.Errorf("dotnet ran with %q, missing %q", ran, want)
		}
	}
	os.Remove(mark)

	// In HEAD and unformatted (the test dotnet fails with --verify-no-changes): it is not touched
	gitRun(t, repo, "add", "-A")
	gitRun(t, repo, "commit", "-q", "-m", "base")
	formatHook()
	if exists(mark) {
		t.Error("a file that was not formatted in HEAD is not formatted")
	}
	if leftovers, _ := filepath.Glob(filepath.Join(repo, "src", ".format-head-*")); len(leftovers) > 0 {
		t.Errorf("the temporary copy was left: %v", leftovers)
	}
}

// Monorepo with Angular at the root and a NestJS API in `api/`: the front hooks do not act on the API
func TestAngularWithNestAPI(t *testing.T) {
	isolateGit(t)
	mono := t.TempDir()
	put(t, mono, "angular.json", `{"projects":{"ui":{"projectType":"library","root":"projects\\ui"},"app":{"projectType":"application","root":""}}}`)
	put(t, mono, "package.json", `{"dependencies":{"@angular/core":"^22.0.0"}}`)
	put(t, mono, "api/nest-cli.json", "{}")
	put(t, mono, "src/app/viejo.ts", "export const a = 1;\n")
	gitRun(t, mono, "init", "-q")
	gitRun(t, mono, "add", "-A")
	gitRun(t, mono, "commit", "-q", "-m", "base")
	t.Chdir(mono)

	specAsk := func(file string) string {
		out, _ := hook(t, "guard-spec", nil, event("cwd", mono, "tool_input", jsonx.Obj("file_path", file)))
		return out
	}
	want := `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"guard-spec: the develop-front skill does not create test files (§08). Approve only if you explicitly asked for tests."}}`
	if got := specAsk("src/app/user.spec.ts"); got != want {
		t.Errorf("guard-spec asks in the Angular part: %q", got)
	}
	if got := specAsk(filepath.Join(mono, "src", "app", "USER.TEST.TS")); got != want {
		t.Errorf("guard-spec with an absolute path: %q", got)
	}
	if got := specAsk("api/src/users/users.service.spec.ts"); got != "" {
		t.Errorf("guard-spec does not act in the NestJS API: %q", got)
	}
	if got := specAsk("src/app/user.ts"); got != "" {
		t.Errorf("guard-spec only looks at test files: %q", got)
	}
	put(t, mono, "src/app/ya.spec.ts", "")
	if got := specAsk("src/app/ya.spec.ts"); got != "" {
		t.Errorf("editing a spec that already exists does not ask: %q", got)
	}
	os.Remove(filepath.Join(mono, "src", "app", "ya.spec.ts"))

	if out, code := hook(t, "guard-rules", []string{"--reporte"}, ""); out != "No findings.\n" || code != 0 {
		t.Errorf("report with no changes: %q, code %d", out, code)
	}
	if out, code := hook(t, "guard-rules", nil, event("cwd", mono)); out != "" || code != 0 {
		t.Errorf("Stop with no changes: %q, code %d", out, code)
	}

	legacy := "@Input() nombre = '';\n"
	put(t, mono, "src/app/user.ts", legacy)
	put(t, mono, "api/src/users/users.service.ts", legacy)
	put(t, mono, "src/app/viejo.ts", "export const a = 1;\nprivate b = 2;\n")
	put(t, mono, "projects/ui/src/boton.scss", ".boton { margin: 1rem; font-size: 12px; }\n")
	put(t, mono, "src/app/components/lista.component.ts", "export class Lista {}\n")
	put(t, mono, "node_modules/x/a.ts", legacy)
	put(t, mono, "src/app/notas.md", legacy)
	put(t, mono, "src/app/grande.html", rep("<p></p>\n", 200))

	findings := []string{
		"src/app/viejo.ts:2: private member without _ prefix (02 §2.3)",
		"projects/ui/src/boton.scss:1: rem in a library: use px, it depends on the html of each consuming app (07 §7.2)",
		"src/app/components/lista.component.ts:1: Suffix in the name: user-list.ts exports UserList (01)",
		"src/app/components/lista.component.ts:1: components/ folder outside shared/: nest it in the parent's folder (01)",
		"src/app/grande.html:201: 201 lines, maximum 200: split by responsibility (01 §1.4)",
		"src/app/user.ts:1: @Input / @Output: use input() / output() (02)",
	}
	report, code := hook(t, "guard-rules", []string{"--reporte"}, "")
	if report != strings.Join(findings, "\n")+"\n" || code != 1 {
		t.Errorf("guard-rules checks Angular and skips the NestJS API; code %d, report:\n%s", code, report)
	}

	block := `{"decision":"block","reason":"guard-rules (develop-front): the change breaks skill rules.\n` + strings.Join(findings, `\n`) +
		`\nFix each one. If one is an exception the user asked for or a convention the repo already had, say so in the final answer."}`
	if out, code := hook(t, "guard-rules", nil, event("cwd", filepath.Join(mono, "src"))); out != block || code != 0 {
		t.Errorf("Stop with findings; code %d:\n%s\nexpected:\n%s", code, out, block)
	}
	// Only once per turn
	if out, _ := hook(t, "guard-rules", nil, event("cwd", mono, "stop_hook_active", true)); out != "" {
		t.Errorf("with stop_hook_active it does not block again: %q", out)
	}

	// A repo that already uses suffixes keeps its convention
	put(t, mono, "src/app/otro.service.ts", "export class Otro {}\n")
	gitRun(t, mono, "add", "src/app/otro.service.ts")
	if report, _ := hook(t, "guard-rules", []string{"--reporte"}, ""); strings.Contains(report, "Suffix in the name") {
		t.Errorf("with suffixes already versioned the suffix is not flagged:\n%s", report)
	}

	// Without Angular in package.json it is not a front repo: nothing
	put(t, mono, "package.json", `{"dependencies":{"express":"^5.0.0"}}`)
	if out, code := hook(t, "guard-rules", []string{"--reporte"}, ""); out != "" || code != 0 {
		t.Errorf("repo without Angular: %q, code %d", out, code)
	}
}

func TestLibraryRoots(t *testing.T) {
	root := t.TempDir()
	for content, want := range map[string]string{
		`{"projects":{"a":{"projectType":"library","root":"libs/a"},"b":{"projectType":"library","root":"libs\\b/"},"c":{"projectType":"application","root":"x"},"d":{"projectType":"library","root":""}}}`: "libs/a/,libs/b/",
		`{"projects":[{"projectType":"library","root":"l"},"texto",7]}`: "l/",
		`{}`:                 "",
		`{"projects":null}`:  "",
		`{"projects":"abc"}`: "",
		`{"projects":{"a":{"projectType":"library","root":"l"},"b":null}}`:                                   "",
		`{"projects":{"a":{"projectType":"library","root":"l"},"b":{"projectType":"library","root":5}}}`:     "",
		`{"projects":{"a":{"projectType":"library","root":"l"},"b":{"projectType":"application","root":5}}}`: "l/",
		`no es json`: "",
	} {
		put(t, root, "angular.json", content)
		if got := strings.Join(libraryRoots(root), ","); got != want {
			t.Errorf("libraryRoots with %s = %q, expected %q", content, got, want)
		}
	}
}

func TestAngularMajor(t *testing.T) {
	root := t.TempDir()
	for content, want := range map[string]int{
		`{"dependencies":{"@angular/core":"^22.0.0"}}`:                                       22,
		`{"devDependencies":{"@angular/core":"~17.3.1"}}`:                                    17,
		`{"dependencies":{"@angular/core":null},"devDependencies":{"@angular/core":"19.x"}}`: 19,
		`{"dependencies":{"@angular/core":""},"devDependencies":{"@angular/core":"19.x"}}`:   -1,
		`{"dependencies":{"@angular/core":21}}`:                                              21,
		`{"dependencies":{"@angular/core":"next"}}`:                                          -1,
		`{"dependencies":"@angular/core"}`:                                                   -1,
		`[]`:                                                                                 -1,
		`{`:                                                                                  -1,
		"\ufeff" + `{"dependencies":{"@angular/core":"^22.0.0"}}`:                            -1,
		`{"dependencies":{"@angular/core":"workspace:*"},"devDependencies":{"@angular/core":"18"}}`: -1,
	} {
		put(t, root, "package.json", content)
		got, ok := angularMajor(root)
		if !ok {
			got = -1
		}
		if got != want {
			t.Errorf("angularMajor with %s = %d, expected %d", content, got, want)
		}
	}
}
