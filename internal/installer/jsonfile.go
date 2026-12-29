package installer

import (
	"fmt"
	"os"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
)

// readJSONObject reads a configuration file (settings.json, mcp.json, hooks.json): an empty object if it does not
// exist, nil if it is not a valid JSON object.
func readJSONObject(path string) *jsonx.Object {
	if !exists(path) {
		return jsonx.NewObject()
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	// Without the BOM that PowerShell 5 and some Windows editors add
	object, err := jsonx.ParseObject(strings.TrimPrefix(string(content), "\ufeff"))
	if err != nil {
		return nil
	}
	return object
}

// writeJSON saves the object with the usual format (two spaces and final line break).
func writeJSON(path string, object *jsonx.Object) bool {
	return writeTextSafe(path, jsonx.Pretty(object)+"\n")
}

// childObject returns the object of that key and creates it if missing. If the key holds something else (a text, a
// list), the file does not have the shape the agent uses: the run is cut without touching it.
func childObject(parent *jsonx.Object, key string) *jsonx.Object {
	switch value := parent.Value(key).(type) {
	case *jsonx.Object:
		if value != nil {
			return value
		}
	case nil:
	default:
		panic(runError{fmt.Errorf("expected an object in %q but found another type of value", key)})
	}
	child := jsonx.NewObject()
	parent.Set(key, child)
	return child
}

// childList returns the list of that key (empty if missing). Like childObject, it cuts if there is another type of value.
func childList(parent *jsonx.Object, key string) []any {
	switch value := parent.Value(key).(type) {
	case []any:
		return value
	case nil:
		return []any{}
	}
	panic(runError{fmt.Errorf("expected a list in %q but found another type of value", key)})
}

// dropIfEmpty removes the key if it is an object with no keys.
func dropIfEmpty(parent *jsonx.Object, key string) {
	if child := parent.Object(key); child != nil && child.Len() == 0 {
		parent.Delete(key)
	}
}

// Rules the installer added in previous runs: `uninstall` removes only those
func remember(settingsState *jsonx.Object, key string, values []string) {
	if len(values) > 0 {
		settingsState.Set(key, jsonx.List(unique(append(settingsState.Strings(key), values...))))
	}
}

// listHas says whether the JSON list has that text.
func listHas(list []any, text string) bool {
	for _, item := range list {
		if item == text {
			return true
		}
	}
	return false
}
