// Package review is mrydex-ai's review with evidence. It ties a review to the exact change (hash of the diff) and
// leaves a receipt: what risk it had, which lenses (subagents) looked at it, which commands ran and with what
// result. If the code changes after freezing it, the receipt is not issued: it has to be reviewed again.
//
//	assess    risk of the current change (passive | medium | high). Read-only
//	start     freezes the change and lists the lenses to run (--fresh discards the open review)
//	run -- <command>   runs build or tests and ties the result to the change
//	record --lens <name> --verdict ok|findings [--summary "..."]
//	approve   writes the receipt if nothing is missing
//	status    which step it is at
//	mode on|off|status
//	hook-start | hook-stop   Claude Code SessionStart and Stop hooks
//
// Options: --cwd <repo>, --base-ref <ref> (reviews <ref>..HEAD instead of the working tree),
// --escalate-item <1-6> --escalate-reason "<text>", --json.
//
// A receipt never authorizes commit, push or PR. The package does not depend on the installer: the files it leaves in
// ~/.mrydex-ai/reviews have the same format as those of the JavaScript version.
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

// Command is how this command is invoked in the texts the agent reads (the Stop hook reminder).
// Empty: the path of this executable followed by `review`.
var Command string

// commandNote explains how a command with a quoted path is run in PowerShell.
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
	// No quotes if the path does not need them: the command works the same in bash and PowerShell
	if !strings.HasPrefix(exe, "~") && strings.IndexFunc(exe, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("_./:~-", r))
	}) < 0 {
		return exe + " review"
	}
	// Single quotes: they expand nothing. PowerShell wants `&` in front of a quoted path.
	return "'" + strings.ReplaceAll(exe, "'", `'\''`) + "' review"
}

// Main runs `mrydex-ai review <args>` and returns the exit code.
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
			refuse(flag + " needs a value")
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
		refuse("--escalate-item and --escalate-reason go together")
	}
	if item != "" && (len(item) != 1 || item[0] < '1' || item[0] > '6') {
		refuse("--escalate-item: 1 to 6 (" + itemHelp() + ")")
	}
	if strings.Contains(reason, "\n") || len(reason) > 500 {
		refuse("--escalate-reason: one line of up to 500 bytes")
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

// quoteArg quotes again an argument that the shell would split or interpret.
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

// Open transaction of the repo, and whether it is still tied to the current change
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
		refuse("no open review: run start")
	}
	if !bound {
		refuse("the code changed after freezing: run start again")
	}
	return txPath, tx
}

func cmdMode(args options, print printer) int {
	if args.arg == "on" || args.arg == "off" {
		writeJSON(filepath.Join(reviewsDir(), "mode.json"), jsonx.Obj("enabled", args.arg == "on"))
	} else if args.arg != "" && args.arg != "status" {
		refuse("mode on | off | status")
	}
	state := "off"
	if isEnabled() {
		state = "on"
	}
	print("review with evidence: " + state)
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
	print(fmt.Sprintf("risk: %s (%d files, %d lines)", result.risk, result.paths, result.lines))
	for _, each := range result.reasons {
		print("  - " + each.describe())
	}
	if result.reviewDue() {
		print("review: yes (" + result.due + "); continue with start")
	} else {
		print("review: no (" + result.due + ")")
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

// Why start opens nothing ("" if there is something to review)
func startSkipMessage(result assessment) string {
	switch {
	case result.candidate.id == "":
		return "no changes: nothing to review"
	case result.consumed:
		return "this change already has a receipt (" + short(result.candidate.id) + ")"
	case result.risk == "passive":
		return "documentation only: no review needed"
	}
	return ""
}

// The change is another one: every lens looks at it again. A verdict on the previous diff says
// nothing about the code the correction added. `correction_of` leaves the trail in the receipt. `corrections`
// counts the rounds that followed confirmed findings: a repeated start before the lenses does not add.
// It comes from the review that was open (`opened`), also with --fresh: discarding it does not reset the cap.
// One that was left open for more than a day does not count: it was other work.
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
		correction = " · correction of " + short(of)
	}
	if count := corrections(tx); count != 0 {
		correction += fmt.Sprintf(" · corrections %d of %d", min(count, maxCorrections), maxCorrections)
	}
	print("frozen change " + short(tx.String("candidate")) + " · risk " + tx.String("risk") + correction)
	reasons, _ := tx.Array("reasons")
	for _, each := range reasons {
		print("  - " + describeStored(each))
	}
	print("lenses (one subagent each, in parallel, with the diff and the request): " + strings.Join(tx.Strings("lenses"), ", "))
	print("then: record per lens, run -- <build or tests>, approve")
}

func cmdStart(args options, root string, print printer) int {
	txPath, opened, _ := openTx(root)
	// --fresh discards the open review (a misspelled command that was recorded as a failure)
	old := opened
	if args.fresh {
		old = nil
	}
	// Repeating start on the same change returns the same transaction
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
		print("no open review. Next: assess")
		return 0
	}
	state := "the code changed: run start again"
	if bound {
		state = "bound to the current change"
	}
	print("review " + short(tx.String("candidate")) + " · risk " + tx.String("risk") + " · " + state)
	for _, line := range pending {
		print("  - " + line)
	}
	print("next: " + next)
	return 0
}

func cmdRun(args options, root string, print printer) int {
	txPath, frozen := boundTx(root)
	if len(args.rest) == 0 {
		refuse("run -- <command>")
	}
	// A single argument is the whole command line. Several: each one is quoted again if
	// the shell would split or interpret it (spaces, |, &, ;, <, >, empty)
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
	// Only the tail: the full output of a build does not go into the agent's context
	lines := strings.Split(jsre.TrimRight(output), "\n")
	print(strings.Join(lines[max(0, len(lines)-40):], "\n"))
	change := frozen.String("candidate")
	if readCandidate(root, frozen.String("base")).id != change {
		refuse("the command changed files in the repo: not recorded. Run start again")
	}
	entry := jsonx.Obj("command", redact(command), "exit", exit, "output_sha256", sha(output), "ms", time.Since(started).Milliseconds(), "at", nowISO())
	updateTx(txPath, change, func(tx *jsonx.Object) {
		checks, _ := tx.Array("checks")
		tx.Set("checks", append(checks, entry))
	})
	print("recorded for " + short(change) + ": exit " + strconv.Itoa(exit))
	return exit
}

func cmdRecord(args options, root string, print printer) int {
	txPath, frozen := boundTx(root)
	allowed := append(frozen.Strings("lenses"), refuter)
	if args.lens == nil || !contains(allowed, *args.lens) {
		refuse("--lens: one of " + strings.Join(allowed, ", "))
	}
	args.verdict = normalVerdict(args.verdict)
	if args.verdict != "ok" && args.verdict != "findings" {
		refuse("--verdict ok | findings")
	}
	if args.verdict == "findings" && args.summary == "" {
		refuse(`--summary "<one line>" is required with findings`)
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
		print("recorded. Missing:\n" + bullets(pending))
	} else {
		print("recorded. Nothing pending: approve")
	}
	return 0
}

func cmdApprove(args options, root string, print printer) int {
	txPath, tx := boundTx(root)
	if pending := missing(tx); len(pending) > 0 {
		refuse("cannot approve:\n" + bullets(pending))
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
	print(fmt.Sprintf("receipt %s: risk %s, lenses %s, %d verifications", short(change), tx.String("risk"), strings.Join(tx.Strings("lenses"), ", "), len(checks)))
	print(receiptPath)
	print("The receipt does not authorize commit, push or PR: that is for the person to decide.")
	return 0
}

// run, record and approve require an open review tied to the current change (boundTx)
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
		refuse("Commands: assess | start | run -- <command> | record | approve | status | mode on|off|status")
	}
	if !isEnabled() {
		print("review with evidence is off (mode on turns it on)")
		return 0
	}
	root := repoRoot(args.cwd)
	if root == "" {
		refuse(args.cwd + " is not in a git repo")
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

// Compacting or resuming fires SessionStart again: the base is that of the first start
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
	// Already reminded in this session and there is no receipt yet: work goes on over several turns on the same thing,
	// and repeating it in each one would force a review per turn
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

// Claude Code hooks. SessionStart records the change the session starts with; Stop reminds about the
// review only if this session produced the change and it is high risk: once, and again only
// when there was a receipt and another high-risk change appears.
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
		// A hook never cuts the session over an error of its own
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
