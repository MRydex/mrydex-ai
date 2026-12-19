package installer

import (
	"fmt"
	"os"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
)

// readJSONObject lee un archivo de configuración (settings.json, mcp.json, hooks.json): un objeto vacío si no
// existe, nil si no es un objeto JSON válido.
func readJSONObject(path string) *jsonx.Object {
	if !exists(path) {
		return jsonx.NewObject()
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	// Sin el BOM que agregan PowerShell 5 y algunos editores de Windows
	object, err := jsonx.ParseObject(strings.TrimPrefix(string(content), "\ufeff"))
	if err != nil {
		return nil
	}
	return object
}

// writeJSON guarda el objeto con el formato de siempre (dos espacios y salto de línea final).
func writeJSON(path string, object *jsonx.Object) bool {
	return writeTextSafe(path, jsonx.Pretty(object)+"\n")
}

// childObject devuelve el objeto de esa clave y lo crea si falta. Si la clave tiene otra cosa (un texto, una
// lista), el archivo no tiene la forma que usa el agente: la corrida se corta sin tocarlo.
func childObject(parent *jsonx.Object, key string) *jsonx.Object {
	switch value := parent.Value(key).(type) {
	case *jsonx.Object:
		if value != nil {
			return value
		}
	case nil:
	default:
		panic(runError{fmt.Errorf("se esperaba un objeto en %q y hay otro tipo de valor", key)})
	}
	child := jsonx.NewObject()
	parent.Set(key, child)
	return child
}

// childList devuelve la lista de esa clave (vacía si falta). Como childObject, corta si hay otro tipo de valor.
func childList(parent *jsonx.Object, key string) []any {
	switch value := parent.Value(key).(type) {
	case []any:
		return value
	case nil:
		return []any{}
	}
	panic(runError{fmt.Errorf("se esperaba una lista en %q y hay otro tipo de valor", key)})
}

// dropIfEmpty quita la clave si es un objeto sin claves.
func dropIfEmpty(parent *jsonx.Object, key string) {
	if child := parent.Object(key); child != nil && child.Len() == 0 {
		parent.Delete(key)
	}
}

// Reglas que agregó el instalador en corridas anteriores: `uninstall` quita solo esas
func remember(settingsState *jsonx.Object, key string, values []string) {
	if len(values) > 0 {
		settingsState.Set(key, jsonx.List(unique(append(settingsState.Strings(key), values...))))
	}
}

// listHas dice si la lista JSON tiene ese texto.
func listHas(list []any, text string) bool {
	for _, item := range list {
		if item == text {
			return true
		}
	}
	return false
}
