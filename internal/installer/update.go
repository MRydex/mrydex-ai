package installer

// `mrydex-ai` command in the terminal, `update` and the lookup of the latest published version.
//
// There are two ways to have the command. With npx (`npx github:MRydex/mrydex-ai`), the npm launcher downloads the
// binary and runs it from a temporary folder: `install` also leaves the package global with npm, and `update`
// goes through npx again. With the standalone binary (install.ps1, install.sh, `go install`), `update` downloads the
// latest release binary and runs its `install`.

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

// npm may be left waiting on a proxy or git: the end of install does not hang because of that
const npmTimeout = 2 * time.Minute

func npm(args ...string) result {
	return runNpm("npm", command{args: args, timeout: npmTimeout})
}

// The npm launcher (bin/mrydex-ai.js) leaves this marker in the environment
func launchedByNpm() bool { return os.Getenv("MRYDEX_AI_LAUNCHER") == "npm" }

var globalVersion = jsre.Compile(`^\S+ mrydex-ai@(\d+\.\d+\.\d+\S*)`, "m")

var ansiColor = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// Global version according to `npm ls -g --depth=0 mrydex-ai` (line "+-- mrydex-ai@2.1.4"), or "".
// Testing `mrydex-ai --version` does not work: npx puts its temporary folder on the PATH while the installer runs.
func globalVersionOf(npmLsOutput string) string {
	// With `color=always` (.npmrc or npm_config_color) npm paints also toward a pipe: "\x1b[0m`-- \x1b[33mmrydex-ai@2.1.4\x1b[39m"
	plain := ansiColor.ReplaceAllString(npmLsOutput, "")
	if match := globalVersion.FindStringSubmatch(lineEnds(plain)); match != nil {
		return match[1]
	}
	return ""
}

// Result of installGlobalCommand
const (
	globalNotNeeded = iota // did not run through npx, or it is --dry-run
	globalMissing          // not left there: a notice on how to do it by hand is needed
	globalInstalled
)

// Installs the global command if `install` ran through npx. Returns the version that was left installed.
// run is npm; it is injected in the tests.
func installGlobalCommand(run func(args ...string) result) (status int, version string) {
	if os.Getenv("npm_command") != "exec" {
		return globalNotNeeded, ""
	}
	// --no-external and CI: the global npm is not written to unless someone expects it
	if opts.noExternal || os.Getenv("CI") != "" {
		return globalMissing, ""
	}
	// The tag of the running version, so doctor's version check stays green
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
		replaces = ", replaces the global v" + current
	}
	title("Command", pkgName+" in the terminal (npm install -g)"+replaces+"...")
	result := run(tagged...)
	// Without the tag (version not published yet): the main branch
	if !result.ok {
		result = run("install", "-g", "--allow-git=root", npmRepo)
	}
	if !result.ok {
		// No output: npm did not answer and the timeout cut it
		cause := errorTail(result.output)
		if cause == "" {
			cause = pick(result.err != "", result.err, "npm did not answer in 2 minutes")
		}
		logDim("  Could not install: %s", cause)
		return globalMissing, ""
	}
	// npm exits with 0 even when it leaves the package broken (seen: `mrydex-ai@ -> <clon temporal ya borrado>`, without
	// bin/): without a version in `npm ls` it is not considered installed
	if version = installed(); version == "" {
		logDim("  npm finished without error but the global package was not left installed (npm ls -g does not show it with its version)")
		return globalMissing, ""
	}
	return globalInstalled, version
}

// `update` through npx: downloads the latest version and runs its `install`, which updates what is installed and replaces the global
// command. Without a time limit and with live output: it is a full installation and is cut with Ctrl+C.
func updateByNpx(installArgs []string) bool {
	args := append([]string{"-y", "--allow-git=root", npmRepo, "install"}, installArgs...)
	if opts.dryRun {
		logDim("[dry-run] npx %s", strings.Join(args, " "))
		return true
	}
	title("Update", "latest version of "+pkgName+" (npx "+strings.Join(args[2:], " ")+")...")
	result := runNpm("npx", command{args: args, timeout: -1, live: true})
	// The output was already seen live: here it only remains to say why npx did not start
	if !result.ok && result.err != "" {
		logDim("  %s", result.err)
	}
	return result.ok
}

// Where the binaries of a release are downloaded from. MRYDEX_AI_RELEASE_URL changes it in the tests.
func releaseURL(version, file string) string {
	base := envOr("MRYDEX_AI_RELEASE_URL", "https://github.com/MRydex/"+pkgName+"/releases/download")
	return strings.TrimRight(base, "/") + "/v" + version + "/" + file
}

// Downloads the binary of release `version` to binPath(), verified against the SHA-256 of checksums.txt of the same
// release. Returns false with the reason already shown.
func downloadSelf(version string) bool {
	asset := releaseAsset(version)
	workDir := must(os.MkdirTemp("", pkgName+"-"))
	defer os.RemoveAll(workDir)
	assetPath, sumsPath := filepath.Join(workDir, asset), filepath.Join(workDir, "checksums.txt")
	if !download(releaseURL(version, asset), assetPath) || !download(releaseURL(version, "checksums.txt"), sumsPath) {
		logWarn("Could not download %s v%s (no network, or the release has no binary for %s)", pkgName, version, asset)
		return false
	}
	if !checksumMatches(asset, assetPath, sumsPath) {
		logWarn("The downloaded binary does not match its published SHA-256: not installed")
		return false
	}
	content := must(os.ReadFile(assetPath))
	check(os.MkdirAll(binDir(), 0o755))
	works := func(file string) bool {
		result := command{name: file, args: []string{"--version"}, timeout: time.Minute}.run()
		if strings.TrimSpace(result.stdout) == "v"+version {
			return true
		}
		// Seen with a corporate antivirus: it stops and deletes a just-downloaded executable that it does not know yet
		logDim("  The downloaded binary did not run%s. If the antivirus stopped it, it can be built on this machine: go install github.com/MRydex/%s/cmd/%s@main",
			pick(result.err != "", " ("+result.err+")", ""), pkgName, pkgName)
		return false
	}
	return replaceBinary(binPath(), func(file string) error { return os.WriteFile(file, content, 0o755) }, works)
}

// `update` with the standalone binary: downloads the latest release to binPath() and runs its `install`.
func updateByRelease(installArgs []string) bool {
	latest := publishedVersion()
	if latest == "" {
		logWarn("Could not check the latest version (no network, no access to the repo or check turned off).")
		return false
	}
	target := binPath()
	if opts.dryRun {
		logDim("[dry-run] Download %s v%s to %s if it is newer than v%s and run: %s install %s", pkgName, latest, target, pkgVersion, pkgName, strings.Join(installArgs, " "))
		return true
	}
	if isNewer(latest, pkgVersion) {
		title("Update", pkgName+" v"+pkgVersion+" → v"+latest+"...")
		if !downloadSelf(latest) {
			return false
		}
		logOk("%s v%s in %s", pkgName, latest, target)
		if self := selfPath(); !samePath(self, target) {
			logDim("  The command you ran (%s) is still at v%s: replace it with %s or install it again the way you installed it", self, pkgVersion, target)
		}
	} else {
		logOk("You already have the latest version (v%s): what it brings is reinstalled", pkgVersion)
		target = selfPath()
	}
	return command{name: target, args: append([]string{"install"}, installArgs...), timeout: -1, live: true}.run().ok
}

// --- Latest published version ---
// For `mrydex-ai version` and `update`. It is the only version lookup that remains: neither the command at the end nor
// the agents' hooks notify of a new version.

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

// Highest version among the `vX.Y.Z` tags in the `git ls-remote` output, or ""
func highestTag(lsRemoteOutput string) string {
	best := ""
	for _, match := range versionTag.FindAllStringSubmatch(lineEnds(lsRemoteOutput), -1) {
		if isNewer(match[1], best) {
			best = match[1]
		}
	}
	return best
}

// Repo tags read with git, or "" if it could not
func latestTag() string {
	result := command{ // uses the git on the user's PATH on purpose
		name:    "git",
		args:    []string{"ls-remote", "--tags", "--refs", "https://github.com/MRydex/" + pkgName + ".git", "v*"},
		env:     append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never"),
		timeout: versionCheckTimeout * 3,
	}.run()
	return highestTag(result.stdout)
}

// Latest published version, or "" if it could not be read. `MRYDEX_AI_NO_UPDATE_CHECK=1` turns the lookup off;
// MRYDEX_AI_VERSION_URL changes where it is read from (tests, or a release copied to a folder: `file://`). Through npx the latest is `main`'s, which is what npx
// installs; with the standalone binary, the last release's: a `main` version without a release cannot be downloaded yet.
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
		// If the public read fails (private repo: 404), the `vX.Y.Z` tags (created by `npm version`) are read with git,
		// which already has the credentials; without them it asks nothing and there is no answer.
		latest = latestTag()
	}
	// The value comes from the network and ends up in the terminal: only a version number is accepted
	if !plainVersion.MatchString(latest) {
		return ""
	}
	return latest
}
