// Package hooks tiene los hooks de Claude Code que instala mrydex-ai, como subcomandos del binario:
// `mrydex-ai hook <nombre>`. Cada uno lee el evento por stdin y contesta por stdout con el contrato de
// Claude Code. Ante un error propio ninguno bloquea: un hook roto no debe frenar el trabajo.
package hooks

import (
	"bytes"
	"context"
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
)

// Command es el comando con el que se invoca un hook; lo que un hook imprime sobre sí mismo sale de acá.
var Command = "mrydex-ai hook"

// Names son los hooks que existen.
var Names = []string{"guard-secrets", "guard-rules", "guard-spec", "format-dotnet", "format-prettier", "session-start"}

// Main corre el hook y devuelve el código de salida del proceso.
func Main(name string, args []string) int {
	return run(name, args, os.Stdin, os.Stdout, os.Stderr)
}

func run(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) (code int) {
	var hook func(args []string, stdin io.Reader, stdout io.Writer) int
	switch name {
	case "guard-secrets":
		hook = guardSecrets
	case "guard-rules":
		hook = guardRules
	case "guard-spec":
		hook = guardSpec
	case "format-dotnet":
		hook = formatDotnet
	case "format-prettier":
		hook = formatPrettier
	case "session-start":
		hook = sessionStart
	default:
		// Sale con 1 y no con 2: para Claude Code un 2 bloquea la herramienta, y un nombre mal escrito en la
		// configuración no puede frenar cada edición
		fmt.Fprintf(stderr, "Hook desconocido: %s. Uso: %s <%s>\n", name, Command, strings.Join(Names, " | "))
		return 1
	}
	// Windows busca un ejecutable primero en la carpeta actual, que puede ser un repo ajeno: así solo se usa el PATH
	os.Setenv("NoDefaultCurrentDirectoryInExePath", "1")
	defer func() {
		if recover() != nil {
			code = 0
		}
	}()
	return hook(args, stdin, stdout)
}

// readEvent devuelve el evento de stdin, o nil si no es un objeto JSON.
func readEvent(stdin io.Reader) *jsonx.Object {
	data, err := io.ReadAll(stdin)
	if err != nil {
		return nil
	}
	event, err := jsonx.ParseObject(string(data))
	if err != nil {
		return nil
	}
	return event
}

// toolInput devuelve `tool_input` del evento; si falta o no es un objeto, uno vacío.
func toolInput(event *jsonx.Object) *jsonx.Object {
	if input := event.Object("tool_input"); input != nil {
		return input
	}
	return jsonx.NewObject()
}

// eventCwd devuelve `cwd` del evento, o la carpeta actual si no viene. Un `cwd` que no es texto no sirve.
func eventCwd(event *jsonx.Object) (string, bool) {
	switch cwd := event.Value("cwd").(type) {
	case nil:
		dir, err := os.Getwd()
		return dir, err == nil
	case string:
		return cwd, true
	default:
		return "", false
	}
}

// jsText convierte un valor JSON en texto como lo hace String() de JavaScript; null queda vacío.
func jsText(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	case jsonx.Number:
		number, err := strconv.ParseFloat(string(v), 64)
		if err != nil {
			return string(v)
		}
		if number == float64(int64(number)) {
			return strconv.FormatInt(int64(number), 10)
		}
		return strconv.FormatFloat(number, 'g', -1, 64)
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = jsText(item)
		}
		return strings.Join(parts, ",")
	default:
		return "[object Object]"
	}
}

// truthy dice si un valor JSON cuenta como verdadero en JavaScript.
func truthy(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case bool:
		return v
	case string:
		return v != ""
	case jsonx.Number:
		number, err := strconv.ParseFloat(string(v), 64)
		return err != nil || number != 0
	default:
		return true
	}
}

// resolve devuelve la ruta absoluta de file, relativa a cwd si no lo es.
func resolve(cwd, file string) string {
	if !filepath.IsAbs(file) {
		rooted := runtime.GOOS == "windows" && file != "" && (file[0] == '/' || file[0] == '\\') && filepath.VolumeName(file) == ""
		if base, err := filepath.Abs(cwd); rooted && err == nil {
			// `\carpeta\archivo` en Windows: la unidad es la de cwd
			file = filepath.VolumeName(base) + file
		} else {
			file = filepath.Join(cwd, file)
		}
	}
	absolute, err := filepath.Abs(file)
	if err != nil {
		return filepath.Clean(file)
	}
	return absolute
}

// relative devuelve target relativo a base; si no se puede (otra unidad), target.
func relative(base, target string) string {
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return target
	}
	return rel
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// capped guarda la salida de un proceso hasta un tope; pasado el tope la salida no sirve.
type capped struct {
	buf  bytes.Buffer
	max  int
	over bool
}

func (c *capped) Write(p []byte) (int, error) {
	if c.over || c.buf.Len()+len(p) > c.max {
		c.over = true
		return len(p), nil
	}
	return c.buf.Write(p)
}

// noStatus es el estado de un proceso que no terminó solo: no arrancó, pasó el tiempo o la salida pasó el tope.
const noStatus = -1

// spawn corre un programa del PATH en dir y devuelve su código de salida y, con capture > 0, su salida
// estándar (hasta capture bytes). El resto de la salida se descarta. timeout 0 es sin límite.
func spawn(dir string, timeout time.Duration, stdin []byte, capture int, name string, args ...string) (int, []byte) {
	program, err := exec.LookPath(name)
	if err != nil {
		return noStatus, nil
	}
	ctx := context.Background()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	cmd := command(ctx, program, args...)
	if cmd == nil {
		return noStatus, nil
	}
	cmd.Dir = dir
	// Un proceso nieto puede dejar abierta la salida: no se lo espera más que esto
	cmd.WaitDelay = time.Second
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	out := &capped{max: capture}
	if capture > 0 {
		cmd.Stdout = out
	}
	_ = cmd.Run()
	// En Windows un proceso cortado por tiempo sale con 1, que no se puede confundir con su propia respuesta
	if ctx.Err() != nil || cmd.ProcessState == nil || out.over {
		return noStatus, nil
	}
	return cmd.ProcessState.ExitCode(), out.buf.Bytes()
}
