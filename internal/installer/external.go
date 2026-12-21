package installer

// Código de terceros: caveman, skills externas, plugins de Claude Code y el MCP context7.
// Nada de esto corre con `--no-external` ni en `sync`.

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// Ruta al proxy de Headroom que dejaban versiones anteriores del instalador
const legacyHeadroomURL = "http://127.0.0.1:8787"

// Caveman: la skill sola no alcanza (medido: +33% de palabras sin el plugin). Se usa el instalador
// oficial, que detecta los agentes; en un repo, --with-init deja reglas siempre activas.
const cavemanPkg = "github:JuliusBrussee/caveman"

type claudePlugin struct {
	id string
	// Repo del marketplace; "" para el oficial (ya conocido por Claude Code)
	repo string
}

func pluginName(id string) string { name, _, _ := strings.Cut(id, "@"); return name }
func pluginMarketplace(id string) string {
	_, marketplace, _ := strings.Cut(id, "@")
	return marketplace
}

func pluginIDs(plugins []claudePlugin) []string {
	ids := make([]string, len(plugins))
	for i, plugin := range plugins {
		ids[i] = plugin.id
	}
	return ids
}

func warnLine(format string, args ...any) { say("  "+yellow+"⚠"+reset+" "+format, args...) }

// Activa plugins de Claude Code desde settings.json: Claude Code los instala al arrancar.
func enableClaudePlugins(plugins []claudePlugin) {
	if !exists(rootOf("claude")) {
		return
	}
	settingsPath := claudeSettingsPath()
	settings := readJSONObject(settingsPath)
	if settings == nil {
		warnLine("~/.claude/settings.json no es JSON válido: no se activaron plugins")
		return
	}
	// Un plugin ya activo desde otro marketplace no se duplica (mismo nombre antes de '@')
	enabledNames := map[string]bool{}
	enabled := settings.Object("enabledPlugins")
	for _, key := range enabled.Keys() {
		if enabled.Value(key) == true {
			enabledNames[pluginName(key)] = true
		}
	}
	var missing []claudePlugin
	for _, plugin := range plugins {
		if !enabledNames[pluginName(plugin.id)] {
			missing = append(missing, plugin)
		}
	}
	if len(missing) == 0 {
		return
	}
	marketplaces := childObject(settings, "extraKnownMarketplaces")
	enabled = childObject(settings, "enabledPlugins")
	for _, plugin := range missing {
		if marketplace := pluginMarketplace(plugin.id); plugin.repo != "" && marketplaces.Value(marketplace) == nil {
			// Mismo formato que `claude plugin marketplace add`: si difiere, el CLI rechaza el marketplace
			marketplaces.Set(marketplace, jsonx.Obj("source", jsonx.Obj("source", "github", "repo", plugin.repo)))
		}
		enabled.Set(plugin.id, true)
	}
	writeJSON(settingsPath, settings)
	logOk("Claude Code: %s activado en ~/.claude/settings.json", strings.Join(pluginIDs(missing), ", "))
}

var (
	cavemanDetected = regexp.MustCompile(`→ ([^\n\r\x{2028}\x{2029}]+?) detected`)
	cavemanNpxLine  = jsre.Compile(`^[ \t]*\$ npx (.+)$`, "m")
	cavemanSource   = regexp.MustCompile(`^JuliusBrussee/caveman(?:[@#][\w.-]+)?$`)
	spaces          = jsre.Compile(`\s+`, "")
)

func installCaveman(repoRoots []string) {
	say("\n%s%sCaveman:%s instalando el plugin para los agentes detectados...", bold, cyan, reset)
	// --no-hooks: en Claude Code los hooks los trae el plugin; sumarlos en settings.json los duplica
	// --allow-git=root: npm 12 no baja de un origen git por defecto (EALLOWGIT); npm 10 y 11 ignoran el flag
	base := []string{"-y", "--allow-git=root", cavemanPkg, "--", "--non-interactive", "--no-color", "--no-hooks"}
	withInit := append(append([]string{}, base...), "--with-init")
	if opts.dryRun {
		say("%s[dry-run] npx %s%s", dim, strings.Join(base, " "), reset)
		for _, root := range repoRoots {
			say("%s[dry-run] (en %s) npx %s%s", dim, root, strings.Join(withInit, " "), reset)
		}
		return
	}

	global := runNpx(homeDir(), base...)
	var agents []string
	for _, match := range cavemanDetected.FindAllStringSubmatch(global.output, -1) {
		agents = append(agents, match[1])
	}
	globalOk := global.ok
	if !globalOk {
		// En Windows el instalador de caveman no logra lanzar sus propios `npx skills add`:
		// se reintentan directo los mismos comandos que listó.
		ran := 0
		globalOk = true
		for _, match := range cavemanNpxLine.FindAllStringSubmatch(lineEnds(global.output), -1) {
			args := filter(spaces.Split(jsTrim(match[1]), -1), func(arg string) bool { return arg != "-y" })
			if len(args) < 3 || args[0] != "skills" || args[1] != "add" || !cavemanSource.MatchString(args[2]) {
				continue
			}
			ran++
			globalOk = globalOk && runNpx(homeDir(), append([]string{"-y", skillsCLI}, args[1:]...)...).ok
		}
		globalOk = globalOk && ran > 0
	}
	if globalOk {
		detected := "sin agentes detectados"
		if len(agents) > 0 {
			detected = strings.Join(agents, ", ")
		}
		logOk("caveman global: %s", detected)
	} else {
		warnLine("caveman global falló. Correr a mano: npx -y --allow-git=root %s", cavemanPkg)
	}
	// Si el instalador oficial no encuentra el CLI `claude`, se activa el plugin desde settings.json
	enableClaudePlugins([]claudePlugin{{id: "caveman@caveman", repo: "JuliusBrussee/caveman"}})

	for _, root := range repoRoots {
		if runNpx(root, withInit...).ok {
			logOk("caveman: reglas siempre activas en %s", root)
		} else {
			warnLine("caveman --with-init falló en %s", root)
		}
	}
}

// Sin enlaces: uno dentro de un repo de terceros puede apuntar a cualquier archivo de la máquina
func copyWithoutLinks(source, dest string) error {
	return copyTree(source, dest, func(path string, entry fs.DirEntry) bool { return isSymlink(path) })
}

// Posiciones donde empieza una línea, como las ve `^` con la opción `m` de JavaScript
func lineStarts(text string) []int {
	starts := []int{0}
	normalized := lineEnds(text)
	for i := 0; i < len(normalized); i++ {
		if normalized[i] == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

// findAtLineStart busca la primera línea donde la regla (anclada con \A) coincide desde su comienzo.
func findAtLineStart(rule *regexp.Regexp, text string) []int {
	for _, start := range lineStarts(text) {
		if match := rule.FindStringSubmatchIndex(text[start:]); match != nil {
			for i := range match {
				if match[i] >= 0 {
					match[i] += start
				}
			}
			return match
		}
	}
	return nil
}

// Espacio de JavaScript que no es fin de línea (`[^\S\r\n]`)
const blank = `[\t\x0b\f \x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}]`

var (
	frontmatterBlock = regexp.MustCompile(`\A---\r?\n(?s:.*?)\r?\n---`)
	noModelFlag      = jsre.Compile(`^disable-model-invocation:\s*true[ \t]*\r?\n`, "")
	descriptionTitle = regexp.MustCompile(`\A## Description(?:` + blank + `*\r?\n)+([^\r\n]+)`)
)

// Skills que su autor marcó solo para `/nombre` (`disable-model-invocation: true`): el agente no las ve en su
// listado ni las puede cargar solo. Se quita la marca en la copia instalada, así todas las skills que trae
// el paquete quedan usables por el agente. Devuelve las que cambió.
func enableModelInvocation(names []string) []string {
	var enabled []string
	for _, name := range names {
		for _, dir := range []string{".agents", ".claude"} {
			file := filepath.Join(homeDir(), dir, "skills", name, "SKILL.md")
			content, err := os.ReadFile(file)
			if err != nil {
				continue
			}
			text := string(content)
			frontmatter := frontmatterBlock.FindString(text)
			if frontmatter == "" {
				continue
			}
			match := findAtLineStart(noModelFlag, frontmatter)
			if match == nil {
				continue
			}
			check(os.WriteFile(file, []byte(frontmatter[:match[0]]+frontmatter[match[1]:]+text[len(frontmatter):]), 0o644))
			enabled = append(enabled, name)
		}
	}
	return unique(enabled)
}

// `skills add` sale con 0 aunque saltee una skill: pasa cuando el repo de origen publica el SKILL.md sin
// frontmatter. Esas se copian desde un clon con un frontmatter mínimo (nombre de la carpeta y el párrafo
// de "## Description"), así el agente las lista y las puede cargar. Devuelve las que quedaron instaladas.
func installWithoutFrontmatter(repo, ref string, names []string) []string {
	tmp := must(os.MkdirTemp("", "skills-src-"))
	defer os.RemoveAll(tmp)
	// El mismo commit fijado que `skills add`: un clon de HEAD traería código sin revisar
	git := func(args ...string) bool { return runCommand("git", append([]string{"-C", tmp}, args...)...).ok }
	if !(git("init", "--quiet") && git("fetch", "--depth", "1", "--quiet", "https://github.com/"+repo+".git", ref) && git("checkout", "--quiet", "FETCH_HEAD")) {
		warnLine("%s: no se pudo bajar el commit %s (¿se borró del repo?)", repo, ref[:7])
		return nil
	}
	// Carpeta de cada skill del clon, por nombre
	sources := map[string]string{}
	check(filepath.WalkDir(tmp, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && entry.Name() == "SKILL.md" {
			sources[filepath.Base(filepath.Dir(path))] = filepath.Dir(path)
		}
		return err
	}))
	var installed []string
	for _, name := range names {
		source, ok := sources[name]
		if !ok || isSymlink(filepath.Join(source, "SKILL.md")) {
			continue
		}
		text := string(must(os.ReadFile(filepath.Join(source, "SKILL.md"))))
		match := findAtLineStart(descriptionTitle, text)
		if strings.HasPrefix(text, "---") || match == nil {
			continue
		}
		description := jsTrim(text[match[2]:match[3]])
		if description == "" {
			continue
		}
		for _, dir := range []string{".agents", ".claude"} {
			if !existsIn(homeDir(), dir) {
				continue
			}
			dest := filepath.Join(homeDir(), dir, "skills", name)
			check(copyWithoutLinks(source, dest))
			check(os.WriteFile(filepath.Join(dest, "SKILL.md"), []byte("---\nname: "+name+"\ndescription: "+jsonx.Quote(description)+"\n---\n\n"+text), 0o644))
		}
		installed = append(installed, name)
	}
	return installed
}

// Informa qué skills de un repo quedaron instaladas, copiadas sin frontmatter o sin instalar
func reportRepoSkills(source pinnedSource) {
	isInstalled := func(name string) bool {
		return name == "*" || existsIn(homeDir(), ".agents", "skills", name, "SKILL.md") || existsIn(homeDir(), ".claude", "skills", name, "SKILL.md")
	}
	skipped := filter(source.skills, func(name string) bool { return !isInstalled(name) })
	var copied []string
	if len(skipped) > 0 {
		copied = installWithoutFrontmatter(source.repo, source.ref, skipped)
	}
	missing := filter(skipped, func(name string) bool { return !contains(copied, name) })
	logOk("%s: %s", source.repo, strings.Join(filter(source.skills, func(name string) bool { return !contains(missing, name) }), ", "))
	if len(copied) > 0 {
		say("  %s%s: %d sin frontmatter en el origen, copiadas con uno mínimo (%s)%s", dim, source.repo, len(copied), strings.Join(copied, ", "), reset)
	}
	// En Windows, Defender puede poner en cuarentena un SKILL.md con payloads de ejemplo (falso positivo).
	// No se agregan exclusiones (regla §11.9 / §15.15): se dice dónde mirar y el usuario decide.
	if len(missing) > 0 {
		antivirus := pick(runtime.GOOS == "windows", ". Si fue el antivirus: Seguridad de Windows > Protección contra virus y amenazas > Historial de protección", "")
		warnLine("%s: no se instalaron %s%s", source.repo, strings.Join(missing, ", "), antivirus)
	}
	if enabled := enableModelInvocation(source.skills); len(enabled) > 0 {
		say("  %s%s: el agente ya puede cargar solo %s (venían solo para /nombre)%s", dim, source.repo, strings.Join(enabled, ", "), reset)
	}
}

func installRepoSkills(source pinnedSource) {
	args := append([]string{"-y", skillsCLI, "add", source.repo + "#" + source.ref, "--global", "--yes", "--skill"}, source.skills...)
	if opts.dryRun {
		say("%s[dry-run] npx %s%s", dim, strings.Join(args, " "), reset)
		return
	}
	if runNpx(homeDir(), args...).ok {
		reportRepoSkills(source)
	} else {
		warnLine("%s falló. Correr a mano: npx %s. Si vuelve a fallar, el commit fijado %s ya no está en el repo: avisar en github.com/MRydex/mrydex-ai", source.repo, strings.Join(args, " "), source.ref[:7])
	}
}

func removeSkillsArgs(names []string) []string {
	return append(append([]string{"-y", skillsCLI, "remove"}, names...), "--global", "--yes")
}

func installExternalSkills(sources []pinnedSource) {
	say("\n%s%sSkills externas:%s instalando el commit revisado de cada repo (global)...", bold, cyan, reset)
	for _, source := range sources {
		installRepoSkills(source)
	}
	removeArgs := removeSkillsArgs(unusedSkills)
	if opts.dryRun {
		say("%s[dry-run] npx %s%s", dim, strings.Join(removeArgs, " "), reset)
	} else if runNpx(homeDir(), removeArgs...).ok {
		logOk("sin skills que no se usan: %s", strings.Join(unusedSkills, ", "))
	}
}

// Plugins solo de Claude Code (sin equivalente como skill suelta).
// claude-mem quedó afuera: su memoria hosteada es paga y, sin suscripción, gasta tokens del plan.
var claudePlugins = []claudePlugin{
	{id: "claude-code-setup@claude-plugins-official"},
	// Escaneo profundo de vulnerabilidades del código propio, con verificación de cada hallazgo
	{id: "claude-security@claude-plugins-official"},
}

// Headroom de versiones anteriores fuera de settings.json (MCP, variables de usuario, tarea programada).
// La variable de usuario ANTHROPIC_BASE_URL al proxy sigue desviando cada sesión aunque settings.json esté
// limpio, y la tarea relanza el proxy cada 2 min. El plugin y su marketplace se desinstalan acá; si el CLI falla,
// applyClaudeSettings (claude.go) igual los saca de settings.json.
func removeLegacyHeadroom() {
	home := homeDir()
	if runCommand("headroom", "--version").ok {
		runCommand("headroom", "install", "remove", "--profile", "init-user")
		runCommand("headroom", "unwrap", "claude")
	}
	if runShell("claude mcp get headroom", home).ok {
		runShell("claude mcp remove headroom --scope user", home)
	}
	runShell("claude plugin uninstall headroom@headroom-marketplace --scope user", home)
	runShell("claude plugin marketplace remove headroom-marketplace", home)
	if runtime.GOOS == "windows" {
		script := strings.Join([]string{
			"[Environment]::GetEnvironmentVariables('User').Keys | Where-Object { $_ -like 'HEADROOM_*' } | ForEach-Object { [Environment]::SetEnvironmentVariable($_, $null, 'User') }",
			"if ([Environment]::GetEnvironmentVariable('ANTHROPIC_BASE_URL', 'User') -eq '" + legacyHeadroomURL + "') { [Environment]::SetEnvironmentVariable('ANTHROPIC_BASE_URL', $null, 'User') }",
			"Unregister-ScheduledTask -TaskName 'headroom-init-user-health' -Confirm:$false -ErrorAction SilentlyContinue",
		}, "; ")
		runCommand("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	}
	logOk("Claude Code: restos de Headroom quitados (cerrar el editor y la terminal para que tome las variables)")
}

// Deja el CLI `claude` instalado y actualizado; devuelve si quedó disponible
func ensureClaudeCli() bool {
	home := homeDir()
	works := func() bool { return runShell("claude --version", "").ok }
	if works() {
		runShell("claude update", home)
	}
	// npm 12 no corre el postinstall sin aprobación y el CLI queda sin su binario nativo ("claude native
	// binary not installed"). Se aprueba solo este paquete; npm 10 y 11 aceptan el flag. Un `claude update`
	// por npm 12 lo vuelve a romper (doc de Claude Code, "Fix an npm 12 install"): se reinstala después.
	if !works() {
		runNpm("npm", command{args: []string{"install", "-g", "--allow-scripts=@anthropic-ai/claude-code", "@anthropic-ai/claude-code"}, dir: home})
	}
	// Con esa versión ya en disco npm no reinstala ni corre el postinstall: se corre a mano
	if !works() {
		root := runNpm("npm", command{args: []string{"root", "-g"}, dir: home})
		script := filepath.Join(lastLine(root.output), "@anthropic-ai", "claude-code", "install.cjs")
		if root.ok && exists(script) {
			runIn(home, nodePath(), script)
		}
	}
	return works()
}

func installOneClaudePlugin(plugin claudePlugin) {
	home := homeDir()
	official := plugin.repo == ""
	if !official {
		runShell("claude plugin marketplace add "+plugin.repo, home)
	}
	install := runShell("claude plugin install "+plugin.id+" --scope user", home)
	// Versiones nuevas de Claude Code renombraron el marketplace oficial
	if !install.ok && official {
		install = runShell("claude plugin install "+pluginName(plugin.id)+"@anthropic-plugin-directory --scope user", home)
	}
	// El directorio integrado no lista todos los plugins oficiales (claude-security falta en una instalación
	// nueva): el marketplace del repo oficial sí
	if !install.ok && official {
		runShell("claude plugin marketplace add anthropics/claude-plugins-official", home)
		install = runShell("claude plugin install "+plugin.id+" --scope user", home)
	}
	if !install.ok {
		warnLine("%s falló: %s", plugin.id, lastLine(install.output))
		return
	}
	// `install` sobre un plugin ya instalado no lo actualiza
	runShell("claude plugin update "+plugin.id+" --scope user", home)
	logOk("Claude Code: plugin %s", plugin.id)
}

const context7URL = "https://mcp.context7.com/mcp"

// Context7: docs vigentes de librerías por MCP (gratis, sin API key). Paso 2 de §14.2.
func installContext7() {
	if runShell("claude mcp get context7", homeDir()).ok {
		logOk("Claude Code: MCP context7 ya instalado")
		return
	}
	mcp := runShell("claude mcp add --transport http --scope user context7 "+context7URL, homeDir())
	if mcp.ok {
		logOk("Claude Code: MCP context7")
	} else {
		warnLine("context7 falló: %s", lastLine(mcp.output))
	}
}

// Plugins con el CLI de Claude Code, que los descarga en el momento: activarlos solo en settings.json
// puede dejarlos registrados sin descargar.
func installClaudePlugins() {
	if !exists(rootOf("claude")) {
		return
	}
	if !ensureClaudeCli() {
		warnLine("sin CLI de Claude Code: plugins activados en settings.json (se descargan al reiniciar)")
		enableClaudePlugins(claudePlugins)
		return
	}
	// Un plugin ya activo desde otro marketplace no se duplica (mismo nombre antes de '@', otro id).
	// El mismo id se reinstala igual: puede estar activo sin descargar.
	// Sin settings.json válido no hay plugins previos que respetar
	enabled := readJSONObject(claudeSettingsPath()).Object("enabledPlugins")
	fromOtherMarketplace := func(id string) bool {
		for _, key := range enabled.Keys() {
			if enabled.Value(key) == true && key != id && pluginName(key) == pluginName(id) {
				return true
			}
		}
		return false
	}
	runShell("claude plugin marketplace update", homeDir())
	for _, plugin := range claudePlugins {
		if !fromOtherMarketplace(plugin.id) {
			installOneClaudePlugin(plugin)
		}
	}

	if enabled.Value("caveman@caveman") == true {
		runShell("claude plugin update caveman@caveman --scope user", homeDir())
	}
	installContext7()
}

// CLIs de npm que alguna skill necesita para funcionar (agent-browser: Chromium no se baja acá, pesa;
// lo trae `agent-browser install` al usarla). Sin versión fija: cada corrida deja la última.
func installNpmGlobals(names []string) {
	for _, name := range names {
		switch {
		case opts.dryRun:
			say("%s[dry-run] npm install -g %s%s", dim, name, reset)
		case runNpm("npm", command{args: []string{"install", "-g", name}, dir: homeDir()}).ok:
			logOk("CLI %s", name)
		case runShell(name+" --version", homeDir()).ok:
			logOk("CLI %s ya instalada (no se pudo actualizar: npm install -g %s)", name, name)
		default:
			warnLine("CLI %s falló. Correr a mano: npm install -g %s", name, name)
		}
	}
}
