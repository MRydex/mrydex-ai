package installer

// Hasta la 4.0.37 el instalador registraba un hook de inicio de sesión (`update-notice.js --agent <nombre>`) en
// Codex, Gemini CLI, Cursor, Copilot CLI y Antigravity para avisar de una versión nueva. Ya no hay aviso: esto
// solo quita esa entrada de quien la tiene (las rutas están en noticeHooks de agents.go), sin tocar los
// hooks de la persona.

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
)

const (
	noticeScript = "update-notice.js"
	noticeEntry  = "mrydex-ai-update-notice"
)

// En el JSON de la entrada: `…update-notice.js\" --agent x` (comando) o `…update-notice.js","--agent"` (Copilot CLI)
var noticeCommand = regexp.MustCompile(`update-notice\.js(\\" |",")--agent`)

func isNoticeEntry(item any) bool { return noticeCommand.MatchString(jsonx.Compact(item)) }

var noticeEvents = map[string]string{"codex": "SessionStart", "gemini": "SessionStart", "cursor": "sessionStart", "copilot": "sessionStart"}

// Quita de la configuración de un agente la entrada propia. El error dice qué parte de los hooks que ya hay no
// tiene la forma que usa el agente: ahí el archivo no se toca.
func withoutNotice(key string, config *jsonx.Object) error {
	if key == "antigravity" {
		config.Delete(noticeEntry)
		return nil
	}
	event := noticeEvents[key]
	if !config.Has("hooks") {
		return nil
	}
	hooks := config.Object("hooks")
	if hooks == nil {
		return errors.New("hooks")
	}
	if !hooks.Has(event) {
		return nil
	}
	list, ok := hooks.Array(event)
	if !ok {
		return errors.New("hooks." + event)
	}
	kept := []any{}
	for _, item := range list {
		if !isNoticeEntry(item) {
			kept = append(kept, item)
		}
	}
	if len(kept) > 0 {
		hooks.Set(event, kept)
	} else {
		hooks.Delete(event)
	}
	dropIfEmpty(config, "hooks")
	return nil
}

// Un archivo que es solo de hooks y quedó sin ninguno (vacío o con solo `version`) se borra
func onlyVersion(config *jsonx.Object) bool {
	for _, name := range config.Keys() {
		if name != "version" {
			return false
		}
	}
	return true
}

// Devuelve true si el archivo cambió. Si la entrada está y no se pudo quitar, suma el archivo a `stuck`.
func removeNoticeFrom(target noticeTarget, stuck *[]string) bool {
	filePath := filepath.Join(append([]string{rootOf(target.root)}, target.file...)...)
	if !exists(filePath) {
		return false
	}
	config := readJSONObject(filePath)
	err := errors.New("JSON")
	before := ""
	if config != nil {
		before = jsonx.Compact(config)
		err = withoutNotice(target.key, config)
	}
	if err != nil {
		// Un archivo ilegible sin la entrada propia no es asunto de este paso: sin aviso
		if !strings.Contains(string(must(os.ReadFile(filePath))), noticeScript) {
			return false
		}
		logWarn("%s: %s no tiene el formato esperado (%s): no se tocó. Quitá a mano el hook que corre %s", target.label, filePath, err, noticeScript)
		*stuck = append(*stuck, filePath)
		return false
	}
	// Sin cambios no se reescribe: el archivo conserva el formato que le dio la persona
	if jsonx.Compact(config) == before {
		return false
	}
	if target.dedicated && onlyVersion(config) {
		removed := removeFile(filePath)
		removeEmptyParent(filePath)
		return removed
	}
	return writeJSON(filePath, config)
}

// Agentes a los que se les quitó la entrada (`changed`) y archivos donde sigue porque no se pudieron editar (`stuck`)
func uninstallNoticeHooks() (changed, stuck []string) {
	for _, target := range noticeHooks {
		if exists(rootOf(target.root)) && removeNoticeFrom(target, &stuck) {
			changed = append(changed, target.label)
		}
	}
	return changed, stuck
}

// La entrada que no se pudo quitar sigue corriendo el script en cada inicio de sesión: en vez de podarlo (hook
// roto) queda uno que no consulta ni avisa. Sin entradas colgadas no se llama, y la poda de archivos propios lo borra.
func keepSilentScript() {
	script := filepath.Join(stateDir(), noticeScript)
	track(script)
	if !opts.dryRun {
		check(os.WriteFile(script, []byte("process.stdout.write('{}');\n"), 0o644))
	}
}
