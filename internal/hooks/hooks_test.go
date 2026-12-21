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

// hook corre un hook con ese evento por stdin y devuelve lo que imprimió y su código de salida.
func hook(t *testing.T, name string, args []string, input string) (string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(name, args, strings.NewReader(input), &stdout, &stderr)
	if stderr.Len() > 0 {
		t.Errorf("%s escribió en stderr: %s", name, stderr.String())
	}
	return stdout.String(), code
}

// event arma el JSON de un evento con pares clave, valor.
func event(pairs ...any) string { return jsonx.Compact(jsonx.Obj(pairs...)) }

// isolateGit deja a git sin la configuración de la máquina y sin repos por encima de las carpetas temporales.
func isolateGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("sin git en el PATH")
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
	// 1 y no 2: un 2 le bloquearía la herramienta al agente
	if code := run("guard-nada", nil, strings.NewReader("{}"), &stdout, &stderr); code != 1 {
		t.Errorf("código %d, esperado 1", code)
	}
	if !strings.Contains(stderr.String(), "Hook desconocido: guard-nada") || !strings.Contains(stderr.String(), Command+" <guard-secrets | ") || stdout.Len() > 0 {
		t.Errorf("stderr %q, stdout %q", stderr.String(), stdout.String())
	}
}

// Un evento roto o con otra forma no frena nada: sin salida y código 0
func TestBrokenEventNeverBlocks(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(t.TempDir()))
	for _, name := range Names {
		for _, input := range []string{"", "no es json", "null", "[]", "5", `{"tool_input":null}`, `{"tool_input":"x","cwd":7}`, `{"cwd":{}}`} {
			if out, code := hook(t, name, nil, input); out != "" || code != 0 {
				t.Errorf("%s con %q: salida %q, código %d", name, input, out, code)
			}
		}
	}
}

// guard-secrets: en un comando de terminal, solo formatos inconfundibles. Los valores se arman acá para no
// dejar uno con forma real en el repo
func TestGuardSecretsHook(t *testing.T) {
	guard := func(pairs ...any) string {
		out, code := hook(t, "guard-secrets", nil, event("tool_input", jsonx.Obj(pairs...)))
		if code != 0 {
			t.Errorf("código %d", code)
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
			t.Errorf("%s: falta %q en %q", what, want, out)
		}
	}
	passes := func(what, out string) {
		t.Helper()
		if out != "" {
			t.Errorf("%s: %q", what, out)
		}
	}
	stops("guard-secrets frena un token en un comando", guard("command", `curl -H "Authorization: Bearer `+fakeToken+`" https://example.test`), "el comando trae un posible secreto")
	stops("guard-secrets frena una clave privada en un comando", guard("command", `echo "`+keyHeader+`\n`+rep("A", 40)+`" > clave.pem`), "clave privada")
	passes("buscar el encabezado de una clave no se frena", guard("command", `grep -rl -- "`+keyHeader+`" .`))
	passes("en un comando no corren las reglas que matchean código", guard("command", `sqlcmd -S srv -Q "select 1" ;`+pw+`=algo123;`))
	stops("guard-secrets sigue frenando en archivos", guard("file_path", "a.cs", "content", `var t = "`+fakeToken+`";`), "el cambio en a.cs")
	stops("guard-secrets frena un JWT en un comando", guard("command", `curl -H "X-Auth: `+fakeJwt+`" https://example.test`), "JWT")
	// WebFetch y WebSearch: mismo criterio que un comando (solo formatos inconfundibles)
	stops("guard-secrets frena un token en la URL de WebFetch", guard("url", "https://example.test/?t="+fakeToken, "prompt", "resumí"), "el pedido web trae un posible secreto")
	stops("guard-secrets frena un token en una búsqueda", guard("query", "qué es "+fakeToken), "No lo mandes a un sitio")
	stops("guard-secrets frena un token en el prompt de WebFetch", guard("url", "https://example.test/docs", "prompt", "usá "+fakeToken), "el pedido web")
	passes("un pedido web sin token de formato conocido pasa", guard("url", "https://example.test/docs?"+strings.ToLower(pw)+"=hunter2hunter2", "prompt", "qué dice de "+pw+`="hunter2hunter2"`))
	passes("una búsqueda común pasa", guard("query", "angular signals"))
	stops("guard-secrets frena una clave de Storage en un comando", guard("command", `az storage blob list --connection-string "AccountName=a;`+accountKey+rep("Ab1+", 8)+`"`), "Azure Storage")
	passes("la clave pública de Azurite no se frena", guard("command", `az storage blob list --connection-string "AccountName=devstoreaccount1;`+accountKey+azurite+`;"`))
	stops("un token con XXXXXXXX en el medio se frena igual", guard("command", "echo ghp_"+rep("a", 14)+rep("X", 8)+rep("b", 14)), "GitHub")
	passes("un token de ejemplo (termina en X) no se frena", guard("command", "echo ghp_"+rep("X", 36)))
	passes("un valor de ejemplo no se frena", guard("command", `echo "`+accountKey+rep("EXAMPLE", 4)+`"`))

	// La respuesta entera, en la forma que espera Claude Code
	want := `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"guard-secrets: el cambio en el archivo trae un posible secreto (token de GitHub). No lo escribas en el repo: usá una variable de entorno, user-secrets, Key Vault o la variable secreta del pipeline, y dejá un placeholder como ${VARIABLE}. Si es un falso positivo, avisale al usuario."}}`
	if got := guard("new_string", fakeToken); got != want {
		t.Errorf("respuesta:\n%s\nesperada:\n%s", got, want)
	}
	// MultiEdit y NotebookEdit
	stops("MultiEdit", guard("file_path", "a.ts", "edits", []any{jsonx.Obj("new_string", "x"), nil, jsonx.Obj("new_string", fakeToken)}), "el cambio en a.ts")
	stops("NotebookEdit", guard("notebook_path", "n.ipynb", "new_source", fakeToken), "el cambio en n.ipynb")
	// Un comando vacío cae en el texto nuevo, que no hay
	passes("comando vacío", guard("command", ""))
}

// Un mínimo de largo se cuenta como en JavaScript: un emoji vale dos
func TestGuardSecretsCountsLikeJavaScript(t *testing.T) {
	assignment := "Pass" + "word" + ` = "`
	if got := findSecret(assignment+rep("😀", 4)+`"`, "a.cs", false); got != "contraseña o API key literal" {
		t.Errorf("cuatro emojis (8 unidades): %q", got)
	}
	if got := findSecret(assignment+rep("😀", 3)+`a"`, "a.cs", false); got != "" {
		t.Errorf("tres emojis y una letra (7 unidades): %q", got)
	}
	// El valor se lee del texto original: un placeholder después de un emoji sigue siendo un placeholder
	if got := findSecret("😀 "+assignment+`${CLAVE}xx"`, "a.cs", false); got != "" {
		t.Errorf("placeholder después de un emoji: %q", got)
	}
	if got := findSecret(`😀 "`+"Pass"+`word": "Contraseña 𝐀"`, "a.json", false); got != "" {
		t.Errorf("texto de UI con una letra fuera del plano básico: %q", got)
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
			t.Errorf("extname(%q) = %q, esperado %q", name, got, want)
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
		t.Errorf("sin lecciones ni snapshots: %q, código %d", out, code)
	}

	// tasks/lessons.md se carga solo; con `tasks` como enlace no, porque puede apuntar a texto de un tercero
	lessonsOf := func(dir string) string {
		out, _ := hook(t, "session-start", nil, event("cwd", filepath.Join(home, dir)))
		return out
	}
	put(t, home, "propio/tasks/lessons.md", "\ufeff\n LECCION-DE-PRUEBA \"x\"\n\n")
	want := `{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"Lecciones de este proyecto (tasks/lessons.md). Aplicarlas en esta sesión; si una no sirvió, reformularla ahí mismo:\n\nLECCION-DE-PRUEBA \"x\""}}`
	if got := lessonsOf("propio"); got != want {
		t.Errorf("tasks/lessons.md se carga al abrir la sesión:\n%s\nesperado:\n%s", got, want)
	}
	if err := os.Mkdir(filepath.Join(home, "enlazado"), 0o777); err != nil {
		t.Fatal(err)
	}
	target, link := filepath.Join(home, "propio", "tasks"), filepath.Join(home, "enlazado", "tasks")
	var err error
	if runtime.GOOS == "windows" {
		// Una unión de carpetas no pide permisos, como la que crea Node con 'junction'
		err = exec.Command("cmd", "/c", "mklink", "/J", link, target).Run()
	} else {
		err = os.Symlink(target, link)
	}
	if err != nil {
		t.Logf("no se pudo crear el enlace: %v", err)
	} else if got := lessonsOf("enlazado"); got != "" {
		t.Errorf("con tasks como enlace no se carga: %q", got)
	}

	// Vacío no se carga; largo se recorta en 12000 unidades
	put(t, home, "vacio/tasks/lessons.md", " \n\t")
	if got := lessonsOf("vacio"); got != "" {
		t.Errorf("lessons.md vacío: %q", got)
	}
	put(t, home, "largo/tasks/lessons.md", rep("a", lessonsMaxChars)+"b")
	if got := lessonsOf("largo"); !strings.Contains(got, `\n\n`+rep("a", lessonsMaxChars)+`\n\n[recortado: leer el resto en tasks/lessons.md]"`) {
		t.Errorf("lessons.md largo no quedó recortado: …%s", got[max(0, len(got)-80):])
	}

	// Versionado: vino con el repo, no se carga solo
	put(t, home, "versionado/tasks/lessons.md", "LECCION-AJENA")
	versioned := filepath.Join(home, "versionado")
	gitRun(t, versioned, "init", "-q")
	if got := lessonsOf("versionado"); !strings.Contains(got, "LECCION-AJENA") {
		t.Errorf("sin versionar se carga: %q", got)
	}
	gitRun(t, versioned, "add", "-A")
	if got := lessonsOf("versionado"); got != "" {
		t.Errorf("un lessons.md versionado no se carga: %q", got)
	}
}

func TestSessionStartPrunesGraphifySnapshots(t *testing.T) {
	isolateGit(t)
	root := t.TempDir()
	for _, day := range []string{"2026-01-01", "2026-01-02", "2026-01-03", "2026-01-04", "2026-01-05"} {
		put(t, root, "graphify-out/"+day+"/graph.json", "{}")
		put(t, root, "graphify-out/"+day+"/.graphify_labels.json", "{}")
	}
	put(t, root, "graphify-out/2026-01-02/notas.txt", "de la persona") // con otro archivo no se borra
	put(t, root, "graphify-out/graph.json", "{}")
	put(t, root, "graphify-out/2026-1-1/graph.json", "{}")

	out, code := hook(t, "session-start", nil, event("cwd", root))
	if want := `{"systemMessage":"graphify: 2 snapshots diarios viejos borrados de graphify-out/ (quedan 2)"}`; out != want || code != 0 {
		t.Errorf("salida %q, código %d", out, code)
	}
	for name, want := range map[string]bool{"2026-01-01": false, "2026-01-02": true, "2026-01-03": false, "2026-01-04": true, "2026-01-05": true, "2026-1-1": true, "graph.json": true} {
		if got := exists(filepath.Join(root, "graphify-out", name)); got != want {
			t.Errorf("graphify-out/%s existe = %v", name, got)
		}
	}
	if out, _ := hook(t, "session-start", nil, event("cwd", root)); out != "" {
		t.Errorf("segunda corrida: %q", out)
	}
}

// El hook de formato corre el prettier que dejó `npm install`, no uno versionado en el repo (vino con el clon)
func TestFormatPrettier(t *testing.T) {
	isolateGit(t)
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("sin node en el PATH")
	}
	repo := t.TempDir()
	ranMark := filepath.Join(repo, "node_modules", "prettier", "bin", "CORRIO")
	put(t, repo, "node_modules/prettier/bin/prettier.cjs", "require('node:fs').writeFileSync(require('node:path').join(__dirname, 'CORRIO'), process.argv.slice(2).join(' '));\n")
	put(t, repo, "package.json", `{"prettier":{}}`)
	put(t, repo, "a.ts", "const a = 1;\n")
	formatHook := func() {
		t.Helper()
		if out, code := hook(t, "format-prettier", nil, event("cwd", repo, "tool_input", jsonx.Obj("file_path", "a.ts"))); out != "" || code != 0 {
			t.Errorf("salida %q, código %d", out, code)
		}
	}
	formatHook()
	if exists(ranMark) {
		t.Fatal("sin repo git no se sabe de dónde salió ese prettier: el hook no lo corre")
	}
	gitRun(t, repo, "init", "-q")
	formatHook()
	ran, err := os.ReadFile(ranMark)
	if err != nil {
		t.Fatal("prettier sin versionar: el hook lo corre")
	}
	if want := "--write " + filepath.Join(repo, "a.ts"); string(ran) != want {
		t.Errorf("prettier corrió con %q, esperado %q", ran, want)
	}
	os.Remove(ranMark)

	// Sin config de Prettier en el camino, el proyecto no lo usa
	os.Remove(filepath.Join(repo, "package.json"))
	formatHook()
	if exists(ranMark) {
		t.Error("sin config de Prettier el hook no formatea")
	}
	put(t, repo, ".prettierrc", "{}")
	// Otra extensión no se formatea
	if hook(t, "format-prettier", nil, event("cwd", repo, "tool_input", jsonx.Obj("file_path", "a.cs"))); exists(ranMark) {
		t.Error("un .cs no pasa por prettier")
	}

	gitRun(t, repo, "add", "-A")
	gitRun(t, repo, "commit", "-q", "-m", "todo versionado")
	formatHook()
	if exists(ranMark) {
		t.Error("prettier versionado en el repo: el hook no lo corre")
	}
}

// fakeDotnet pone en el PATH un `dotnet` que anota sus argumentos en mark y falla con --verify-no-changes.
// En Windows es un .cmd: pasa por cmd.exe, como un shim.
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
			t.Errorf("salida %q, código %d", out, code)
		}
	}
	gitRun(t, repo, "init", "-q")
	formatHook()
	if exists(mark) {
		t.Fatal("sin .editorconfig el repo no define su estilo: no se formatea")
	}
	put(t, repo, ".editorconfig", "root = true\n")
	formatHook()
	ran, err := os.ReadFile(mark)
	if err != nil {
		t.Fatal("archivo nuevo con .editorconfig: se formatea")
	}
	for _, want := range []string{"format", "whitespace", "--folder", "--include", filepath.Join("src", "A.cs")} {
		if !strings.Contains(string(ran), want) {
			t.Errorf("dotnet corrió con %q, falta %q", ran, want)
		}
	}
	os.Remove(mark)

	// En HEAD y sin formatear (el dotnet de prueba falla con --verify-no-changes): no se toca
	gitRun(t, repo, "add", "-A")
	gitRun(t, repo, "commit", "-q", "-m", "base")
	formatHook()
	if exists(mark) {
		t.Error("un archivo que en HEAD no estaba formateado no se formatea")
	}
	if leftovers, _ := filepath.Glob(filepath.Join(repo, "src", ".format-head-*")); len(leftovers) > 0 {
		t.Errorf("quedó la copia temporal: %v", leftovers)
	}
}

// Monorepo con Angular en la raíz y una API NestJS en `api/`: los hooks de front no actúan sobre la API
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
	want := `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"guard-spec: la skill develop-front no crea archivos de test (§08). Aprobá solo si pediste tests explícitamente."}}`
	if got := specAsk("src/app/user.spec.ts"); got != want {
		t.Errorf("guard-spec pregunta en la parte Angular: %q", got)
	}
	if got := specAsk(filepath.Join(mono, "src", "app", "USER.TEST.TS")); got != want {
		t.Errorf("guard-spec con ruta absoluta: %q", got)
	}
	if got := specAsk("api/src/users/users.service.spec.ts"); got != "" {
		t.Errorf("guard-spec no actúa en la API NestJS: %q", got)
	}
	if got := specAsk("src/app/user.ts"); got != "" {
		t.Errorf("guard-spec solo mira archivos de test: %q", got)
	}
	put(t, mono, "src/app/ya.spec.ts", "")
	if got := specAsk("src/app/ya.spec.ts"); got != "" {
		t.Errorf("editar un spec que ya existe no pregunta: %q", got)
	}
	os.Remove(filepath.Join(mono, "src", "app", "ya.spec.ts"))

	if out, code := hook(t, "guard-rules", []string{"--reporte"}, ""); out != "Sin hallazgos.\n" || code != 0 {
		t.Errorf("reporte sin cambios: %q, código %d", out, code)
	}
	if out, code := hook(t, "guard-rules", nil, event("cwd", mono)); out != "" || code != 0 {
		t.Errorf("Stop sin cambios: %q, código %d", out, code)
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
		"src/app/viejo.ts:2: Miembro private sin prefijo _ (02 §2.3)",
		"projects/ui/src/boton.scss:1: rem en una librería: px, depende del html de cada app consumidora (07 §7.2)",
		"src/app/components/lista.component.ts:1: Sufijo en el nombre: user-list.ts exporta UserList (01)",
		"src/app/components/lista.component.ts:1: Carpeta components/ fuera de shared/: anidar en la carpeta del padre (01)",
		"src/app/grande.html:201: 201 líneas, máximo 200: dividir por responsabilidad (01 §1.4)",
		"src/app/user.ts:1: @Input / @Output: usar input() / output() (02)",
	}
	report, code := hook(t, "guard-rules", []string{"--reporte"}, "")
	if report != strings.Join(findings, "\n")+"\n" || code != 1 {
		t.Errorf("guard-rules revisa Angular y saltea la API NestJS; código %d, reporte:\n%s", code, report)
	}

	block := `{"decision":"block","reason":"guard-rules (develop-front): el cambio rompe reglas de la skill.\n` + strings.Join(findings, `\n`) +
		`\nCorregí cada uno. Si alguno es una excepción que pidió el usuario o una convención que el repo ya tenía, decilo en la respuesta final."}`
	if out, code := hook(t, "guard-rules", nil, event("cwd", filepath.Join(mono, "src"))); out != block || code != 0 {
		t.Errorf("Stop con hallazgos; código %d:\n%s\nesperado:\n%s", code, out, block)
	}
	// Una sola vez por turno
	if out, _ := hook(t, "guard-rules", nil, event("cwd", mono, "stop_hook_active", true)); out != "" {
		t.Errorf("con stop_hook_active no vuelve a bloquear: %q", out)
	}

	// Un repo que ya usa sufijos conserva su convención
	put(t, mono, "src/app/otro.service.ts", "export class Otro {}\n")
	gitRun(t, mono, "add", "src/app/otro.service.ts")
	if report, _ := hook(t, "guard-rules", []string{"--reporte"}, ""); strings.Contains(report, "Sufijo en el nombre") {
		t.Errorf("con sufijos ya versionados no se marca el sufijo:\n%s", report)
	}

	// Sin Angular en el package.json no es un repo de front: nada
	put(t, mono, "package.json", `{"dependencies":{"express":"^5.0.0"}}`)
	if out, code := hook(t, "guard-rules", []string{"--reporte"}, ""); out != "" || code != 0 {
		t.Errorf("repo sin Angular: %q, código %d", out, code)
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
			t.Errorf("libraryRoots con %s = %q, esperado %q", content, got, want)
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
			t.Errorf("angularMajor con %s = %d, esperado %d", content, got, want)
		}
	}
}
