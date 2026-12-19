package installer

// ~/.claude/settings.json: hooks, variables, listado de skills, reglas deny y advisor.
// Cada clave que agrega queda anotada en el estado (`state.settings`), así `uninstall` quita solo lo
// que puso este instalador y nunca una configuración que ya estaba.

import (
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

func claudeSettingsPath() string { return filepath.Join(rootOf("claude"), "settings.json") }

// Carpeta donde las versiones hasta la 4.2.8 copiaban los hooks como scripts de Node
func legacyHookDir() string { return filepath.Join(rootOf("claude"), "hooks", pkgName) }

const (
	autocompactPct = "40"
	// §14.3.4: un subagente sin `model` (general-purpose, skills, plugins) hereda el modelo de la sesión;
	// medido con sesión Fable: $0.90 la corrida contra $0.15 en Sonnet, mismo resultado.
	subagentModel = "sonnet"
	// Listado de skills que Claude Code manda al modelo: por defecto 1% del contexto. Medido con las dos skills
	// instaladas (135 skills en el listado): con 1%, 77 quedaban solo con el nombre y no se activaban solas;
	// con 2%, 5; con 2,5%, ninguna. Costo: 11.500 tokens más por sesión (38.600 a 50.100 de prompt inicial).
	skillListingFraction = "0.025"
	// Modo de permisos: `auto`, un clasificador de Claude Code revisa cada acción y frena las riesgosas. Solo se pone
	// si el usuario no eligió un modo; `--bypass` pone el modo sin revisión y `--no-auto` no pone ninguno. Los dos se
	// recuerdan. El aviso de primera vez de Claude Code no se saltea: lo acepta la persona. Sin modo auto en la cuenta
	// o el modelo, Claude Code arranca en el modo normal.
	permissionMode = "auto"
	bypassMode     = "bypassPermissions"
)

var envDefaults = []struct{ key, value string }{
	{"CLAUDE_AUTOCOMPACT_PCT_OVERRIDE", autocompactPct},
	{"CLAUDE_CODE_SUBAGENT_MODEL", subagentModel},
}

var secretDeny = []string{
	"Read(~/.ssh/**)", "Read(~/.aws/credentials)", "Read(**/.env)", "Read(**/.env.*)",
	"Read(**/*.pem)", "Read(**/*.key)", "Read(**/*.pfx)", "Read(**/secrets/**)",
	// Credenciales de gh y del sistema, escritura sobre claves y borrados de raíz o del home. Con
	// permissionMode son lo único que frena una herramienta: las reglas deny valen en todos los modos.
	"Read(~/.config/gh/hosts.yml)", "Read(~/.credentials/**)", "Read(~/Library/Keychains/**)",
	"Edit(~/.ssh/**)", "Edit(~/.aws/credentials)",
	"Bash(rm -rf /)", "Bash(rm -rf ~)", "Bash(sudo rm -rf /)", "Bash(sudo rm -rf ~)",
	// Las reglas de Bash comparan el comando exacto: las variantes más comunes van aparte
	"Bash(rm -rf /*)", "Bash(rm -rf ~/)", "Bash(rm -rf ~/*)", "Bash(rm -rf $HOME)",
}

// Ruta que sh, Git Bash y PowerShell leen igual sin comillas. La `~` de un nombre corto de Windows
// (`USUARI~1`) no se expande: solo lo hace al principio de la palabra.
var plainPath = regexp.MustCompile(`^[A-Za-z0-9_./:-][A-Za-z0-9_./:~-]*$`)

// hookLine es el comando de settings.json que corre un subcomando del binario, y el shell que pide.
// Claude Code corre el comando con sh; en Windows con Git Bash, y con PowerShell si no hay Git Bash. Una
// ruta sin espacios va sin comillas y vale en los tres. Otra va entre comillas simples, que no expanden nada, y
// PowerShell solo ejecuta una ruta entre comillas con `&` delante: sin Git Bash la entrada pide ese shell.
func hookLine(binary, subcommand string, windows, gitBash bool) (command, shell string) {
	binary = slashed(binary)
	switch {
	case plainPath.MatchString(binary):
		return binary + " " + subcommand, ""
	case windows && !gitBash:
		return "& '" + strings.ReplaceAll(binary, "'", "''") + "' " + subcommand, "powershell"
	}
	return "'" + strings.ReplaceAll(binary, "'", `'\''`) + "' " + subcommand, ""
}

// hasGitBash dice si Claude Code tiene un Git Bash que usar en Windows: el que se le configuró, el de un git
// del PATH o el de las carpetas donde lo deja el instalador de Git.
func hasGitBash() bool {
	if os.Getenv("CLAUDE_CODE_GIT_BASH_PATH") != "" {
		return true
	}
	if _, err := lookExe("git"); err == nil {
		return true
	}
	for _, base := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LOCALAPPDATA")} {
		if base != "" && (exists(filepath.Join(base, "Git", "bin", "bash.exe")) || exists(filepath.Join(base, "Programs", "Git", "bin", "bash.exe"))) {
			return true
		}
	}
	return false
}

// Un hook de este binario: `…/mrydex-ai hook <nombre>` o `…/mrydex-ai review hook-start|hook-stop`, con la ruta
// entre comillas o sin ellas
var ownBinaryHook = regexp.MustCompile(`[/\\]` + regexp.QuoteMeta(pkgName) + `(\.exe)?["']? (hook [a-z-]+|review hook-(start|stop))$`)

// entryCommands son los comandos de una entrada de hooks de settings.json.
func entryCommands(entry any) []string {
	object, _ := entry.(*jsonx.Object)
	list, _ := object.Array("hooks")
	commands := make([]string, 0, len(list))
	for _, item := range list {
		each, _ := item.(*jsonx.Object)
		commands = append(commands, each.String("command"))
	}
	return commands
}

func anyCommand(entry any, match func(command string) bool) bool {
	for _, command := range entryCommands(entry) {
		if match(command) {
			return true
		}
	}
	return false
}

// Hook de este paquete (el binario, o los scripts de Node de las versiones hasta la 4.2.8) o de uno de los
// paquetes anteriores con esos marcadores
func usesMarker(entry any, markers []string) bool {
	return anyCommand(entry, func(command string) bool {
		if ownBinaryHook.MatchString(command) {
			return true
		}
		for _, marker := range markers {
			if strings.Contains(command, "/"+marker+"/") {
				return true
			}
		}
		return false
	})
}

// eachHookEvent pasa por los eventos de settings.hooks que tienen una lista y la reemplaza por lo que devuelve keep.
func filterHookEntries(settings *jsonx.Object, keep func(entry any) bool) {
	hooks := settings.Object("hooks")
	for _, event := range hooks.Keys() {
		list, ok := hooks.Array(event)
		if !ok {
			continue
		}
		kept := []any{}
		for _, entry := range list {
			if keep(entry) {
				kept = append(kept, entry)
			}
		}
		hooks.Set(event, kept)
	}
}

// Quita de settings.hooks las entradas de este paquete y, de los paquetes anteriores, las que se
// reemplazan: las de los stacks pedidos, y siempre session-start y guard-secrets (son el mismo hook en
// todos: dos entradas lo correrían dos veces).
func stripOwnHooks(settings *jsonx.Object, keys []string) {
	markers := append([]string{pkgName}, legacyMarkersOf(keys)...)
	shared := func(command string) bool {
		for _, marker := range legacyMarkers {
			if strings.Contains(command, "/"+marker+"/session-start.js") || strings.Contains(command, "/"+marker+"/guard-secrets.js") {
				return true
			}
		}
		return false
	}
	filterHookEntries(settings, func(entry any) bool { return !usesMarker(entry, markers) && !anyCommand(entry, shared) })
}

func dropEmptyHooks(settings *jsonx.Object) {
	hooks := settings.Object("hooks")
	for _, event := range hooks.Keys() {
		if list, ok := hooks.Array(event); ok && len(list) == 0 {
			hooks.Delete(event)
		}
	}
	dropIfEmpty(settings, "hooks")
}

// Reinstalar reemplaza solo las entradas propias; el resto de los hooks no se toca
func addOwnHooks(settings *jsonx.Object, keys []string, hooks []hook) {
	settingsHooks := childObject(settings, "hooks")
	stripOwnHooks(settings, keys)
	windows := runtime.GOOS == "windows"
	gitBash := !windows || hasGitBash()
	entry := func(subcommand string, timeout int) *jsonx.Object {
		command, shell := hookLine(binPath(), subcommand, windows, gitBash)
		item := jsonx.Obj("type", "command", "command", command)
		if shell != "" {
			item.Set("shell", shell)
		}
		item.Set("timeout", timeout)
		return item
	}
	sessionStart, _ := settingsHooks.Array("SessionStart")
	settingsHooks.Set("SessionStart", append(sessionStart, jsonx.Obj("hooks", []any{entry("hook session-start", 30)})))
	for _, each := range hooks {
		item := jsonx.NewObject()
		if each.matcher != "" {
			item.Set("matcher", each.matcher)
		}
		item.Set("hooks", []any{entry(each.command(), each.timeout)})
		settingsHooks.Set(each.event, append(childList(settingsHooks, each.event), item))
	}
}

// Hooks de caveman sueltos que versiones anteriores dejaban junto al plugin (cada evento se
// inyectaba dos veces). El de subagentes se queda: el plugin no lo trae. También los hooks
// `headroom init hook ensure` y `graphify hook-guard` de versiones anteriores (§14.5).
var (
	cavemanLooseHook = jsre.Compile(`\.claude[\\/]+hooks[\\/]+caveman-(activate|mode-tracker)\.js"?$`, "")
	headroomHook     = jsre.Compile(`headroom(\.exe)?"? init hook ensure`, "i")
	graphifyGuard    = jsre.Compile(`graphify(\.exe)?"? hook-guard`, "i")
)

func dropStaleHooks(settings *jsonx.Object) {
	cavemanPlugin := settings.Object("enabledPlugins").Value("caveman@caveman") == true
	stale := func(command string) bool {
		return (cavemanPlugin && cavemanLooseHook.MatchString(command)) || headroomHook.MatchString(command) || graphifyGuard.MatchString(command)
	}
	filterHookEntries(settings, func(entry any) bool { return !anyCommand(entry, stale) })
	dropEmptyHooks(settings)
}

// Plugin de Headroom de versiones anteriores: sus hooks relanzan el proxy en cada sesión
func dropLegacyHeadroom(settings *jsonx.Object) {
	settings.Object("enabledPlugins").Delete("headroom@headroom-marketplace")
	settings.Object("extraKnownMarketplaces").Delete("headroom-marketplace")
	if env := childObject(settings, "env"); env.Value("ANTHROPIC_BASE_URL") == legacyHeadroomURL {
		env.Delete("ANTHROPIC_BASE_URL")
	}
}

// Variables de entorno por defecto y listado de skills. Devuelve si hay otra ruta al modelo
func applyEnvAndListing(settings, settingsState *jsonx.Object) bool {
	env := settings.Object("env")
	// No pisar un gateway o proveedor propio (variable del sistema, Bedrock o Vertex)
	ownRoute := false
	for _, key := range []string{"ANTHROPIC_BASE_URL", "CLAUDE_CODE_USE_BEDROCK", "CLAUDE_CODE_USE_VERTEX"} {
		for _, value := range []any{env.Value(key), os.Getenv(key)} {
			ownRoute = ownRoute || (truthy(value) && value != legacyHeadroomURL)
		}
	}
	// Un valor que el usuario ya configuró no se pisa
	for _, each := range envDefaults {
		if !env.Has(each.key) {
			env.Set(each.key, each.value)
			remember(settingsState, "env", []string{each.key})
		}
	}
	if !settings.Has("skillListingBudgetFraction") {
		settings.Set("skillListingBudgetFraction", jsonx.Number(skillListingFraction))
		settingsState.Set("listing", true)
	}
	return ownRoute
}

// Las skills que instala este paquete van al listado solo con el nombre: el nombre ya dice de qué son, y el
// bloque global y las tablas de la skill del equipo indican cuándo cargarlas. Medido con 41 pedidos que no
// nombran la skill: 41 aciertos con descripción completa y 41 con solo nombre, con 14.000 tokens menos por
// sesión (56.300 a 42.200 de prompt inicial). Devuelve la cantidad de skills propias.
func applySkillOverrides(settings, settingsState *jsonx.Object, keys []string) int {
	overrides := childObject(settings, "skillOverrides")
	installedSkills := dirNames(filepath.Join(rootOf("claude"), "skills"))
	var ownSkills []string
	for _, key := range keys {
		ownSkills = append(ownSkills, stacks[key].skill)
	}
	for _, name := range skillNames(externalFor(keys)) {
		if name == "*" {
			// `*` (ponytail): las carpetas que dejó, que empiezan todas con el nombre del repo
			ownSkills = append(ownSkills, filter(installedSkills, func(dir string) bool { return strings.HasPrefix(dir, "ponytail") })...)
		} else {
			ownSkills = append(ownSkills, name)
		}
	}
	// La skill de un stack quitado ya no está: su override, si es el que puso este instalador, tampoco
	for _, key := range stackKeys {
		skill := stacks[key].skill
		if !contains(ownSkills, skill) && contains(settingsState.Strings("overrides"), skill) && overrides.Value(skill) == "name-only" {
			overrides.Delete(skill)
		}
	}
	var newOverrides []string
	for _, name := range ownSkills {
		if !overrides.Has(name) {
			overrides.Set(name, "name-only")
			newOverrides = append(newOverrides, name)
		}
	}
	remember(settingsState, "overrides", newOverrides)
	return len(ownSkills)
}

// Lista base de secretos que el agente no lee. Suma las reglas nuevas sin quitar las del usuario.
func applyDenyRules(settings, settingsState *jsonx.Object) {
	permissions := childObject(settings, "permissions")
	deny := childList(permissions, "deny")
	newDeny := filter(secretDeny, func(rule string) bool { return !listHas(deny, rule) })
	permissions.Set("deny", append(deny, jsonx.List(newDeny)...))
	remember(settingsState, "deny", newDeny)
}

// `mode` en el estado: el modo que puso este instalador; false = se pidió --no-auto y no se pone ninguno.
// true es de las versiones hasta 2.1.6, que ponían bypassPermissions sin que nadie lo pidiera: pasa a auto.
func ownMode(settingsState *jsonx.Object) string {
	if settingsState.Value("mode") == true {
		return bypassMode
	}
	return settingsState.String("mode")
}

// Deja el modo de permisos que corresponde. Devuelve el aviso de un modo que cambió solo o de una opción que
// no se aplicó ("" si no hay nada que avisar).
func applyPermissionMode(settings, settingsState *jsonx.Object) string {
	permissions := settings.Object("permissions")
	current, hasCurrent := permissions.Get("defaultMode")
	own := ownMode(settingsState)
	isOurs := own != "" && current == own
	if opts.modeSet && opts.mode == "" {
		if isOurs {
			permissions.Delete("defaultMode")
		}
		settingsState.Set("mode", false)
		return ""
	}
	wanted := opts.mode
	if !opts.modeSet {
		switch remembered := settingsState.Value("mode"); remembered {
		case nil, true:
			wanted = permissionMode
		default:
			wanted, _ = remembered.(string) // false: se pidió no poner ninguno
		}
	}
	if wanted == "" {
		return ""
	}
	// Un modo que eligió la persona no se pisa
	if hasCurrent && !isOurs {
		if opts.modeSet && current != opts.mode {
			return "Claude Code: ya tenías elegido el modo " + display(current) + ", no se cambia a " + opts.mode + ". Para cambiarlo, borrá permissions.defaultMode de ~/.claude/settings.json y repetí el comando con la misma opción"
		}
		return ""
	}
	note := ""
	if isOurs && current == bypassMode && wanted == permissionMode {
		note = "Claude Code: el modo pasó de " + bypassMode + " a " + permissionMode + ". Si tu cuenta o modelo no tiene el modo auto, Claude Code usa el modo normal (pide aprobación). Volver al anterior: install --bypass"
	}
	permissions.Set("defaultMode", wanted)
	settingsState.Set("mode", wanted)
	return note
}

// display muestra un valor de settings.json dentro de un mensaje: un texto tal cual, lo demás como JSON.
func display(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	return jsonx.Compact(value)
}

func logPermissionMode(settings, settingsState *jsonx.Object, note string) {
	if note != "" {
		logWarn("%s", note)
	}
	mode := settings.Object("permissions").String("defaultMode")
	if mode == "" || mode != settingsState.String("mode") {
		return
	}
	if mode == bypassMode {
		logWarn("Claude Code: modo %s, las herramientas corren sin pedir aprobación (siguen valiendo las reglas deny). Volver al modo auto: install --auto", bypassMode)
	}
	if mode == permissionMode {
		logOk("Claude Code: modo %s, un clasificador revisa cada acción y frena las riesgosas (siguen valiendo las reglas deny). Claude Code pide aceptarlo la primera vez. No ponerlo: install --no-auto", permissionMode)
	}
}

// percent es una fracción de settings.json como porcentaje: 0.025 → "2.5".
func percent(value any) string {
	number, ok := value.(jsonx.Number)
	fraction, err := strconv.ParseFloat(string(number), 64)
	if !ok || err != nil {
		return display(value)
	}
	return formatNumber(fraction * 100)
}

// Hooks (SessionStart: carga tasks/lessons.md del proyecto; edición: secretos, formato y reglas del
// stack), autocompactación, modelo de subagentes, listado de skills y reglas deny. Quita lo que dejó
// Headroom en versiones anteriores (ruta al proxy y sus hooks): sin el proxy, cada llamada al modelo falla.
func applyClaudeSettings(keys []string, settingsState *jsonx.Object) {
	claudeDir := rootOf("claude")
	if !exists(claudeDir) {
		return
	}
	settingsPath := claudeSettingsPath()
	settings := readJSONObject(settingsPath)
	if settings == nil {
		logWarn("~/.claude/settings.json no es JSON válido: no se instalaron los hooks")
		return
	}

	hooks := hooksFor(keys)
	names := []string{"session-start"}
	for _, each := range hooks {
		names = append(names, each.name)
	}
	names = unique(names)
	// Carpetas de hooks de los paquetes que este reemplaza
	if !opts.dryRun {
		for _, marker := range legacyMarkersOf(keys) {
			check(os.RemoveAll(filepath.Join(claudeDir, "hooks", marker)))
		}
	}

	addOwnHooks(settings, keys, hooks)
	dropStaleHooks(settings)
	dropLegacyHeadroom(settings)
	ownRoute := applyEnvAndListing(settings, settingsState)
	ownSkillCount := applySkillOverrides(settings, settingsState, keys)
	advisorNote := configureAdvisor(settings, ownRoute)
	applyDenyRules(settings, settingsState)
	modeNote := applyPermissionMode(settings, settingsState)
	if settingsState.Bool("usageMod") {
		enableUsageMod(settings)
	}

	changed := writeJSON(settingsPath, settings)
	logPermissionMode(settings, settingsState, modeNote)
	if opts.dryRun {
		say("%s[dry-run] Claude Code: hooks %s; settings.json %s%s", dim, strings.Join(names, ", "), pick(changed, "cambiaría", "sin cambios"), reset)
		return
	}
	logOk("Claude Code: hooks %s", strings.Join(names, ", "))
	if ownRoute {
		say("  %sYa hay otra ruta al modelo (ANTHROPIC_BASE_URL, Bedrock o Vertex): no se cambió%s", dim, reset)
	}
	env := settings.Object("env")
	logOk("Claude Code: autocompactación al %s%%, subagentes sin modelo propio en %s, listado de skills con %s%% del contexto",
		display(env.Value("CLAUDE_AUTOCOMPACT_PCT_OVERRIDE")), display(env.Value("CLAUDE_CODE_SUBAGENT_MODEL")), percent(settings.Value("skillListingBudgetFraction")))
	logOk("Claude Code: %d skills listadas solo con el nombre (skillOverrides), %d reglas deny de lectura de secretos", ownSkillCount, len(childList(settings.Object("permissions"), "deny")))
	say("%s", advisorNote)
}

// Advisor (§14.3.5): no se configura por defecto. Anthropic (nov 2026) midió que ningún pareo supera
// claramente al ejecutor solo y el equipo midió 10x de costo con un advisor del mismo nivel. Solo con
// `--advisor <modelo>` explícito; `off` quita el que haya. Devuelve la línea a mostrar.
func configureAdvisor(settings *jsonx.Object, ownRoute bool) string {
	sessionIsFable := strings.Contains(settings.String("model"), "fable")
	if opts.advisor == "off" {
		settings.Delete("advisorModel")
		return "  " + green + "✔" + reset + " Claude Code: advisor quitado"
	}
	if opts.advisor != "" {
		settings.Set("advisorModel", opts.advisor)
	}
	if advisor := settings.Value("advisorModel"); truthy(advisor) {
		warn := ""
		if ownRoute {
			warn = "\n  " + yellow + "⚠" + reset + " El advisor funciona con la API de Anthropic, Claude Platform on AWS y Claude Models on Google Cloud; no con Bedrock, Agent Platform ni Foundry. Si el plan cobra Fable con usage credits, correr /model fable antes"
		}
		return "  " + green + "✔" + reset + " Claude Code: advisor " + display(advisor) + " (se cobra al precio del advisor; el modelo lo consulta solo al orientarse, al trabarse y antes de terminar; quitar con --advisor off)" + warn
	}
	if sessionIsFable {
		return "  " + dim + "Advisor: la sesión ya es Fable, un advisor del mismo nivel no suma" + reset
	}
	return "  " + dim + "Advisor: no se configura por defecto (medido: no mejora al ejecutor solo); --advisor fable lo activa" + reset
}

// Quita las claves que puso este instalador, solo si siguen con el valor que se les puso
func removeOwnValues(settings, settingsState *jsonx.Object) {
	env := settings.Object("env")
	for _, key := range settingsState.Strings("env") {
		for _, each := range envDefaults {
			if each.key == key && env.Value(key) == each.value {
				env.Delete(key)
			}
		}
	}
	if number, ok := settings.Value("skillListingBudgetFraction").(jsonx.Number); ok && settingsState.Bool("listing") {
		fraction, err := strconv.ParseFloat(string(number), 64)
		wanted, _ := strconv.ParseFloat(skillListingFraction, 64)
		if err == nil && math.Abs(fraction-wanted) < 2.220446049250313e-16 {
			settings.Delete("skillListingBudgetFraction")
		}
	}
	overrides := settings.Object("skillOverrides")
	for _, name := range settingsState.Strings("overrides") {
		if overrides.Value(name) == "name-only" {
			overrides.Delete(name)
		}
	}
	permissions := settings.Object("permissions")
	if own := ownMode(settingsState); own != "" && permissions.Value("defaultMode") == own {
		permissions.Delete("defaultMode")
	}
	for _, list := range []string{"deny", "allow"} {
		rules, ok := permissions.Array(list)
		if !ok {
			continue
		}
		own := settingsState.Strings(list)
		kept := []any{}
		for _, rule := range rules {
			if text, isText := rule.(string); !isText || !contains(own, text) {
				kept = append(kept, rule)
			}
		}
		permissions.Set(list, kept)
	}
}

// Objetos que quedaron vacíos por esta limpieza
func dropEmptyObjects(settings *jsonx.Object) {
	dropIfEmpty(settings, "env")
	dropIfEmpty(settings, "skillOverrides")
	permissions := settings.Object("permissions")
	for _, list := range []string{"deny", "allow"} {
		if rules, ok := permissions.Array(list); ok && len(rules) == 0 {
			permissions.Delete(list)
		}
	}
	dropIfEmpty(settings, "permissions")
}

// Desinstalación: saca los hooks propios y lo que el estado dice que agregó este instalador, solo si
// sigue con el valor que se le puso. Lo que el usuario cambió después queda.
func cleanClaudeSettings(settingsState *jsonx.Object) {
	settingsPath := claudeSettingsPath()
	if !exists(settingsPath) {
		disableUsageMod(jsonx.NewObject()) // sin settings.json queda la carpeta del mod
		return
	}
	settings := readJSONObject(settingsPath)
	if settings == nil {
		logWarn("~/.claude/settings.json no es JSON válido: no se limpió")
		return
	}
	stripOwnHooks(settings, nil)
	dropEmptyHooks(settings)
	removeOwnValues(settings, settingsState)
	disableUsageMod(settings)
	dropEmptyObjects(settings)

	if writeJSON(settingsPath, settings) {
		logOk("%sClaude Code: hooks y configuración de %s fuera de settings.json", pick(opts.dryRun, "[dry-run] ", ""), pkgName)
	}
	// Scripts de hooks de las versiones hasta la 4.2.8
	if !opts.dryRun {
		check(os.RemoveAll(legacyHookDir()))
	}
	removeEmptyParent(legacyHookDir())
}
