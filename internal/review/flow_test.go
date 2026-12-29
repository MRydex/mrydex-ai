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

// The test binary stands in as the command for `run --`: `helper exit <n>` exits with that code and
// `helper echo <args>` prints its arguments, one per line.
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

// review runs the command in the repo: --cwd goes with the own options, before `--`.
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
		t.Fatalf("not JSON: %v\n%s\n%s", err, out.stdout, out.stderr)
	}
	return object
}

func setup(t *testing.T, stacks ...string) (home string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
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

// Review with evidence: the receipt is issued only with lenses and verification on the exact change
func TestReviewFlow(t *testing.T) {
	home := setup(t, "back", "front")
	previousCommand := Command
	expect(t, powershellNote("C:/bin/mrydex-ai.exe review") == "", "simple path: no PowerShell note")
	expect(t, strings.Contains(powershellNote("'C:/mi bin/mrydex-ai.exe' review"), "`& ` before") && strings.Contains(powershellNote(`'C:/o'\''b x/mrydex-ai.exe' review`), "written as `''`"), "PowerShell note with the path in quotes")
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
			t.Errorf("%s: exit %d, %s", kind, status, stderr.String())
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

	expect(t, review(work, "status").stdout == "no open review. Next: assess\n", "status with no review")
	expect(t, review(work, "start").stdout == "no changes: nothing to review\n", "start with no changes")
	expect(t, risk().String("risk") == "none" && risk().String("review_due_reason") == "no_changes", "no changes")
	session("hook-start")
	appendTo(t, filepath.Join(work, "README.md"), "más\n")
	expect(t, risk().String("risk") == "passive", "documentation only")
	expect(t, review(work, "start").stdout == "documentation only: no review needed\n", "start with documentation only")
	write(t, filepath.Join(work, "src", "design-tokens.scss"), ":root {}\n")
	expect(t, risk().String("risk") == "medium", "medium risk")
	expect(t, session("hook-stop") == "", "medium risk: no reminder")
	write(t, source, "class AuthService {}\n")
	assessed := risk()
	reasons, _ := assessed.Array("reasons")
	expect(t, assessed.String("risk") == "high" && assessed.Bool("review_due") && len(reasons) > 0 && reasons[0].(*jsonx.Object).String("code") == "seguridad", "high risk", jsonx.Compact(assessed))
	expect(t, strings.Join(assessed.Strings("lenses"), ",") == "revisor-confiabilidad,revisor-auth", "lenses", assessed.Strings("lenses"))
	text := review(work, "assess").stdout
	expect(t, text == "risk: high (3 files, 3 lines)\n  - seguridad: src/AuthService.cs\nreview: yes (high_risk); continue with start\n", "assess as text", text)
	reminder := session("hook-stop")
	expect(t, strings.Contains(reminder, `"decision":"block"`) && strings.Contains(reminder, "Run `\\\"C:/bin/mrydex-ai.exe\\\" review start`") && strings.Contains(reminder, "(seguridad: src/AuthService.cs)"), "high risk made in the session: reminder", reminder)
	expect(t, session("hook-stop") == "", "only once per change")
	appendTo(t, source, "// otro turno\n")
	expect(t, session("hook-stop") == "", "no receipt yet: not repeated on every turn")

	missingTx := review(work, "approve")
	expect(t, missingTx.status == 1 && missingTx.stderr == "✖ no open review: run start\n", "with no open review there is no receipt", missingTx.stderr)
	started := review(work, "start")
	expect(t, started.status == 0 && strings.HasPrefix(started.stdout, "frozen change ") && strings.Contains(started.stdout, " · risk high\n  - seguridad: src/AuthService.cs\nlenses (one subagent each, in parallel, with the diff and the request): revisor-confiabilidad, revisor-auth\nthen: record per lens, run -- <build or tests>, approve\n"), "start", started.stdout)
	expect(t, review(work, "record", "--lens", "nadie", "--verdict", "ok").stderr == "✖ --lens: one of revisor-confiabilidad, revisor-auth, refutador\n", "unknown lens")
	expect(t, review(work, "record", "--lens", "revisor-auth", "--verdict", "tal vez").stderr == "✖ --verdict ok | findings\n", "unknown verdict")
	expect(t, review(work, "record", "--lens", "revisor-auth", "--verdict", "findings").status == 1, "findings without a summary")
	expect(t, review(work, "record", "--lens", "revisor_auth", "--verdict", "findings", "--summary", "falta validar issuer").status == 0, "record with underscore")
	recorded := review(work, "record", "--lens", "revisor-confiabilidad", "--verdict", "ok")
	expect(t, recorded.status == 0 && recorded.stdout == "recorded. Missing:\n  - there are findings (revisor-auth): missing verdict from refutador\n  - missing a verification that passes: run -- <build or tests>\n", "record", recorded.stdout)
	expect(t, review(work, "run").stderr == "✖ run -- <command>\n", "run with no command")
	expect(t, review(work, pass...).status == 0, "run")
	expect(t, strings.Contains(review(work, helper("echo", "con espacio")...).stdout, "con espacio"), "run keeps the quotes")
	expect(t, strings.Contains(review(work, helper("echo", "a|b&c")...).stdout, "a|b&c"), "run does not let the shell interpret an argument")
	// The receipt does not keep the value of an argument named like a secret
	expect(t, review(work, helper("exit", "0", "--", "--api-key", "valor-de-prueba-123")...).status == 0, "run with --api-key")
	stored := review(work, "status", "--json").stdout
	expect(t, strings.Contains(stored, "--api-key ***") && !strings.Contains(stored, "valor-de-prueba-123"), "run does not store the value of --api-key")
	// Nor a token of a known format, /p:Password=, a variable or Bearer. The token is built here
	madeToken := "ghp_" + strings.Repeat("b", 36)
	values := []string{madeToken, "clave-de-prueba-1", "otro-valor-2", "opaco-valor-3", "cabecera-valor-4"}
	expect(t, review(work, helper("exit", "0", "--", values[0], "/p:Pass"+"word="+values[1], "MI_TO"+"KEN="+values[2], "Bearer", values[3], "X-Api-Key: "+values[4], "user-secrets", "set", "--secret-file", "a.txt")...).status == 0, "run with secrets")
	redacted := review(work, "status", "--json").stdout
	for _, value := range values {
		expect(t, !strings.Contains(redacted, value), "run does not store tokens or secret values", value)
	}
	expect(t, strings.Contains(redacted, "user-secrets set --secret-file a.txt"), "run does not redact too much")
	if runtime.GOOS == "windows" {
		// A script in the folder (gradlew, build.cmd) is still found: only git is limited to the PATH.
		// Ignored by git: does not count as a change in the test repo
		if previous, had := os.LookupEnv("NoDefaultCurrentDirectoryInExePath"); had {
			os.Unsetenv("NoDefaultCurrentDirectoryInExePath")
			defer os.Setenv("NoDefaultCurrentDirectoryInExePath", previous)
		}
		appendTo(t, filepath.Join(work, ".git", "info", "exclude"), "saluda.cmd\n")
		write(t, filepath.Join(work, "saluda.cmd"), "@echo SCRIPT-LOCAL\r\n")
		expect(t, strings.Contains(review(work, "run", "--", "saluda").stdout, "SCRIPT-LOCAL"), "run finds a script in the folder")
		os.Remove(filepath.Join(work, "saluda.cmd"))
	}
	expect(t, strings.Contains(review(work, "approve").stderr, "refutador"), "with findings the refutador is needed")
	review(work, "record", "--lens", "refutador", "--verdict", "hallazgos", "--summary", "confirmado") // the name up to 5.0.12 still works
	confirmed := review(work, "approve")
	expect(t, confirmed.status == 1 && strings.Contains(confirmed.stderr, "✖ cannot approve:\n  - confirmed findings: fix the code and run start again\n"), "confirmed finding: not approved", confirmed.stderr)

	// Correction: the change is another one, the old verdict does not apply and every lens looks at it again
	write(t, source, "class AuthService { /* issuer */ }\n")
	changed := review(work, "record", "--lens", "refutador", "--verdict", "ok")
	expect(t, changed.status == 1 && changed.stderr == "✖ the code changed after freezing: run start again\n", "the code changed", changed.stderr)
	expect(t, strings.Contains(review(work, "status").stdout, "the code changed: run start again\nnext: start\n"), "status with the code changed")
	correction := parsed(t, review(work, "start", "--json"))
	expect(t, correction.String("correction_of") != "" && len(correction.Strings("lenses")) == 2, "correction: all the lenses")
	expect(t, corrections(correction) == 1, "one correction after confirmed findings")
	expect(t, strings.Join(correction.Keys(), ",") == "candidate,repo,head,base,risk,reasons,escalation,lenses,results,checks,correction_of,corrections,started_at", "key order", correction.Keys())
	// Cap: after two corrections with confirmed findings, what follows is to report, not another round
	review(work, "record", "--lens", correction.Strings("lenses")[0], "--verdict", "findings", "--summary", "sigue")
	review(work, "record", "--lens", "refutador", "--verdict", "findings", "--summary", "confirmado")
	write(t, source, "class AuthService { /* issuer, lifetime */ }\n")
	second := parsed(t, review(work, "start", "--json"))
	expect(t, corrections(second) == 2, "second correction")
	expect(t, corrections(parsed(t, review(work, "start", "--json"))) == 2, "repeating start does not add")
	expect(t, corrections(parsed(t, review(work, "start", "--fresh", "--json"))) == 2, "--fresh does not reset the cap")
	expect(t, strings.Contains(review(work, "start").stdout, "corrections 2 of 2"), "start shows the round")
	review(work, "record", "--lens", second.Strings("lenses")[0], "--verdict", "findings", "--summary", "sigue")
	expect(t, strings.Contains(review(work, "record", "--lens", "refutador", "--verdict", "findings", "--summary", "confirmado").stdout, "tell the user"), "correction cap")
	for _, lens := range correction.Strings("lenses") {
		review(work, "record", "--lens", lens, "--verdict", "ok")
	}
	failed := review(work, helper("exit", "3")...)
	expect(t, failed.status == 3 && strings.HasSuffix(failed.stdout, ": exit 3\n"), "run returns the command's exit code", failed.stdout)
	expect(t, review(work, pass...).status == 0, "run")
	blocked := review(work, "approve")
	expect(t, blocked.status == 1 && strings.Contains(blocked.stderr, "  - failed (exit 3): "), "a failing verification blocks the receipt", blocked.stderr)
	fresh := parsed(t, review(work, "start", "--fresh", "--json"))
	checks, isList := fresh.Array("checks")
	expect(t, isList && len(checks) == 0, "--fresh discards the open review")

	write(t, source, "class AuthService { /* issuer, audience */ }\n")
	expect(t, strings.Join(parsed(t, review(work, "start", "--json")).Strings("lenses"), ",") == "revisor-confiabilidad,revisor-auth", "lenses of the correction")
	// The lenses run in parallel and their records arrive together: they do not overwrite each other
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
	expect(t, strings.HasSuffix(status.stdout, " · bound to the current change\nnext: approve\n"), "status before approving", status.stdout)
	approved := review(work, "approve")
	lines := strings.Split(approved.stdout, "\n")
	expect(t, approved.status == 0 && len(lines) == 4 && strings.HasSuffix(lines[0], ": risk high, lenses revisor-confiabilidad, revisor-auth, 1 verifications") && lines[2] == "The receipt does not authorize commit, push or PR: that is for the person to decide.", "approve", approved.stdout, approved.stderr)
	// The receipt carries its own hash: that of the receipt without that field, on one line
	receipt, err := os.ReadFile(lines[1])
	if err != nil {
		t.Fatal(err)
	}
	stamped, err := jsonx.ParseObject(string(receipt))
	if err != nil {
		t.Fatal(err)
	}
	expect(t, string(receipt) == jsonx.Pretty(stamped)+"\n", "receipt format")
	keys := stamped.Keys()
	expect(t, keys[0] == "schema" && strings.Join(keys[len(keys)-2:], ",") == "approved_at,sha256" && stamped.String("schema") == "mrydex-ai.review-receipt/v1", "receipt keys", keys)
	hash := stamped.String("sha256")
	stamped.Delete("sha256")
	expect(t, sha(jsonx.Compact(stamped)) == hash, "receipt hash")
	_, err = os.Stat(filepath.Join(filepath.Dir(filepath.Dir(lines[1])), "tx.json"))
	expect(t, os.IsNotExist(err), "approve closes the review")
	expect(t, risk().String("review_due_reason") == "already_reviewed", "change with a receipt")
	expect(t, strings.HasPrefix(review(work, "start").stdout, "this change already has a receipt ("), "start with a receipt")
	expect(t, session("hook-stop") == "", "change with a receipt: no reminder")
	appendTo(t, source, "// después del recibo\n")
	expect(t, strings.Contains(session("hook-stop"), `"decision":"block"`), "new change after a receipt: reminded again")

	// --base-ref reviews commits instead of the working tree; an escalation raises the risk
	based := review(work, "assess", "--base-ref", "no-existe")
	expect(t, based.status == 1 && based.stderr == "✖ --base-ref: no-existe is not a commit of this repo\n", "unknown --base-ref", based.stderr)
	expect(t, parsed(t, review(work, "assess", "--json", "--base-ref", "HEAD")).String("risk") == "none", "--base-ref with no new commits")
	escalated := parsed(t, review(work, "assess", "--json", "--escalate-item", "4", "--escalate-reason", "dos hilos"))
	last, _ := escalated.Array("reasons")
	expect(t, jsonx.Compact(last[len(last)-1]) == `{"code":"escalado_por_agente","detail":"concurrencia: dos hilos"}` && strings.HasSuffix(strings.Join(escalated.Strings("lenses"), ","), "revisor-riesgo"), "escalated", jsonx.Compact(escalated))
	expect(t, review(work, "assess", "--escalate-item", "7", "--escalate-reason", "x").stderr == "✖ --escalate-item: 1 to 6 (1 datos o efectos irreversibles, 2 seguridad, 3 contratos que consumen otros, 4 concurrencia, 5 entrega o entorno, 6 ningún test lo detectaría)\n", "--escalate-item out of range")
	expect(t, review(work, "assess", "--escalate-item", "2").stderr == "✖ --escalate-item and --escalate-reason go together\n", "--escalate-item with no reason")
	var stdout, stderr bytes.Buffer
	expect(t, run([]string{"assess", "--cwd", work, "--base-ref"}, strings.NewReader(""), &stdout, &stderr) == 1 && stderr.String() == "✖ --base-ref needs a value\n", "option with no value", stderr.String())
	stderr.Reset()

	review(work, "mode", "off")
	expect(t, strings.Contains(review(work, "assess").stdout, "review with evidence is off"), "mode off")
	expect(t, session("hook-stop") == "", "off: no reminder")
	expect(t, review(work, "mode", "status").stdout == "review with evidence: off\n", "mode status")
	expect(t, review(work, "mode", "on").stdout == "review with evidence: on\n", "mode on")
	expect(t, review(work, "mode", "tal vez").stderr == "✖ mode on | off | status\n", "unknown mode")
	unknown := review(work, "aprobar")
	expect(t, unknown.status == 1 && unknown.stderr == "✖ Commands: assess | start | run -- <command> | record | approve | status | mode on|off|status\n", "unknown command", unknown.stderr)
	outside := review(home, "assess")
	expect(t, outside.status == 1 && outside.stderr == "✖ "+home+" is not in a git repo\n", "outside a repo", outside.stderr)
	expect(t, run([]string{"hook-otro"}, strings.NewReader(""), &stdout, &stderr) == 0 && stdout.Len()+stderr.Len() == 0, "a hook never fails")
	expect(t, run([]string{"hook-stop"}, strings.NewReader("no es json"), &stdout, &stderr) == 0 && stdout.Len()+stderr.Len() == 0, "hook with broken input")
}

// Review with games only: a `token*` file goes to the general lens, because revisor-auth is not installed
func TestReviewGameOnly(t *testing.T) {
	home := setup(t, "game")
	repo := filepath.Join(home, "juego")
	write(t, filepath.Join(repo, "token_shop.gd"), "extends Node\n")
	gitIn(t, repo, "init", "-q")
	started := review(repo, "start").stdout
	expect(t, strings.Contains(started, "revisor-riesgo") && !strings.Contains(started, "revisor-auth"), "lenses with games only", started)
	os.Remove(filepath.Join(repo, "token_shop.gd"))
	write(t, filepath.Join(repo, "web.gd"), "var html = \"innerHTML\"\n")
	content := review(repo, "start").stdout
	expect(t, strings.Contains(content, "seguridad") && !strings.Contains(content, "revisor-auth"), "lens by content with games only", content)
}

// An untracked file counts by its content: binary, huge or a folder with its own repo
func TestUntracked(t *testing.T) {
	home := setup(t)
	repo := filepath.Join(home, "repo")
	write(t, filepath.Join(repo, "a.txt"), "uno\ndos")
	write(t, filepath.Join(repo, "b.bin"), "a\x00b\n")
	write(t, filepath.Join(repo, "vacio.txt"), "")
	gitIn(t, repo, "init", "-q")
	first := readCandidate(repo, "")
	expect(t, first.head == "" && first.base == "" && len(first.files) == 3 && first.id != "", "repo with no commits", first)
	lines := map[string]int{}
	for _, file := range first.files {
		lines[file.path] = file.lines
	}
	expect(t, lines["a.txt"] == 2 && lines["b.bin"] == 0 && lines["vacio.txt"] == 0, "lines of an untracked file", lines)
	expect(t, first.added == "uno\ndos\n\n", "added text", strconv.Quote(first.added))
	expect(t, readCandidate(repo, "").id == first.id, "the same change has the same id")
	appendTo(t, filepath.Join(repo, "a.txt"), "\n")
	expect(t, readCandidate(repo, "").id != first.id, "other content, other id")
}

// A review opened by a version up to 5.0.12 has "hallazgos" stored: it still counts as findings
func TestStoredLegacyVerdict(t *testing.T) {
	legacy := func(refuterVerdict string) *jsonx.Object {
		tx, err := jsonx.ParseObject(`{"lenses":["revisor-auth"],"results":{"revisor-auth":{"verdict":"hallazgos"},"refutador":{"verdict":"` + refuterVerdict + `"}}}`)
		if err != nil {
			t.Fatal(err)
		}
		return tx
	}
	expect(t, len(lensFindings(legacy("ok"))) == 1 && !hasConfirmed(legacy("ok")), "lens with stored findings, refuted")
	expect(t, hasConfirmed(legacy("hallazgos")), "stored findings and confirmed: not approved")
}
