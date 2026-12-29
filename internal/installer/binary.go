package installer

// The installed binary: ~/.mrydex-ai/bin/mrydex-ai. Claude Code hooks and the evidence-based review
// run it by that path, so they do not depend on PATH or on where the one that ran `install` was downloaded.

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

// Name of this platform's binary in a release
func releaseAsset(version string) string {
	return pkgName + "_" + version + "_" + runtime.GOOS + "_" + runtime.GOARCH + exeSuffix
}

// selfPath is the path of the running binary.
func selfPath() string {
	self := must(os.Executable())
	if resolved, err := filepath.EvalSymlinks(self); err == nil {
		return resolved
	}
	return self
}

// Leaves in binPath() a copy of the running binary. It does not go through the snapshot: it is not a file of the
// person and it weighs several megabytes.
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
		panic(runError{errors.New("could not place the binary in " + dest + ": the hooks and the review need it")})
	}
}

// inPath says whether the folder is in the PATH.
func inPath(dir string) bool {
	for _, each := range pathList() {
		if each != "" && samePath(strings.ReplaceAll(each, `"`, ""), dir) {
			return true
		}
	}
	return false
}
