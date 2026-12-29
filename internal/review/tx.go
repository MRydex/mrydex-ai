package review

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
)

const (
	// Cap on consecutive corrections with confirmed findings: after that the person decides, not another round
	maxCorrections = 2
	chainMs        = 24 * 3600 * 1000
)

// refusal is a request that cannot be fulfilled: reported with ✖ and exit 1. failure is a system error.
type refusal string
type failure struct{ err error }

func refuse(message string) { panic(refusal(message)) }

func check(err error) {
	if err != nil {
		panic(failure{err})
	}
}

func readJSON(file string) any {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	value, err := jsonx.Parse(decodeUTF8(data))
	if err != nil {
		return nil
	}
	return value
}

func readObject(file string) *jsonx.Object {
	object, _ := readJSON(file).(*jsonx.Object)
	return object
}

// Atomic write: whoever reads never finds the file half written
func writeJSON(file string, data any) {
	check(os.MkdirAll(filepath.Dir(file), 0o777))
	temp := file + "." + strconv.Itoa(os.Getpid()) + ".tmp"
	check(os.WriteFile(temp, []byte(jsonx.Pretty(data)+"\n"), 0o666))
	check(os.Rename(temp, file))
}

// number reads a JSON number, freshly built (int) or read from a file (its text).
func number(value any) (float64, bool) {
	switch v := value.(type) {
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case jsonx.Number:
		parsed, err := strconv.ParseFloat(string(v), 64)
		return parsed, err == nil
	}
	return 0, false
}

func numberText(value any) string {
	switch v := value.(type) {
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case jsonx.Number:
		return string(v)
	}
	return jsonx.Compact(value)
}

// Changes the transaction under a lock: the lenses run in parallel and their `record` calls arrive together,
// sometimes while a long `run` is still going. The file is reread inside so as not to overwrite the other's work.
func updateTx(txPath, change string, apply func(tx *jsonx.Object)) *jsonx.Object {
	lock := txPath + ".lock"
	for attempt := 0; ; attempt++ {
		err := os.Mkdir(lock, 0o777)
		if err == nil {
			break
		}
		exists := errors.Is(err, fs.ErrExist)
		modified := 0.0
		if info, statErr := os.Stat(lock); statErr == nil {
			modified = mtimeMs(info)
		}
		switch {
		case exists && float64(time.Now().UnixMilli())-modified > 10000:
			os.RemoveAll(lock) // left over from a process that died
		case !exists || attempt > 200:
			check(err)
		default:
			time.Sleep(25 * time.Millisecond)
		}
	}
	defer os.RemoveAll(lock)
	tx := readObject(txPath)
	if tx == nil || tx.Value("candidate") != any(change) {
		refuse("the open review changed in the meantime: run status")
	}
	apply(tx)
	writeJSON(txPath, tx)
	return tx
}

// "hallazgos" is the name this verdict had up to 5.0.12: `record` still takes it, and so does a review opened before
func normalVerdict(verdict string) string {
	if verdict == "hallazgos" {
		return "findings"
	}
	return verdict
}

func verdictOf(tx *jsonx.Object, lens string) string {
	return normalVerdict(tx.Object("results").Object(lens).String("verdict"))
}

// Lenses with findings, and whether the refutador confirmed them
func lensFindings(tx *jsonx.Object) []string {
	var out []string
	for _, lens := range tx.Strings("lenses") {
		if verdictOf(tx, lens) == "findings" {
			out = append(out, lens)
		}
	}
	return out
}

func hasConfirmed(tx *jsonx.Object) bool {
	return len(lensFindings(tx)) > 0 && verdictOf(tx, refuter) == "findings"
}

func corrections(tx *jsonx.Object) int {
	value, _ := number(tx.Value("corrections"))
	return int(value)
}

// What the transaction is missing to be approved
func missing(tx *jsonx.Object) []string {
	out := []string{}
	results := tx.Object("results")
	for _, lens := range tx.Strings("lenses") {
		if results.Object(lens) == nil {
			out = append(out, "missing lens "+lens)
		}
	}
	findings := lensFindings(tx)
	limit := strconv.Itoa(maxCorrections)
	switch {
	case len(findings) > 0 && results.Object(refuter) == nil:
		out = append(out, "there are findings ("+strings.Join(findings, ", ")+"): missing verdict from "+refuter)
	case hasConfirmed(tx) && corrections(tx) >= maxCorrections:
		out = append(out, "confirmed findings after "+limit+" corrections: stop correcting, tell the user what is still open")
	case hasConfirmed(tx):
		out = append(out, "confirmed findings: fix the code and run start again")
	}
	// Of each command the last run applies, in the order it first appeared
	var order []string
	last := map[string]*jsonx.Object{}
	checks, _ := tx.Array("checks")
	for _, item := range checks {
		each, _ := item.(*jsonx.Object)
		command := each.String("command")
		if _, seen := last[command]; !seen {
			order = append(order, command)
		}
		last[command] = each
	}
	passed := false
	for _, command := range order {
		exit, isNumber := number(last[command].Value("exit"))
		if isNumber && exit == 0 {
			passed = true
			continue
		}
		out = append(out, "failed (exit "+numberText(last[command].Value("exit"))+"): "+command)
	}
	if !passed {
		out = append(out, "missing a verification that passes: run -- <build or tests>")
	}
	return out
}

func bullets(lines []string) string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = "  - " + line
	}
	return strings.Join(out, "\n")
}

func short(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}
