package review

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
)

// El binario de prueba hace de comando para `run --`: `helper exit <n>` sale con ese código y
// `helper echo <args>` imprime sus argumentos, uno por línea.
func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == "helper" {
		switch os.Args[2] {
		case "echo":
			fmt.Println(strings.Join(os.Args[3:], "\n"))
		case "exit":
			code, _ := strconv.Atoi(os.Args[3])
			os.Exit(code)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

type result struct {
	status         int
	stdout, stderr string
}

// review corre el comando en el repo: --cwd va con las opciones propias, antes de `--`.
func review(work string, args ...string) result {
	own, rest := args, []string{}
	if split := indexOf(args, "--"); split >= 0 {
		own, rest = args[:split], args[split:]
	}
	argv := append(append(append([]string{}, own...), "--cwd", work), rest...)
	var stdout, stderr bytes.Buffer
	status := run(argv, strings.NewReader(""), &stdout, &stderr)
	return result{status, stdout.String(), stderr.String()}
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=prueba", "-c", "user.email=prueba@example.test", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

func write(t *testing.T, file, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func appendTo(t *testing.T, file, content string) {
	t.Helper()
	previous, _ := os.ReadFile(file)
	write(t, file, string(previous)+content)
}

func parsed(t *testing.T, out result) *jsonx.Object {
	t.Helper()
	object, err := jsonx.ParseObject(out.stdout)
	if err != nil {
		t.Fatalf("no es JSON: %v\n%s\n%s", err, out.stdout, out.stderr)
	}
	return object
}

func setup(t *testing.T, stacks ...string) (home string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("sin git")
	}
	home = t.TempDir()
	t.Setenv("MRYDEX_AI_HOME", filepath.Join(home, ".mrydex-ai"))
	write(t, filepath.Join(home, ".mrydex-ai", "state.json"), jsonx.Compact(jsonx.Obj("stacks", jsonx.List(stacks))))
	return home
}

func expect(t *testing.T, ok bool, message string, detail ...any) {
	t.Helper()
	if !ok {
		t.Error(append([]any{message}, detail...)...)
	}
}

// Revisión con evidencia: el recibo sale solo con lentes y verificación sobre el cambio exacto
func TestReviewFlow(t *testing.T) {
	home := setup(t, "back", "front")
	previousCommand := Command
	expect(t, powershellNote("C:/bin/mrydex-ai.exe review") == "", "ruta simple: sin nota para PowerShell")
	expect(t, strings.Contains(powershellNote("'C:/mi bin/mrydex-ai.exe' review"), "`& ` before") && strings.Contains(powershellNote(`'C:/o'\''b x/mrydex-ai.exe' review`), "written as `''`"), "nota para PowerShell con la ruta entre comillas")
	Command = `"C:/bin/mrydex-ai.exe" review`
	t.Cleanup(func() { Command = previousCommand })
	work := filepath.Join(home, "repo-review")
	source := filepath.Join(work, "src", "AuthService.cs")
	write(t, filepath.Join(work, "README.md"), "hola\n")
	gitIn(t, work, "init", "-q")
	gitIn(t, work, "add", ".")
	gitIn(t, work, "commit", "-q", "-m", "base")
	session := func(kind string) string {
		var stdout, stderr bytes.Buffer
		input := jsonx.Compact(jsonx.Obj("session_id", "s1", "cwd", work))
		if status := run([]string{kind}, strings.NewReader(input), &stdout, &stderr); status != 0 || stderr.Len() > 0 {
			t.Errorf("%s: salida %d, %s", kind, status, stderr.String())
		}
		return stdout.String()
	}
	risk := func() *jsonx.Object { return parsed(t, review(work, "assess", "--json")) }
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	helper := func(args ...string) []string { return append([]string{"run", "--", self, "helper"}, args...) }
	pass := helper("exit", "0")

	expect(t, review(work, "status").stdout == "sin revisión abierta. Siguiente: assess\n", "status sin revisión")
	expect(t, review(work, "start").stdout == "sin cambios: nada que revisar\n", "start sin cambios")
	expect(t, risk().String("risk") == "none" && risk().String("review_due_reason") == "no_changes", "sin cambios")
	session("hook-start")
	appendTo(t, filepath.Join(work, "README.md"), "más\n")
	expect(t, risk().String("risk") == "passive", "solo documentación")
	expect(t, review(work, "start").stdout == "solo documentación: no necesita revisión\n", "start con solo documentación")
	write(t, filepath.Join(work, "src", "design-tokens.scss"), ":root {}\n")
	expect(t, risk().String("risk") == "medium", "riesgo medio")
	expect(t, session("hook-stop") == "", "riesgo medio: sin recordatorio")
	write(t, source, "class AuthService {}\n")
	assessed := risk()
	reasons, _ := assessed.Array("reasons")
	expect(t, assessed.String("risk") == "high" && assessed.Bool("review_due") && len(reasons) > 0 && reasons[0].(*jsonx.Object).String("code") == "seguridad", "alto riesgo", jsonx.Compact(assessed))
	expect(t, strings.Join(assessed.Strings("lenses"), ",") == "revisor-confiabilidad,revisor-auth", "lentes", assessed.Strings("lenses"))
	text := review(work, "assess").stdout
	expect(t, text == "riesgo: high (3 archivos, 3 líneas)\n  - seguridad: src/AuthService.cs\nrevisión: sí (high_risk); seguir con start\n", "assess en texto", text)
	reminder := session("hook-stop")
	expect(t, strings.Contains(reminder, `"decision":"block"`) && strings.Contains(reminder, "Run `\\\"C:/bin/mrydex-ai.exe\\\" review start`") && strings.Contains(reminder, "(seguridad: src/AuthService.cs)"), "alto riesgo hecho en la sesión: recordatorio", reminder)
	expect(t, session("hook-stop") == "", "una sola vez por cambio")
	appendTo(t, source, "// otro turno\n")
	expect(t, session("hook-stop") == "", "sin recibo todavía: no se repite en cada turno")

	missingTx := review(work, "approve")
	expect(t, missingTx.status == 1 && missingTx.stderr == "✖ no hay una revisión abierta: correr start\n", "sin revisión abierta no hay recibo", missingTx.stderr)
	started := review(work, "start")
	expect(t, started.status == 0 && strings.HasPrefix(started.stdout, "cambio congelado ") && strings.Contains(started.stdout, " · riesgo high\n  - seguridad: src/AuthService.cs\nlentes (un subagente cada uno, en paralelo, con el diff y el pedido): revisor-confiabilidad, revisor-auth\ndespués: record por lente, run -- <build o tests>, approve\n"), "start", started.stdout)
	expect(t, review(work, "record", "--lens", "nadie", "--verdict", "ok").stderr == "✖ --lens: uno de revisor-confiabilidad, revisor-auth, refutador\n", "lente desconocido")
	expect(t, review(work, "record", "--lens", "revisor-auth", "--verdict", "tal vez").stderr == "✖ --verdict ok | hallazgos\n", "veredicto desconocido")
	expect(t, review(work, "record", "--lens", "revisor-auth", "--verdict", "hallazgos").status == 1, "hallazgos sin resumen")
	expect(t, review(work, "record", "--lens", "revisor_auth", "--verdict", "hallazgos", "--summary", "falta validar issuer").status == 0, "record con guion bajo")
	recorded := review(work, "record", "--lens", "revisor-confiabilidad", "--verdict", "ok")
	expect(t, recorded.status == 0 && recorded.stdout == "registrado. Falta:\n  - hay hallazgos (revisor-auth): falta el veredicto de refutador\n  - falta una verificación que pase: run -- <build o tests>\n", "record", recorded.stdout)
	expect(t, review(work, "run").stderr == "✖ run -- <comando>\n", "run sin comando")
	expect(t, review(work, pass...).status == 0, "run")
	expect(t, strings.Contains(review(work, helper("echo", "con espacio")...).stdout, "con espacio"), "run conserva las comillas")
	expect(t, strings.Contains(review(work, helper("echo", "a|b&c")...).stdout, "a|b&c"), "run no deja que el shell interprete un argumento")
	// El recibo no guarda el valor de un argumento con nombre de secreto
	expect(t, review(work, helper("exit", "0", "--", "--api-key", "valor-de-prueba-123")...).status == 0, "run con --api-key")
	stored := review(work, "status", "--json").stdout
	expect(t, strings.Contains(stored, "--api-key ***") && !strings.Contains(stored, "valor-de-prueba-123"), "run no guarda el valor de --api-key")
	// Tampoco un token de formato conocido, /p:Password=, una variable ni Bearer. El token se arma acá
	madeToken := "ghp_" + strings.Repeat("b", 36)
	values := []string{madeToken, "clave-de-prueba-1", "otro-valor-2", "opaco-valor-3", "cabecera-valor-4"}
	expect(t, review(work, helper("exit", "0", "--", values[0], "/p:Pass"+"word="+values[1], "MI_TO"+"KEN="+values[2], "Bearer", values[3], "X-Api-Key: "+values[4], "user-secrets", "set", "--secret-file", "a.txt")...).status == 0, "run con secretos")
	redacted := review(work, "status", "--json").stdout
	for _, value := range values {
		expect(t, !strings.Contains(redacted, value), "run no guarda tokens ni valores de secretos", value)
	}
	expect(t, strings.Contains(redacted, "user-secrets set --secret-file a.txt"), "run no redacta de más")
	if runtime.GOOS == "windows" {
		// Un script de la carpeta (gradlew, build.cmd) se sigue encontrando: solo git queda limitado al PATH.
		// Ignorado por git: no cuenta como cambio del repo de prueba
		if previous, had := os.LookupEnv("NoDefaultCurrentDirectoryInExePath"); had {
			os.Unsetenv("NoDefaultCurrentDirectoryInExePath")
			defer os.Setenv("NoDefaultCurrentDirectoryInExePath", previous)
		}
		appendTo(t, filepath.Join(work, ".git", "info", "exclude"), "saluda.cmd\n")
		write(t, filepath.Join(work, "saluda.cmd"), "@echo SCRIPT-LOCAL\r\n")
		expect(t, strings.Contains(review(work, "run", "--", "saluda").stdout, "SCRIPT-LOCAL"), "run encuentra un script de la carpeta")
		os.Remove(filepath.Join(work, "saluda.cmd"))
	}
	expect(t, strings.Contains(review(work, "approve").stderr, "refutador"), "con hallazgos hace falta el refutador")
	review(work, "record", "--lens", "refutador", "--verdict", "hallazgos", "--summary", "confirmado")
	confirmed := review(work, "approve")
	expect(t, confirmed.status == 1 && strings.Contains(confirmed.stderr, "✖ no se puede aprobar:\n  - hallazgos confirmados: corregir el código y correr start de nuevo\n"), "hallazgo confirmado: no se aprueba", confirmed.stderr)

	// Corrección: el cambio es otro, el veredicto viejo no vale y todos los lentes lo miran de nuevo
	write(t, source, "class AuthService { /* issuer */ }\n")
	changed := review(work, "record", "--lens", "refutador", "--verdict", "ok")
	expect(t, changed.status == 1 && changed.stderr == "✖ el código cambió después de congelarlo: correr start de nuevo\n", "el código cambió", changed.stderr)
	expect(t, strings.Contains(review(work, "status").stdout, "el código cambió: correr start de nuevo\nsiguiente: start\n"), "status con el código cambiado")
	correction := parsed(t, review(work, "start", "--json"))
	expect(t, correction.String("correction_of") != "" && len(correction.Strings("lenses")) == 2, "corrección: todos los lentes")
	expect(t, corrections(correction) == 1, "una corrección tras hallazgos confirmados")
	expect(t, strings.Join(correction.Keys(), ",") == "candidate,repo,head,base,risk,reasons,escalation,lenses,results,checks,correction_of,corrections,started_at", "orden de las claves", correction.Keys())
	// Tope: tras dos correcciones con hallazgos confirmados, lo que sigue es informar, no otra vuelta
	review(work, "record", "--lens", correction.Strings("lenses")[0], "--verdict", "hallazgos", "--summary", "sigue")
	review(work, "record", "--lens", "refutador", "--verdict", "hallazgos", "--summary", "confirmado")
	write(t, source, "class AuthService { /* issuer, lifetime */ }\n")
	second := parsed(t, review(work, "start", "--json"))
	expect(t, corrections(second) == 2, "segunda corrección")
	expect(t, corrections(parsed(t, review(work, "start", "--json"))) == 2, "repetir start no suma")
	expect(t, corrections(parsed(t, review(work, "start", "--fresh", "--json"))) == 2, "--fresh no reinicia el tope")
	expect(t, strings.Contains(review(work, "start").stdout, "correcciones 2 de 2"), "start muestra la vuelta")
	review(work, "record", "--lens", second.Strings("lenses")[0], "--verdict", "hallazgos", "--summary", "sigue")
	expect(t, strings.Contains(review(work, "record", "--lens", "refutador", "--verdict", "hallazgos", "--summary", "confirmado").stdout, "informar al usuario"), "tope de correcciones")
	for _, lens := range correction.Strings("lenses") {
		review(work, "record", "--lens", lens, "--verdict", "ok")
	}
	failed := review(work, helper("exit", "3")...)
	expect(t, failed.status == 3 && strings.HasSuffix(failed.stdout, ": salida 3\n"), "run devuelve la salida del comando", failed.stdout)
	expect(t, review(work, pass...).status == 0, "run")
	blocked := review(work, "approve")
	expect(t, blocked.status == 1 && strings.Contains(blocked.stderr, "  - falló (salida 3): "), "una verificación que falla frena el recibo", blocked.stderr)
	fresh := parsed(t, review(work, "start", "--fresh", "--json"))
	checks, isList := fresh.Array("checks")
	expect(t, isList && len(checks) == 0, "--fresh descarta la revisión abierta")

	write(t, source, "class AuthService { /* issuer, audience */ }\n")
	expect(t, strings.Join(parsed(t, review(work, "start", "--json")).Strings("lenses"), ",") == "revisor-confiabilidad,revisor-auth", "lentes de la corrección")
	// Los lentes corren en paralelo y sus record llegan juntos: no se pisan
	var wait sync.WaitGroup
	for _, lens := range []string{"revisor-confiabilidad", "revisor-auth"} {
		wait.Add(1)
		go func() {
			defer wait.Done()
			review(work, "record", "--lens", lens, "--verdict", "ok")
		}()
	}
	wait.Wait()
	review(work, pass...)
	status := review(work, "status")
	expect(t, strings.HasSuffix(status.stdout, " · atada al cambio actual\nsiguiente: approve\n"), "status antes de aprobar", status.stdout)
	approved := review(work, "approve")
	lines := strings.Split(approved.stdout, "\n")
	expect(t, approved.status == 0 && len(lines) == 4 && strings.HasSuffix(lines[0], ": riesgo high, lentes revisor-confiabilidad, revisor-auth, 1 verificaciones") && lines[2] == "El recibo no autoriza commit, push ni PR: eso lo decide la persona.", "approve", approved.stdout, approved.stderr)
	// El recibo lleva su propio hash: el del recibo sin ese campo, en una línea
	receipt, err := os.ReadFile(lines[1])
	if err != nil {
		t.Fatal(err)
	}
	stamped, err := jsonx.ParseObject(string(receipt))
	if err != nil {
		t.Fatal(err)
	}
	expect(t, string(receipt) == jsonx.Pretty(stamped)+"\n", "formato del recibo")
	keys := stamped.Keys()
	expect(t, keys[0] == "schema" && strings.Join(keys[len(keys)-2:], ",") == "approved_at,sha256" && stamped.String("schema") == "mrydex-ai.review-receipt/v1", "claves del recibo", keys)
	hash := stamped.String("sha256")
	stamped.Delete("sha256")
	expect(t, sha(jsonx.Compact(stamped)) == hash, "hash del recibo")
	_, err = os.Stat(filepath.Join(filepath.Dir(filepath.Dir(lines[1])), "tx.json"))
	expect(t, os.IsNotExist(err), "approve cierra la revisión")
	expect(t, risk().String("review_due_reason") == "already_reviewed", "cambio con recibo")
	expect(t, strings.HasPrefix(review(work, "start").stdout, "este cambio ya tiene recibo ("), "start con recibo")
	expect(t, session("hook-stop") == "", "cambio con recibo: sin recordatorio")
	appendTo(t, source, "// después del recibo\n")
	expect(t, strings.Contains(session("hook-stop"), `"decision":"block"`), "cambio nuevo después de un recibo: se recuerda de nuevo")

	// --base-ref revisa commits en vez del working tree; un escalado sube el riesgo
	based := review(work, "assess", "--base-ref", "no-existe")
	expect(t, based.status == 1 && based.stderr == "✖ --base-ref: no-existe no es un commit de este repo\n", "--base-ref desconocido", based.stderr)
	expect(t, parsed(t, review(work, "assess", "--json", "--base-ref", "HEAD")).String("risk") == "none", "--base-ref sin commits nuevos")
	escalated := parsed(t, review(work, "assess", "--json", "--escalate-item", "4", "--escalate-reason", "dos hilos"))
	last, _ := escalated.Array("reasons")
	expect(t, jsonx.Compact(last[len(last)-1]) == `{"code":"escalado_por_agente","detail":"concurrencia: dos hilos"}` && strings.HasSuffix(strings.Join(escalated.Strings("lenses"), ","), "revisor-riesgo"), "escalado", jsonx.Compact(escalated))
	expect(t, review(work, "assess", "--escalate-item", "7", "--escalate-reason", "x").stderr == "✖ --escalate-item: del 1 al 6 (1 datos o efectos irreversibles, 2 seguridad, 3 contratos que consumen otros, 4 concurrencia, 5 entrega o entorno, 6 ningún test lo detectaría)\n", "--escalate-item fuera de rango")
	expect(t, review(work, "assess", "--escalate-item", "2").stderr == "✖ --escalate-item y --escalate-reason van juntos\n", "--escalate-item sin motivo")
	var stdout, stderr bytes.Buffer
	expect(t, run([]string{"assess", "--cwd", work, "--base-ref"}, strings.NewReader(""), &stdout, &stderr) == 1 && stderr.String() == "✖ --base-ref necesita un valor\n", "opción sin valor", stderr.String())
	stderr.Reset()

	review(work, "mode", "off")
	expect(t, strings.Contains(review(work, "assess").stdout, "desactivada"), "mode off")
	expect(t, session("hook-stop") == "", "desactivada: sin recordatorio")
	expect(t, review(work, "mode", "status").stdout == "revisión con evidencia: desactivada\n", "mode status")
	expect(t, review(work, "mode", "on").stdout == "revisión con evidencia: activada\n", "mode on")
	expect(t, review(work, "mode", "tal vez").stderr == "✖ mode on | off | status\n", "mode desconocido")
	unknown := review(work, "aprobar")
	expect(t, unknown.status == 1 && unknown.stderr == "✖ Comandos: assess | start | run -- <comando> | record | approve | status | mode on|off|status\n", "comando desconocido", unknown.stderr)
	outside := review(home, "assess")
	expect(t, outside.status == 1 && outside.stderr == "✖ "+home+" no está en un repo git\n", "fuera de un repo", outside.stderr)
	expect(t, run([]string{"hook-otro"}, strings.NewReader(""), &stdout, &stderr) == 0 && stdout.Len()+stderr.Len() == 0, "un hook nunca falla")
	expect(t, run([]string{"hook-stop"}, strings.NewReader("no es json"), &stdout, &stderr) == 0 && stdout.Len()+stderr.Len() == 0, "hook con entrada rota")
}

// Revisión con solo juegos: un archivo `token*` va al lente general, porque revisor-auth no está instalado
func TestReviewGameOnly(t *testing.T) {
	home := setup(t, "game")
	repo := filepath.Join(home, "juego")
	write(t, filepath.Join(repo, "token_shop.gd"), "extends Node\n")
	gitIn(t, repo, "init", "-q")
	started := review(repo, "start").stdout
	expect(t, strings.Contains(started, "revisor-riesgo") && !strings.Contains(started, "revisor-auth"), "lentes con solo juegos", started)
	os.Remove(filepath.Join(repo, "token_shop.gd"))
	write(t, filepath.Join(repo, "web.gd"), "var html = \"innerHTML\"\n")
	content := review(repo, "start").stdout
	expect(t, strings.Contains(content, "seguridad") && !strings.Contains(content, "revisor-auth"), "lente por contenido con solo juegos", content)
}

// Un archivo sin trackear cuenta por su contenido: binario, enorme o carpeta con su propio repo
func TestUntracked(t *testing.T) {
	home := setup(t)
	repo := filepath.Join(home, "repo")
	write(t, filepath.Join(repo, "a.txt"), "uno\ndos")
	write(t, filepath.Join(repo, "b.bin"), "a\x00b\n")
	write(t, filepath.Join(repo, "vacio.txt"), "")
	gitIn(t, repo, "init", "-q")
	first := readCandidate(repo, "")
	expect(t, first.head == "" && first.base == "" && len(first.files) == 3 && first.id != "", "repo sin commits", first)
	lines := map[string]int{}
	for _, file := range first.files {
		lines[file.path] = file.lines
	}
	expect(t, lines["a.txt"] == 2 && lines["b.bin"] == 0 && lines["vacio.txt"] == 0, "líneas de un archivo sin trackear", lines)
	expect(t, first.added == "uno\ndos\n\n", "texto agregado", strconv.Quote(first.added))
	expect(t, readCandidate(repo, "").id == first.id, "el mismo cambio tiene el mismo id")
	appendTo(t, filepath.Join(repo, "a.txt"), "\n")
	expect(t, readCandidate(repo, "").id != first.id, "otro contenido, otro id")
}
