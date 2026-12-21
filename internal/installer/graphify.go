package installer

// Graphify: instala el CLI (paquete PyPI "graphifyy") con el primer instalador de Python que funcione
// y arma el grafo del repo. Trae uv o el Python oficial si la máquina no tiene ninguno.

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"

	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// Instaladores Python en orden de preferencia para un paquete PyPI
// pip solo con wheels precompilados: con un Python más nuevo que los wheels publicados (ej. 3.15),
// pip intenta compilar tree-sitter / pyyaml y falla sin Visual C++ Build Tools. Así falla rápido y
// pasa a uv, que usa su propio Python 3.13.
var pipArgs = []string{"install", "--upgrade", "--only-binary=:all:"}

func pipInstallArgs(pkg string, prefix ...string) []string {
	return append(append(prefix, pipArgs...), pkg)
}

func uvCandidate(pkg string) command {
	// Python 3.13 propio de uv: el Python del sistema puede ser uno que las dependencias no soportan todavía
	return command{name: "uv", args: []string{"tool", "install", "--upgrade", "--python", "3.13", pkg}}
}

func pipCandidates(pkg string) []command {
	return []command{
		// `pip` a secas va último: en Windows con Smart App Control, `pip.exe` no está firmado y cada intento
		// muestra un aviso de Seguridad de Windows, aunque después se instale bien por `python -m pip`.
		{name: "python", args: pipInstallArgs(pkg, "-m", "pip")},
		{name: "py", args: pipInstallArgs(pkg, "-m", "pip")},
		{name: "python3", args: pipInstallArgs(pkg, "-m", "pip")},
		{name: "pip", args: pipInstallArgs(pkg)},
		uvCandidate(pkg),
	}
}

func uvBinDir() string { return filepath.Join(homeDir(), ".local", "bin") }

// Carpeta donde uv deja sus ejecutables. Se suma al PATH de este proceso: en una PC recién
// preparada todavía no está y `graphify` no se encontraría aunque esté instalado.
func addUvBinToPath() { prependPath(uvBinDir()) }

// uv de la última versión publicada, verificado con el `sha256.sum` del mismo release: un archivo
// corrupto o cambiado en el camino no se instala. Sin curl, wget ni tar del sistema,
// binario estático (musl) en Linux y sin admin. Clave: sistema y arquitectura de Go.
const uvRelease = "https://github.com/astral-sh/uv/releases/latest/download"

var uvTargets = map[string]string{
	"windows-amd64": "x86_64-pc-windows-msvc", "windows-arm64": "aarch64-pc-windows-msvc", "windows-386": "i686-pc-windows-msvc",
	"darwin-amd64": "x86_64-apple-darwin", "darwin-arm64": "aarch64-apple-darwin",
	"linux-amd64": "x86_64-unknown-linux-musl", "linux-arm64": "aarch64-unknown-linux-musl",
	"linux-386": "i686-unknown-linux-musl", "linux-arm": "arm-unknown-linux-musleabihf",
	"linux-riscv64": "riscv64gc-unknown-linux-musl", "linux-ppc64le": "powerpc64le-unknown-linux-gnu",
	"linux-s390x": "s390x-unknown-linux-gnu",
}

// Copia uv y uvx del archivo descargado a binDir; false si no se pudieron extraer
func copyUvBinaries(archivePath, workDir, binDir string) bool {
	if runtime.GOOS == "windows" {
		if !extractZip(archivePath, workDir) {
			return false
		}
		for _, name := range []string{"uv.exe", "uvx.exe"} {
			content, err := os.ReadFile(filepath.Join(workDir, name))
			if err != nil || os.WriteFile(filepath.Join(binDir, name), content, 0o755) != nil {
				return false
			}
		}
		return true
	}
	for _, name := range []string{"uv", "uvx"} {
		content := extractFromTarGz(archivePath, name)
		if content == nil || os.WriteFile(filepath.Join(binDir, name), content, 0o755) != nil {
			return false
		}
	}
	return true
}

// Sin Python ni uv: instala uv en ~/.local/bin (mismo lugar que su instalador oficial), que trae su
// propio Python 3.13.
func bootstrapUv() bool {
	platform := runtime.GOOS + "-" + runtime.GOARCH
	target := uvTargets[platform]
	if target == "" {
		logWarn("uv no publica binario para %s: instalar Python 3.11.5 a 3.14 con pip", platform)
		return false
	}
	archive := "uv-" + target + pick(runtime.GOOS == "windows", ".zip", ".tar.gz")
	workDir := must(os.MkdirTemp("", "uv-"))
	defer os.RemoveAll(workDir)
	archivePath := filepath.Join(workDir, archive)
	sumsPath := filepath.Join(workDir, "sha256.sum")
	if !download(uvRelease+"/"+archive, archivePath) || !download(uvRelease+"/sha256.sum", sumsPath) {
		logWarn("No se pudo descargar uv de GitHub (¿sin red o proxy?)")
		return false
	}
	if !checksumMatches(archive, archivePath, sumsPath) {
		logWarn("uv descargado no coincide con su SHA-256 publicado: no se instaló")
		return false
	}
	check(os.MkdirAll(uvBinDir(), 0o755))
	if !copyUvBinaries(archivePath, workDir, uvBinDir()) {
		return false
	}
	addUvBinToPath()
	ok := runCommand("uv", "--version").ok
	if ok {
		logOk("uv instalado")
	}
	return ok
}

var uvUpdated bool

// Instala un paquete PyPI con el primer instalador que funcione; si no hay uv, lo trae y reintenta.
// Devuelve la salida del último intento fallido para mostrar la causa real.
func pipInstall(pkg string) (ok bool, lastError string) {
	addUvBinToPath()
	// uv se instala solo si falta: si ya está, se actualiza una vez por corrida (falla si vino de otro gestor)
	if !uvUpdated && runCommand("uv", "--version").ok {
		runCommand("uv", "self", "update")
	}
	uvUpdated = true
	attempt := func(candidate command) bool {
		result := candidate.run()
		if !result.ok && jsTrim(result.output) != "" {
			lastError = result.output
		}
		return result.ok
	}
	for _, candidate := range pipCandidates(pkg) {
		if attempt(candidate) {
			return true, lastError
		}
	}
	if !runCommand("uv", "--version").ok && bootstrapUv() && attempt(uvCandidate(pkg)) {
		return true, lastError
	}
	// Por ruta absoluta: `python` a secas puede seguir resolviendo al alias de la Tienda (WindowsApps)
	if pythonDir := installSignedPython(pkg); pythonDir != "" {
		lastError = ""
		if attempt(command{name: filepath.Join(pythonDir, "python.exe"), args: pipInstallArgs(pkg, "-m", "pip")}) {
			return true, lastError
		}
	}
	return false, lastError
}

var officialPythonDir = regexp.MustCompile(`^Python3(\d+)$`)

// Carpeta del Python oficial (por usuario o para todos), o "". Primero el 3.13 que instala winget:
// uno más nuevo puede no tener wheels publicados todavía y pip fallaría con `--only-binary`.
func findOfficialPython() string {
	rank := func(name string) int {
		if name == "Python313" {
			return 1 << 30
		}
		minor, _ := strconv.Atoi(officialPythonDir.FindStringSubmatch(name)[1])
		return minor
	}
	roots := []string{filepath.Join(envOr("LOCALAPPDATA", filepath.Join(homeDir(), "AppData", "Local")), "Programs", "Python")}
	if programFiles := os.Getenv("ProgramFiles"); programFiles != "" {
		roots = append(roots, programFiles)
	}
	for _, root := range roots {
		names := filter(dirNames(root), officialPythonDir.MatchString)
		sort.SliceStable(names, func(i, j int) bool { return rank(names[i]) > rank(names[j]) })
		for _, name := range names {
			if existsIn(root, name, "python.exe") {
				return filepath.Join(root, name)
			}
		}
	}
	return ""
}

var wingetAlreadyThere = jsre.Compile(`already installed|upgrade found|ya está instalado|actualización aplicable`, "i")

// Windows con Smart App Control bloquea el Python que trae uv (no está firmado; "Una directiva de Control de
// aplicaciones bloqueó este archivo", os error 4551). Plan B: el Python oficial (firmado por la PSF) por
// winget, por usuario y sin admin, y se saca el shim roto de uv para que no tape al `graphify` de pip.
func installSignedPython(pkg string) string {
	if runtime.GOOS != "windows" || !runCommand("winget", "--version").ok {
		return ""
	}
	say("  %sInstalando Python 3.13 oficial con winget (el de uv quedó bloqueado o no hay Python)...%s", dim, reset)
	result := runCommand("winget", "install", "--id", "Python.Python.3.13", "-e", "--scope", "user", "--silent",
		"--accept-package-agreements", "--accept-source-agreements", "--disable-interactivity")
	if !result.ok && !wingetAlreadyThere.MatchString(result.output) {
		logWarn("winget no pudo instalar Python: %s", errorTail(result.output))
		return ""
	}
	pythonDir := findOfficialPython()
	if pythonDir == "" {
		logWarn(`winget terminó, pero no hay Python en %%LOCALAPPDATA%%\Programs\Python ni en %%ProgramFiles%% (¿se instaló en el perfil de otro usuario?)`)
		return ""
	}
	// La terminal actual no ve el PATH nuevo: se suman las carpetas de ese Python a este proceso
	prependPath(pythonDir, filepath.Join(pythonDir, "Scripts"))
	runCommand("uv", "tool", "uninstall", pkg)
	logOk("Python oficial instalado en %s", pythonDir)
	return pythonDir
}

// 0 = todavía no se probó en esta corrida
var graphifyReady int

// Por qué no quedó instalado graphify
func installFailureCause(pipOk bool, lastError string, graphifyCheck result) string {
	if pipOk {
		cause := errorTail(graphifyCheck.output)
		if cause == "" {
			cause = "no está en el PATH"
		}
		return "pip instaló el paquete, pero `graphify` no corre: " + cause
	}
	if lastError != "" {
		return errorTail(lastError)
	}
	return "sin pip/python/uv y falló la instalación de uv"
}

// Copias globales de la skill de graphify que `graphify install --platform <clave>` refresca. La de Claude
// Code la escribe `graphify install` a secas.
var graphifyPlatforms = []struct {
	platform string
	dir      []string
}{
	{"agents", []string{".agents", "skills", "graphify"}},
	{"antigravity", []string{".gemini", "config", "skills", "graphify"}},
	{"gemini", []string{".gemini", "skills", "graphify"}},
}

func graphifySkillDirs() []string {
	dirs := []string{filepath.Join(homeDir(), ".claude", "skills", "graphify")}
	for _, each := range graphifyPlatforms {
		dirs = append(dirs, filepath.Join(append([]string{homeDir()}, each.dir...)...))
	}
	return dirs
}

// Lo que `graphify install` escribe en su SKILL.md y contradice el bloque global (§14.5): la descripción
// manda al grafo antes que a grep, y un paso de la extracción grita su regla. Si graphify cambia ese texto,
// el patrón no encuentra nada y el archivo queda como vino.
var graphifySkillPatches = []struct {
	from *regexp.Regexp
	to   string
}{
	{
		jsre.Compile(`^description: .*before any raw file search.*$`, "m"),
		`description: "Turns any input (code, docs, papers, images, videos) into a persistent knowledge graph with god nodes, community detection, and query/path/explain tools. Use when the user asks for a graph or types /graphify, and for flow or structure questions with no known name to search for; a lookup by name goes to a plain text search first."`,
	},
	{
		jsre.Compile(`^\*\*MANDATORY: You MUST use the Agent tool here\..*\*\*$`, "m"),
		"Use the Agent tool here: reading the files yourself one by one is 5-10x slower.",
	},
}

func patchGraphifySkill(text string) string {
	for _, patch := range graphifySkillPatches {
		// Las posiciones se buscan con los fines de línea normalizados y valen para el texto original
		if match := patch.from.FindStringIndex(lineEnds(text)); match != nil {
			text = text[:match[0]] + patch.to + text[match[1]:]
		}
	}
	return text
}

// `graphify install` reescribe su SKILL.md entero: el parche va después de cada install.
func patchGraphifySkills() {
	for _, dir := range graphifySkillDirs() {
		if file := filepath.Join(dir, "SKILL.md"); exists(file) {
			writeTextSafe(file, patchGraphifySkill(string(must(os.ReadFile(file)))))
		}
	}
}

// Instala o actualiza el CLI de graphify (paquete PyPI "graphifyy") y su skill global.
func ensureGraphifyCli() bool {
	if graphifyReady != 0 {
		return graphifyReady > 0
	}
	graphifyReady = -1

	say("\n%s%sGraphify:%s instalando/actualizando el CLI...", bold, cyan, reset)
	if opts.dryRun {
		say("%s[dry-run] pip install --upgrade graphifyy && graphify install%s", dim, reset)
		graphifyReady = 1
		return true
	}

	pipOk, lastError := pipInstall("graphifyy")
	graphifyCheck := runCommand("graphify", "--help")
	if !graphifyCheck.ok {
		// Con pip en verde el error viejo de otro intento confunde: se muestra por qué no corre `graphify`
		say("  %s⚠ No se pudo instalar graphify%s: %s", yellow, reset, installFailureCause(pipOk, lastError, graphifyCheck))
		say("  %sInstalar a mano: Python 3.13 oficial (python.org o winget install Python.Python.3.13) y correr: pip install graphifyy && graphify install%s", dim, reset)
		return false
	}

	runCommand("graphify", "install")
	// `graphify install` solo refresca el agente detectado: las otras copias globales quedan viejas.
	for _, each := range graphifyPlatforms {
		if existsIn(homeDir(), each.dir...) {
			runCommand("graphify", "install", "--platform", each.platform)
		}
	}
	patchGraphifySkills()
	say("  %s✔%s graphify listo", green, reset)
	graphifyReady = 1
	return true
}

var rebuiltNodes = regexp.MustCompile(`Rebuilt: (\d+) nodes`)

// Infraestructura graphify de la skill (§14.5): hooks git y grafo inicial. Sin integración por agente.
func setupGraphifyProject(projectRoot string) {
	if !ensureGraphifyCli() {
		return
	}

	hadGitattributes := existsIn(projectRoot, ".gitattributes")
	say("\n%s%sGraphify en el proyecto:%s %s%s%s", bold, cyan, reset, dim, projectRoot, reset)
	// Solo hooks git (reconstruyen el grafo sin LLM). Sin `graphify <agente> install` ni `--strict`: la regla la
	// traen la skill y los templates; el hook `hook-guard` sumaba 130-180 tokens a cada tool call (§14.5).
	if opts.dryRun {
		say("%s[dry-run] graphify hook install%s", dim, reset)
		say("%s[dry-run] graphify update .%s", dim, reset)
		return
	}
	hooksOk := runIn(projectRoot, "graphify", "hook", "install").ok
	say("  %s%s hooks git", pick(hooksOk, green+"✔", yellow+"⚠"), reset)

	// Ignorar lo generado antes de armar el grafo, así no indexa los archivos de los agentes
	if !hadGitattributes && existsIn(projectRoot, ".gitattributes") {
		ensureAiGitignore(projectRoot, ".gitattributes")
	} else {
		ensureAiGitignore(projectRoot)
	}

	build := runIn(projectRoot, "graphify", "update", ".")
	if nodes := rebuiltNodes.FindStringSubmatch(build.output); build.ok && nodes != nil {
		say("  %s✔%s grafo armado: %s nodos (sin LLM)", green, reset, nodes[1])
	} else {
		say("  %s⚠%s No se pudo armar el grafo. Correr a mano: graphify update .", yellow, reset)
	}
}
