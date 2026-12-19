// Package installer es el instalador: copia las skills, escribe los subagentes y el bloque global de cada
// agente, configura Claude Code y trae las herramientas de terceros. cli.go lee las opciones y decide el
// comando; el estado de lo instalado vive en ~/.mrydex-ai/state.json (state.go).
package installer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	mrydexai "github.com/MRydex/mrydex-ai"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

const (
	reset   = "\x1b[0m"
	bold    = "\x1b[1m"
	dim     = "\x1b[2m"
	cyan    = "\x1b[36m"
	green   = "\x1b[32m"
	yellow  = "\x1b[33m"
	magenta = "\x1b[35m"
	red     = "\x1b[31m"
)

// Opciones de la corrida. Las llena cli.go antes de llamar a cualquier otra función.
var opts struct {
	dryRun bool
	// Saltea lo que baja y corre código de terceros: caveman, skills externas, plugins y el CLI de Claude Code
	noExternal bool
	// Modo de permisos de Claude Code que pidió la persona; modeSet = false: lo recordado
	mode    string // "auto" | "bypassPermissions" | "" (ninguno, con modeSet)
	modeSet bool
	// Advisor de Claude Code: "" = no tocar
	advisor string
}

var (
	pkgName    = mrydexai.Name
	pkgVersion = mrydexai.Version
	// Cómo se corre el instalador sin tenerlo instalado
	installCmd = "npx -y --allow-git=root github:MRydex/" + pkgName

	stdout io.Writer = os.Stdout
	stderr io.Writer = os.Stderr
)

func say(format string, args ...any)     { fmt.Fprintf(stdout, format+"\n", args...) }
func sayErr(format string, args ...any)  { fmt.Fprintf(stderr, format+"\n", args...) }
func logOk(format string, args ...any)   { say("  "+green+"✔"+reset+" "+format, args...) }
func logWarn(format string, args ...any) { say("  "+yellow+"⚠"+reset+" "+format, args...) }
func logDim(format string, args ...any)  { say(dim+format+reset, args...) }
func title(name, rest string)            { say("\n%s%s%s:%s %s", bold, cyan, name, reset, rest) }

// Avance de la corrida: un paso por fase, contado al terminarla, así el último llega siempre a 100%.
// Son líneas planas (sin redibujar ni mover el cursor): sirven igual en pipes, CI y tests.
var progress struct{ total, done int }

const barWidth = 20

func startProgress(total int) {
	progress.total = total
	progress.done = 0
}

func stepDone(label string) {
	progress.done = min(progress.done+1, progress.total)
	ratio := float64(progress.done) / float64(progress.total)
	filled := int(math.Round(ratio * barWidth))
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
	say("\n%s%s%s %s%3d%%%s %s[%d/%d] %s%s", green, bar, reset, bold, int(math.Round(ratio*100)), reset, dim, progress.done, progress.total, label, reset)
}

// Cartel de la consola: MRYDEX-AI
const bannerText = `███╗   ███╗██████╗ ██╗   ██╗██████╗ ███████╗██╗  ██╗       █████╗ ██╗
████╗ ████║██╔══██╗╚██╗ ██╔╝██╔══██╗██╔════╝╚██╗██╔╝      ██╔══██╗██║
██╔████╔██║██████╔╝ ╚████╔╝ ██║  ██║█████╗   ╚███╔╝ █████╗███████║██║
██║╚██╔╝██║██╔══██╗  ╚██╔╝  ██║  ██║██╔══╝   ██╔██╗ ╚════╝██╔══██║██║
██║ ╚═╝ ██║██║  ██║   ██║   ██████╔╝███████╗██╔╝ ██╗      ██║  ██║██║
╚═╝     ╚═╝╚═╝  ╚═╝   ╚═╝   ╚═════╝ ╚══════╝╚═╝  ╚═╝      ╚═╝  ╚═╝╚═╝`

func banner() { say("\n%s%s%s%s", bold, cyan, bannerText, reset) }

var lineBreak = regexp.MustCompile(`\r?\n`)

// splitLines corta en `\n` o `\r\n`.
func splitLines(text string) []string { return lineBreak.Split(text, -1) }

// lastLine es la última línea de una salida, sin los espacios de las puntas.
func lastLine(output string) string {
	lines := splitLines(jsre.TrimSpace(output))
	return lines[len(lines)-1]
}

// Últimas líneas de un error de instalación, en una sola línea
func errorTail(output string) string {
	lines := splitLines(jsre.TrimSpace(output))
	return strings.Join(lines[max(0, len(lines)-3):], " | ")
}

// --- Fallas ---

// exitError corta el comando con ese código. El mensaje ya se mostró.
type exitError struct{ code int }

// fail muestra el mensaje y corta el comando.
func fail(format string, args ...any) {
	sayErr(red+"✖ "+format+reset, args...)
	panic(exitError{1})
}

// runError es un error de archivos o de un paso que no se puede saltear: corta la corrida, que devuelve los
// archivos de la persona a como estaban (ver apply en cli.go).
type runError struct{ err error }

// check corta la corrida si err no es nil.
func check(err error) {
	if err != nil {
		panic(runError{err})
	}
}

// must devuelve value, o corta la corrida si err no es nil.
func must[T any](value T, err error) T {
	check(err)
	return value
}

// errCode es el motivo corto de un error de archivos (`EBUSY`, `EPERM`...), como lo mostraba Node; si no es
// uno de los conocidos, el mensaje entero.
func errCode(err error) string {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return "ENOENT"
	case errors.Is(err, os.ErrPermission):
		return "EPERM"
	case errors.Is(err, os.ErrExist):
		return "EEXIST"
	case isBusy(err):
		return "EBUSY"
	}
	return err.Error()
}

// --- Archivos ---

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// isSymlink dice si la ruta es un enlace. Cuenta también un junction de Windows, que Lstat no marca como symlink.
func isSymlink(path string) bool {
	_, err := os.Readlink(path)
	return err == nil
}

// dirNames son los nombres de una carpeta, o nil si no se puede leer.
func dirNames(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

// absPath es la ruta absoluta y sin `..`, como path.resolve.
func absPath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	return abs
}

// slashed es la ruta con `/`, para escribirla en un comando o en un archivo de configuración.
func slashed(path string) string { return strings.ReplaceAll(path, `\`, "/") }

var home string

// homeDir es la carpeta personal: HOME o USERPROFILE, como en Node.
func homeDir() string {
	if home == "" {
		dir, err := os.UserHomeDir()
		if err != nil || dir == "" {
			sayErr("%s✖ No se pudo saber cuál es tu carpeta personal (HOME o USERPROFILE sin definir).%s", red, reset)
			panic(exitError{1})
		}
		home = dir
	}
	return home
}

func pathList() []string { return filepath.SplitList(os.Getenv("PATH")) }

// prependPath suma carpetas al principio del PATH de este proceso, sin repetir las que ya están.
func prependPath(dirs ...string) {
	current := pathList()
	var missing []string
	for _, dir := range dirs {
		if !contains(current, dir) {
			missing = append(missing, dir)
		}
	}
	if len(missing) > 0 {
		os.Setenv("PATH", strings.Join(append(missing, current...), string(os.PathListSeparator)))
	}
}

// --- Listas ---

func contains(list []string, item string) bool {
	for _, each := range list {
		if each == item {
			return true
		}
	}
	return false
}

// unique quita los repetidos y conserva el orden.
func unique(list []string) []string {
	seen := make(map[string]bool, len(list))
	out := make([]string, 0, len(list))
	for _, item := range list {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	return out
}

func filter(list []string, keep func(string) bool) []string {
	out := make([]string, 0, len(list))
	for _, item := range list {
		if keep(item) {
			out = append(out, item)
		}
	}
	return out
}

// formatNumber escribe un número como lo hace JavaScript: 2.5, 40, 7.000000000000001.
func formatNumber(value float64) string { return strconv.FormatFloat(value, 'f', -1, 64) }

// --- Comandos ---

// Una red colgada (npx, pip, winget, claude) no deja el instalador esperando para siempre
const commandTimeout = 10 * time.Minute

type result struct {
	ok     bool
	output string // salida y errores del comando, en ese orden
	stdout string // solo la salida
	// Por qué el comando no arrancó (no está en el PATH) o se cortó por tiempo; "" si corrió
	err string
}

type command struct {
	name    string
	args    []string
	dir     string
	env     []string      // nil: el de este proceso
	timeout time.Duration // 0: commandTimeout; negativo: sin límite
	live    bool          // muestra la salida en vivo en vez de devolverla
}

// run corre un ejecutable sin shell. En Windows solo .exe y .com, buscados en el PATH y nunca en la carpeta
// actual, que puede ser un repo ajeno: un .cmd se corre con runShell o con node (runNpm).
func (c command) run() result {
	path, err := lookExe(c.name)
	if err != nil {
		return result{err: err.Error()}
	}
	timeout := c.timeout
	if timeout == 0 {
		timeout = commandTimeout
	}
	ctx := context.Background()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	cmd := exec.CommandContext(ctx, path, c.args...)
	return finish(ctx, cmd, c)
}

func finish(ctx context.Context, cmd *exec.Cmd, c command) result {
	cmd.Dir = c.dir
	cmd.Env = c.env
	// Un nieto que hereda la salida no deja colgado el Wait después del corte por tiempo
	cmd.WaitDelay = 5 * time.Second
	var out, errOut bytes.Buffer
	if c.live {
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	} else {
		cmd.Stdout, cmd.Stderr = &out, &errOut
	}
	err := cmd.Run()
	res := result{ok: err == nil, output: out.String() + errOut.String(), stdout: out.String()}
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		res.ok = false
		res.err = "se cortó por tiempo de espera"
	case err != nil && !errors.As(err, &exit):
		res.err = err.Error()
	}
	return res
}

func runCommand(name string, args ...string) result { return command{name: name, args: args}.run() }

func runIn(dir, name string, args ...string) result {
	return command{name: name, args: args, dir: dir}.run()
}

// lookExe busca un ejecutable. Un nombre con carpeta se usa tal cual.
func lookExe(name string) (string, error) {
	if runtime.GOOS != "windows" || strings.ContainsAny(name, `/\`) {
		return exec.LookPath(name)
	}
	names := []string{name + ".exe", name + ".com"}
	if ext := strings.ToLower(filepath.Ext(name)); ext == ".exe" || ext == ".com" {
		names = []string{name}
	}
	for _, dir := range pathList() {
		dir = strings.ReplaceAll(dir, `"`, "")
		if !filepath.IsAbs(dir) {
			continue
		}
		for _, candidate := range names {
			full := filepath.Join(dir, candidate)
			if info, err := os.Stat(full); err == nil && !info.IsDir() {
				return full, nil
			}
		}
	}
	return "", fmt.Errorf("%s no está en el PATH", name)
}

// runShell corre una línea con el shell del sistema: hace falta para los comandos que npm instala como .cmd
// en Windows (claude, codex). Solo recibe líneas fijas; lo que varía (una ruta) va con shellQuote.
func runShell(line, dir string) result {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	return finish(ctx, shellCommand(ctx, line), command{dir: dir})
}

// --- Node y npm ---

// Mínimo que pide `skills@1.10.1`
const nodeMinMajor, nodeMinMinor = 22, 20

var node struct {
	checked bool
	path    string // "" si no hay Node, o es más viejo que el mínimo
	found   string // versión que hay, para el aviso
}

// nodePath es la ruta de un Node que sirve para npm y npx, o "".
func nodePath() string {
	if node.checked {
		return node.path
	}
	node.checked = true
	path, err := lookExe("node")
	if err != nil {
		return ""
	}
	version := command{name: path, args: []string{"--version"}, timeout: 30 * time.Second}.run()
	node.found = strings.TrimPrefix(strings.TrimSpace(version.output), "v")
	parts := strings.Split(node.found, ".")
	if !version.ok || len(parts) < 2 {
		return ""
	}
	major, _ := strconv.Atoi(parts[0])
	minor, _ := strconv.Atoi(parts[1])
	if major > nodeMinMajor || (major == nodeMinMajor && minor >= nodeMinMinor) {
		node.path = path
	}
	return node.path
}

// nodeMissing dice por qué no se puede usar npm ni npx.
func nodeMissing() string {
	nodePath()
	if node.found != "" {
		return fmt.Sprintf("hace falta Node %d.%d o superior (tenés %s)", nodeMinMajor, nodeMinMinor, node.found)
	}
	return fmt.Sprintf("hace falta Node %d.%d o superior en el PATH (nodejs.org)", nodeMinMajor, nodeMinMinor)
}

// runNpm corre npm o npx. Son .cmd en Windows y no se pueden lanzar sin shell: se corre su script con node.
func runNpm(tool string, c command) result {
	nodeExe := nodePath()
	if nodeExe == "" {
		return result{err: nodeMissing()}
	}
	script := tool + "-cli.js"
	for _, candidate := range []string{
		filepath.Join(filepath.Dir(nodeExe), "node_modules", "npm", "bin", script),
		filepath.Join(filepath.Dir(nodeExe), "..", "lib", "node_modules", "npm", "bin", script),
	} {
		if exists(candidate) {
			c.name, c.args = nodeExe, append([]string{candidate}, c.args...)
			return c.run()
		}
	}
	c.name = tool
	return c.run()
}

func runNpx(dir string, args ...string) result {
	return runNpm("npx", command{args: args, dir: dir})
}

// jsTrim quita los espacios de las puntas como String.prototype.trim de JavaScript.
func jsTrim(text string) string { return jsre.TrimSpace(text) }
