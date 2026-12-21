package hooks

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// Hook SessionStart, uno solo para todas las skills. Carga `tasks/lessons.md` del proyecto (§13.8 de
// develop-back, §11.8 de develop-front) como contexto, así las lecciones se aplican sin depender de que el
// agente lo lea, y poda los snapshots diarios de graphify (§14.5).

// lessonsMaxChars es el tope de lessons.md, en unidades UTF-16 (el largo de un string de JavaScript).
const lessonsMaxChars = 12000

// graphify copia graph.json entero a graphify-out/AAAA-MM-DD cada día y nunca lo borra (medido: 442 MB en
// 27 carpetas en un repo de 12.600 nodos). Solo se borran carpetas con esos archivos y nada más.
const snapshotsKeep = 2

var snapshotFiles = []string{"graph.json", "GRAPH_REPORT.md", "manifest.json", "cost.json", ".graphify_labels.json",
	".graphify_analysis.json", ".graphify_semantic_marker"}

var snapshotName = jsre.Compile(`^\d{4}-\d{2}-\d{2}$`, "")

// sessionCwd: Claude Code manda el evento por stdin (incluye `cwd`); sin stdin, el directorio actual.
func sessionCwd(stdin io.Reader) (string, bool) {
	current := func() (string, bool) {
		dir, err := os.Getwd()
		return dir, err == nil
	}
	if file, ok := stdin.(*os.File); ok {
		if info, err := file.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
			return current()
		}
	}
	data, err := io.ReadAll(stdin)
	if err != nil {
		return current()
	}
	event, err := jsonx.ParseObject(string(data))
	if err != nil || !truthy(event.Value("cwd")) {
		return current()
	}
	cwd, ok := event.Value("cwd").(string)
	return cwd, ok
}

// isTrackedByGit: un tasks/lessons.md versionado vino con el repo (el instalador lo pone en .gitignore): puede
// traer instrucciones de un tercero, así que no se carga solo.
func isTrackedByGit(cwd, file string) bool {
	status, _ := spawn(cwd, 0, nil, 0, "git", "ls-files", "--error-unmatch", file)
	return status == 0
}

// isLink: un enlace puede apuntar a un archivo que git no ve como versionado en esa ruta. Readlink responde
// para un enlace simbólico y, en Windows, también para una unión de carpetas (junction).
func isLink(file string) bool {
	_, err := os.Readlink(file)
	return err == nil
}

// cutUnits corta el texto en max unidades UTF-16 sin partir un carácter, y dice si cortó.
func cutUnits(content string, max int) (string, bool) {
	units := 0
	for i, r := range content {
		width := 1
		if r > 0xffff {
			width = 2
		}
		if units+width > max {
			return content[:i], true
		}
		units += width
	}
	return content, false
}

func lessonsContext(cwd string) string {
	if isLink(filepath.Join(cwd, "tasks")) || isLink(filepath.Join(cwd, "tasks", "lessons.md")) || isTrackedByGit(cwd, "tasks/lessons.md") {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(cwd, "tasks", "lessons.md"))
	if err != nil {
		return ""
	}
	lessons := jsre.TrimSpace(strings.ToValidUTF8(string(data), "\ufffd"))
	if lessons == "" {
		return ""
	}
	if head, cut := cutUnits(lessons, lessonsMaxChars); cut {
		lessons = head + "\n\n[recortado: leer el resto en tasks/lessons.md]"
	}
	return "Lecciones de este proyecto (tasks/lessons.md). Aplicarlas en esta sesión; " +
		"si una no sirvió, reformularla ahí mismo:\n\n" + lessons
}

// pruneGraphifySnapshots devuelve cuántos snapshots borró. Quedan los snapshotsKeep más nuevos (el nombre es
// la fecha).
func pruneGraphifySnapshots(cwd string) int {
	out := filepath.Join(cwd, "graphify-out")
	entries, err := os.ReadDir(out)
	if err != nil {
		return 0
	}
	var dated []string
	for _, entry := range entries {
		if snapshotName.MatchString(entry.Name()) {
			dated = append(dated, entry.Name())
		}
	}
	slices.Sort(dated)
	removed := 0
	for i := 0; i < len(dated)-snapshotsKeep; i++ {
		dir := filepath.Join(out, dated[i])
		files, err := os.ReadDir(dir)
		if err != nil || slices.ContainsFunc(files, func(file os.DirEntry) bool { return !slices.Contains(snapshotFiles, file.Name()) }) {
			continue
		}
		// Si otro proceso lo tiene abierto, se reintenta en la próxima sesión
		if os.RemoveAll(dir) == nil {
			removed++
		}
	}
	return removed
}

func sessionStart(_ []string, stdin io.Reader, stdout io.Writer) int {
	cwd, ok := sessionCwd(stdin)
	if !ok {
		return 0
	}
	output := jsonx.NewObject()
	if context := lessonsContext(cwd); context != "" {
		output.Set("hookSpecificOutput", jsonx.Obj("hookEventName", "SessionStart", "additionalContext", context))
	}
	if pruned := pruneGraphifySnapshots(cwd); pruned > 0 {
		output.Set("systemMessage", fmt.Sprintf("graphify: %d snapshots diarios viejos borrados de graphify-out/ (quedan %d)", pruned, snapshotsKeep))
	}
	if output.Len() > 0 {
		io.WriteString(stdout, jsonx.Compact(output))
	}
	return 0
}
