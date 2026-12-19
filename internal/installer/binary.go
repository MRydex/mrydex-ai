package installer

// El binario instalado: ~/.mrydex-ai/bin/mrydex-ai. Los hooks de Claude Code y la revisión con evidencia lo
// corren por esa ruta, así no dependen del PATH ni de dónde se haya bajado el que corrió `install`.

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

var exeSuffix = pick(runtime.GOOS == "windows", ".exe", "")

func binDir() string  { return filepath.Join(stateDir(), "bin") }
func binPath() string { return filepath.Join(binDir(), pkgName+exeSuffix) }

// Nombre del binario de esta plataforma en un release
func releaseAsset(version string) string {
	return pkgName + "_" + version + "_" + runtime.GOOS + "_" + runtime.GOARCH + exeSuffix
}

// selfPath es la ruta del binario que está corriendo.
func selfPath() string {
	self := must(os.Executable())
	if resolved, err := filepath.EvalSymlinks(self); err == nil {
		return resolved
	}
	return self
}

// Deja en binPath() una copia del binario que está corriendo. No pasa por el snapshot: no es un archivo de la
// persona y pesa varios megas.
func installBinary() {
	if opts.dryRun {
		return
	}
	self, dest := selfPath(), binPath()
	if samePath(self, dest) {
		return
	}
	content := must(os.ReadFile(self))
	if current, err := os.ReadFile(dest); err == nil && bytes.Equal(current, content) {
		return
	}
	check(os.MkdirAll(binDir(), 0o755))
	write := func(file string) error { return os.WriteFile(file, content, 0o755) }
	if !replaceBinary(dest, write, nil) {
		panic(runError{errors.New("no se pudo dejar el binario en " + dest + ": los hooks y la revisión lo necesitan")})
	}
}

// inPath dice si la carpeta está en el PATH.
func inPath(dir string) bool {
	for _, each := range pathList() {
		if each != "" && samePath(strings.ReplaceAll(each, `"`, ""), dir) {
			return true
		}
	}
	return false
}
