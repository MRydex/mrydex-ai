package hooks

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// Hooks PostToolUse (Edit | Write | MultiEdit) de formato. Los dos formatean solo el archivo editado, solo si
// el repo ya define su estilo, y no ensucian el diff: si el archivo está versionado y en HEAD no estaba
// formateado, no lo tocan (formatearlo cambiaría líneas que nadie editó, §13.5). Si algo falla, no hacen nada.

const (
	gitShowTimeout   = 5 * time.Second
	gitShowMaxOutput = 20 << 20
	dotnetTimeout    = 27 * time.Second
	prettierTimeout  = 12 * time.Second
)

// editedFile devuelve la ruta absoluta del archivo del evento si su nombre cumple con names.
func editedFile(stdin io.Reader, names func(string) bool) (string, bool) {
	event := readEvent(stdin)
	if event == nil {
		return "", false
	}
	file := jsText(toolInput(event).Value("file_path"))
	if !names(file) {
		return "", false
	}
	cwd, ok := eventCwd(event)
	if !ok {
		return "", false
	}
	return resolve(cwd, file), true
}

// headVersion devuelve el archivo como está en HEAD, y si está versionado.
func headVersion(file string) ([]byte, bool) {
	status, out := spawn(filepath.Dir(file), gitShowTimeout, nil, gitShowMaxOutput, "git", "show", "HEAD:./"+filepath.Base(file))
	return out, status == 0
}

// ---------- format-dotnet ----------
// Corre `dotnet format whitespace --folder` y solo si hay un `.editorconfig` (en la carpeta del archivo o
// arriba, hasta la raíz del repo). `--folder` no carga la solución: es rápido y no necesita restore.

var csFile = jsre.Compile(`\.cs$`, "i")

// editorconfigRoot devuelve la carpeta con `.editorconfig` más cercana, sin pasar la raíz del repo (.git).
func editorconfigRoot(file string) string {
	for dir := filepath.Dir(file); ; {
		if exists(filepath.Join(dir, ".editorconfig")) {
			return dir
		}
		if exists(filepath.Join(dir, ".git")) {
			return ""
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func dotnetFormat(root, file string, extra ...string) int {
	args := append([]string{"format", "whitespace", root, "--folder", "--include", file}, extra...)
	status, _ := spawn(root, dotnetTimeout, nil, 0, "dotnet", args...)
	return status
}

// dotnetWasFormatted es false solo si el archivo está en HEAD y esa versión no estaba formateada (o si no se
// pudo comprobar). La versión de HEAD se chequea en una copia temporal en una subcarpeta oculta, así le aplica
// el mismo `.editorconfig` y un `dotnet build` en paralelo no la compila (MSBuild ignora las carpetas que
// empiezan con punto; una copia suelta junto al archivo daba CS0101, clase duplicada).
func dotnetWasFormatted(root, file string) bool {
	head, tracked := headVersion(file)
	if !tracked {
		return true
	}
	tempDir := filepath.Join(filepath.Dir(file), ".format-head-"+strconv.Itoa(os.Getpid()))
	temp := filepath.Join(tempDir, filepath.Base(file))
	defer os.RemoveAll(tempDir)
	if err := os.Mkdir(tempDir, 0o777); err != nil {
		return false
	}
	current, err := os.ReadFile(file)
	if err != nil {
		return false
	}
	// git guarda LF; con autocrlf la copia de trabajo es CRLF y `end_of_line` la validaría en falso
	if bytes.Contains(current, []byte("\r\n")) {
		head = bytes.ReplaceAll(bytes.ReplaceAll(head, []byte("\r\n"), []byte("\n")), []byte("\n"), []byte("\r\n"))
	}
	if err := os.WriteFile(temp, head, 0o666); err != nil {
		return false
	}
	return dotnetFormat(root, relative(root, temp), "--verify-no-changes") == 0
}

func formatDotnet(_ []string, stdin io.Reader, _ io.Writer) int {
	absolute, ok := editedFile(stdin, csFile.MatchString)
	if !ok {
		return 0
	}
	root := editorconfigRoot(absolute)
	if root == "" || !dotnetWasFormatted(root, absolute) {
		return 0
	}
	dotnetFormat(root, relative(root, absolute))
	return 0
}

// ---------- format-prettier ----------
// Formatea con Prettier solo si el proyecto ya lo usa: config de Prettier entre el archivo y la raíz del repo, y
// `prettier` instalado en un node_modules de ese camino (sirve también para librerías en `projects/<lib>/`).
// Nunca descarga nada (sin npx). Prettier corre con el `node` del PATH: sin Node, el hook no hace nada.

var prettierFile = jsre.Compile(`\.(ts|mts|cts|js|mjs|cjs|html|scss|css|json)$`, "i")

var prettierConfigs = []string{".prettierrc", ".prettierrc.json", ".prettierrc.yaml", ".prettierrc.yml", ".prettierrc.json5",
	".prettierrc.js", ".prettierrc.cjs", ".prettierrc.mjs", ".prettierrc.toml",
	"prettier.config.js", "prettier.config.cjs", "prettier.config.mjs", "prettier.config.ts"}

func hasPrettierConfig(dir string) bool {
	for _, name := range prettierConfigs {
		if exists(filepath.Join(dir, name)) {
			return true
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return false
	}
	pkg, err := jsonx.ParseObject(string(data))
	return err == nil && pkg.Has("prettier")
}

// prettierBin devuelve el ejecutable de Prettier 3 (bin/prettier.cjs) o 2 (bin-prettier.js) instalado en dir, o "".
func prettierBin(dir string) string {
	for _, rel := range []string{filepath.Join("bin", "prettier.cjs"), "bin-prettier.js"} {
		if candidate := filepath.Join(dir, "node_modules", "prettier", rel); exists(candidate) {
			return candidate
		}
	}
	return ""
}

// findPrettier sube desde la carpeta del archivo hasta la raíz del repo (.git) o del disco. Devuelve el
// ejecutable y la carpeta donde está instalado, o "" si no hay, o si no hay config en el camino.
func findPrettier(file string) (bin, root string) {
	config := false
	for dir := filepath.Dir(file); ; {
		config = config || hasPrettierConfig(dir)
		if bin := prettierBin(dir); bin != "" {
			if !config {
				return "", ""
			}
			return bin, dir
		}
		if exists(filepath.Join(dir, ".git")) {
			return "", ""
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ""
		}
		dir = parent
	}
}

// isInstalledByUser: solo se ejecuta el prettier que dejó `npm install`: dentro de un repo git y sin versionar
// (`ls-files --error-unmatch` sale con 1). Uno versionado vino con el clon y es código de un tercero; sin repo
// git, o si git falla, no se puede saber y tampoco se ejecuta.
func isInstalledByUser(file string) bool {
	status, _ := spawn(filepath.Dir(file), gitShowTimeout, nil, 0, "git", "ls-files", "--error-unmatch", filepath.Base(file))
	return status == 1
}

// prettierWasFormatted es false solo si el archivo está en HEAD y esa versión no estaba formateada.
func prettierWasFormatted(node, bin, root, file string) bool {
	head, tracked := headVersion(file)
	if !tracked {
		return true
	}
	if head == nil {
		head = []byte{}
	}
	status, _ := spawn(root, prettierTimeout, head, 0, node, bin, "--check", "--stdin-filepath", file)
	return status == 0
}

func formatPrettier(_ []string, stdin io.Reader, _ io.Writer) int {
	absolute, ok := editedFile(stdin, prettierFile.MatchString)
	if !ok {
		return 0
	}
	bin, root := findPrettier(absolute)
	if bin == "" {
		return 0
	}
	node, err := exec.LookPath("node")
	if err != nil || !isInstalledByUser(bin) || !prettierWasFormatted(node, bin, root, absolute) {
		return 0
	}
	spawn(root, prettierTimeout, nil, 0, node, bin, "--write", absolute)
	return 0
}
