package installer

// Tests of the installer's pieces, without running the command. The full lifecycle is in lifecycle_test.go.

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

// sandbox leaves the installer looking at a temporary home and returns what it prints.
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

// linkDir creates a link to a folder: junction on Windows (it asks for no permissions), symlink elsewhere.
func linkDir(t *testing.T, target, link string) {
	t.Helper()
	var err error
	if runtime.GOOS == "windows" {
		err = exec.Command("cmd", "/d", "/c", "mklink", "/J", link, target).Run()
	} else {
		err = os.Symlink(target, link)
	}
	if err != nil {
		t.Fatalf("link %s: %v", link, err)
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

// If the copy fails, the folder is left as is and its hash stays: the next run still sees the changes
func TestCarryFolder(t *testing.T) {
	sandbox(t)
	probe := t.TempDir()
	put(t, filepath.Join(probe, "a.md"), "uno")
	recordFolder(probe)
	recorded := hashes[absPath(probe)]
	useLedger(&installState{hashes: map[string]string{absPath(probe): "hash-anterior"}})
	carryFolder(probe)
	expect(t, recorded != "" && hashes[absPath(probe)] == "hash-anterior", "the previous hash carries over: %q", hashes[absPath(probe)])
}

// Stack detection: a NestJS API is backend, by `nest-cli.json` or by `@nestjs/core` in package.json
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
		{map[string]string{"nest-cli.json": "{}", "angular.json": "{}"}, []string{"back", "front"}, "nest-cli.json at the root is back"},
		{map[string]string{"api/nest-cli.json": "{}", "angular.json": "{}"}, []string{"back", "front"}, "nest-cli.json one level down is back"},
		{map[string]string{"package.json": `{"dependencies":{"@nestjs/core":"^11.0.1"}}`}, []string{"back"}, "@nestjs/core in package.json is back and not front"},
		{map[string]string{"package.json": `{"dependencies":{"@angular/core":"^22.0.0"}}`}, []string{"front"}, "an Angular repo is not back"},
		// Games: Unity, Unreal and Godot with C# generate .sln and .csproj, and are not backend for that
		{unity, []string{"game"}, "Unity is not back"},
		{map[string]string{"Juego.uproject": "{}", "Juego.sln": ""}, []string{"game"}, "Unreal is not back"},
		{map[string]string{"dev/project.godot": "", "dev/Juego.csproj": "", "dev/Juego.sln": ""}, []string{"game"}, "Godot with C# one level down is not back"},
		{map[string]string{"project.godot": "", "Juego.csproj": "", "Tests/Tests.csproj": ""}, []string{"game"}, "the tests of a game are not back"},
		{with(unity, map[string]string{"server/Program.cs": ""}), []string{"back", "game"}, "the server inside a game is back"},
		{with(unity, map[string]string{"server/Server.sln": "", "server/src/Api/Program.cs": ""}), []string{"back", "game"}, "a server with its own solution inside a game is back"},
		{map[string]string{"dev/project.godot": "", "server/Api.csproj": ""}, []string{"back", "game"}, "game and server in sibling folders"},
		{map[string]string{"Api.sln": "", "src/Api.csproj": ""}, []string{"back"}, "a .NET API is not a game"},
	} {
		root := t.TempDir()
		for name, text := range each.files {
			put(t, filepath.Join(root, filepath.FromSlash(name)), text)
		}
		equal(t, stacksForRepo(root, stackKeys), each.want, each.what)
	}
}

// A game registered with only back and front installed: it receives nothing and says so
func TestWorkspaceOfMissingStack(t *testing.T) {
	_, out := sandbox(t)
	root := t.TempDir()
	put(t, filepath.Join(root, "project.godot"), "")
	installWorkspace(root, []string{"back", "front"})
	expect(t, strings.Contains(out.String(), "install --stack game") && len(dirNames(root)) == 1, "repo of a stack that is not installed: warns and writes nothing: %s", out)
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
	equal(t, names("game"), []string{"guard-secrets", "review", "review", "format-dotnet"}, "games only: no Angular or Prettier hooks")
	equal(t, count("format-dotnet", "back", "game"), 1, "format-dotnet: once with back and games")
	equal(t, []int{count("format-prettier", "back"), count("format-prettier", "front"), count("format-prettier", "back", "front")}, []int{1, 1, 1}, "format-prettier: once with any stack")
	for _, each := range hooksFor(stackKeys) {
		expect(t, slices.Contains(hookcmd.Names, each.name) || each.name == "review", "the hook %s is not a subcommand of the binary", each.name)
	}

	equal(t, len(sharedRoles(nil)), 0, "with no stacks there are no shared roles")
	for _, keys := range [][]string{{"back"}, {"front"}, {"back", "front"}} {
		executor := sharedRoles(keys)[0]
		expect(t, containsAll(executor.instructions, "`odd/tasks/<feature>.md`", "`## Log`", "(`S#`)"), "%s %v: reads the task document and reports its specs", executor.name, keys)
	}
	// With a single stack the text is only that stack's and goes inline, without a bullet per repo
	onlyBack, onlyFront := sharedRoles([]string{"back"})[0].instructions, sharedRoles([]string{"front"})[0].instructions
	expect(t, !containsAny(onlyBack, []string{"Angular", "develop-front", "\n   - In a"}), "ejecutor back only: no front text")
	expect(t, !containsAny(onlyFront, []string{"dotnet", "develop-back", "\n   - In a"}), "ejecutor front only: no back text")
	for _, text := range []string{onlyBack, onlyFront} {
		expect(t, strings.Contains(text, "NEEDS_ADVISOR: <exact error>"), "migration in red: stops with the exact error")
	}
	var onlyGame []string
	for _, each := range sharedRoles([]string{"game"}) {
		onlyGame = append(onlyGame, each.instructions)
	}
	gameText := strings.Join(onlyGame, ",")
	expect(t, !regexp.MustCompile(`develop-(back|front)|Angular|dotnet`).MatchString(gameText) && strings.Contains(gameText, "develop-game"), "ejecutor and revisor games only: no web text")
	webOnly := regexp.MustCompile(`offensive|xss|cors|ui|browser`)
	for _, source := range stacks["game"].external {
		for _, name := range source.skills {
			expect(t, !webOnly.MatchString(name), "games does not install web skills: %s", name)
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

// The subagents, hooks and global block of each stack combination, against what the JavaScript version generated
// (up to 4.2.9). testdata/roles.json stores the hash of each text.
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
	equal(t, len(cases), 8, "stack combinations")
	for _, each := range cases {
		var hooks [][]any
		for _, own := range hooksFor(each.Keys) {
			hooks = append(hooks, []any{own.event, own.matcher, own.name, own.args, float64(own.timeout)})
		}
		equal(t, hooks, each.Hooks, "hooks of "+strings.Join(each.Keys, "+"))
		if len(each.Keys) > 0 {
			for _, block := range []struct {
				memory string
				want   *string
			}{{"", each.Block}, {memoryBlock, each.BlockMemory}} {
				text := strings.ReplaceAll(delegationBlock(each.Keys, block.memory), reviewCommand(), "{{REVIEW}}")
				expect(t, block.want != nil && shortHash(text) == *block.want, "global block of %v (memory: %v) changed", each.Keys, block.memory != "")
			}
		}
		equal(t, len(each.Targets), len(subagentTargets), "agents with subagents")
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
			equal(t, []string{target.label, target.root}, []string{want.Label, want.Root}, "agent")
			equal(t, files, want.Files, "subagents of "+strings.Join(each.Keys, "+")+" in "+target.label)
		}
	}
}

// Operations on the marked block of the instructions files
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
		equal(t, pointer(withBlock(each.Text, next)), each.Put, "put the block in "+jsonx.Quote(each.Text))
		equal(t, pointer(withBlock(each.Text, "")), each.Drop, "remove the block from "+jsonx.Quote(each.Text))
		equal(t, appendBlock(each.Text, next), each.Append, "append the block to "+jsonx.Quote(each.Text))
		equal(t, dropBlock(each.Text, "skills-backend-mrydex"), each.DropLegacy, "remove the old block from "+jsonx.Quote(each.Text))
		equal(t, append([]string{}, markedBlocks(each.Text)...), each.Marked, "marked blocks of "+jsonx.Quote(each.Text))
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
	equal(t, len(cases.NeedsDownload)+len(cases.GlobalVersionOf)+len(cases.HighestTag)+len(cases.IsNewer)+len(cases.PatchGraphify)+len(stackCases), 75+9+6+144+11+14, "cases read")
}

// The SKILL.md that `graphify install` writes is left with the global block's rule: grep before the graph
func TestPatchGraphifySkill(t *testing.T) {
	upstream := strings.Join([]string{
		"---", "name: graphify",
		`description: "Use for any question about a codebase — the existing graph should answer the question before any raw file search. Turns any input into a graph."`,
		"---", "", "**MANDATORY: You MUST use the Agent tool here. Reading files yourself one-by-one is forbidden. If you do not use the Agent tool you are doing this wrong.**", "",
	}, "\r\n")
	patched := patchGraphifySkill(upstream)
	expect(t, !regexp.MustCompile(`before any raw file search|MANDATORY`).MatchString(patched) && containsAll(patched, "plain text search first", "Use the Agent tool here:"), "graphify skill patch: %s", patched)
	expect(t, strings.HasPrefix(patched, "---\r\nname: graphify\r\ndescription: \"Turns any input") && strings.HasSuffix(patched, "slower.\r\n"), "the patch leaves the rest and the line breaks alone")
	equal(t, patchGraphifySkill(patched), patched, "patching twice changes nothing")
	equal(t, patchGraphifySkill("otro texto"), "otro texto", "without the expected text, it stays as it came")
}

func TestPublishedVersionHelpers(t *testing.T) {
	expect(t, isNewer("2.1.10", "2.1.9") && !isNewer("2.1.9", "2.1.9") && !isNewer("2.0.9", "2.1.0"), "version comparison")
	// The highest tag is chosen by number, not by text order or arrival order
	var lines []string
	for _, tag := range []string{"v2.1.13", "v2.1.14", "v1.0.0", "v1.0.2", "v1.0.10"} {
		lines = append(lines, "abc\trefs/tags/"+tag)
	}
	equal(t, highestTag(strings.Join(lines, "\n")), "2.1.14", "the highest tag")
	equal(t, highestTag(strings.Join(lines[2:], "\r\n")), "1.0.10", "compares by number, also with CRLF")
	equal(t, highestTag(""), "", "with no tags there is no version")
}

// The rest of the permission mode combinations: [mode in the state, option, current mode] -> [mode, state, notice]
// Downloads read from the network or from a folder (`file://`)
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
	expect(t, fetchTo(server.URL+"/archivo", out) == nil && slurp(t, out) == "de la red", "downloads over HTTP")
	expect(t, fetchTo(server.URL+"/otro", filepath.Join(dir, "nada")) != nil && !exists(filepath.Join(dir, "nada")), "a 404 leaves no file")

	local := filepath.Join(dir, "con espacio", "archivo")
	put(t, local, "de la carpeta")
	location := slashed(local)
	if !strings.HasPrefix(location, "/") {
		location = "/" + location
	}
	address := (&url.URL{Scheme: "file", Path: location}).String()
	equal(t, localPath(address), local, "path of a file:// URL")
	equal(t, []string{localPath("https://example.com/x"), localPath("C:/x"), localPath("%zz")}, []string{"", "", ""}, "what is not file:// is not a local path")
	expect(t, fetchTo(address, out) == nil && slurp(t, out) == "de la carpeta", "reads from a folder")
	expect(t, !download(address+"-que-no-esta", filepath.Join(dir, "nada")) && !exists(filepath.Join(dir, "nada")), "a file that is not there is not downloaded")
}

// The review block's note says how to run in PowerShell a command with the path in quotes
func TestPowershellNote(t *testing.T) {
	equal(t, powershellNote("C:/Users/ana/.mrydex-ai/bin/mrydex-ai.exe review"), "", "simple path: no note")
	spaced := powershellNote("'C:/Users/ana maria/.mrydex-ai/bin/mrydex-ai.exe' review")
	expect(t, strings.Contains(spaced, "`& `") && !strings.Contains(spaced, "''"), "path with spaces: %s", spaced)
	quoted := powershellNote(`'C:/Users/o'\''neil x/.mrydex-ai/bin/mrydex-ai.exe' review`)
	expect(t, strings.Contains(quoted, "`& `") && strings.Contains(quoted, "as `''`"), "path with apostrophe: %s", quoted)
}

// The hook line runs in sh, in Git Bash and in PowerShell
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
		expect(t, ownBinaryHook.MatchString(command) && hasOwnHook([]string{command}, "hook x"), "recognized as own: %s", command)
	}
}

func TestPermissionMode(t *testing.T) {
	sandbox(t)
	const moved, kept = "changed from bypassPermissions to auto", "you had already chosen the"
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
			"permission mode: state "+jsonx.Compact(each.state)+", option "+jsonx.Compact(each.option)+", current "+jsonx.Compact(each.current))
	}
}

const oldNoticeScript = "C:/Users/x/.mrydex-ai/update-notice.js"

func noticeCommandOf(key string) string { return `node "` + oldNoticeScript + `" --agent ` + key }

// Shape of the old version-notice entry in each agent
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
		t.Fatalf("%v in %s", err, text)
	}
	return object
}

// Shape of the old entry in each agent: it is removed on its own, without touching the person's hooks
func TestWithoutNotice(t *testing.T) {
	without := func(key string, config *jsonx.Object) string {
		t.Helper()
		// Round trip through text: what is read from a file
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
			jsonx.Compact(jsonx.Obj("hooks", jsonx.Obj(event, []any{mine}, "Stop", []any{mine}))), key+": on removal the person's stays")
		equal(t, without(key, jsonx.Obj("version", jsonx.Number("1"), "hooks", jsonx.Obj(event, []any{entry}))), `{"version":1}`, key+": with no hooks of the person nothing is left")
	}
	antigravity := jsonx.Obj("otro", jsonx.Obj("SessionStart", []any{mine}),
		"mrydex-ai-update-notice", jsonx.Obj("SessionStart", []any{jsonx.Obj("type", "command", "command", noticeCommandOf("antigravity"), "timeout", jsonx.Number("30"))}))
	equal(t, without("antigravity", antigravity), `{"otro":{"SessionStart":[{"command":"./mio.sh"}]}}`, "Antigravity: own key")

	// A person's hook that is only named similarly is not the own one, and an odd shape of `hooks` is not overwritten
	lookalike := `{"hooks":{"SessionStart":[{"command":"node ~/bin/update-notice.js"}]}}`
	equal(t, without("codex", parsed(t, lookalike)), lookalike, "a third-party script with the same name is kept")
	expect(t, withoutNotice("cursor", parsed(t, `{"hooks":{"sessionStart":{"command":"x"}}}`)) != nil, "event that is not a list")
	expect(t, withoutNotice("gemini", parsed(t, `{"hooks":"no"}`)) != nil, "hooks that is not an object")
}

// On disk, with the five agents present: remove, repeat, and what is left empty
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
	equal(t, len(changed), 4, "dry-run: counts what would change (not Cursor: its JSON is broken)")
	expect(t, exists(at(".codex", "hooks.json")), "dry-run does not write")
	opts.dryRun = false
	changed, stuck := uninstallNoticeHooks()
	equal(t, changed, []string{"Codex", "Gemini CLI", "Copilot CLI", "Antigravity"}, "a broken JSON without the own entry is not touched or counted")
	equal(t, len(stuck), 0, "no dangling entries")
	equal(t, slurp(t, at(".cursor", "hooks.json")), "{ roto", "Cursor's broken JSON stays as it was")
	equal(t, jsonx.Compact(readJSONObject(at(".gemini", "settings.json"))), `{"theme":"dark"}`, "Gemini CLI's settings.json stays as it was")
	for _, gone := range [][]string{{".codex", "hooks.json"}, {".copilot", "hooks", "mrydex-ai.json"}, {".gemini", "config", "hooks.json"}} {
		expect(t, !exists(at(gone...)), "%s: hooks-only file, empty, is deleted", strings.Join(gone, "/"))
	}
	changed, _ = uninstallNoticeHooks()
	equal(t, len(changed), 0, "removing twice rewrites nothing")
	expect(t, !exists(at(".copilot", "hooks")) && exists(at(".copilot")) && exists(at(".codex")), "the folder left empty goes; the agent's root stays")

	// A folder that is a link (dotfiles) is not deleted even if left empty
	if err := os.Mkdir(at("dotfiles"), 0o755); err != nil {
		t.Fatal(err)
	}
	linkDir(t, at("dotfiles"), at(".codex", "agents"))
	removeEmptyParent(at(".codex", "agents", "propio.md"))
	expect(t, isSymlink(at(".codex", "agents")), "the person's link stays")
}

func TestReplaceBinary(t *testing.T) {
	dir, _ := sandbox(t)
	// A folder with brackets: the path is not read as a pattern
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
	expect(t, replaceBinary(bin, writes("nuevo"), nil) && slurp(t, bin) == "nuevo" && !exists(bin+".old") && len(leftovers()) == 0, "replaces with a rename, leaving no leftovers")
	var seen string
	looks := func(file string) bool { seen = slurp(t, bin); return true }
	expect(t, replaceBinary(bin, writes("otro"), looks) && seen == "nuevo" && slurp(t, bin) == "otro", "while the new one is checked, the old one stays in place")
	put(t, bin, "nuevo")
	expect(t, !replaceBinary(bin, func(string) error { return errors.New("en uso") }, nil) && slurp(t, bin) == "nuevo", "if it fails, the one that was there stays")
	expect(t, !replaceBinary(bin, half, nil) && slurp(t, bin) == "nuevo" && len(leftovers()) == 0, "half-written: the old one stays")
	expect(t, !replaceBinary(bin, writes("roto"), func(string) bool { return false }) && slurp(t, bin) == "nuevo", "the new one does not run: the old one stays")

	// An old leftover from another run goes away; a recent one, which may be in use, stays
	stale, recent := bin+".new1.exe", bin+".new2.exe"
	put(t, stale, "x")
	put(t, recent, "x")
	os.Chtimes(stale, time.Now().Add(-time.Hour), time.Now().Add(-time.Hour))
	expect(t, replaceBinary(bin, writes("nuevo"), nil) && !exists(stale) && exists(recent), "deletes the old leftovers and keeps the recent ones")
	os.Remove(recent)

	// The binary in use on Windows cannot be overwritten but can be renamed: the previous one is left as .old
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
	expect(t, replaceBinary(bin, writes("tercero"), nil) && slurp(t, bin) == "tercero" && slurp(t, bin+".old") == "nuevo" && len(leftovers()) == 0, "in use: the old one becomes .old and the new one goes in")
	inUse(2)
	expect(t, !replaceBinary(bin, writes("cuarto"), nil) && slurp(t, bin) == "tercero" && !exists(bin+".old") && len(leftovers()) == 0, "in use and unable to go in: the old one comes back")
	renameFile = func(from, to string) error {
		return &os.LinkError{Op: "rename", Old: from, New: to, Err: errors.New("tomado")}
	}
	expect(t, !replaceBinary(bin, writes("quinto"), nil) && slurp(t, bin) == "tercero" && len(leftovers()) == 0, "neither overwrite nor rename: the old one stays")
	renameFile = os.Rename
	os.Remove(bin)
	os.Remove(bin + ".old")
	expect(t, !replaceBinary(bin, half, nil) && !exists(bin) && len(leftovers()) == 0, "new install left half-done: does not leave the broken file")
}

// Engram already installed: the release is downloaded only if the binary is older or does not state its version
func TestNeedsDownload(t *testing.T) {
	expect(t, needsDownload("Update available: 2.0.0 -> 3.7.2\nengram 2.0.0", "3.7.2") && needsDownload("engram 3.7.2", "3.10.0") && needsDownload("", "3.7.2"), "older or with no version: downloaded")
	expect(t, !needsDownload("engram 3.7.2", "3.7.2") && !needsDownload("engram 3.8.0", "3.7.2"), "up to date or newer: not downloaded")
	expect(t, needsDownload("engram 2.0.0\nUpdate available: 2.0.0 -> 3.7.2", "3.7.2") && !needsDownload("go1.22.1 engram v3.7.2", "3.7.2"), "neither the notice nor Go's version count")
}

// MCP of memory in a JSON: removing it leaves no mcp.json without servers, and Gemini CLI's settings.json stays
func TestSetJSONTarget(t *testing.T) {
	dir, _ := sandbox(t)
	cursor, gemini := mcpJSONTargets[0], mcpJSONTargets[1]
	cursorFile, geminiFile := filepath.Join(dir, ".cursor", "mcp.json"), filepath.Join(dir, ".gemini", "settings.json")
	put(t, cursorFile, "{}")
	put(t, geminiFile, `{"theme":"dark"}`)
	expect(t, setJSONTarget(cursor, "engram") && setJSONTarget(gemini, "engram") && readJSONObject(cursorFile).Object("mcpServers").Has("engram"), "MCP set in Cursor and Gemini CLI")
	expect(t, setJSONTarget(cursor, "") && !exists(cursorFile), "Cursor's mcp.json with no servers: deleted")
	expect(t, setJSONTarget(gemini, "") && jsonx.Compact(readJSONObject(geminiFile)) == `{"theme":"dark"}`, "Gemini CLI's settings.json stays: %s", slurp(t, geminiFile))
	expect(t, !setJSONTarget(gemini, ""), "removing twice does not rewrite")
	put(t, cursorFile, `{"mcpServers":"x"}`)
	expect(t, !setJSONTarget(cursor, ""), "mcpServers with another shape: not touched or cut")
	put(t, cursorFile, `{"mcpServers":{"otro":{"command":"x"},"engram":{"command":"engram"}}}`)
	expect(t, setJSONTarget(cursor, "") && readJSONObject(cursorFile).Object("mcpServers").Has("otro"), "the person's servers stay")
	put(t, cursorFile, "\ufeff"+`{"mcpServers":{"engram":{}}}`)
	expect(t, setJSONTarget(cursor, "") && !exists(cursorFile), "a JSON with a BOM is read")
}

// Old copies are pruned, except the first: it has the files as they were before installing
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
	expect(t, len(all) == snapshotsKeep+1 && all[len(all)-1].id == first && first != "", "the last 10 copies and the first remain: %d", len(all))
}

// A third-party skill is copied without its links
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
	expect(t, !exists(filepath.Join(dir, "copia-enlazado", "tasks")) && exists(filepath.Join(dir, "copia-propio", "tasks", "lessons.md")), "copy without links")
}

// Windows: the rename fails while another process has the destination open (seen with VS Code over
// ~/.copilot/agents). It is retried; if it is still held it is written over; another error propagates without leaving the temporary.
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
	expect(t, writeTextSafe(locked, "reintento") && slurp(t, locked) == "reintento", "the rename is retried")
	equal(t, calls, 3, "two failures and the rename that goes through")
	failing(busy, 1<<30)
	expect(t, writeTextSafe(locked, "encima") && slurp(t, locked) == "encima", "destination taken: written over")
	failing(syscall.ENOSPC, 1<<30)
	failure := func() (failure any) {
		defer func() { failure = recover() }()
		writeTextSafe(locked, "no")
		return nil
	}()
	cause, isRunError := failure.(runError)
	expect(t, isRunError && errors.Is(cause.err, syscall.ENOSPC), "another error propagates: %v", failure)
	equal(t, slurp(t, locked), "encima", "another error does not touch the file")
	expect(t, len(filter(dirNames(dir), func(name string) bool { return strings.HasSuffix(name, ".tmp") })) == 0, "no stray temporaries")
}

// The mrydex-ai repo is recognized by its go.mod, also in a checkout with CRLF: install does not overwrite its skills/
func TestIsSourceRepo(t *testing.T) {
	for name, ending := range map[string]string{"LF": "\n", "CRLF": "\r\n"} {
		dir := t.TempDir()
		put(t, filepath.Join(dir, "go.mod"), "module github.com/MRydex/mrydex-ai"+ending+ending+"go 1.24"+ending)
		expect(t, isSourceRepo(filepath.Join(dir, "skills")), "source repo with go.mod in %s", name)
		expect(t, !isSourceRepo(filepath.Join(dir, "otra")), "another folder of the repo is not the skills one")
	}
	dir := t.TempDir()
	expect(t, !isSourceRepo(filepath.Join(dir, "skills")), "without go.mod it is not the source repo")
	put(t, filepath.Join(dir, "go.mod"), "module github.com/MRydex/mrydex-ai-fork\n")
	expect(t, !isSourceRepo(filepath.Join(dir, "skills")), "another module's go.mod is not the source repo")
}

// An agent whose folder appears mid-install (created by a third-party tool, seen with ~/.gemini)
// receives its skills in that same run: install looks at the folders again after those tools
func TestLateSkillDirs(t *testing.T) {
	dir, _ := sandbox(t)
	all := agentSet{all: true}
	known := skillDirs(all)
	equal(t, labels(known), []string{"Claude Code", "Codex"}, "skills folders without extra agents")
	if err := os.Mkdir(filepath.Join(dir, ".gemini"), 0o755); err != nil {
		t.Fatal(err)
	}
	equal(t, labels(lateSkillDirs(all, known)), []string{"Antigravity", "Gemini CLI"}, "folders that appeared later")
	onlyClaude := agentSet{list: []string{"claude"}}
	equal(t, labels(lateSkillDirs(onlyClaude, skillDirs(onlyClaude))), []string{}, "a hand-picked agent adds no folders")

	source := strings.ReplaceAll(slurp(t, "cli.go"), "\r\n", "\n") // a checkout with core.autocrlf brings CRLF
	externalAt, lateAt := strings.Index(source, "installExternalTools(keys, repos)\n"), strings.Index(source, "lateSkillDirs(agents, firstDirs)")
	expect(t, externalAt > 0 && lateAt > externalAt && lateAt < strings.Index(source, "installSubagents(keys, agents"), "install installs the skills of the new folders after the third-party tools")
}

// Global command after an npx install: npm is injected, so the test installs nothing and uses no network
func TestInstallGlobalCommand(t *testing.T) {
	sandbox(t)
	equal(t, globalVersionOf("C:\\npm\n`-- mrydex-ai@2.1.4\n"), "2.1.4", "global version")
	equal(t, globalVersionOf("+-- mrydex-ai@2.1.4-beta.1 (git+https://github.com/MRydex/mrydex-ai.git#abc)"), "2.1.4-beta.1", "global version with suffix")
	equal(t, globalVersionOf("+-- mrydex-ai@2.1.4 -> ./repo"), "2.1.4", "linked global version")
	// Real output of npm 12.2.0 with npm_config_color=always
	equal(t, globalVersionOf("\x1b[0mC:\\npm\x1b[0m\n\x1b[0m`-- \x1b[33mmrydex-ai@2.1.4\x1b[39m\x1b[0m\n\x1b[0m\x1b[0m\n"), "2.1.4", "global version with color")
	equal(t, globalVersionOf("C:\\npm\n`-- (empty)\n"), "", "no global package")
	equal(t, globalVersionOf("npm error could not resolve mrydex-ai@2.1.4"), "", "an error line does not count as installed")

	type answer = result
	fake := func(answers ...answer) (calls *[]string, run func(args ...string) result) {
		calls = &[]string{}
		return calls, func(args ...string) result {
			*calls = append(*calls, strings.Join(args, " "))
			if len(answers) == 0 {
				t.Fatalf("npm called too many times: %v", *calls)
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
		t.Fatalf("npm was not supposed to run: %v", args)
		return result{}
	}
	t.Setenv("CI", "")
	t.Setenv("npm_command", "")
	equal(t, global(never), []any{globalNotNeeded, ""}, "without npx, npm does not run")
	t.Setenv("npm_command", "exec")
	calls, run := fake(listed(pkgVersion))
	equal(t, global(run), []any{globalInstalled, pkgVersion}, "already installed at this version")
	equal(t, len(*calls), 1, "already installed at this version: does not reinstall")
	calls, run = fake(listed(""), answer{ok: true}, listed(pkgVersion))
	equal(t, global(run), []any{globalInstalled, pkgVersion}, "new install")
	expect(t, strings.HasSuffix((*calls)[1], "github:MRydex/mrydex-ai#v"+pkgVersion), "installs the tag of the running version: %s", (*calls)[1])
	calls, run = fake(listed("0.0.1"), answer{output: "sin tag"}, answer{ok: true}, listed("9.9.9"))
	equal(t, global(run), []any{globalInstalled, "9.9.9"}, "with no tag it installs the main branch and returns the real version")
	expect(t, strings.HasSuffix((*calls)[2], "github:MRydex/mrydex-ai"), "main branch: %s", (*calls)[2])
	_, run = fake(listed(""), answer{output: "EACCES"}, answer{output: "EACCES"})
	equal(t, global(run), []any{globalMissing, ""}, "if npm fails it is not taken as installed")
	// npm exits with 0 and leaves a link to a temporary clone already deleted: `npm ls` shows it without a version
	broken := answer{ok: true, output: "C:\\npm\n`-- mrydex-ai@ -> .\\..\\..\\Local\\npm-cache\\_cacache\\tmp\\git-cloneWZVzUM\n"}
	equal(t, globalVersionOf(broken.output), "", "broken global package: no version")
	_, run = fake(listed(""), answer{ok: true}, broken)
	equal(t, global(run), []any{globalMissing, ""}, "npm exits fine but the package is broken: not taken as installed")
	opts.noExternal = true
	equal(t, global(never), []any{globalMissing, ""}, "with --no-external npm does not run")
	opts.noExternal = false
	t.Setenv("CI", "true")
	equal(t, global(never), []any{globalMissing, ""}, "in CI npm does not run")
}

// An executable in the current folder is not taken for a PATH tool (Windows would look for it there first)
func TestLookExeIgnoresCurrentDir(t *testing.T) {
	dir := t.TempDir()
	name := "mrydex-ai-prueba-local"
	put(t, filepath.Join(dir, name+exeSuffix), "")
	os.Chmod(filepath.Join(dir, name+exeSuffix), 0o755)
	t.Chdir(dir)
	if found, err := lookExe(name); err == nil {
		t.Errorf("lookExe found %s in the current folder", found)
	}
}

// Templates and skills say the same as the installer
func TestTemplatesAndSkills(t *testing.T) {
	statusSection := regexp.MustCompile(`\bEstado\b`)
	for _, key := range []string{"back", "front"} {
		for _, name := range []string{"AGENTS.md", "CLAUDE.md", ".cursorrules"} {
			file := "templates/" + key + "/" + name
			text := asset(t, file)
			expect(t, strings.Contains(text, `A read-only audit ("only report") runs it too, without editing`), "%s: the read-only audit runs too", file)
			expect(t, strings.Contains(text, "in a read-only request do not install it, only say so"), "%s: in read-only it does not install", file)
			expect(t, strings.Contains(text, "odd/tasks/<feature>.md") && !strings.Contains(text, "tasks/todo.md") && !statusSection.MatchString(text), "%s: ODD document, without the old format or the Status section", file)
		}
		expect(t, strings.Contains(asset(t, "skills/develop-"+key+"/references/14-agent-efficiency.md"), "its copy in Engram"), "develop-%s §14.4: the copy in Engram before compacting", key)
	}
	// The .gitignore lists of the skills (§13.9, §10.9) say the same as the installer
	for _, file := range []string{"skills/develop-back/references/13-workflow-orchestration.md", "skills/develop-front/references/10-environment-tooling.md"} {
		lines := splitLines(asset(t, file))
		for _, entry := range []string{"odd/tasks/", "tasks/todo.md", "tasks/lessons.md", "tasks/brief-*.md"} {
			expect(t, slices.Contains(lines, entry) && slices.Contains(aiGitignoreEntries, entry), "%s: .gitignore list equal to the installer's (%s)", file, entry)
		}
	}
	for _, file := range []string{"skills/develop-back/references/13-workflow-orchestration.md", "skills/develop-front/references/11-workflow-orchestration.md"} {
		expect(t, containsAll(asset(t, file), "**Copy in Engram**", "`topic_key: odd/<feature>/tasks`", "`odd/tasks/<feature>.md`", "Status: CLOSED", "`[CLOSED]`", "`[omitted]`", "**Record before writing**", "**Delegate a task**", "- <date> Blocker:"),
			"%s: document per feature and its copy in Engram with the same key as the global block", file)
	}
	frontFlow := asset(t, "skills/develop-front/references/11-workflow-orchestration.md")
	expect(t, strings.Contains(frontFlow, "**Test first, without test files**") && !strings.Contains(frontFlow, "only if the user asked for tests"), "front: no test files, but testing first (§8)")
	// Each external skill is installed from its pinned commit
	expect(t, strings.HasPrefix(skillsCLI, "skills@"), "skills CLI with a pinned version")
	for _, source := range externalFor(stackKeys) {
		expect(t, regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(source.ref), "%s without a pinned commit", source.repo)
	}
}
