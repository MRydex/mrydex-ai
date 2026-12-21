package installer

// Pruebas de las piezas del instalador, sin correr el comando. El ciclo de vida completo está en lifecycle_test.go.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	hookcmd "github.com/MRydex/mrydex-ai/internal/hooks"
	"github.com/MRydex/mrydex-ai/internal/jsonx"
)

// sandbox deja el instalador mirando un home temporal y devuelve lo que imprime.
func sandbox(t *testing.T) (dir string, out *bytes.Buffer) {
	t.Helper()
	dir = t.TempDir()
	for name, value := range map[string]string{
		"HOME": dir, "USERPROFILE": dir, "MRYDEX_AI_HOME": filepath.Join(dir, ".mrydex-ai"),
		"CODEX_HOME": "", "COPILOT_HOME": "", "XDG_CONFIG_HOME": "",
	} {
		t.Setenv(name, value)
	}
	savedHome, savedOut, savedErr, savedOpts := home, stdout, stderr, opts
	out = &bytes.Buffer{}
	home, stdout, stderr = dir, out, out
	opts.dryRun, opts.noExternal, opts.mode, opts.modeSet, opts.advisor = false, false, "", false, ""
	reset := func() {
		written, hashes, preserved = map[string]bool{}, map[string]string{}, nil
		useLedger(nil)
		watched, watchedOrder = map[string][]byte{}, nil
		snapshot.dir, snapshot.entries = "", nil
	}
	reset()
	t.Cleanup(func() {
		reset()
		home, stdout, stderr, opts = savedHome, savedOut, savedErr, savedOpts
	})
	return dir, out
}

func put(t *testing.T, file, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func slurp(t *testing.T, file string) string {
	t.Helper()
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func expect(t *testing.T, ok bool, format string, args ...any) {
	t.Helper()
	if !ok {
		t.Errorf(format, args...)
	}
}

func equal[T any](t *testing.T, got, want T, what string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\n  got  %#v\n  want %#v", what, got, want)
	}
}

// linkDir crea un enlace a una carpeta: junction en Windows (no pide permisos), symlink en el resto.
func linkDir(t *testing.T, target, link string) {
	t.Helper()
	var err error
	if runtime.GOOS == "windows" {
		err = exec.Command("cmd", "/d", "/c", "mklink", "/J", link, target).Run()
	} else {
		err = os.Symlink(target, link)
	}
	if err != nil {
		t.Fatalf("enlace %s: %v", link, err)
	}
	t.Cleanup(func() { os.Remove(link) })
}

func asset(t *testing.T, name string) string {
	t.Helper()
	content, err := fs.ReadFile(assets, name)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func golden(t *testing.T, name string, into any) {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(content, into); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func shortHash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])[:12]
}

func labels(dirs []skillDir) []string {
	names := []string{}
	for _, each := range dirs {
		names = append(names, each.label)
	}
	return names
}

// Si la copia falla, la carpeta queda como está y su hash sigue: la corrida siguiente todavía ve los cambios
func TestCarryFolder(t *testing.T) {
	sandbox(t)
	probe := t.TempDir()
	put(t, filepath.Join(probe, "a.md"), "uno")
	recordFolder(probe)
	recorded := hashes[absPath(probe)]
	useLedger(&installState{hashes: map[string]string{absPath(probe): "hash-anterior"}})
	carryFolder(probe)
	expect(t, recorded != "" && hashes[absPath(probe)] == "hash-anterior", "el hash anterior se arrastra: %q", hashes[absPath(probe)])
}

// Detección de stack: una API NestJS es backend, por `nest-cli.json` o por `@nestjs/core` en package.json
func TestStacksForRepo(t *testing.T) {
	unity := map[string]string{"ProjectSettings/ProjectVersion.txt": "m_EditorVersion: 6000.7.0f1", "Juego.sln": "", "Assembly-CSharp.csproj": ""}
	with := func(base map[string]string, extra map[string]string) map[string]string {
		merged := map[string]string{}
		for name, text := range base {
			merged[name] = text
		}
		for name, text := range extra {
			merged[name] = text
		}
		return merged
	}
	for _, each := range []struct {
		files map[string]string
		want  []string
		what  string
	}{
		{map[string]string{"nest-cli.json": "{}", "angular.json": "{}"}, []string{"back", "front"}, "nest-cli.json en la raíz es back"},
		{map[string]string{"api/nest-cli.json": "{}", "angular.json": "{}"}, []string{"back", "front"}, "nest-cli.json un nivel abajo es back"},
		{map[string]string{"package.json": `{"dependencies":{"@nestjs/core":"^11.0.1"}}`}, []string{"back"}, "@nestjs/core en package.json es back y no front"},
		{map[string]string{"package.json": `{"dependencies":{"@angular/core":"^22.0.0"}}`}, []string{"front"}, "un repo Angular no es back"},
		// Juegos: Unity, Unreal y Godot con C# generan .sln y .csproj, y no por eso son backend
		{unity, []string{"game"}, "Unity no es back"},
		{map[string]string{"Juego.uproject": "{}", "Juego.sln": ""}, []string{"game"}, "Unreal no es back"},
		{map[string]string{"dev/project.godot": "", "dev/Juego.csproj": "", "dev/Juego.sln": ""}, []string{"game"}, "Godot con C# un nivel abajo no es back"},
		{map[string]string{"project.godot": "", "Juego.csproj": "", "Tests/Tests.csproj": ""}, []string{"game"}, "los tests de un juego no son back"},
		{with(unity, map[string]string{"server/Program.cs": ""}), []string{"back", "game"}, "el servidor dentro de un juego sí es back"},
		{with(unity, map[string]string{"server/Server.sln": "", "server/src/Api/Program.cs": ""}), []string{"back", "game"}, "un servidor con su solución dentro de un juego es back"},
		{map[string]string{"dev/project.godot": "", "server/Api.csproj": ""}, []string{"back", "game"}, "juego y servidor en carpetas hermanas"},
		{map[string]string{"Api.sln": "", "src/Api.csproj": ""}, []string{"back"}, "una API .NET no es un juego"},
	} {
		root := t.TempDir()
		for name, text := range each.files {
			put(t, filepath.Join(root, filepath.FromSlash(name)), text)
		}
		equal(t, stacksForRepo(root, stackKeys), each.want, each.what)
	}
}

// Un juego registrado con solo back y front instalados: no recibe nada y lo dice
func TestWorkspaceOfMissingStack(t *testing.T) {
	_, out := sandbox(t)
	root := t.TempDir()
	put(t, filepath.Join(root, "project.godot"), "")
	installWorkspace(root, []string{"back", "front"})
	expect(t, strings.Contains(out.String(), "install --stack game") && len(dirNames(root)) == 1, "repo de un stack sin instalar: avisa y no escribe: %s", out)
}

func TestHooksAndRolesByStack(t *testing.T) {
	names := func(keys ...string) []string {
		var list []string
		for _, each := range hooksFor(keys) {
			list = append(list, each.name)
		}
		return list
	}
	count := func(name string, keys ...string) int {
		return len(filter(names(keys...), func(each string) bool { return each == name }))
	}
	equal(t, names("game"), []string{"guard-secrets", "review", "review", "format-dotnet"}, "solo juegos: sin hooks de Angular ni Prettier")
	equal(t, count("format-dotnet", "back", "game"), 1, "format-dotnet: una vez con back y juegos")
	equal(t, []int{count("format-prettier", "back"), count("format-prettier", "front"), count("format-prettier", "back", "front")}, []int{1, 1, 1}, "format-prettier: una vez con cualquier stack")
	for _, each := range hooksFor(stackKeys) {
		expect(t, slices.Contains(hookcmd.Names, each.name) || each.name == "review", "el hook %s no es un subcomando del binario", each.name)
	}

	equal(t, len(sharedRoles(nil)), 0, "sin stacks no hay roles compartidos")
	for _, keys := range [][]string{{"back"}, {"front"}, {"back", "front"}} {
		executor := sharedRoles(keys)[0]
		expect(t, containsAll(executor.instructions, "`odd/tasks/<feature>.md`", "`## Log`", "(`S#`)"), "%s %v: lee el documento de la task y reporta sus specs", executor.name, keys)
	}
	// Con un solo stack el texto es solo de ese stack y va seguido, sin una viñeta por repo
	onlyBack, onlyFront := sharedRoles([]string{"back"})[0].instructions, sharedRoles([]string{"front"})[0].instructions
	expect(t, !containsAny(onlyBack, []string{"Angular", "develop-front", "\n   - En un repo"}), "ejecutor solo back: sin texto de front")
	expect(t, !containsAny(onlyFront, []string{"dotnet", "develop-back", "\n   - En un repo"}), "ejecutor solo front: sin texto de back")
	for _, text := range []string{onlyBack, onlyFront} {
		expect(t, strings.Contains(text, "NECESITA_ADVISOR: <error exacto>"), "migración en rojo: se frena con el error exacto")
	}
	var onlyGame []string
	for _, each := range sharedRoles([]string{"game"}) {
		onlyGame = append(onlyGame, each.instructions)
	}
	gameText := strings.Join(onlyGame, ",")
	expect(t, !regexp.MustCompile(`develop-(back|front)|Angular|dotnet`).MatchString(gameText) && strings.Contains(gameText, "develop-game"), "ejecutor y revisor solo juegos: sin texto web")
	webOnly := regexp.MustCompile(`offensive|xss|cors|ui|browser`)
	for _, source := range stacks["game"].external {
		for _, name := range source.skills {
			expect(t, !webOnly.MatchString(name), "juegos no instala skills web: %s", name)
		}
	}
}

func containsAll(text string, parts ...string) bool {
	for _, part := range parts {
		if !strings.Contains(text, part) {
			return false
		}
	}
	return true
}

// Los subagentes, los hooks y el bloque global de cada combinación de stacks, contra lo que generaba la versión
// en JavaScript (hasta la 4.2.9). testdata/roles.json guarda el hash de cada texto.
func TestRolesGolden(t *testing.T) {
	sandbox(t)
	var cases []struct {
		Keys               []string
		Hooks              [][]any
		Block, BlockMemory *string
		Targets            []struct {
			Label, Root string
			Files       [][2]string
		}
	}
	golden(t, "roles.json", &cases)
	equal(t, len(cases), 8, "combinaciones de stacks")
	for _, each := range cases {
		var hooks [][]any
		for _, own := range hooksFor(each.Keys) {
			hooks = append(hooks, []any{own.event, own.matcher, own.name, own.args, float64(own.timeout)})
		}
		equal(t, hooks, each.Hooks, "hooks de "+strings.Join(each.Keys, "+"))
		if len(each.Keys) > 0 {
			for _, block := range []struct {
				memory string
				want   *string
			}{{"", each.Block}, {memoryBlock, each.BlockMemory}} {
				text := strings.ReplaceAll(delegationBlock(each.Keys, block.memory), reviewCommand(), "{{REVIEW}}")
				expect(t, block.want != nil && shortHash(text) == *block.want, "bloque global de %v (memoria: %v) cambió", each.Keys, block.memory != "")
			}
		}
		equal(t, len(each.Targets), len(subagentTargets), "agentes con subagentes")
		for i, target := range subagentTargets {
			roles := rolesFor(each.Keys)
			if target.label == "Claude Code" {
				roles = append(roles, exploreRole)
			}
			files := [][2]string{}
			for _, own := range roles {
				files = append(files, [2]string{target.file(own), shortHash(target.render(own))})
			}
			want := each.Targets[i]
			if want.Files == nil {
				want.Files = [][2]string{}
			}
			equal(t, []string{target.label, target.root}, []string{want.Label, want.Root}, "agente")
			equal(t, files, want.Files, "subagentes de "+strings.Join(each.Keys, "+")+" en "+target.label)
		}
	}
}

// Operaciones sobre el bloque marcado de los archivos de instrucciones
func TestBlocksGolden(t *testing.T) {
	var cases []struct {
		Text, Append, DropLegacy string
		Put, Drop                *string
		Marked                   []string
	}
	golden(t, "blocks.json", &cases)
	const next = "<!-- mrydex-ai:start -->\nNUEVO\n<!-- mrydex-ai:end -->"
	pointer := func(text string, ok bool) *string {
		if !ok {
			return nil
		}
		return &text
	}
	for _, each := range cases {
		equal(t, pointer(withBlock(each.Text, next)), each.Put, "poner el bloque en "+jsonx.Quote(each.Text))
		equal(t, pointer(withBlock(each.Text, "")), each.Drop, "quitar el bloque de "+jsonx.Quote(each.Text))
		equal(t, appendBlock(each.Text, next), each.Append, "agregar el bloque a "+jsonx.Quote(each.Text))
		equal(t, dropBlock(each.Text, "skills-backend-mrydex"), each.DropLegacy, "quitar el bloque anterior de "+jsonx.Quote(each.Text))
		equal(t, append([]string{}, markedBlocks(each.Text)...), each.Marked, "bloques marcados de "+jsonx.Quote(each.Text))
	}
}

func TestMiscGolden(t *testing.T) {
	var cases struct {
		NeedsDownload   [][3]any
		GlobalVersionOf [][2]*string
		HighestTag      [][2]string
		IsNewer         [][3]any
		PatchGraphify   [][2]string
		ParseStacks     []struct {
			Value string
			Keys  []string
		}
	}
	var raw map[string]json.RawMessage
	golden(t, "misc.json", &raw)
	for name, into := range map[string]any{"needsDownload": &cases.NeedsDownload, "globalVersionOf": &cases.GlobalVersionOf, "highestTag": &cases.HighestTag, "isNewer": &cases.IsNewer, "patchGraphify": &cases.PatchGraphify} {
		if err := json.Unmarshal(raw[name], into); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	var stackCases [][2]any
	if err := json.Unmarshal(raw["parseStacks"], &stackCases); err != nil {
		t.Fatal(err)
	}
	for _, each := range cases.NeedsDownload {
		equal(t, needsDownload(each[0].(string), each[1].(string)), each[2].(bool), "needsDownload "+jsonx.Compact(each[0])+" "+each[1].(string))
	}
	for _, each := range cases.GlobalVersionOf {
		want := ""
		if each[1] != nil {
			want = *each[1]
		}
		equal(t, globalVersionOf(*each[0]), want, "globalVersionOf "+jsonx.Quote(*each[0]))
	}
	for _, each := range cases.HighestTag {
		equal(t, highestTag(each[0]), each[1], "highestTag "+jsonx.Quote(each[0]))
	}
	for _, each := range cases.IsNewer {
		equal(t, isNewer(each[0].(string), each[1].(string)), each[2].(bool), "isNewer "+each[0].(string)+" "+each[1].(string))
	}
	for _, each := range cases.PatchGraphify {
		equal(t, patchGraphifySkill(each[0]), each[1], "patchGraphifySkill "+jsonx.Quote(each[0]))
	}
	for _, each := range stackCases {
		var want []string
		if list, ok := each[1].([]any); ok {
			want = jsonx.Strings(list)
		}
		equal(t, parseStacks(each[0].(string)), want, "parseStacks "+jsonx.Compact(each[0]))
	}
	equal(t, len(cases.NeedsDownload)+len(cases.GlobalVersionOf)+len(cases.HighestTag)+len(cases.IsNewer)+len(cases.PatchGraphify)+len(stackCases), 75+9+6+144+11+14, "casos leídos")
}

// El SKILL.md que escribe `graphify install` queda con la regla del bloque global: grep antes que el grafo
func TestPatchGraphifySkill(t *testing.T) {
	upstream := strings.Join([]string{
		"---", "name: graphify",
		`description: "Use for any question about a codebase — the existing graph should answer the question before any raw file search. Turns any input into a graph."`,
		"---", "", "**MANDATORY: You MUST use the Agent tool here. Reading files yourself one-by-one is forbidden. If you do not use the Agent tool you are doing this wrong.**", "",
	}, "\r\n")
	patched := patchGraphifySkill(upstream)
	expect(t, !regexp.MustCompile(`before any raw file search|MANDATORY`).MatchString(patched) && containsAll(patched, "plain text search first", "Use the Agent tool here:"), "parche de la skill de graphify: %s", patched)
	expect(t, strings.HasPrefix(patched, "---\r\nname: graphify\r\ndescription: \"Turns any input") && strings.HasSuffix(patched, "slower.\r\n"), "el parche no toca el resto ni los saltos de línea")
	equal(t, patchGraphifySkill(patched), patched, "parchear dos veces no cambia nada")
	equal(t, patchGraphifySkill("otro texto"), "otro texto", "sin el texto esperado, queda como vino")
}

func TestPublishedVersionHelpers(t *testing.T) {
	expect(t, isNewer("2.1.10", "2.1.9") && !isNewer("2.1.9", "2.1.9") && !isNewer("2.0.9", "2.1.0"), "comparación de versiones")
	// El tag más alto se elige por número, no por orden de texto ni de llegada
	var lines []string
	for _, tag := range []string{"v2.1.13", "v2.1.14", "v1.0.0", "v1.0.2", "v1.0.10"} {
		lines = append(lines, "abc\trefs/tags/"+tag)
	}
	equal(t, highestTag(strings.Join(lines, "\n")), "2.1.14", "el tag más alto")
	equal(t, highestTag(strings.Join(lines[2:], "\r\n")), "1.0.10", "compara por número, también con CRLF")
	equal(t, highestTag(""), "", "sin tags no hay versión")
}

// El resto de las combinaciones del modo de permisos: [modo en el estado, opción, modo actual] -> [modo, estado, aviso]
// Las descargas leen de la red o de una carpeta (`file://`)
func TestFetchTo(t *testing.T) {
	dir, _ := sandbox(t)
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/archivo" {
			http.NotFound(response, request)
			return
		}
		response.Write([]byte("de la red"))
	}))
	defer server.Close()
	out := filepath.Join(dir, "bajado")
	expect(t, fetchTo(server.URL+"/archivo", out) == nil && slurp(t, out) == "de la red", "baja por HTTP")
	expect(t, fetchTo(server.URL+"/otro", filepath.Join(dir, "nada")) != nil && !exists(filepath.Join(dir, "nada")), "un 404 no deja archivo")

	local := filepath.Join(dir, "con espacio", "archivo")
	put(t, local, "de la carpeta")
	location := slashed(local)
	if !strings.HasPrefix(location, "/") {
		location = "/" + location
	}
	address := (&url.URL{Scheme: "file", Path: location}).String()
	equal(t, localPath(address), local, "ruta de una URL file://")
	equal(t, []string{localPath("https://example.com/x"), localPath("C:/x"), localPath("%zz")}, []string{"", "", ""}, "lo que no es file:// no es una ruta local")
	expect(t, fetchTo(address, out) == nil && slurp(t, out) == "de la carpeta", "lee de una carpeta")
	expect(t, !download(address+"-que-no-esta", filepath.Join(dir, "nada")) && !exists(filepath.Join(dir, "nada")), "un archivo que no está no se baja")
}

// La nota del bloque de revisión dice cómo correr en PowerShell un comando con la ruta entre comillas
func TestPowershellNote(t *testing.T) {
	equal(t, powershellNote("C:/Users/ana/.mrydex-ai/bin/mrydex-ai.exe review"), "", "ruta simple: sin nota")
	spaced := powershellNote("'C:/Users/ana maria/.mrydex-ai/bin/mrydex-ai.exe' review")
	expect(t, strings.Contains(spaced, "`& `") && !strings.Contains(spaced, "''"), "ruta con espacios: %s", spaced)
	quoted := powershellNote(`'C:/Users/o'\''neil x/.mrydex-ai/bin/mrydex-ai.exe' review`)
	expect(t, strings.Contains(quoted, "`& `") && strings.Contains(quoted, "as `''`"), "ruta con apóstrofe: %s", quoted)
}

// La línea del hook corre en sh, en Git Bash y en PowerShell
func TestHookLine(t *testing.T) {
	for _, each := range []struct {
		binary           string
		windows, gitBash bool
		command, shell   string
	}{
		{`C:\Users\ana\.mrydex-ai\bin\mrydex-ai.exe`, true, false, "C:/Users/ana/.mrydex-ai/bin/mrydex-ai.exe hook x", ""},
		{`C:\Users\ANAMAR~1.EMP\.mrydex-ai\bin\mrydex-ai.exe`, true, true, "C:/Users/ANAMAR~1.EMP/.mrydex-ai/bin/mrydex-ai.exe hook x", ""},
		{"/home/ana/.mrydex-ai/bin/mrydex-ai", false, true, "/home/ana/.mrydex-ai/bin/mrydex-ai hook x", ""},
		{"/home/ana maria/.mrydex-ai/bin/mrydex-ai", false, true, `'/home/ana maria/.mrydex-ai/bin/mrydex-ai' hook x`, ""},
		{`C:\Users\ana maria\.mrydex-ai\bin\mrydex-ai.exe`, true, true, `'C:/Users/ana maria/.mrydex-ai/bin/mrydex-ai.exe' hook x`, ""},
		{`C:\Users\ana maria\.mrydex-ai\bin\mrydex-ai.exe`, true, false, `& 'C:/Users/ana maria/.mrydex-ai/bin/mrydex-ai.exe' hook x`, "powershell"},
		{"/home/a$b/.mrydex-ai/bin/mrydex-ai", false, true, `'/home/a$b/.mrydex-ai/bin/mrydex-ai' hook x`, ""},
		{"/home/o'neil/.mrydex-ai/bin/mrydex-ai", false, true, `'/home/o'\''neil/.mrydex-ai/bin/mrydex-ai' hook x`, ""},
		{`C:\Users\o'neil x\.mrydex-ai\bin\mrydex-ai.exe`, true, false, `& 'C:/Users/o''neil x/.mrydex-ai/bin/mrydex-ai.exe' hook x`, "powershell"},
	} {
		command, shell := hookLine(each.binary, "hook x", each.windows, each.gitBash)
		equal(t, []string{command, shell}, []string{each.command, each.shell}, each.binary)
		expect(t, ownBinaryHook.MatchString(command) && hasOwnHook([]string{command}, "hook x"), "se reconoce como propio: %s", command)
	}
}

func TestPermissionMode(t *testing.T) {
	sandbox(t)
	const moved, kept = "pasó de bypassPermissions a auto", "ya tenías elegido el modo"
	type row struct{ state, option, current, wantMode, wantState, wantNote any }
	for _, each := range []row{
		{nil, nil, nil, "auto", "auto", ""},
		{"auto", "bypassPermissions", "auto", "bypassPermissions", "bypassPermissions", ""},
		{"bypassPermissions", "auto", "bypassPermissions", "auto", "auto", moved},
		{"bypassPermissions", nil, "bypassPermissions", "bypassPermissions", "bypassPermissions", ""},
		{nil, nil, "bypassPermissions", "bypassPermissions", nil, ""},
		{nil, "auto", "bypassPermissions", "bypassPermissions", nil, kept},
		{true, nil, "bypassPermissions", "auto", "auto", moved},
		{true, nil, nil, "auto", "auto", ""},
		{true, "bypassPermissions", "bypassPermissions", "bypassPermissions", "bypassPermissions", ""},
		{true, nil, "plan", "plan", true, ""},
		{true, false, "bypassPermissions", nil, false, ""},
		{"auto", false, "plan", "plan", false, ""},
		{false, nil, nil, nil, false, ""},
		{false, "auto", nil, "auto", "auto", ""},
	} {
		permissions, state := jsonx.NewObject(), jsonx.NewObject()
		if each.current != nil {
			permissions.Set("defaultMode", each.current)
		}
		if each.state != nil {
			state.Set("mode", each.state)
		}
		opts.mode, opts.modeSet = "", each.option != nil
		if text, ok := each.option.(string); ok {
			opts.mode = text
		}
		note := applyPermissionMode(jsonx.Obj("permissions", permissions), state)
		for _, kind := range []string{moved, kept} {
			if strings.Contains(note, kind) {
				note = kind
			}
		}
		equal(t, []any{permissions.Value("defaultMode"), state.Value("mode"), note}, []any{each.wantMode, each.wantState, each.wantNote},
			"modo de permisos: estado "+jsonx.Compact(each.state)+", opción "+jsonx.Compact(each.option)+", actual "+jsonx.Compact(each.current))
	}
}

const oldNoticeScript = "C:/Users/x/.mrydex-ai/update-notice.js"

func noticeCommandOf(key string) string { return `node "` + oldNoticeScript + `" --agent ` + key }

// Forma de la entrada vieja del aviso de versión en cada agente
func oldNoticeEntry(key string) (event string, entry *jsonx.Object) {
	command := noticeCommandOf(key)
	switch key {
	case "codex":
		return "SessionStart", jsonx.Obj("matcher", "startup", "hooks", []any{jsonx.Obj("type", "command", "command", command, "timeout", jsonx.Number("30"))})
	case "gemini":
		return "SessionStart", jsonx.Obj("matcher", "startup", "hooks", []any{jsonx.Obj("name", "mrydex-ai-update-notice", "type", "command", "command", command, "timeout", jsonx.Number("30000"))})
	case "cursor":
		return "sessionStart", jsonx.Obj("command", command, "timeout", jsonx.Number("30"))
	}
	return "sessionStart", jsonx.Obj("type", "command", "exec", "node", "args", []any{oldNoticeScript, "--agent", "copilot"}, "timeoutSec", jsonx.Number("30"))
}

func parsed(t *testing.T, text string) *jsonx.Object {
	t.Helper()
	object, err := jsonx.ParseObject(text)
	if err != nil {
		t.Fatalf("%v en %s", err, text)
	}
	return object
}

// Forma de la entrada vieja en cada agente: se quita sola, sin tocar los hooks de la persona
func TestWithoutNotice(t *testing.T) {
	without := func(key string, config *jsonx.Object) string {
		t.Helper()
		// Ida y vuelta por texto: lo que se lee de un archivo
		config = parsed(t, jsonx.Compact(config))
		if err := withoutNotice(key, config); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		return jsonx.Compact(config)
	}
	mine := jsonx.Obj("command", "./mio.sh")
	for _, key := range []string{"codex", "gemini", "cursor", "copilot"} {
		event, entry := oldNoticeEntry(key)
		equal(t, without(key, jsonx.Obj("hooks", jsonx.Obj(event, []any{mine, entry}, "Stop", []any{mine}))),
			jsonx.Compact(jsonx.Obj("hooks", jsonx.Obj(event, []any{mine}, "Stop", []any{mine}))), key+": al quitar queda lo de la persona")
		equal(t, without(key, jsonx.Obj("version", jsonx.Number("1"), "hooks", jsonx.Obj(event, []any{entry}))), `{"version":1}`, key+": sin hooks de la persona no queda nada")
	}
	antigravity := jsonx.Obj("otro", jsonx.Obj("SessionStart", []any{mine}),
		"mrydex-ai-update-notice", jsonx.Obj("SessionStart", []any{jsonx.Obj("type", "command", "command", noticeCommandOf("antigravity"), "timeout", jsonx.Number("30"))}))
	equal(t, without("antigravity", antigravity), `{"otro":{"SessionStart":[{"command":"./mio.sh"}]}}`, "Antigravity: clave propia")

	// Un hook de la persona que solo se llama parecido no es el propio, y una forma rara de `hooks` no se pisa
	lookalike := `{"hooks":{"SessionStart":[{"command":"node ~/bin/update-notice.js"}]}}`
	equal(t, without("codex", parsed(t, lookalike)), lookalike, "un script ajeno con el mismo nombre se conserva")
	expect(t, withoutNotice("cursor", parsed(t, `{"hooks":{"sessionStart":{"command":"x"}}}`)) != nil, "evento que no es una lista")
	expect(t, withoutNotice("gemini", parsed(t, `{"hooks":"no"}`)) != nil, "hooks que no es un objeto")
}

// En disco, con los cinco agentes presentes: quitar, repetir, y lo que queda vacío
func TestUninstallNoticeHooks(t *testing.T) {
	dir, _ := sandbox(t)
	at := func(parts ...string) string { return filepath.Join(append([]string{dir}, parts...)...) }
	for _, each := range [][]string{{".codex"}, {".gemini", "config"}, {".cursor"}, {".copilot", "hooks"}} {
		if err := os.MkdirAll(at(each...), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	old := func(key string, extra ...any) string {
		event, entry := oldNoticeEntry(key)
		return jsonx.Compact(jsonx.Obj(append(extra, "hooks", jsonx.Obj(event, []any{entry}))...))
	}
	put(t, at(".codex", "hooks.json"), old("codex"))
	put(t, at(".gemini", "settings.json"), old("gemini", "theme", "dark"))
	put(t, at(".copilot", "hooks", "mrydex-ai.json"), old("copilot", "version", jsonx.Number("1")))
	put(t, at(".gemini", "config", "hooks.json"), `{"mrydex-ai-update-notice":{"SessionStart":[{"type":"command","command":`+jsonx.Quote(noticeCommandOf("antigravity"))+`,"timeout":30}]}}`)
	put(t, at(".cursor", "hooks.json"), "{ roto")

	opts.dryRun = true
	changed, _ := uninstallNoticeHooks()
	equal(t, len(changed), 4, "dry-run: cuenta lo que cambiaría (Cursor no: su JSON está roto)")
	expect(t, exists(at(".codex", "hooks.json")), "dry-run no escribe")
	opts.dryRun = false
	changed, stuck := uninstallNoticeHooks()
	equal(t, changed, []string{"Codex", "Gemini CLI", "Copilot CLI", "Antigravity"}, "un JSON roto sin la entrada propia no se toca ni cuenta")
	equal(t, len(stuck), 0, "sin entradas colgadas")
	equal(t, slurp(t, at(".cursor", "hooks.json")), "{ roto", "el JSON roto de Cursor queda como estaba")
	equal(t, jsonx.Compact(readJSONObject(at(".gemini", "settings.json"))), `{"theme":"dark"}`, "el settings.json de Gemini CLI queda como estaba")
	for _, gone := range [][]string{{".codex", "hooks.json"}, {".copilot", "hooks", "mrydex-ai.json"}, {".gemini", "config", "hooks.json"}} {
		expect(t, !exists(at(gone...)), "%s: archivo solo de hooks, vacío se borra", strings.Join(gone, "/"))
	}
	changed, _ = uninstallNoticeHooks()
	equal(t, len(changed), 0, "quitar dos veces no reescribe nada")
	expect(t, !exists(at(".copilot", "hooks")) && exists(at(".copilot")) && exists(at(".codex")), "la carpeta que quedó vacía se va; la raíz del agente queda")

	// Una carpeta que es un enlace (dotfiles) no se borra aunque quede vacía
	if err := os.Mkdir(at("dotfiles"), 0o755); err != nil {
		t.Fatal(err)
	}
	linkDir(t, at("dotfiles"), at(".codex", "agents"))
	removeEmptyParent(at(".codex", "agents", "propio.md"))
	expect(t, isSymlink(at(".codex", "agents")), "el enlace de la persona queda")
}

func TestReplaceBinary(t *testing.T) {
	dir, _ := sandbox(t)
	// Una carpeta con corchetes: la ruta no se lee como patrón
	bin := filepath.Join(dir, "a[1]", "engram-bin")
	writes := func(text string) func(string) error {
		return func(file string) error { return os.WriteFile(file, []byte(text), 0o755) }
	}
	half := func(file string) error {
		os.WriteFile(file, []byte("a medias"), 0o755)
		return errors.New("disco lleno")
	}
	leftovers := func() []string {
		var found []string
		entries, _ := os.ReadDir(filepath.Dir(bin))
		for _, entry := range entries {
			if strings.Contains(entry.Name(), ".new") {
				found = append(found, entry.Name())
			}
		}
		return found
	}
	put(t, bin, "viejo")
	expect(t, replaceBinary(bin, writes("nuevo"), nil) && slurp(t, bin) == "nuevo" && !exists(bin+".old") && len(leftovers()) == 0, "reemplaza con un rename, sin dejar restos")
	var seen string
	looks := func(file string) bool { seen = slurp(t, bin); return true }
	expect(t, replaceBinary(bin, writes("otro"), looks) && seen == "nuevo" && slurp(t, bin) == "otro", "mientras se comprueba el nuevo, en su lugar sigue el anterior")
	put(t, bin, "nuevo")
	expect(t, !replaceBinary(bin, func(string) error { return errors.New("en uso") }, nil) && slurp(t, bin) == "nuevo", "si falla, queda el que estaba")
	expect(t, !replaceBinary(bin, half, nil) && slurp(t, bin) == "nuevo" && len(leftovers()) == 0, "escritura a medias: sigue el anterior")
	expect(t, !replaceBinary(bin, writes("roto"), func(string) bool { return false }) && slurp(t, bin) == "nuevo", "el nuevo no corre: sigue el anterior")

	// Un resto viejo de otra corrida se va; uno reciente, que puede estar en uso, queda
	stale, recent := bin+".new1.exe", bin+".new2.exe"
	put(t, stale, "x")
	put(t, recent, "x")
	os.Chtimes(stale, time.Now().Add(-time.Hour), time.Now().Add(-time.Hour))
	expect(t, replaceBinary(bin, writes("nuevo"), nil) && !exists(stale) && exists(recent), "borra los restos viejos y deja los recientes")
	os.Remove(recent)

	// El binario en uso en Windows no se puede pisar pero sí renombrar: el anterior queda como .old
	defer func() { renameFile = os.Rename }()
	inUse := func(failures int) {
		renameFile = func(from, to string) error {
			if to == bin && strings.Contains(from, ".new") && failures > 0 {
				failures--
				return &os.LinkError{Op: "rename", Old: from, New: to, Err: errors.New("en uso")}
			}
			return os.Rename(from, to)
		}
	}
	inUse(1)
	expect(t, replaceBinary(bin, writes("tercero"), nil) && slurp(t, bin) == "tercero" && slurp(t, bin+".old") == "nuevo" && len(leftovers()) == 0, "en uso: el anterior queda como .old y entra el nuevo")
	inUse(2)
	expect(t, !replaceBinary(bin, writes("cuarto"), nil) && slurp(t, bin) == "tercero" && !exists(bin+".old") && len(leftovers()) == 0, "en uso y sin poder entrar: vuelve el anterior")
	renameFile = func(from, to string) error {
		return &os.LinkError{Op: "rename", Old: from, New: to, Err: errors.New("tomado")}
	}
	expect(t, !replaceBinary(bin, writes("quinto"), nil) && slurp(t, bin) == "tercero" && len(leftovers()) == 0, "ni pisar ni renombrar: sigue el anterior")
	renameFile = os.Rename
	os.Remove(bin)
	os.Remove(bin + ".old")
	expect(t, !replaceBinary(bin, half, nil) && !exists(bin) && len(leftovers()) == 0, "instalación nueva que queda a medias: no deja el archivo roto")
}

// Engram ya instalado: se baja el release solo si el binario es más viejo o no dice su versión
func TestNeedsDownload(t *testing.T) {
	expect(t, needsDownload("Update available: 2.0.0 -> 3.7.2\nengram 2.0.0", "3.7.2") && needsDownload("engram 3.7.2", "3.10.0") && needsDownload("", "3.7.2"), "más viejo o sin versión: se baja")
	expect(t, !needsDownload("engram 3.7.2", "3.7.2") && !needsDownload("engram 3.8.0", "3.7.2"), "al día o más nuevo: no se baja")
	expect(t, needsDownload("engram 2.0.0\nUpdate available: 2.0.0 -> 3.7.2", "3.7.2") && !needsDownload("go1.22.1 engram v3.7.2", "3.7.2"), "ni el aviso ni la versión de Go cuentan")
}

// MCP de memoria en un JSON: al quitarlo no queda un mcp.json sin servidores, y el settings.json de Gemini CLI sigue
func TestSetJSONTarget(t *testing.T) {
	dir, _ := sandbox(t)
	cursor, gemini := mcpJSONTargets[0], mcpJSONTargets[1]
	cursorFile, geminiFile := filepath.Join(dir, ".cursor", "mcp.json"), filepath.Join(dir, ".gemini", "settings.json")
	put(t, cursorFile, "{}")
	put(t, geminiFile, `{"theme":"dark"}`)
	expect(t, setJSONTarget(cursor, "engram") && setJSONTarget(gemini, "engram") && readJSONObject(cursorFile).Object("mcpServers").Has("engram"), "MCP puesto en Cursor y Gemini CLI")
	expect(t, setJSONTarget(cursor, "") && !exists(cursorFile), "mcp.json de Cursor sin servidores: se borra")
	expect(t, setJSONTarget(gemini, "") && jsonx.Compact(readJSONObject(geminiFile)) == `{"theme":"dark"}`, "el settings.json de Gemini CLI sigue: %s", slurp(t, geminiFile))
	expect(t, !setJSONTarget(gemini, ""), "quitar dos veces no reescribe")
	put(t, cursorFile, `{"mcpServers":"x"}`)
	expect(t, !setJSONTarget(cursor, ""), "mcpServers con otra forma: no se toca ni corta")
	put(t, cursorFile, `{"mcpServers":{"otro":{"command":"x"},"engram":{"command":"engram"}}}`)
	expect(t, setJSONTarget(cursor, "") && readJSONObject(cursorFile).Object("mcpServers").Has("otro"), "los servidores de la persona quedan")
	put(t, cursorFile, "\ufeff"+`{"mcpServers":{"engram":{}}}`)
	expect(t, setJSONTarget(cursor, "") && !exists(cursorFile), "un JSON con BOM se lee")
}

// Las copias viejas se podan, salvo la primera: tiene los archivos como estaban antes de instalar
func TestSnapshotPruning(t *testing.T) {
	dir, _ := sandbox(t)
	first := ""
	for i := 0; i < 13; i++ {
		writeTextSafe(filepath.Join(dir, ".cursor", "poda.json"), `{"n":`+string(rune('a'+i))+`}`)
		id := finishSnapshot()
		if first == "" {
			first = id
		}
	}
	all := listSnapshots()
	expect(t, len(all) == snapshotsKeep+1 && all[len(all)-1].id == first && first != "", "quedan las 10 últimas copias y la primera: %d", len(all))
}

// Una skill de terceros se copia sin sus enlaces
func TestCopyWithoutLinks(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "propio", "tasks", "lessons.md"), "x")
	put(t, filepath.Join(dir, "propio", "SKILL.md"), "x")
	if err := os.Mkdir(filepath.Join(dir, "enlazado"), 0o755); err != nil {
		t.Fatal(err)
	}
	linkDir(t, filepath.Join(dir, "propio", "tasks"), filepath.Join(dir, "enlazado", "tasks"))
	for _, name := range []string{"enlazado", "propio"} {
		if err := copyWithoutLinks(filepath.Join(dir, name), filepath.Join(dir, "copia-"+name)); err != nil {
			t.Fatal(err)
		}
	}
	expect(t, !exists(filepath.Join(dir, "copia-enlazado", "tasks")) && exists(filepath.Join(dir, "copia-propio", "tasks", "lessons.md")), "copia sin enlaces")
}

// Windows: el rename falla mientras otro proceso tiene abierto el destino (visto con VS Code sobre
// ~/.copilot/agents). Se reintenta; si sigue tomado se escribe encima; otro error se propaga sin dejar el temporal.
func TestWriteFileSafeRetriesRename(t *testing.T) {
	dir, _ := sandbox(t)
	locked := filepath.Join(dir, "locked.md")
	calls := 0
	failing := func(cause error, times int) {
		calls = 0
		renameFile = func(from, to string) error {
			calls++
			if calls <= times {
				return &os.LinkError{Op: "rename", Old: from, New: to, Err: cause}
			}
			return os.Rename(from, to)
		}
	}
	defer func() { renameFile = os.Rename }()
	busy := syscall.EBUSY
	if runtime.GOOS == "windows" {
		busy = syscall.Errno(32) // ERROR_SHARING_VIOLATION
	}
	put(t, locked, "viejo")
	failing(fs.ErrPermission, 2)
	expect(t, writeTextSafe(locked, "reintento") && slurp(t, locked) == "reintento", "el rename se reintenta")
	equal(t, calls, 3, "dos fallos y el rename que entra")
	failing(busy, 1<<30)
	expect(t, writeTextSafe(locked, "encima") && slurp(t, locked) == "encima", "destino tomado: se escribe encima")
	failing(syscall.ENOSPC, 1<<30)
	failure := func() (failure any) {
		defer func() { failure = recover() }()
		writeTextSafe(locked, "no")
		return nil
	}()
	cause, isRunError := failure.(runError)
	expect(t, isRunError && errors.Is(cause.err, syscall.ENOSPC), "otro error se propaga: %v", failure)
	equal(t, slurp(t, locked), "encima", "otro error no toca el archivo")
	expect(t, len(filter(dirNames(dir), func(name string) bool { return strings.HasSuffix(name, ".tmp") })) == 0, "sin temporales sueltos")
}

// El repo de mrydex-ai se reconoce por su go.mod, también en un checkout con CRLF: install no pisa su skills/
func TestIsSourceRepo(t *testing.T) {
	for name, ending := range map[string]string{"LF": "\n", "CRLF": "\r\n"} {
		dir := t.TempDir()
		put(t, filepath.Join(dir, "go.mod"), "module github.com/MRydex/mrydex-ai"+ending+ending+"go 1.24"+ending)
		expect(t, isSourceRepo(filepath.Join(dir, "skills")), "repo fuente con go.mod en %s", name)
		expect(t, !isSourceRepo(filepath.Join(dir, "otra")), "otra carpeta del repo no es la de skills")
	}
	dir := t.TempDir()
	expect(t, !isSourceRepo(filepath.Join(dir, "skills")), "sin go.mod no es el repo fuente")
	put(t, filepath.Join(dir, "go.mod"), "module github.com/MRydex/mrydex-ai-fork\n")
	expect(t, !isSourceRepo(filepath.Join(dir, "skills")), "el go.mod de otro módulo no es el repo fuente")
}

// Un agente cuya carpeta aparece a mitad de install (la crea una herramienta de terceros, visto con ~/.gemini)
// recibe sus skills en esa misma corrida: install vuelve a mirar las carpetas después de esas herramientas
func TestLateSkillDirs(t *testing.T) {
	dir, _ := sandbox(t)
	all := agentSet{all: true}
	known := skillDirs(all)
	equal(t, labels(known), []string{"Claude Code", "Codex"}, "carpetas de skills sin agentes de más")
	if err := os.Mkdir(filepath.Join(dir, ".gemini"), 0o755); err != nil {
		t.Fatal(err)
	}
	equal(t, labels(lateSkillDirs(all, known)), []string{"Antigravity", "Gemini CLI"}, "carpetas que aparecieron después")
	onlyClaude := agentSet{list: []string{"claude"}}
	equal(t, labels(lateSkillDirs(onlyClaude, skillDirs(onlyClaude))), []string{}, "un agente elegido a mano no suma carpetas")

	source := strings.ReplaceAll(slurp(t, "cli.go"), "\r\n", "\n") // un checkout con core.autocrlf trae CRLF
	externalAt, lateAt := strings.Index(source, "installExternalTools(keys, repos)\n"), strings.Index(source, "lateSkillDirs(agents, firstDirs)")
	expect(t, externalAt > 0 && lateAt > externalAt && lateAt < strings.Index(source, "installSubagents(keys, agents"), "install instala las skills de las carpetas nuevas después de las herramientas de terceros")
}

// Comando global tras un install por npx: npm se inyecta, así la prueba no instala nada ni usa la red
func TestInstallGlobalCommand(t *testing.T) {
	sandbox(t)
	equal(t, globalVersionOf("C:\\npm\n`-- mrydex-ai@2.1.4\n"), "2.1.4", "versión global")
	equal(t, globalVersionOf("+-- mrydex-ai@2.1.4-beta.1 (git+https://github.com/MRydex/mrydex-ai.git#abc)"), "2.1.4-beta.1", "versión global con sufijo")
	equal(t, globalVersionOf("+-- mrydex-ai@2.1.4 -> ./repo"), "2.1.4", "versión global enlazada")
	// Salida real de npm 12.2.0 con npm_config_color=always
	equal(t, globalVersionOf("\x1b[0mC:\\npm\x1b[0m\n\x1b[0m`-- \x1b[33mmrydex-ai@2.1.4\x1b[39m\x1b[0m\n\x1b[0m\x1b[0m\n"), "2.1.4", "versión global con color")
	equal(t, globalVersionOf("C:\\npm\n`-- (empty)\n"), "", "sin paquete global")
	equal(t, globalVersionOf("npm error could not resolve mrydex-ai@2.1.4"), "", "una línea de error no cuenta como instalado")

	type answer = result
	fake := func(answers ...answer) (calls *[]string, run func(args ...string) result) {
		calls = &[]string{}
		return calls, func(args ...string) result {
			*calls = append(*calls, strings.Join(args, " "))
			if len(answers) == 0 {
				t.Fatalf("npm llamado de más: %v", *calls)
			}
			next := answers[0]
			answers = answers[1:]
			return next
		}
	}
	listed := func(found string) answer {
		if found == "" {
			return answer{ok: true, output: "`-- (empty)"}
		}
		return answer{ok: true, output: "+-- mrydex-ai@" + found}
	}
	global := func(run func(args ...string) result) []any {
		status, version := installGlobalCommand(run)
		return []any{status, version}
	}
	never := func(args ...string) result {
		t.Fatalf("npm no tenía que correr: %v", args)
		return result{}
	}
	t.Setenv("CI", "")
	t.Setenv("npm_command", "")
	equal(t, global(never), []any{globalNotNeeded, ""}, "sin npx no corre npm")
	t.Setenv("npm_command", "exec")
	calls, run := fake(listed(pkgVersion))
	equal(t, global(run), []any{globalInstalled, pkgVersion}, "ya instalado en esta versión")
	equal(t, len(*calls), 1, "ya instalado en esta versión: no reinstala")
	calls, run = fake(listed(""), answer{ok: true}, listed(pkgVersion))
	equal(t, global(run), []any{globalInstalled, pkgVersion}, "instalación nueva")
	expect(t, strings.HasSuffix((*calls)[1], "github:MRydex/mrydex-ai#v"+pkgVersion), "instala el tag de la versión en ejecución: %s", (*calls)[1])
	calls, run = fake(listed("0.0.1"), answer{output: "sin tag"}, answer{ok: true}, listed("9.9.9"))
	equal(t, global(run), []any{globalInstalled, "9.9.9"}, "sin tag instala la rama principal y devuelve la versión real")
	expect(t, strings.HasSuffix((*calls)[2], "github:MRydex/mrydex-ai"), "rama principal: %s", (*calls)[2])
	_, run = fake(listed(""), answer{output: "EACCES"}, answer{output: "EACCES"})
	equal(t, global(run), []any{globalMissing, ""}, "si npm falla no se da por instalado")
	// npm sale con 0 y deja un enlace a un clon temporal ya borrado: `npm ls` lo muestra sin versión
	broken := answer{ok: true, output: "C:\\npm\n`-- mrydex-ai@ -> .\\..\\..\\Local\\npm-cache\\_cacache\\tmp\\git-cloneWZVzUM\n"}
	equal(t, globalVersionOf(broken.output), "", "paquete global roto: sin versión")
	_, run = fake(listed(""), answer{ok: true}, broken)
	equal(t, global(run), []any{globalMissing, ""}, "npm sale bien pero el paquete quedó roto: no se da por instalado")
	opts.noExternal = true
	equal(t, global(never), []any{globalMissing, ""}, "con --no-external no corre npm")
	opts.noExternal = false
	t.Setenv("CI", "true")
	equal(t, global(never), []any{globalMissing, ""}, "en CI no corre npm")
}

// Un ejecutable de la carpeta actual no se toma por una herramienta del PATH (Windows lo buscaría ahí primero)
func TestLookExeIgnoresCurrentDir(t *testing.T) {
	dir := t.TempDir()
	name := "mrydex-ai-prueba-local"
	put(t, filepath.Join(dir, name+exeSuffix), "")
	os.Chmod(filepath.Join(dir, name+exeSuffix), 0o755)
	t.Chdir(dir)
	if found, err := lookExe(name); err == nil {
		t.Errorf("lookExe encontró %s en la carpeta actual", found)
	}
}

// Las plantillas y las skills dicen lo mismo que el instalador
func TestTemplatesAndSkills(t *testing.T) {
	estado := regexp.MustCompile(`\bEstado\b`)
	for _, key := range []string{"back", "front"} {
		for _, name := range []string{"AGENTS.md", "CLAUDE.md", ".cursorrules"} {
			file := "templates/" + key + "/" + name
			text := asset(t, file)
			expect(t, strings.Contains(text, `A read-only audit ("only report") runs it too, without editing`), "%s: la auditoría de solo lectura también corre", file)
			expect(t, strings.Contains(text, "in a read-only request do not install it, only say so"), "%s: en solo lectura no instala", file)
			expect(t, strings.Contains(text, "odd/tasks/<feature>.md") && !strings.Contains(text, "tasks/todo.md") && !estado.MatchString(text), "%s: documento ODD, sin el formato anterior ni la sección Estado", file)
		}
		expect(t, strings.Contains(asset(t, "skills/develop-"+key+"/references/14-agent-efficiency.md"), "su copia en Engram"), "develop-%s §14.4: la copia en Engram antes de compactar", key)
	}
	// Las listas de .gitignore de las skills (§13.9, §10.9) dicen lo mismo que el instalador
	for _, file := range []string{"skills/develop-back/references/13-workflow-orchestration.md", "skills/develop-front/references/10-environment-tooling.md"} {
		lines := splitLines(asset(t, file))
		for _, entry := range []string{"odd/tasks/", "tasks/todo.md", "tasks/lessons.md", "tasks/brief-*.md"} {
			expect(t, slices.Contains(lines, entry) && slices.Contains(aiGitignoreEntries, entry), "%s: lista de .gitignore igual a la del instalador (%s)", file, entry)
		}
	}
	for _, file := range []string{"skills/develop-back/references/13-workflow-orchestration.md", "skills/develop-front/references/11-workflow-orchestration.md"} {
		expect(t, containsAll(asset(t, file), "**Copia en Engram**", "`topic_key: odd/<feature>/tasks`", "`odd/tasks/<feature>.md`", "Estado: CERRADA", "`[CERRADA]`", "`[omitido]`", "**Registrar antes de escribir**", "**Delegar una task**", "- <fecha> Bloqueo:"),
			"%s: documento por feature y su copia en Engram con la misma clave que el bloque global", file)
	}
	frontFlow := asset(t, "skills/develop-front/references/11-workflow-orchestration.md")
	expect(t, strings.Contains(frontFlow, "**Probar primero, sin archivos de test**") && !strings.Contains(frontFlow, "solo si el usuario pidió tests"), "front: sin archivos de test, pero probando primero (§8)")
	// Cada skill externa se instala desde su commit fijado
	expect(t, strings.HasPrefix(skillsCLI, "skills@"), "CLI de skills con versión fija")
	for _, source := range externalFor(stackKeys) {
		expect(t, regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(source.ref), "%s sin commit fijado", source.repo)
	}
}
