package installer

// Comando `mrydex-ai` en la terminal, `update` y la consulta de la última versión publicada.
//
// Hay dos formas de tener el comando. Con npx (`npx github:MRydex/mrydex-ai`), el lanzador de npm baja el
// binario y lo corre desde una carpeta temporal: `install` deja además el paquete global con npm, y `update`
// vuelve a pasar por npx. Con el binario suelto (install.ps1, install.sh, `go install`), `update` baja el
// binario del último release y corre su `install`.

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/MRydex/mrydex-ai/internal/jsre"
)

var npmRepo = "github:MRydex/" + pkgName

// npm puede quedar esperando a un proxy o a git: no se cuelga el final de install por eso
const npmTimeout = 2 * time.Minute

func npm(args ...string) result {
	return runNpm("npm", command{args: args, timeout: npmTimeout})
}

// El lanzador de npm (bin/mrydex-ai.js) deja esta marca en el entorno
func launchedByNpm() bool { return os.Getenv("MRYDEX_AI_LAUNCHER") == "npm" }

var globalVersion = jsre.Compile(`^\S+ mrydex-ai@(\d+\.\d+\.\d+\S*)`, "m")

var ansiColor = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// Versión global según `npm ls -g --depth=0 mrydex-ai` (línea "+-- mrydex-ai@2.1.4"), o "".
// No sirve probar `mrydex-ai --version`: npx mete su carpeta temporal en el PATH mientras corre el instalador.
func globalVersionOf(npmLsOutput string) string {
	// Con `color=always` (.npmrc o npm_config_color) npm pinta también hacia un pipe: "\x1b[0m`-- \x1b[33mmrydex-ai@2.1.4\x1b[39m"
	plain := ansiColor.ReplaceAllString(npmLsOutput, "")
	if match := globalVersion.FindStringSubmatch(lineEnds(plain)); match != nil {
		return match[1]
	}
	return ""
}

// Resultado de installGlobalCommand
const (
	globalNotNeeded = iota // no corrió por npx, o es --dry-run
	globalMissing          // no quedó: hay que avisar cómo hacerlo a mano
	globalInstalled
)

// Instala el comando global si `install` corrió por npx. Devuelve la versión que quedó instalada.
// run es npm; se inyecta en las pruebas.
func installGlobalCommand(run func(args ...string) result) (status int, version string) {
	if os.Getenv("npm_command") != "exec" {
		return globalNotNeeded, ""
	}
	// --no-external y CI: no se escribe en el npm global sin que alguien lo espere
	if opts.noExternal || os.Getenv("CI") != "" {
		return globalMissing, ""
	}
	// El tag de la versión en ejecución, así el chequeo de versión de doctor queda en verde
	tagged := []string{"install", "-g", "--allow-git=root", npmRepo + "#v" + pkgVersion}
	if opts.dryRun {
		logDim("[dry-run] npm %s", strings.Join(tagged, " "))
		return globalNotNeeded, ""
	}
	installed := func() string { return globalVersionOf(run("ls", "-g", "--depth=0", pkgName).output) }
	current := installed()
	if current == pkgVersion {
		return globalInstalled, current
	}
	replaces := ""
	if current != "" {
		replaces = ", reemplaza la v" + current + " global"
	}
	title("Comando", pkgName+" en la terminal (npm install -g)"+replaces+"...")
	result := run(tagged...)
	// Sin el tag (versión todavía sin publicar): la rama principal
	if !result.ok {
		result = run("install", "-g", "--allow-git=root", npmRepo)
	}
	if !result.ok {
		// Sin salida: npm no contestó y lo cortó el tiempo de espera
		cause := errorTail(result.output)
		if cause == "" {
			cause = pick(result.err != "", result.err, "npm no respondió en 2 minutos")
		}
		logDim("  No se pudo instalar: %s", cause)
		return globalMissing, ""
	}
	// npm sale con 0 también cuando deja el paquete roto (visto: `mrydex-ai@ -> <clon temporal ya borrado>`, sin
	// bin/): sin versión en `npm ls` no se da por instalado
	if version = installed(); version == "" {
		logDim("  npm terminó sin error pero el paquete global no quedó instalado (npm ls -g no lo muestra con su versión)")
		return globalMissing, ""
	}
	return globalInstalled, version
}

// `update` por npx: baja la última versión y corre su `install`, que actualiza lo instalado y reemplaza el comando
// global. Sin límite de tiempo y con la salida en vivo: es una instalación completa y se corta con Ctrl+C.
func updateByNpx(installArgs []string) bool {
	args := append([]string{"-y", "--allow-git=root", npmRepo, "install"}, installArgs...)
	if opts.dryRun {
		logDim("[dry-run] npx %s", strings.Join(args, " "))
		return true
	}
	title("Actualizar", "última versión de "+pkgName+" (npx "+strings.Join(args[2:], " ")+")...")
	result := runNpm("npx", command{args: args, timeout: -1, live: true})
	// La salida ya se vio en vivo: acá solo queda decir por qué npx no arrancó
	if !result.ok && result.err != "" {
		logDim("  %s", result.err)
	}
	return result.ok
}

// De dónde se bajan los binarios de un release. MRYDEX_AI_RELEASE_URL lo cambia en las pruebas.
func releaseURL(version, file string) string {
	base := envOr("MRYDEX_AI_RELEASE_URL", "https://github.com/MRydex/"+pkgName+"/releases/download")
	return strings.TrimRight(base, "/") + "/v" + version + "/" + file
}

// Baja el binario del release `version` a binPath(), verificado contra el SHA-256 de checksums.txt del mismo
// release. Devuelve false con el motivo ya mostrado.
func downloadSelf(version string) bool {
	asset := releaseAsset(version)
	workDir := must(os.MkdirTemp("", pkgName+"-"))
	defer os.RemoveAll(workDir)
	assetPath, sumsPath := filepath.Join(workDir, asset), filepath.Join(workDir, "checksums.txt")
	if !download(releaseURL(version, asset), assetPath) || !download(releaseURL(version, "checksums.txt"), sumsPath) {
		logWarn("No se pudo descargar %s v%s (¿sin red, o el release no trae binario para %s?)", pkgName, version, asset)
		return false
	}
	if !checksumMatches(asset, assetPath, sumsPath) {
		logWarn("El binario descargado no coincide con su SHA-256 publicado: no se instaló")
		return false
	}
	content := must(os.ReadFile(assetPath))
	check(os.MkdirAll(binDir(), 0o755))
	works := func(file string) bool {
		result := command{name: file, args: []string{"--version"}, timeout: time.Minute}.run()
		if strings.TrimSpace(result.stdout) == "v"+version {
			return true
		}
		// Visto con un antivirus corporativo: frena y borra un ejecutable recién bajado que todavía no conoce
		logDim("  El binario bajado no corrió%s. Si lo frenó el antivirus, se puede compilar en la máquina: go install github.com/MRydex/%s/cmd/%s@main",
			pick(result.err != "", " ("+result.err+")", ""), pkgName, pkgName)
		return false
	}
	return replaceBinary(binPath(), func(file string) error { return os.WriteFile(file, content, 0o755) }, works)
}

// `update` con el binario suelto: baja el último release a binPath() y corre su `install`.
func updateByRelease(installArgs []string) bool {
	latest := publishedVersion()
	if latest == "" {
		logWarn("No se pudo consultar la última versión (sin red, sin acceso al repo o consulta apagada).")
		return false
	}
	target := binPath()
	if opts.dryRun {
		logDim("[dry-run] Bajar %s v%s a %s si es más nueva que v%s y correr: %s install %s", pkgName, latest, target, pkgVersion, pkgName, strings.Join(installArgs, " "))
		return true
	}
	if isNewer(latest, pkgVersion) {
		title("Actualizar", pkgName+" v"+pkgVersion+" → v"+latest+"...")
		if !downloadSelf(latest) {
			return false
		}
		logOk("%s v%s en %s", pkgName, latest, target)
		if self := selfPath(); !samePath(self, target) {
			logDim("  El comando que corriste (%s) sigue en v%s: reemplazalo por %s o volvé a instalarlo como lo instalaste", self, pkgVersion, target)
		}
	} else {
		logOk("Ya tenés la última versión (v%s): se reinstala lo que trae", pkgVersion)
		target = selfPath()
	}
	return command{name: target, args: append([]string{"install"}, installArgs...), timeout: -1, live: true}.run().ok
}

// --- Última versión publicada ---
// Para `mrydex-ai version` y `update`. Es la única consulta de versión que queda: ni el comando al terminar ni
// los hooks de los agentes avisan de una versión nueva.

const versionCheckTimeout = 3 * time.Second

var plainVersion = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

func isNewer(remote, local string) bool {
	a, b := strings.Split(remote, "."), strings.Split(local, ".")
	part := func(parts []string, i int) int {
		if i >= len(parts) {
			return 0
		}
		number, _ := strconv.Atoi(parts[i])
		return number
	}
	for i := 0; i < 3; i++ {
		if part(a, i) != part(b, i) {
			return part(a, i) > part(b, i)
		}
	}
	return false
}

var versionTag = jsre.Compile(`refs\/tags\/v(\d+\.\d+\.\d+)$`, "m")

// Versión más alta entre los tags `vX.Y.Z` de la salida de `git ls-remote`, o ""
func highestTag(lsRemoteOutput string) string {
	best := ""
	for _, match := range versionTag.FindAllStringSubmatch(lineEnds(lsRemoteOutput), -1) {
		if isNewer(match[1], best) {
			best = match[1]
		}
	}
	return best
}

// Tags del repo leídos con git, o "" si no se pudo
func latestTag() string {
	result := command{ // usa el git del PATH del usuario a propósito
		name:    "git",
		args:    []string{"ls-remote", "--tags", "--refs", "https://github.com/MRydex/" + pkgName + ".git", "v*"},
		env:     append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never"),
		timeout: versionCheckTimeout * 3,
	}.run()
	return highestTag(result.stdout)
}

// Última versión publicada, o "" si no se pudo leer. `MRYDEX_AI_NO_UPDATE_CHECK=1` apaga la consulta;
// MRYDEX_AI_VERSION_URL cambia de dónde se lee (pruebas, o un release copiado a una carpeta: `file://`). Por npx la última es la de `main`, que es lo que npx
// instala; con el binario solo, la del último release: una versión de `main` sin release todavía no se puede bajar.
func publishedVersion() string {
	if os.Getenv("MRYDEX_AI_NO_UPDATE_CHECK") != "" {
		return ""
	}
	url := "https://github.com/MRydex/" + pkgName + "/releases/latest/download/package.json"
	if launchedByNpm() {
		url = "https://raw.githubusercontent.com/MRydex/" + pkgName + "/main/package.json"
	}
	url = envOr("MRYDEX_AI_VERSION_URL", url)
	var body []byte
	found := false
	if local := localPath(url); local != "" {
		content, err := os.ReadFile(local)
		body, found = content, err == nil
	} else {
		client := &http.Client{Timeout: versionCheckTimeout}
		response, err := client.Get(url)
		if err != nil {
			return ""
		}
		defer response.Body.Close()
		if found = response.StatusCode == http.StatusOK; found {
			if body, err = io.ReadAll(io.LimitReader(response.Body, 1<<20)); err != nil {
				return ""
			}
		}
	}
	latest := ""
	if found {
		var pkg struct{ Version any }
		if json.Unmarshal(body, &pkg) != nil {
			return ""
		}
		latest, _ = pkg.Version.(string)
	} else {
		// Si la lectura pública falla (repo privado: 404), los tags `vX.Y.Z` (los crea `npm version`) se leen con git,
		// que ya tiene las credenciales; sin ellas no pregunta nada y no hay respuesta.
		latest = latestTag()
	}
	// El valor viene de la red y termina en la terminal: solo se acepta un número de versión
	if !plainVersion.MatchString(latest) {
		return ""
	}
	return latest
}
