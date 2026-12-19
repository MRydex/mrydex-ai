package installer

// mrydex-ai CLI
// Instalador único de las skills del equipo (.NET 10 backend, Angular 22+ frontend y juegos) para
// Antigravity, Claude Code, Cursor, Windsurf, GitHub Copilot, Codex y el estándar Agent Skills.
//
// Comandos: install (por defecto), update, sync, uninstall, doctor, restore, review, usage, version. El estado de lo
// instalado vive en ~/.mrydex-ai/state.json y cada corrida que cambia archivos del usuario deja un snapshot para
// `restore`. `review <opción>` y `hook <nombre>` los atiende cmd/mrydex-ai antes de llegar acá.

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
)

var commands = []string{"install", "sync", "uninstall", "doctor", "restore", "review", "usage", "update", "version", "help"}

var (
	agentNames     = []string{"all", "antigravity", "claude", "codex", "cursor", "windsurf", "universal", "copilot"}
	advisorAliases = []string{"fable", "opus", "sonnet", "off"}
	// Opciones que llevan un valor detrás
	valued = []string{"-s", "--stack", "-a", "--agent", "-t", "--target", "--advisor"}
)

// Argumentos de la corrida, sin el comando
var args []string

func has(flags ...string) bool {
	for _, flag := range flags {
		if contains(args, flag) {
			return true
		}
	}
	return false
}

// Valor de una opción. ok = false si la opción no está.
func argValue(flags ...string) (value string, ok bool) {
	for _, flag := range flags {
		for i, arg := range args {
			if arg != flag {
				continue
			}
			// `-a --global`: el valor falta; tomar el flag siguiente como valor instalaba otra cosa sin avisar
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				fail("%s necesita un valor.", flag)
			}
			return args[i+1], true
		}
	}
	return "", false
}

// Primer argumento que no es una opción, o ""
func firstWord() string {
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			return arg
		}
	}
	return ""
}

func isYes() bool { return has("-y", "--yes") }

// Main corre el comando y devuelve el código de salida del proceso.
func Main(argv []string) (code int) {
	defer func() {
		switch failure := recover().(type) {
		case nil:
		case exitError:
			code = failure.code
		case runError:
			sayErr("%sError durante la ejecución:%s %v", red, reset, failure.err)
			code = 1
		default:
			sayErr("%sError durante la ejecución:%s %v\n%s", red, reset, failure, debug.Stack())
			code = 1
		}
	}()
	platformInit()

	command := "install"
	args = argv
	if len(argv) > 0 && contains(commands, argv[0]) {
		command, args = argv[0], argv[1:]
	} else if contains(argv, "--doctor") {
		command = "doctor"
	}

	if command == "help" || has("-h", "--help") {
		printHelp()
		return 0
	}

	// El comando va primero: detrás de una opción no se lee, y `--yes uninstall` instalaría
	if len(argv) > 0 && strings.HasPrefix(argv[0], "-") {
		for i := 1; i < len(argv); i++ {
			if contains(commands, argv[i]) && !contains(valued, argv[i-1]) {
				sayErr("%s✖ El comando va primero: %s %s [opciones]%s", red, pkgName, argv[i], reset)
				return 1
			}
		}
	}

	// Una palabra suelta que no es un comando (un error de tipeo) no instala
	if len(argv) > 0 && !strings.HasPrefix(argv[0], "-") && !contains(commands, argv[0]) {
		sayErr("%s✖ Comando desconocido: %s. Ver los comandos: %s help%s", red, argv[0], pkgName, reset)
		return 1
	}

	if has("-v", "--version") {
		say("v%s", pkgVersion)
		return 0
	}

	opts.dryRun = has("--dry-run")
	opts.noExternal = has("--no-external")
	switch {
	case has("--no-auto", "--no-bypass"):
		opts.mode, opts.modeSet = "", true
	case has("--bypass"):
		opts.mode, opts.modeSet = bypassMode, true
	case has("--auto"):
		opts.mode, opts.modeSet = permissionMode, true
	}
	// Advisor de Claude Code (§14.3.5): no se configura por defecto (medido: no mejora al ejecutor solo).
	// `--advisor <modelo>` lo activa y el modelo decide cuándo consultarlo; `off` quita el que haya.
	opts.advisor, _ = argValue("--advisor")
	if opts.advisor != "" && !contains(advisorAliases, opts.advisor) && !strings.HasPrefix(opts.advisor, "claude-") {
		fail(`--advisor: valor inválido "%s". Usar %s o un id completo (claude-...).`, opts.advisor, strings.Join(advisorAliases, " | "))
	}

	switch command {
	case "install":
		install()
	case "sync":
		syncInstalled()
	case "uninstall":
		uninstall()
	case "doctor":
		return doctor()
	case "restore":
		restore()
	case "usage":
		usage()
	case "update":
		update()
	case "version":
		version()
	case "review":
		fail("review: assess | start | run -- <comando> | record | approve | status | mode on|off|status")
	}
	return 0
}

// Stacks de --stack. given = false si la opción no está.
func stacksArg() (keys []string, given bool) {
	value, ok := argValue("-s", "--stack")
	if !ok {
		return nil, false
	}
	keys = parseStacks(value)
	if keys == nil {
		fail("Stack desconocido: %s. Usar %s | all.", value, strings.Join(stackKeys, " | "))
	}
	return keys, true
}

var stdin = bufio.NewReader(os.Stdin)

func ask(query string) string {
	fmt.Fprint(stdout, query)
	answer, _ := stdin.ReadString('\n')
	return jsTrim(answer)
}

func agentList(value string) []string {
	var names []string
	for _, name := range strings.Split(value, ",") {
		if name = jsTrim(name); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// desiredState es cómo tiene que quedar la máquina.
type desiredState struct {
	stacks            []string
	agents            agentSet
	repos             []string
	memory, memoryOff bool
}

// Deja la máquina en el estado pedido: skills, repos, subagentes, bloque global y settings de los
// stacks de `desired`. Lo que el estado anterior tenía y ya no corresponde se borra. Sin stacks,
// desinstala. `withExternal`: también instala/actualiza las herramientas de terceros y graphify.
func apply(desired desiredState, prev *installState, withExternal bool) {
	defer func() {
		failure := recover()
		if failure == nil {
			return
		}
		// Corte a mitad de camino: tus archivos vuelven a como estaban antes de esta corrida
		if _, isExit := failure.(exitError); !isExit && !opts.dryRun {
			undoRun()
		}
		panic(failure)
	}()
	applyChanges(desired, prev, withExternal)
}

// undoRun devuelve los archivos de la persona que la corrida llegó a cambiar. Si eso también falla, queda dicho
// dónde está el snapshot.
func undoRun() {
	dir := snapshot.dir
	defer func() {
		if recover() != nil && dir != "" {
			logWarn("La corrida falló y no se pudieron devolver todos los archivos: quedaron en %s", dir)
		}
	}()
	if id := finishSnapshot(); id != "" {
		restoreSnapshot(id)
		finishSnapshot()
		logWarn("La corrida falló: los archivos que había cambiado volvieron a como estaban (snapshot %s).", id)
	}
}

func installGlobalSkills(keys []string, dirs []skillDir) {
	if len(keys) > 0 && len(dirs) > 0 {
		title("Skills", strings.Join(labelsOf(keys), " + "))
	}
	for _, key := range keys {
		for _, target := range dirs {
			if !installSkill(stacks[key], target.dir, target.label+" (global)") {
				panic(runError{fmt.Errorf("no se pudo instalar %s en %s", stacks[key].skill, target.dir)})
			}
		}
	}
}

func installRepoFiles(keys, repos []string) {
	if len(keys) == 0 {
		return
	}
	for _, root := range repos {
		installWorkspace(root, keys)
	}
	// El binario que corren los hooks y la revisión con evidencia
	installBinary()
}

func installExternalTools(keys, repos []string) {
	if len(repos) == 0 {
		ensureGraphifyCli()
	}
	for _, root := range repos {
		setupGraphifyProject(root)
	}
	if opts.noExternal {
		logDim("\n--no-external: sin caveman, skills externas ni plugins")
		return
	}
	// caveman, las skills externas y los CLIs de npm se bajan con npx
	if !opts.dryRun && nodePath() == "" {
		logWarn("Sin caveman, skills externas ni CLIs de npm: %s. Instalá Node y volvé a correr install", nodeMissing())
		return
	}
	installCaveman(repos)
	installExternalSkills(externalFor(keys))
	var globals []string
	for _, key := range keys {
		globals = append(globals, stacks[key].npmGlobal...)
	}
	installNpmGlobals(globals)
}

func prepareClaudeExternal() {
	if opts.dryRun {
		if !opts.noExternal {
			logDim("[dry-run] Claude Code: activar %s y el MCP context7", strings.Join(pluginIDs(claudePlugins), ", "))
		}
		logDim("[dry-run] Claude Code: quitar restos de Headroom")
		return
	}
	addUvBinToPath()
	removeLegacyHeadroom()
	if !opts.noExternal {
		installClaudePlugins()
	}
}

func configureClaude(keys []string, withExternal bool, settingsState *jsonx.Object) {
	if len(keys) == 0 {
		cleanClaudeSettings(settingsState)
		return
	}
	title("Claude Code", "hooks y configuración...")
	if withExternal {
		prepareClaudeExternal()
	}
	applyClaudeSettings(keys, settingsState)
}

// Memoria (por defecto): el binario y el MCP solo en install; el protocolo va en el bloque global.
// sync y --no-external no bajan nada: ahí queda como estaba.
func resolveMemory(desired desiredState, prev *installState, withExternal bool) bool {
	had := prev != nil && prev.memory
	withMemory := len(desired.stacks) > 0 && desired.memory
	// Si la bajada falla (sin red), lo que ya estaba registrado no se quita: el próximo install reintenta
	if withMemory && withExternal && !opts.noExternal {
		withMemory = installMemory() || had
	} else if withMemory {
		withMemory = had
	}
	if had && !withMemory {
		uninstallMemory()
	}
	return withMemory
}

// Ya no hay aviso de versión nueva al abrir sesión: se quita el hook que dejó una versión hasta la 4.0.37
func removeNoticeHooks(keys []string) {
	changed, stuck := uninstallNoticeHooks()
	removeUpdateStamps()
	// En uninstall no queda nada propio: tampoco el script
	if len(stuck) > 0 && len(keys) > 0 {
		keepSilentScript()
	}
	if len(changed) > 0 {
		logOk("Hook de aviso de versión nueva quitado: %s (la última versión se consulta con %s version)", strings.Join(changed, ", "), pkgName)
	}
}

// Quita un archivo propio del estado anterior que esta corrida ya no escribió
func pruneFile(file string, edited *[]string) {
	if isDir(file) {
		if !isOwnInstall(file) {
			return // otra cosa ocupa esa carpeta: no se toca
		}
		kept, err := keepEditedFolder(file)
		if err != nil {
			logWarn("%s tiene cambios tuyos y no se pudieron copiar (%s): no se quitó. Copiala a mano antes de volver a instalar", file, errCode(err))
			// Sigue registrada con su hash anterior: la próxima corrida reintenta la copia
			track(file)
			carryFolder(file)
			return
		}
		if kept != "" {
			logWarn("%s tenía cambios tuyos: %s una copia en %s", file, pick(opts.dryRun, "quedaría", "quedó"), kept)
		}
		if !opts.dryRun {
			check(os.RemoveAll(file))
		}
	} else if isUserEdited(file) {
		*edited = append(*edited, file) // lo editaste vos: deja de ser del paquete y queda donde está
		return
	} else {
		removeFile(file)
	}
	removeEmptyParent(file)
	logDim("  %s: %s", pick(opts.dryRun, "[dry-run] Quitar", "Quitado"), file)
}

// Poda: archivos propios del estado anterior que esta corrida ya no escribió. Devuelve los editados por el usuario
func pruneStale(prev *installState, files []string) []string {
	edited := append([]string{}, preserved...)
	if prev == nil {
		return edited
	}
	for _, file := range prev.files {
		if !contains(files, file) && exists(file) {
			pruneFile(file, &edited)
		}
	}
	return edited
}

func reportEdited(edited []string) {
	if len(edited) == 0 {
		return
	}
	logWarn("%d archivos del paquete tienen cambios tuyos: no se pisaron ni se borraron.", len(edited))
	for _, file := range edited {
		logDim("    %s", file)
	}
	logDim("    Para volver a la versión del paquete, borrá el archivo y corré sync.")
}

// Fases de applyChanges que llaman a stepDone: el total sale de acá, así el último paso es siempre 100%
const applySteps = 7

func applyChanges(desired desiredState, prev *installState, withExternal bool) {
	keys, agents := desired.stacks, desired.agents
	repos := filter(desired.repos, exists)
	settingsState := jsonx.NewObject()
	if prev != nil {
		settingsState = jsonx.Clone(prev.settings).(*jsonx.Object)
	}
	written, hashes, preserved = map[string]bool{}, map[string]string{}, nil
	useLedger(prev)
	watch(append(delegationPaths(), claudeSettingsPath()))

	firstDirs := skillDirs(agents)
	startProgress(applySteps)
	installGlobalSkills(keys, firstDirs)
	installRepoFiles(keys, repos)

	// Subagentes y bloque global se escriben al final: `graphify install` reescribe ~/.claude/CLAUDE.md y
	// borraría el bloque si corriera después. Los bloques que ya estaban se guardan antes y se devuelven después.
	var saved []savedBlocks
	if !opts.dryRun {
		saved = snapshotBlocks()
	}
	if len(keys) > 0 {
		for _, root := range repos {
			ensureAiGitignore(root)
		}
	}
	stepDone("Skills y archivos del repo")

	if withExternal {
		installExternalTools(keys, repos)
		// Una herramienta de terceros puede crear la carpeta de un agente que está en el PATH (visto: ~/.gemini).
		// Sus skills van en esta misma corrida: si no, doctor las marca en falta hasta el próximo install
		installGlobalSkills(keys, lateSkillDirs(agents, firstDirs))
	} else if len(keys) > 0 {
		// sync no corre `graphify install`, pero alguien pudo correrlo a mano: su SKILL.md vuelve a quedar parchado
		patchGraphifySkills()
	}
	stepDone("Herramientas de terceros")
	configureClaude(keys, withExternal, settingsState)
	stepDone("Claude Code")
	withMemory := resolveMemory(desired, prev, withExternal)
	stepDone("Memoria")
	removeNoticeHooks(keys)
	stepDone("Avisos de versión")

	if !opts.dryRun {
		restoreBlocks(saved)
	}
	installSubagents(keys, agents, settingsState, pick(withMemory, memoryBlock, ""), mcpAgents)
	stepDone("Subagentes y bloque global")

	reportEdited(pruneStale(prev, trackedFiles()))
	// Carpeta de hooks de Claude Code: si la poda sacó de ahí los scripts de las versiones hasta la 4.2.8 y quedó vacía
	removeEmptyParent(legacyHookDir())

	if len(keys) > 0 {
		writeState(installState{stacks: keys, agents: agents, repos: repos, files: trackedFiles(), hashes: hashes,
			settings: settingsState, memory: withMemory, memoryOff: desired.memoryOff})
	} else {
		removeState()
	}
	stepDone("Limpieza y estado")
	if opts.dryRun {
		return
	}
	if id := finishSnapshot(); id != "" {
		logDim("\nSnapshot %s guardado. Deshacer los cambios en tus archivos: %s restore %s", id, pkgName, id)
	}
}

func cancelInstall() { say("%sInstalación cancelada.%s", yellow, reset) }

// Devuelve los stacks elegidos, o nil si se canceló
func askStacks() []string {
	say("%s¿Qué querés instalar?%s", bold, reset)
	say("  %s1)%s %sTodo%s", green, reset, bold, reset)
	for i, key := range stackKeys {
		say("  %s%d)%s %s", green, i+2, reset, stacks[key].label)
	}
	answer := ask(fmt.Sprintf("%sOpción [1-%d], o varias con coma: 2,3 (default 1): %s", cyan, len(stackKeys)+1, reset))
	if answer == "" {
		answer = "1"
	}
	var numbers []int
	for _, item := range strings.Split(answer, ",") {
		number, err := strconv.Atoi(jsTrim(item))
		if err != nil {
			number = 0 // no es una opción
		}
		if number == 1 {
			return append([]string{}, stackKeys...)
		}
		numbers = append(numbers, number)
	}
	var picked []string
	for _, number := range numbers {
		if number < 2 || number > len(stackKeys)+1 {
			cancelInstall()
			return nil
		}
		picked = append(picked, stackKeys[number-2])
	}
	return filter(stackKeys, func(key string) bool { return contains(picked, key) })
}

// Devuelve el agente elegido, o "" si se canceló
func askAgent(repoRoot string) string {
	projectHint := "Global (no estás en un repo)"
	if repoRoot != "" {
		projectHint = "Global + repo " + repoRoot
	}
	say("\n%s¿Dónde?%s", bold, reset)
	say("  %s1)%s %sTodos los agentes instalados%s %s(Claude Code, Codex, Cursor, Copilot, Gemini CLI y los demás. %s)%s", green, reset, bold, reset, dim, projectHint, reset)
	say("  %s2)%s Antigravity global %s(~/.gemini/config/skills/)%s", green, reset, dim, reset)
	say("  %s3)%s Claude Code global %s(~/.claude/skills/)%s", green, reset, dim, reset)
	say("  %s4)%s Codex global %s(~/.agents/skills/)%s", green, reset, dim, reset)
	say("  %s5)%s Cancelar\n", green, reset)
	answer := ask(fmt.Sprintf("%sOpción [1-5] (default 1): %s", cyan, reset))
	if answer == "" {
		answer = "1"
	}
	options := []string{"all", "antigravity", "claude", "codex"}
	number, err := strconv.Atoi(answer)
	if err != nil || number < 1 || number > len(options) {
		cancelInstall()
		return ""
	}
	return options[number-1]
}

// Primera vez, sin opciones y con alguien delante: se pregunta
func shouldPrompt(explicit bool, prev *installState) bool {
	explicit = explicit || has("-g", "--global", "-w", "--workspace", "-b", "--bridge") || isYes() ||
		has("--memory", "--no-memory", "--auto", "--no-auto", "--bypass", "--no-bypass")
	return !explicit && prev == nil && isTerminal()
}

func installCustomTarget(customTarget, agentArg string, keys []string, cwd string) {
	if agentArg != "" {
		logDim("Aviso: --target tiene prioridad; se ignora --agent %s.", agentArg)
	}
	targetDir := customTarget
	if !filepath.IsAbs(targetDir) {
		targetDir = filepath.Join(cwd, customTarget)
	}
	if keys == nil {
		keys = stackKeys
	}
	for _, key := range keys {
		if !installSkill(stacks[key], targetDir, "directorio personalizado") {
			panic(exitError{1})
		}
	}
}

// Agentes que quedan instalados: los de antes más los pedidos. Sin --agent, la primera vez (o con --yes) son
// todos; el agentArg que devuelve ya lo dice.
func resolveAgents(prev *installState, agentArg string) (string, agentSet) {
	if agentArg == "" && (prev == nil || isYes()) {
		agentArg = "all"
	}
	var agents agentSet
	if prev != nil {
		agents = prev.agents
	}
	if agentArg == "" {
		return agentArg, agents
	}
	// cursor, windsurf, universal y copilot no tienen carpeta propia de skills: usan las de todos
	picked := agentList(agentArg)
	for _, name := range picked {
		if _, ok := coreSkillDir(name); !ok {
			return agentArg, agentSet{all: true}
		}
	}
	if agents.all {
		return agentArg, agents
	}
	return agentArg, agentSet{list: unique(append(append([]string{}, agents.list...), picked...))}
}

// Agentes que también reciben la skill y los archivos puente en el repo actual
var repoAgents = []string{"all", "cursor", "windsurf", "universal", "codex", "copilot"}

func resolveRepos(prev *installState, repoRoot, agentArg string, agents agentSet) []string {
	repoAgent := agents.all
	if agentArg != "" {
		repoAgent = false
		for _, name := range agentList(agentArg) {
			repoAgent = repoAgent || contains(repoAgents, name)
		}
	}
	var repos []string
	if prev != nil {
		repos = append(repos, prev.repos...)
	}
	wantsRepo := has("-w", "--workspace", "-b", "--bridge")
	if repoRoot != "" && (wantsRepo || (!has("-g", "--global") && repoAgent)) {
		repos = append(repos, repoRoot)
	}
	return unique(repos)
}

// install suma: nunca achica lo que ya estaba (para quitar, uninstall). Sin --stack van todos los stacks, también con
// estado previo: `update` corre este install, y así un stack nuevo llega solo, aun desde un `update` de una versión vieja
func buildDesired(prev *installState, keys []string, agentArg, repoRoot string) desiredState {
	if keys == nil {
		keys = stackKeys
	}
	agentArg, agents := resolveAgents(prev, agentArg)
	memoryOff := has("--no-memory") || (prev != nil && prev.memoryOff && !has("--memory"))
	return desiredState{
		stacks: filter(stackKeys, func(key string) bool { return contains(keys, key) || (prev != nil && contains(prev.stacks, key)) }),
		agents: agents,
		repos:  resolveRepos(prev, repoRoot, agentArg, agents),
		// Activa por defecto. --no-memory la quita y se recuerda; --memory la vuelve a poner
		memory:    !memoryOff,
		memoryOff: memoryOff,
	}
}

func printInstallDone(desired desiredState) {
	var where, skills []string
	for _, target := range skillDirs(desired.agents) {
		where = append(where, target.label)
	}
	for _, key := range desired.stacks {
		skills = append(skills, "/"+stacks[key].skill)
	}
	repos := ""
	if len(desired.repos) > 0 {
		repos = " " + dim + "· repos: " + strings.Join(desired.repos, ", ") + reset
	}
	say("\n%s%s✔ ¡Configuración completada!%s %sStacks: %s%s\n\n%sSkills en:%s %s%s\n%sSe cargan solas en un repo de su stack. A mano: %s%s\n",
		bold, green, reset, dim, strings.Join(desired.stacks, ", "), reset, bold, reset, strings.Join(where, ", "), repos, dim, strings.Join(skills, " y "), reset)
	// Con npx el paquete corre desde una carpeta temporal: el comando no queda en el PATH si no se instala
	switch status, installed := installGlobalCommand(npm); {
	case status == globalInstalled:
		say("%s✔%s Comando %s%s%s v%s instalado. Chequear la instalación: %s%s doctor%s\n%sSi la terminal no lo reconoce, abrí una nueva. Los demás comandos: %s help%s\n",
			green, reset, cyan, pkgName, reset, installed, cyan, pkgName, reset, dim, pkgName, reset)
	case status == globalMissing:
		say("%sEl comando \"%s\" no quedó instalado (npx no deja el comando): escribirlo a secas da \"no se reconoce\".%s\n  Chequear la instalación:      %s%s doctor%s\n  Dejar el comando %s:   %snpm install -g --allow-git=root %s%s\n%ssync, restore y uninstall se corren igual que doctor.%s\n",
			yellow, pkgName, reset, cyan, installCmd, reset, pkgName, cyan, npmRepo, reset, dim, reset)
	case !opts.dryRun && !inPath(binDir()) && !commandInPath():
		// Binario suelto que no quedó en el PATH: el comando es el que dejó install en su carpeta
		say("%sEl comando quedó en %s. Para escribir \"%s\" a secas en cualquier terminal, sumá %s al PATH.%s\n", dim, binPath(), pkgName, binDir(), reset)
	}
}

// commandInPath dice si escribir `mrydex-ai` a secas encuentra un comando.
func commandInPath() bool {
	_, err := lookExe(pkgName)
	return err == nil
}

func install() {
	banner()
	say("\n%s%s=== %s v%s: skills del equipo para agentes de IA ===%s", bold, magenta, pkgName, pkgVersion, reset)
	logDim("Compatible con Antigravity, Claude Code, Cursor, Windsurf, Copilot & Codex\n")

	cwd := must(os.Getwd())
	// Fuera de un repo git todo se instala global; dentro, además en la raíz del repo.
	repoRoot := getRepoRoot(cwd)
	prev := readState()
	keys, stacksGiven := stacksArg()
	agentArg, agentGiven := argValue("-a", "--agent")
	agentArg = strings.ToLower(agentArg)
	if agentGiven {
		picked := agentList(agentArg)
		for _, name := range picked {
			if !contains(agentNames, name) {
				fail("Agente desconocido: %s. Ver --help.", name)
			}
		}
		if len(picked) == 0 {
			fail("Agente desconocido: %s. Ver --help.", pick(agentArg != "", agentArg, "(vacío)"))
		}
	}

	if customTarget, _ := argValue("-t", "--target"); customTarget != "" {
		installCustomTarget(customTarget, agentArg, keys, cwd)
		return
	}

	if shouldPrompt(stacksGiven || agentArg != "", prev) {
		if keys = askStacks(); keys == nil {
			return
		}
		if agentArg = askAgent(repoRoot); agentArg == "" {
			return
		}
	}

	desired := buildDesired(prev, keys, agentArg, repoRoot)
	apply(desired, prev, true)
	printInstallDone(desired)
}

// Las opciones que siguen a `update` pasan tal cual al `install` de la versión nueva
func update() {
	installArgs := filter(args, func(arg string) bool { return arg != "--dry-run" })
	updated := false
	if launchedByNpm() {
		updated = updateByNpx(installArgs)
	} else {
		updated = updateByRelease(installArgs)
	}
	if !updated {
		fail("No se pudo actualizar. A mano: %s install", installCmd)
	}
}

// Solo lectura: versión de este comando, la de lo instalado y la última publicada (consulta la red cada vez)
func version() {
	prev := readState()
	say("%s%s v%s%s", bold, pkgName, pkgVersion, reset)
	if prev == nil {
		logDim("Sin instalación registrada. Instalar: %s install", pkgName)
	} else if prev.version != pkgVersion {
		logWarn("Lo instalado quedó en v%s. Ponerlo al día: %s install", prev.version, pkgName)
	}
	latest := publishedVersion()
	switch {
	case latest == "":
		logDim("No se pudo consultar la última versión (sin red, sin acceso al repo o consulta apagada).")
	case isNewer(latest, pkgVersion):
		logWarn("Hay una versión nueva: v%s. Actualizar: %s update", latest, pkgName)
	default:
		logOk("Estás en la última versión (publicada: v%s).", latest)
	}
}

// desired es lo instalado, como pedido: lo que reaplica `sync`.
func (state *installState) desired() desiredState {
	return desiredState{stacks: state.stacks, agents: state.agents, repos: state.repos, memory: state.memory, memoryOff: state.memoryOff}
}

func syncInstalled() {
	prev := readState()
	if prev == nil {
		fail("No hay una instalación de %s registrada. Correr primero: %s install", pkgName, pkgName)
	}
	say("\n%s%s=== %s sync ===%s %s%s%s", bold, magenta, pkgName, reset, dim, strings.Join(prev.stacks, ", "), reset)
	apply(prev.desired(), prev, false)
	say("\n%s%s✔ Sincronizado.%s %sHerramientas de terceros (caveman, skills externas, plugins, graphify): %s install%s", bold, green, reset, dim, pkgName, reset)
}

// Con --yes o --dry-run no pregunta; sin terminal no hay a quién preguntar
func confirmUninstall() bool {
	if isYes() || opts.dryRun {
		return true
	}
	if !isTerminal() {
		fail("Sin terminal interactiva: confirmar con --yes.")
	}
	return contains([]string{"s", "si", "sí", "y", "yes"}, strings.ToLower(ask(cyan+"¿Continuar? [s/N]: "+reset)))
}

func uninstall() {
	prev := readState()
	if prev == nil {
		fail("No hay una instalación de %s registrada (%s). Los paquetes anteriores (skills-backend-mrydex, skills-frontend-mrydex) no dejaban estado: no se quitan desde acá.", pkgName, stateDir())
	}
	wanted, given := stacksArg()
	if !given {
		wanted = prev.stacks
	}
	removed := filter(wanted, func(key string) bool { return contains(prev.stacks, key) })
	if len(removed) == 0 {
		fail("Ese stack no está instalado. Instalado: %s", strings.Join(prev.stacks, ", "))
	}
	remaining := filter(prev.stacks, func(key string) bool { return !contains(removed, key) })
	withExternal := has("--all")
	// Sin poder leerlo no se pueden quitar los hooks: borrar el resto los dejaría corriendo sin nada instalado
	if settingsPath := claudeSettingsPath(); exists(settingsPath) && readJSONObject(settingsPath) == nil {
		fail("%s no es JSON válido: no se quitó nada. Corregilo y volvé a correr uninstall.", settingsPath)
	}

	say("\n%s%s=== %s uninstall ===%s", bold, magenta, pkgName, reset)
	remainingNote := ""
	if len(remaining) > 0 {
		remainingNote = " (queda " + strings.Join(remaining, ", ") + ")"
	}
	say("Se quita: %s%s%s%s", bold, strings.Join(labelsOf(removed), ", "), reset, remainingNote)
	say("%sSkills, subagentes, bloque global, hooks y la configuración que agregó este instalador%s.%s", dim, pick(withExternal, ", más skills externas, plugins y context7", ""), reset)
	if !confirmUninstall() {
		say("%sCancelado.%s", yellow, reset)
		return
	}

	desired := prev.desired()
	desired.stacks = remaining
	apply(desired, prev, false)
	if withExternal {
		uninstallExternal(removed, remaining)
	}

	say("\n%s%s✔ %s%s", bold, green, pick(opts.dryRun, "[dry-run] Nada se quitó.", "Desinstalado."), reset)
	logDim("No se tocan: graphify (uv tool uninstall graphifyy / pip uninstall graphifyy), caveman (claude plugin uninstall caveman@caveman)%s.", pick(withExternal, "", ", skills externas y plugins (--all los quita)"))
	// El comando no se quita solo: borrarse a sí mismo mientras corre no es seguro
	if len(remaining) == 0 {
		logDim("Para quitar también el comando %s: borrar %s (y, si lo instalaste con npm, npm uninstall -g %s)", pkgName, binDir(), pkgName)
	}
}

// Skills externas que ya no usa ningún stack instalado; plugins y context7 solo si no queda ninguno
func uninstallExternal(removed, remaining []string) {
	home := homeDir()
	kept := skillNames(externalFor(remaining))
	var ponytail []string
	for _, dir := range []string{".claude", ".agents"} {
		ponytail = append(ponytail, filter(dirNames(filepath.Join(home, dir, "skills")), func(name string) bool { return strings.HasPrefix(name, "ponytail") })...)
	}
	ponytail = unique(ponytail)
	// Sin stacks instalados se quitan las de todos: las de un stack quitado antes sin --all siguen ahí
	from := removed
	if len(remaining) == 0 {
		from = stackKeys
	}
	var names []string
	for _, name := range skillNames(externalFor(from)) {
		switch {
		case contains(kept, name):
		case name == "*":
			names = append(names, ponytail...)
		default:
			names = append(names, name)
		}
	}
	title("Skills externas", fmt.Sprintf("%d a quitar", len(names)))
	if len(names) > 0 {
		removeArgs := removeSkillsArgs(names)
		switch {
		case opts.dryRun:
			logDim("[dry-run] npx %s", strings.Join(removeArgs, " "))
		case runNpx(home, removeArgs...).ok:
			logOk("quitadas: %s", strings.Join(names, ", "))
		default:
			logWarn("no se pudieron quitar. Correr a mano: npx %s", strings.Join(removeArgs, " "))
		}
	}
	if len(remaining) > 0 {
		return
	}
	// Cada plugin está activo con el id del marketplace desde el que se instaló (el oficial cambió de nombre)
	var lines []string
	enabled := readJSONObject(claudeSettingsPath()).Object("enabledPlugins").Keys()
	for _, plugin := range claudePlugins {
		for _, id := range enabled {
			if pluginName(id) == pluginName(plugin.id) {
				lines = append(lines, "claude plugin uninstall "+id+" --scope user")
			}
		}
	}
	if runShell("claude mcp get context7", home).ok {
		lines = append(lines, "claude mcp remove context7 --scope user")
	}
	for _, line := range lines {
		switch {
		case opts.dryRun:
			logDim("[dry-run] %s", line)
		case runShell(line, home).ok:
			logOk("%s", line)
		default:
			logWarn("falló: %s", line)
		}
	}
}

func printSnapshots(snapshots []snapshotInfo) {
	if len(snapshots) == 0 {
		say("Sin snapshots todavía.")
		return
	}
	for _, item := range snapshots {
		say("%s%s%s %sv%s, %d archivos%s", bold, item.id, reset, dim, item.version, len(item.entries), reset)
		for _, entry := range item.entries {
			say("  %s%s: %s%s", dim, pick(entry.existed, "vuelve a como estaba", "se borra (no existía)"), entry.path, reset)
		}
	}
	say("\nRestaurar: %s restore latest | <id>", pkgName)
}

func restore() {
	snapshots := listSnapshots()
	id := firstWord()
	if id == "" || has("--list") {
		printSnapshots(snapshots)
		return
	}
	target := id
	if id == "latest" {
		target = ""
		if len(snapshots) > 0 {
			target = snapshots[0].id
		}
	}
	changed := -1
	if target != "" {
		changed = restoreSnapshot(target)
	}
	if changed < 0 {
		fail("No existe el snapshot %s. Ver: %s restore --list", id, pkgName)
	}
	undo := ""
	if !opts.dryRun {
		undo = finishSnapshot()
	}
	logOk("%sSnapshot %s: %d archivos restaurados", pick(opts.dryRun, "[dry-run] ", ""), target, changed)
	if undo != "" {
		logDim("Estado anterior guardado en el snapshot %s.", undo)
	}
	logDim("restore devuelve tus archivos (settings.json, CLAUDE.md, AGENTS.md, .gitignore...). Las skills y subagentes propios se reponen con: %s sync (o %s install, si habías desinstalado)", pkgName, pkgName)
}

// Prende o apaga el mod del uso del plan. No reinstala nada más: conserva la versión del estado
func usage() {
	action := firstWord()
	if action == "" {
		action = "status"
	}
	if !contains([]string{"on", "off", "status"}, action) {
		fail(`usage: opción desconocida "%s". Usar on | off | status`, action)
	}
	prev := readState()
	if action == "status" {
		say("Uso del plan en Claude Code: %s. Cambiarlo: %s usage on | off", pick(prev != nil && prev.settings.Bool("usageMod"), "activado", "desactivado"), pkgName)
		return
	}
	if prev == nil {
		fail("No hay una instalación de %s registrada. Correr primero: %s install", pkgName, pkgName)
	}
	settingsPath := claudeSettingsPath()
	settings := readJSONObject(settingsPath)
	if settings == nil {
		fail("%s no es JSON válido: no se cambió nada.", settingsPath)
	}
	if !exists(filepath.Dir(settingsPath)) {
		fail("Claude Code no está instalado (falta ~/.claude).")
	}

	isOn := action == "on"
	if isOn {
		enableUsageMod(settings)
	} else {
		disableUsageMod(settings)
	}
	writeJSON(settingsPath, settings)
	prev.settings.Set("usageMod", isOn)
	prev.raw.Set("settings", prev.settings)
	writeStateObject(prev.raw)
	if !opts.dryRun {
		finishSnapshot()
	}
	logOk("%sUso del plan %s. Vale para las sesiones nuevas de Claude Code", pick(opts.dryRun, "[dry-run] ", ""), pick(isOn, "activado", "desactivado"))
}
