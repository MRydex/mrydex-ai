// Package review es la revisión con evidencia de mrydex-ai. Ata una revisión al cambio exacto (hash del diff) y
// deja un recibo: qué riesgo tenía, qué lentes (subagentes) lo miraron, qué comandos corrieron y con qué
// resultado. Si el código cambia después de congelarlo, el recibo no sale: hay que revisar de nuevo.
//
//	assess    riesgo del cambio actual (passive | medium | high). Solo lectura
//	start     congela el cambio y lista los lentes a correr (--fresh descarta la revisión abierta)
//	run -- <comando>   corre build o tests y ata el resultado al cambio
//	record --lens <nombre> --verdict ok|hallazgos [--summary "..."]
//	approve   escribe el recibo si no falta nada
//	status    en qué paso está
//	mode on|off|status
//	hook-start | hook-stop   hooks SessionStart y Stop de Claude Code
//
// Opciones: --cwd <repo>, --base-ref <ref> (revisa <ref>..HEAD en vez del working tree),
// --escalate-item <1-6> --escalate-reason "<texto>", --json.
//
// Un recibo nunca autoriza commit, push ni PR. El paquete no depende del instalador: los archivos que deja en
// ~/.mrydex-ai/reviews tienen el mismo formato que los de la versión en JavaScript.
package review

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// Command es cómo se invoca este comando en los textos que lee el agente (el recordatorio del hook Stop).
// Vacío: la ruta de este ejecutable seguida de `review`.
var Command string

// commandNote aclara cómo se corre en PowerShell un comando con la ruta entre comillas.
func commandNote() string { return powershellNote(commandText()) }

func powershellNote(command string) string {
	switch {
	case strings.Contains(command, `'\''`):
		return " (in PowerShell, with `& ` before the quoted path and each `'\\''` written as `''`)"
	case strings.HasPrefix(command, "'"):
		return " (in PowerShell, with `& ` before the quoted path)"
	}
	return ""
}

func commandText() string {
	if Command != "" {
		return Command
	}
	exe, err := os.Executable()
	if err != nil {
		return "mrydex-ai review"
	}
	exe = strings.ReplaceAll(exe, `\`, "/")
	// Sin comillas si la ruta no las necesita: el comando vale igual en bash y en PowerShell
	if !strings.HasPrefix(exe, "~") && strings.IndexFunc(exe, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("_./:~-", r))
	}) < 0 {
		return exe + " review"
	}
	// Comillas simples: no expanden nada. PowerShell pide `&` delante de una ruta entre comillas.
	return "'" + strings.ReplaceAll(exe, "'", `'\''`) + "' review"
}

// Main corre `mrydex-ai review <args>` y devuelve el código de salida.
func Main(args []string) int { return run(args, os.Stdin, os.Stdout, os.Stderr) }

type options struct {
	command, arg string
	cwd          string
	baseRef      *string
	escalation   *escalation
	json, fresh  bool
	lens         *string
	verdict      string
	summary      string
	rest         []string
}

func indexOf(list []string, item string) int {
	for i, each := range list {
		if each == item {
			return i
		}
	}
	return -1
}

func parse(argv []string) options {
	own, rest := argv, []string{}
	if split := indexOf(argv, "--"); split >= 0 {
		own, rest = argv[:split], argv[split+1:]
	}
	value := func(flag string) *string {
		index := indexOf(own, flag)
		if index < 0 {
			return nil
		}
		if index+1 >= len(own) {
			refuse(flag + " necesita un valor")
		}
		return &own[index+1]
	}
	text := func(pointer *string) string {
		if pointer == nil {
			return ""
		}
		return *pointer
	}
	item := text(value("--escalate-item"))
	reason := text(value("--escalate-reason"))
	if (item != "") != (reason != "") {
		refuse("--escalate-item y --escalate-reason van juntos")
	}
	if item != "" && (len(item) != 1 || item[0] < '1' || item[0] > '6') {
		refuse("--escalate-item: del 1 al 6 (" + itemHelp() + ")")
	}
	if strings.Contains(reason, "\n") || len(reason) > 500 {
		refuse("--escalate-reason: una línea de hasta 500 bytes")
	}
	out := options{rest: rest}
	if len(own) > 0 {
		out.command = own[0]
	}
	if len(own) > 1 {
		out.arg = own[1]
	}
	cwd, err := filepath.Abs(text(value("--cwd")))
	check(err)
	out.cwd = cwd
	out.baseRef = value("--base-ref")
	if item != "" {
		out.escalation = &escalation{item: int(item[0] - '0'), reason: reason}
	}
	out.json = indexOf(own, "--json") >= 0
	out.fresh = indexOf(own, "--fresh") >= 0
	if lens := value("--lens"); lens != nil {
		renamed := strings.ReplaceAll(*lens, "_", "-")
		out.lens = &renamed
	}
	out.verdict = text(value("--verdict"))
	out.summary = text(value("--summary"))
	return out
}

func isSpaceIn(text string) bool { return strings.IndexFunc(text, jsre.IsSpace) >= 0 }

// quoteArg vuelve a poner entre comillas un argumento que el shell partiría o interpretaría.
func quoteArg(arg string) string {
	if runtime.GOOS == "windows" {
		if arg == "" || isSpaceIn(arg) || strings.ContainsAny(arg, `"&|<>^()%!;,=`) {
			return `"` + strings.ReplaceAll(arg, `"`, `\"`) + `"`
		}
		return arg
	}
	plain := arg != ""
	for i := 0; plain && i < len(arg); i++ {
		plain = isWordByte(arg[i]) || strings.IndexByte("@%+=:,./-", arg[i]) >= 0
	}
	if plain {
		return arg
	}
	return `'` + strings.ReplaceAll(arg, `'`, `'\''`) + `'`
}

type printer func(text string)

// Transacción abierta del repo, y si sigue atada al cambio actual
func openTx(root string) (txPath string, tx *jsonx.Object, bound bool) {
	txPath = filepath.Join(repoDir(root), "tx.json")
	tx = readObject(txPath)
	if tx != nil {
		current := readCandidate(root, tx.String("base"))
		bound = current.id != "" && tx.Value("candidate") == any(current.id)
	}
	return txPath, tx, bound
}

func boundTx(root string) (string, *jsonx.Object) {
	txPath, tx, bound := openTx(root)
	if tx == nil {
		refuse("no hay una revisión abierta: correr start")
	}
	if !bound {
		refuse("el código cambió después de congelarlo: correr start de nuevo")
	}
	return txPath, tx
}

func cmdMode(args options, print printer) int {
	if args.arg == "on" || args.arg == "off" {
		writeJSON(filepath.Join(reviewsDir(), "mode.json"), jsonx.Obj("enabled", args.arg == "on"))
	} else if args.arg != "" && args.arg != "status" {
		refuse("mode on | off | status")
	}
	state := "desactivada"
	if isEnabled() {
		state = "activada"
	}
	print("revisión con evidencia: " + state)
	return 0
}

func baseRefOf(args options, fallback string) string {
	if args.baseRef != nil {
		return *args.baseRef
	}
	return fallback
}

func cmdAssess(args options, root string, print printer) int {
	result := assess(root, readCandidate(root, baseRefOf(args, "")), args.escalation)
	if args.json {
		print(jsonx.Pretty(result.json()))
		return 0
	}
	print(fmt.Sprintf("riesgo: %s (%d archivos, %d líneas)", result.risk, result.paths, result.lines))
	for _, each := range result.reasons {
		print("  - " + each.describe())
	}
	if result.reviewDue() {
		print("revisión: sí (" + result.due + "); seguir con start")
	} else {
		print("revisión: no (" + result.due + ")")
	}
	return 0
}

func escalationOf(tx *jsonx.Object) *escalation {
	stored := tx.Object("escalation")
	if stored == nil {
		return nil
	}
	item, _ := number(stored.Value("item"))
	return &escalation{item: int(item), reason: stored.String("reason")}
}

// Por qué start no abre nada ("" si hay algo que revisar)
func startSkipMessage(result assessment) string {
	switch {
	case result.candidate.id == "":
		return "sin cambios: nada que revisar"
	case result.consumed:
		return "este cambio ya tiene recibo (" + short(result.candidate.id) + ")"
	case result.risk == "passive":
		return "solo documentación: no necesita revisión"
	}
	return ""
}

// El cambio es otro: todos los lentes lo miran de nuevo. Un veredicto sobre el diff anterior no dice
// nada del código que sumó la corrección. `correction_of` deja el rastro en el recibo. `corrections`
// cuenta las vueltas que siguieron a hallazgos confirmados: un start repetido antes de los lentes no suma.
// Sale de la revisión que estaba abierta (`opened`), también con --fresh: descartarla no reinicia el tope.
// Una que quedó abierta hace más de un día no cuenta: era otro trabajo.
func newTx(root string, args options, result assessment, old, opened *jsonx.Object) *jsonx.Object {
	change := result.candidate
	count := 0
	if opened != nil {
		started, err := time.Parse(time.RFC3339Nano, opened.String("started_at"))
		if err == nil && time.Since(started) < chainMs*time.Millisecond {
			count = corrections(opened)
			if opened.Value("candidate") != any(change.id) && hasConfirmed(opened) {
				count++
			}
		}
	}
	var correctionOf any
	if old != nil {
		correctionOf = old.Value("candidate")
	}
	return jsonx.Obj(
		"candidate", change.id, "repo", root, "head", orNull(change.head), "base", orNull(change.base), "risk", result.risk, "reasons", reasonsJSON(result.reasons),
		"escalation", args.escalation.json(),
		"lenses", jsonx.List(result.lenses),
		"results", jsonx.NewObject(), "checks", []any{}, "correction_of", correctionOf,
		"corrections", count,
		"started_at", nowISO(),
	)
}

func describeStored(stored any) string {
	object, _ := stored.(*jsonx.Object)
	return reason{code: object.String("code"), path: object.String("path"), detail: object.String("detail")}.describe()
}

func printFrozen(tx *jsonx.Object, print printer) {
	correction := ""
	if of := tx.String("correction_of"); of != "" {
		correction = " · corrección de " + short(of)
	}
	if count := corrections(tx); count != 0 {
		correction += fmt.Sprintf(" · correcciones %d de %d", min(count, maxCorrections), maxCorrections)
	}
	print("cambio congelado " + short(tx.String("candidate")) + " · riesgo " + tx.String("risk") + correction)
	reasons, _ := tx.Array("reasons")
	for _, each := range reasons {
		print("  - " + describeStored(each))
	}
	print("lentes (un subagente cada uno, en paralelo, con el diff y el pedido): " + strings.Join(tx.Strings("lenses"), ", "))
	print("después: record por lente, run -- <build o tests>, approve")
}

func cmdStart(args options, root string, print printer) int {
	txPath, opened, _ := openTx(root)
	// --fresh descarta la revisión abierta (un comando mal escrito que quedó registrado como fallo)
	old := opened
	if args.fresh {
		old = nil
	}
	// Repetir start sobre el mismo cambio devuelve la misma transacción
	change := readCandidate(root, baseRefOf(args, old.String("base")))
	same := old != nil && change.id != "" && old.Value("candidate") == any(change.id)
	escalated := args.escalation
	if escalated == nil && same {
		escalated = escalationOf(old)
	}
	result := assess(root, change, escalated)
	if skip := startSkipMessage(result); skip != "" {
		print(skip)
		return 0
	}
	tx := old
	if !same {
		tx = newTx(root, args, result, old, opened)
		writeJSON(txPath, tx)
	}
	if args.json {
		print(jsonx.Pretty(tx))
		return 0
	}
	printFrozen(tx, print)
	return 0
}

func cmdStatus(args options, root string, print printer) int {
	_, tx, bound := openTx(root)
	pending := []string{}
	if tx != nil && bound {
		pending = missing(tx)
	}
	next := "approve"
	switch {
	case tx == nil:
		next = "assess"
	case !bound:
		next = "start"
	case len(pending) > 0:
		next = pending[0]
	}
	if args.json {
		var transaction any
		if tx != nil {
			transaction = tx
		}
		print(jsonx.Pretty(jsonx.Obj("transaction", transaction, "bound", bound, "missing", jsonx.List(pending), "next", next)))
		return 0
	}
	if tx == nil {
		print("sin revisión abierta. Siguiente: assess")
		return 0
	}
	state := "el código cambió: correr start de nuevo"
	if bound {
		state = "atada al cambio actual"
	}
	print("revisión " + short(tx.String("candidate")) + " · riesgo " + tx.String("risk") + " · " + state)
	for _, line := range pending {
		print("  - " + line)
	}
	print("siguiente: " + next)
	return 0
}

func cmdRun(args options, root string, print printer) int {
	txPath, frozen := boundTx(root)
	if len(args.rest) == 0 {
		refuse("run -- <comando>")
	}
	// Un solo argumento es la línea de comando entera. Varios: cada uno vuelve a ir entre comillas si
	// el shell lo partiría o lo interpretaría (espacios, |, &, ;, <, >, vacío)
	command := args.rest[0]
	if len(args.rest) > 1 {
		quoted := make([]string, len(args.rest))
		for i, arg := range args.rest {
			quoted[i] = quoteArg(arg)
		}
		command = strings.Join(quoted, " ")
	}
	started := time.Now()
	cmd := shellCommand(command)
	cmd.Dir = args.cwd
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	exit := 0
	if err := cmd.Run(); err != nil {
		exit = 1
		var failed *exec.ExitError
		if errors.As(err, &failed) && failed.ExitCode() >= 0 {
			exit = failed.ExitCode()
		}
	}
	output := decodeUTF8(stdout.Bytes()) + decodeUTF8(stderr.Bytes())
	// Solo el final: la salida completa de un build no entra en el contexto del agente
	lines := strings.Split(jsre.TrimRight(output), "\n")
	print(strings.Join(lines[max(0, len(lines)-40):], "\n"))
	change := frozen.String("candidate")
	if readCandidate(root, frozen.String("base")).id != change {
		refuse("el comando cambió archivos del repo: no se registró. Correr start de nuevo")
	}
	entry := jsonx.Obj("command", redact(command), "exit", exit, "output_sha256", sha(output), "ms", time.Since(started).Milliseconds(), "at", nowISO())
	updateTx(txPath, change, func(tx *jsonx.Object) {
		checks, _ := tx.Array("checks")
		tx.Set("checks", append(checks, entry))
	})
	print("registrado para " + short(change) + ": salida " + strconv.Itoa(exit))
	return exit
}

func cmdRecord(args options, root string, print printer) int {
	txPath, frozen := boundTx(root)
	allowed := append(frozen.Strings("lenses"), refuter)
	if args.lens == nil || !contains(allowed, *args.lens) {
		refuse("--lens: uno de " + strings.Join(allowed, ", "))
	}
	if args.verdict != "ok" && args.verdict != "hallazgos" {
		refuse("--verdict ok | hallazgos")
	}
	if args.verdict == "hallazgos" && args.summary == "" {
		refuse(`--summary "<una línea>" es obligatorio con hallazgos`)
	}
	result := jsonx.Obj("verdict", args.verdict, "summary", args.summary, "at", nowISO())
	pending := missing(updateTx(txPath, frozen.String("candidate"), func(tx *jsonx.Object) {
		results := tx.Object("results")
		if results == nil {
			results = jsonx.NewObject()
			tx.Set("results", results)
		}
		results.Set(*args.lens, result)
	}))
	if len(pending) > 0 {
		print("registrado. Falta:\n" + bullets(pending))
	} else {
		print("registrado. Nada pendiente: approve")
	}
	return 0
}

func cmdApprove(args options, root string, print printer) int {
	txPath, tx := boundTx(root)
	if pending := missing(tx); len(pending) > 0 {
		refuse("no se puede aprobar:\n" + bullets(pending))
	}
	receipt := jsonx.Obj("schema", "mrydex-ai.review-receipt/v1")
	for _, key := range tx.Keys() {
		receipt.Set(key, tx.Value(key))
	}
	receipt.Set("approved_at", nowISO())
	receipt.Set("sha256", sha(jsonx.Compact(receipt)))
	change := tx.String("candidate")
	receiptPath := filepath.Join(repoDir(root), "receipts", change+".json")
	writeJSON(receiptPath, receipt)
	if err := os.Remove(txPath); err != nil && !os.IsNotExist(err) {
		check(err)
	}
	if args.json {
		print(jsonx.Pretty(receipt))
		return 0
	}
	checks, _ := tx.Array("checks")
	print(fmt.Sprintf("recibo %s: riesgo %s, lentes %s, %d verificaciones", short(change), tx.String("risk"), strings.Join(tx.Strings("lenses"), ", "), len(checks)))
	print(receiptPath)
	print("El recibo no autoriza commit, push ni PR: eso lo decide la persona.")
	return 0
}

// run, record y approve exigen una revisión abierta atada al cambio actual (boundTx)
var commands = map[string]func(args options, root string, print printer) int{
	"assess":  cmdAssess,
	"start":   cmdStart,
	"status":  cmdStatus,
	"run":     cmdRun,
	"record":  cmdRecord,
	"approve": cmdApprove,
}

func dispatch(argv []string, print printer) int {
	args := parse(argv)
	if args.command == "mode" {
		return cmdMode(args, print)
	}
	handler, known := commands[args.command]
	if !known {
		refuse("Comandos: assess | start | run -- <comando> | record | approve | status | mode on|off|status")
	}
	if !isEnabled() {
		print("revisión con evidencia desactivada (mode on la activa)")
		return 0
	}
	root := repoRoot(args.cwd)
	if root == "" {
		refuse(args.cwd + " no está en un repo git")
	}
	return handler(args, root, print)
}

func truthy(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case bool:
		return v
	case string:
		return v != ""
	case jsonx.Number:
		parsed, _ := number(v)
		return parsed != 0
	}
	return true
}

// Compactar o retomar vuelve a disparar SessionStart: la base es la del primer arranque
func hookStart(root, sessionsDir, sessionPath string) {
	if _, err := os.Stat(sessionPath); err == nil {
		return
	}
	writeJSON(sessionPath, jsonx.Obj("baseline", orNull(readCandidate(root, "").id), "reminded", []any{}))
	week := float64(time.Now().UnixMilli() - 7*24*3600*1000)
	entries, err := os.ReadDir(sessionsDir)
	check(err)
	for _, entry := range entries {
		full := filepath.Join(sessionsDir, entry.Name())
		info, err := os.Stat(full)
		check(err)
		if mtimeMs(info) < week {
			check(os.Remove(full))
		}
	}
}

func lastReceiptTime(root string) float64 {
	receipts := filepath.Join(repoDir(root), "receipts")
	entries, err := os.ReadDir(receipts)
	if err != nil {
		return 0
	}
	last := 0.0
	for _, entry := range entries {
		info, err := os.Stat(filepath.Join(receipts, entry.Name()))
		check(err)
		last = max(last, mtimeMs(info))
	}
	return last
}

func hookStop(root string, input *jsonx.Object, sessionPath string, stdout io.Writer) {
	session := readObject(sessionPath)
	if session == nil || truthy(input.Value("stop_hook_active")) {
		return
	}
	change := readCandidate(root, "")
	reminded, isList := session.Array("reminded")
	if !isList || change.id == "" || session.Value("baseline") == any(change.id) || contains(jsonx.Strings(reminded), change.id) {
		return
	}
	// Ya se recordó en esta sesión y todavía no hubo recibo: se trabaja de a varios turnos sobre lo mismo,
	// y repetirlo en cada uno obligaría a una revisión por turno
	if at, ok := number(session.Value("reminded_at")); ok && at > lastReceiptTime(root) {
		return
	}
	result := assess(root, change, nil)
	if !result.reviewDue() {
		return
	}
	updated := jsonx.Clone(session).(*jsonx.Object)
	updated.Set("reminded", append(append([]any{}, reminded...), change.id))
	updated.Set("reminded_at", time.Now().UnixMilli())
	writeJSON(sessionPath, updated)
	described := make([]string, len(result.reasons))
	for i, each := range result.reasons {
		described[i] = each.describe()
	}
	fmt.Fprintln(stdout, jsonx.Compact(jsonx.Obj(
		"decision", "block",
		"reason", "Review with evidence: this session produced a high-risk change without a receipt ("+strings.Join(described, "; ")+"). Run `"+commandText()+" start`"+commandNote()+" and follow it (lenses, `run -- <build or tests>`, `approve`) before reporting the work as done. If the user declined the review, say so and stop.",
	)))
}

// Hooks de Claude Code. SessionStart anota el cambio con el que arranca la sesión; Stop recuerda la
// revisión solo si el cambio lo produjo esta sesión y es de alto riesgo: una vez, y de nuevo recién
// cuando hubo un recibo y aparece otro cambio de alto riesgo.
func hook(kind string, stdin io.Reader, stdout io.Writer) {
	data, err := io.ReadAll(stdin)
	if err != nil {
		return
	}
	parsed, _ := jsonx.Parse(decodeUTF8(data))
	input, _ := parsed.(*jsonx.Object)
	cwd := input.String("cwd")
	if cwd == "" {
		return
	}
	root := repoRoot(cwd)
	id := input.Value("session_id")
	if root == "" || !truthy(id) || !isEnabled() {
		return
	}
	name, isText := id.(string)
	if !isText {
		name = numberText(id)
	}
	sessionsDir := filepath.Join(reviewsDir(), "sessions")
	sessionPath := filepath.Join(sessionsDir, sha(name)[:16]+".json")
	if kind == "hook-start" {
		hookStart(root, sessionsDir, sessionPath)
	} else {
		hookStop(root, input, sessionPath, stdout)
	}
}

func run(argv []string, stdin io.Reader, stdout, stderr io.Writer) (code int) {
	isHook := len(argv) > 0 && strings.HasPrefix(argv[0], "hook-")
	defer func() {
		problem := recover()
		if problem == nil {
			return
		}
		// Un hook nunca corta la sesión por un error propio
		if isHook {
			code = 0
			return
		}
		switch reason := problem.(type) {
		case refusal:
			fmt.Fprintln(stderr, "✖ "+string(reason))
		case failure:
			fmt.Fprintln(stderr, "✖ "+reason.err.Error())
		default:
			panic(problem)
		}
		code = 1
	}()
	if len(argv) > 0 && (argv[0] == "hook-start" || argv[0] == "hook-stop") {
		hook(argv[0], stdin, stdout)
		return 0
	}
	return dispatch(argv, func(text string) { fmt.Fprintln(stdout, text) })
}
