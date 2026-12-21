package hooks

import (
	"io"
	"path/filepath"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// Hook PreToolUse (Write): la skill no crea archivos de test salvo pedido del usuario (§08). Antes de crear
// `*.spec.ts` / `*.test.ts` en un repo Angular (hay `angular.json` arriba del archivo) pide confirmación al
// usuario en vez de bloquear, así un pedido explícito de tests sigue siendo posible. En otros repos no hace
// nada, tampoco en la carpeta de una API NestJS (`nest-cli.json`) dentro de un workspace Angular.

var specFile = jsre.Compile(`\.(spec|test)\.ts$`, "i")

// inAngularRepo sube desde la carpeta del archivo hasta la raíz del repo (.git) o del disco. En un monorepo con
// una API NestJS dentro de un workspace Angular gana el marcador más cercano: en NestJS los tests son parte
// del trabajo.
func inAngularRepo(file string) bool {
	for dir := filepath.Dir(file); ; {
		if exists(filepath.Join(dir, "angular.json")) {
			return true
		}
		if exists(filepath.Join(dir, "nest-cli.json")) || exists(filepath.Join(dir, ".git")) {
			return false
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
}

func guardSpec(_ []string, stdin io.Reader, stdout io.Writer) int {
	event := readEvent(stdin)
	if event == nil {
		return 0
	}
	file := jsText(toolInput(event).Value("file_path"))
	if !specFile.MatchString(file) {
		return 0
	}
	cwd, ok := eventCwd(event)
	if !ok {
		return 0
	}
	absolute := resolve(cwd, file)
	// Editar un spec que ya existe no es crear uno nuevo (§08: los existentes se mantienen)
	if exists(absolute) || !inAngularRepo(absolute) {
		return 0
	}
	io.WriteString(stdout, jsonx.Compact(jsonx.Obj("hookSpecificOutput", jsonx.Obj(
		"hookEventName", "PreToolUse",
		"permissionDecision", "ask",
		"permissionDecisionReason", "guard-spec: la skill develop-front no crea archivos de test (§08). "+
			"Aprobá solo si pediste tests explícitamente.",
	))))
	return 0
}
