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
	// Tope de correcciones seguidas con hallazgos confirmados: después decide la persona, no otra vuelta
	maxCorrections = 2
	chainMs        = 24 * 3600 * 1000
)

// refusal es un pedido que no se puede cumplir: se informa con ✖ y salida 1. failure es un error del sistema.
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

// Escritura atómica: quien lee nunca encuentra el archivo a medio escribir
func writeJSON(file string, data any) {
	check(os.MkdirAll(filepath.Dir(file), 0o777))
	temp := file + "." + strconv.Itoa(os.Getpid()) + ".tmp"
	check(os.WriteFile(temp, []byte(jsonx.Pretty(data)+"\n"), 0o666))
	check(os.Rename(temp, file))
}

// number lee un número JSON, recién armado (int) o leído de un archivo (su texto).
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

// Cambia la transacción bajo un candado: los lentes corren en paralelo y sus `record` llegan juntos,
// a veces mientras un `run` largo sigue corriendo. Se relee el archivo adentro para no pisar lo del otro.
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
			os.RemoveAll(lock) // quedó de un proceso que murió
		case !exists || attempt > 200:
			check(err)
		default:
			time.Sleep(25 * time.Millisecond)
		}
	}
	defer os.RemoveAll(lock)
	tx := readObject(txPath)
	if tx == nil || tx.Value("candidate") != any(change) {
		refuse("la revisión abierta cambió mientras tanto: correr status")
	}
	apply(tx)
	writeJSON(txPath, tx)
	return tx
}

func verdictOf(tx *jsonx.Object, lens string) string {
	return tx.Object("results").Object(lens).String("verdict")
}

// Lentes con hallazgos, y si el refutador los confirmó
func lensFindings(tx *jsonx.Object) []string {
	var out []string
	for _, lens := range tx.Strings("lenses") {
		if verdictOf(tx, lens) == "hallazgos" {
			out = append(out, lens)
		}
	}
	return out
}

func hasConfirmed(tx *jsonx.Object) bool {
	return len(lensFindings(tx)) > 0 && verdictOf(tx, refuter) == "hallazgos"
}

func corrections(tx *jsonx.Object) int {
	value, _ := number(tx.Value("corrections"))
	return int(value)
}

// Qué le falta a la transacción para aprobarse
func missing(tx *jsonx.Object) []string {
	out := []string{}
	results := tx.Object("results")
	for _, lens := range tx.Strings("lenses") {
		if results.Object(lens) == nil {
			out = append(out, "falta el lente "+lens)
		}
	}
	findings := lensFindings(tx)
	limit := strconv.Itoa(maxCorrections)
	switch {
	case len(findings) > 0 && results.Object(refuter) == nil:
		out = append(out, "hay hallazgos ("+strings.Join(findings, ", ")+"): falta el veredicto de "+refuter)
	case hasConfirmed(tx) && corrections(tx) >= maxCorrections:
		out = append(out, "hallazgos confirmados después de "+limit+" correcciones: no seguir corrigiendo, informar al usuario lo que queda abierto")
	case hasConfirmed(tx):
		out = append(out, "hallazgos confirmados: corregir el código y correr start de nuevo")
	}
	// De cada comando vale la última corrida, en el orden en que apareció por primera vez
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
		out = append(out, "falló (salida "+numberText(last[command].Value("exit"))+"): "+command)
	}
	if !passed {
		out = append(out, "falta una verificación que pase: run -- <build o tests>")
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
