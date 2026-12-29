package main

// Checks the package. Without arguments it checks what is local: links and anchors of the .md files, `§N.M` references,
// the index of each SKILL.md, version, cited subagents and code format (gofmt). With `--online` it adds GitHub: each external skill
// the package installs exists in its repo, at the pinned commit, and is not a wrapper that delegates to another
// skill that is not installed (that is how `grill-me` broke); it warns which repos moved on since that commit. Exits with 1
// if anything fails. Usage: `npm test` or `go run ./cmd/dev check --online`.

import (
	"context"
	"encoding/json"
	"fmt"
	"go/format"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/MRydex/mrydex-ai/internal/installer"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

type checker struct {
	root     string
	checks   int
	failures []string
	texts    map[string]string
}

func (c *checker) check(ok bool, format string, args ...any) {
	c.checks++
	if !ok {
		c.failures = append(c.failures, fmt.Sprintf(format, args...))
	}
}

func (c *checker) read(file string) string {
	text, cached := c.texts[file]
	if !cached {
		content, err := os.ReadFile(file)
		if err != nil {
			panic(err)
		}
		text = string(content)
		c.texts[file] = text
	}
	return text
}

func (c *checker) rel(file string) string {
	rel, err := filepath.Rel(c.root, file)
	if err != nil {
		return file
	}
	return filepath.ToSlash(rel)
}

func exists(file string) bool {
	_, err := os.Stat(file)
	return err == nil
}

// walk returns the files in dir that end in ext, without entering the skip folders.
func walk(dir, ext string, skip ...string) []string {
	var files []string
	err := filepath.WalkDir(dir, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if slices.Contains(skip, entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(file, ext) {
			files = append(files, file)
		}
		return nil
	})
	if err != nil {
		panic(err)
	}
	return files
}

var (
	codeFence    = jsre.Compile("```[\\s\\S]*?```", "")
	lineBreak    = regexp.MustCompile(`\r?\n`)
	headingLine  = regexp.MustCompile(`^#{1,6} `)
	headingMarks = regexp.MustCompile(`^#+`)
	slugMarks    = regexp.MustCompile("[`*_]")
	slugOther    = regexp.MustCompile(`[^\p{L}\p{N}\- ]`)
	numbered     = jsre.Compile(`^(?:§\s*)?(\d+(?:\.\d+)*)\.?\s`, "")
	mdLink       = jsre.Compile(`\[[^[\]]*\]\(([^)\s]+)\)`, "")
	external     = regexp.MustCompile(`^(https?:|mailto:)`)
	lineAnchor   = regexp.MustCompile(`^L\d+`)
	sectionRef   = jsre.Compile(`§\s?(\d+(?:\.\d+)+)\b`, "")
	referenceRef = regexp.MustCompile(`references/([0-9a-z-]+\.md)`)
	roleRef      = regexp.MustCompile("`((?:investigador|ejecutor|revisor|auditor|migrador|generador|operador)[a-z0-9_-]*)`")
	fullSha      = regexp.MustCompile(`^[0-9a-f]{40}$`)
	looseSkills  = regexp.MustCompile(`npx (?:-y )?skills add`)
	skillsCli    = regexp.MustCompile(`\bskills@\d[\d.]*\d`)
	pinnedRef    = regexp.MustCompile(`([\w.-]+/[\w.-]+)#([0-9a-f]{40})`)
)

func stripCode(text string) string { return codeFence.ReplaceAllString(text, "") }

// Same slug as GitHub for headings
func slug(heading string) string {
	text := strings.ToLower(jsre.TrimSpace(heading))
	text = slugOther.ReplaceAllString(slugMarks.ReplaceAllString(text, ""), "")
	return strings.ReplaceAll(text, " ", "-")
}

func (c *checker) headings(file string) []string {
	var list []string
	for _, line := range lineBreak.Split(stripCode(c.read(file)), -1) {
		if headingLine.MatchString(line) {
			list = append(list, jsre.TrimSpace(headingMarks.ReplaceAllString(line, "")))
		}
	}
	return list
}

func (c *checker) sectionsOf(files []string) map[string]bool {
	sections := map[string]bool{}
	for _, file := range files {
		for _, heading := range c.headings(file) {
			if match := numbered.FindStringSubmatch(heading); match != nil {
				sections[match[1]] = true
			}
		}
	}
	return sections
}

// One skill per stack: its .md files, its numbered sections and its templates
type skill struct {
	name, dir       string
	docs, templates []string
	sections        map[string]bool
}

func (s *skill) known(number string) bool {
	if s.sections[number] {
		return true
	}
	for section := range s.sections {
		if strings.HasPrefix(section, number+".") {
			return true
		}
	}
	return false
}

func (c *checker) hasReference(list []*skill, name string) bool {
	return slices.ContainsFunc(list, func(each *skill) bool { return exists(filepath.Join(each.dir, "references", name)) })
}

func check(root string, online bool) (failed bool, err error) {
	defer func() {
		if failure := recover(); failure != nil {
			failed, err = true, fmt.Errorf("check: %v", failure)
		}
	}()
	c := &checker{root: root, texts: map[string]string{}}
	stacks := installer.Stacks()
	var skills []*skill
	for _, stack := range stacks {
		dir := filepath.Join(root, "skills", stack.Skill)
		docs := walk(dir, ".md")
		skills = append(skills, &skill{name: stack.Skill, dir: dir, docs: docs, sections: c.sectionsOf(docs),
			templates: walk(filepath.Join(root, "templates", stack.Key), "")})
	}
	var skillDocs []string
	for _, each := range skills {
		skillDocs = append(skillDocs, each.docs...)
	}
	rootDocs := []string{filepath.Join(root, "README.md"), filepath.Join(root, "FUENTES.md"), filepath.Join(root, "FUNCIONAMIENTO.md"), filepath.Join(root, "MEMORIA.md")}
	// The code: the .go files (without the test data or this file, which names the patterns it looks for) and the npm launcher
	var code []string
	for _, dir := range []string{"cmd", "internal"} {
		code = append(code, walk(filepath.Join(root, dir), ".go", "testdata")...)
	}
	code = slices.DeleteFunc(code, func(file string) bool { return c.rel(file) == "cmd/dev/check.go" })
	code = append(code, walk(filepath.Join(root, "bin"), ".js")...)

	// 0. package.json without preparation scripts. With one, npm runs a second `npm install` inside the clone when
	// installing from git (pacote, lib/git.js); in an `npm install -g` that second one is also global and leaves
	// node_modules/mrydex-ai without bin/mrydex-ai.js: the command ends up broken ("Cannot find module").
	prepareScript := regexp.MustCompile(`"(postinstall|build|preinstall|install|prepack|prepare)"\s*:`)
	c.check(!prepareScript.MatchString(c.read(filepath.Join(root, "package.json"))),
		"package.json: a postinstall, build, preinstall, install, prepack or prepare script breaks `npm install -g` from git")

	// 1. Relative links and anchors
	for _, file := range slices.Concat(skillDocs, rootDocs) {
		for _, match := range mdLink.FindAllStringSubmatch(stripCode(c.read(file)), -1) {
			target := match[1]
			if external.MatchString(target) {
				continue
			}
			parts := strings.Split(target, "#")
			dest := file
			if parts[0] != "" {
				dest = filepath.Join(filepath.Dir(file), parts[0])
			}
			c.check(exists(dest), "%s: broken link %s", c.rel(file), target)
			if len(parts) > 1 && parts[1] != "" && !lineAnchor.MatchString(parts[1]) && exists(dest) && strings.HasSuffix(dest, ".md") {
				slugs := c.headings(dest)
				for i, heading := range slugs {
					slugs[i] = slug(heading)
				}
				c.check(slices.Contains(slugs, parts[1]), "%s: broken anchor %s", c.rel(file), target)
			}
		}
	}

	// 2. `§N.M` points to a numbered heading (`§08` names a file, not a section). The .md files and templates
	// of a skill are checked against it; a skill cites sections of the other on purpose ("skill front
	// §10.14"), and the code and the root .md files talk about both: there either one is valid.
	checkSections := func(files []string) {
		for _, file := range files {
			for _, match := range sectionRef.FindAllStringSubmatch(c.read(file), -1) {
				known := slices.ContainsFunc(skills, func(each *skill) bool { return each.known(match[1]) })
				c.check(known, "%s: §%s does not exist", c.rel(file), match[1])
			}
		}
	}
	for _, each := range skills {
		checkSections(slices.Concat(each.docs, each.templates))
	}
	checkSections(slices.Concat(rootDocs, code))

	// 3. Each SKILL.md lists its references and its version is the package's
	version, err := packageVersion(root)
	if err != nil {
		return true, err
	}
	versionRule := regexp.MustCompile(`version:\s*"?` + regexp.QuoteMeta(version))
	for _, each := range skills {
		text := c.read(filepath.Join(each.dir, "SKILL.md"))
		references, err := os.ReadDir(filepath.Join(each.dir, "references"))
		if err != nil {
			return true, err
		}
		for _, file := range references {
			c.check(strings.Contains(text, file.Name()), "%s/SKILL.md does not list references/%s", each.name, file.Name())
		}
		c.check(versionRule.MatchString(text), "%s/SKILL.md does not have version %s", each.name, version)
	}

	// 4. Reference files named in templates (of their skill) and in code (of any)
	checkReferences := func(files []string, own []*skill) {
		for _, file := range files {
			for _, match := range referenceRef.FindAllStringSubmatch(c.read(file), -1) {
				c.check(c.hasReference(own, match[1]), "%s: references/%s does not exist", c.rel(file), match[1])
			}
		}
	}
	for _, each := range skills {
		checkReferences(each.templates, []*skill{each})
	}
	checkReferences(code, skills)

	// 5. Cited subagents are defined
	defined := installer.RoleNames()
	for _, file := range slices.Concat(skillDocs, rootDocs, code) {
		for _, match := range roleRef.FindAllStringSubmatch(c.read(file), -1) {
			c.check(slices.Contains(defined, strings.ReplaceAll(match[1], "_", "-")), "%s: subagent `%s` is not defined", c.rel(file), match[1])
		}
	}

	// 6. Each external skills repo has its commit pinned (full sha): without it, `skills add` would bring HEAD
	externalRepos := installer.ExternalRepos()
	for _, each := range externalRepos {
		c.check(fullSha.MatchString(each.Ref), "internal/installer/externalskills.go: %s has no commit pinned in pinned", each.Repo)
	}
	// The commands the skills cite use the same pinned CLI as the installer
	for _, file := range skillDocs {
		text := c.read(file)
		c.check(!looseSkills.MatchString(text), "%s: npx skills add without a version (use %s)", c.rel(file), installer.SkillsCLI)
		for _, cli := range skillsCli.FindAllString(text, -1) {
			c.check(cli == installer.SkillsCLI, "%s: %s differs from %s", c.rel(file), cli, installer.SkillsCLI)
		}
		for _, match := range pinnedRef.FindAllStringSubmatch(text, -1) {
			c.check(installer.Pinned(match[1]) == match[2], "%s: %s#%s is not the commit in pinned", c.rel(file), match[1], match[2][:7])
		}
	}
	// The list of pinned commits in §14.9 carries every repo of its stack
	for _, stack := range stacks {
		text := c.read(filepath.Join(root, "skills", stack.Skill, "references", "14-agent-efficiency.md"))
		for _, each := range stack.External {
			c.check(strings.Contains(text, "`"+each.Repo+"#"+each.Ref+"`"), "%s §14.9: %s is missing from the pinned commits", stack.Skill, each.Repo)
		}
	}

	// 7. The code is formatted with gofmt. A Windows checkout with core.autocrlf brings CRLF: it does not count
	for _, file := range walk(root, ".go", ".git", "node_modules", "graphify-out") {
		source := strings.ReplaceAll(c.read(file), "\r\n", "\n")
		formatted, err := format.Source([]byte(source))
		c.check(err == nil && string(formatted) == source, "%s: not formatted (gofmt -w)", c.rel(file))
	}

	if online {
		c.online(externalRepos)
	}
	for _, failure := range c.failures {
		fmt.Printf("✗ %s\n", failure)
	}
	fmt.Printf("check: %d/%d OK\n", c.checks-len(c.failures), c.checks)
	return len(c.failures) > 0, nil
}

// 8. --online: the external skills exist and do not delegate to one that is not installed.
// Each request returns its results without calling `check`: so they run in parallel and the messages come out in the
// usual order.
type outcome struct {
	ok      bool
	message string
}

type treeItem struct {
	Path string
	Size int
}

var (
	httpClient = &http.Client{Timeout: time.Minute}
	skillFile  = regexp.MustCompile(`(^|/)SKILL\.md$`)
	delegates  = regexp.MustCompile("Skill tool with [\"'`]([a-z0-9-]+)[\"'`]")
)

func get(url string) (*http.Response, error) {
	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "skills-check")
	// Without a token the API gives 60 requests per hour per IP: with GITHUB_TOKEN, 5000. It only goes to the GitHub API
	if token := os.Getenv("GITHUB_TOKEN"); token != "" && strings.HasPrefix(url, "https://api.github.com/") {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	return httpClient.Do(request)
}

// Minimal SKILL.md: it is usually a wrapper that calls another skill
func checkWrapper(repo installer.ExternalRepo, name string, item treeItem) outcome {
	response, err := get("https://raw.githubusercontent.com/" + repo.Repo + "/" + repo.Ref + "/" + item.Path)
	if err != nil {
		return outcome{false, fmt.Sprintf("%s: %s unreadable (%v)", repo.Repo, name, err)}
	}
	defer response.Body.Close()
	text, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return outcome{false, fmt.Sprintf("%s: %s unreadable (%v)", repo.Repo, name, err)}
	}
	target := ""
	if match := delegates.FindSubmatch(text); match != nil {
		target = string(match[1])
	}
	return outcome{target == "" || slices.Contains(repo.Skills, target), fmt.Sprintf("%s: %s delegates to %s, which is not installed", repo.Repo, name, target)}
}

func checkExternalRepo(repo installer.ExternalRepo) []outcome {
	response, err := get("https://api.github.com/repos/" + repo.Repo + "/git/trees/" + repo.Ref + "?recursive=1")
	if err != nil {
		return []outcome{{false, fmt.Sprintf("%s: no answer from GitHub (%v)", repo.Repo, err)}}
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode > 299 {
		if response.Header.Get("x-ratelimit-remaining") == "0" {
			seconds, _ := strconv.ParseInt(response.Header.Get("x-ratelimit-reset"), 10, 64)
			return []outcome{{false, fmt.Sprintf("%s: not verified, GitHub API limit exhausted until %s (or set GITHUB_TOKEN)", repo.Repo, time.Unix(seconds, 0).Format("15:04:05"))}}
		}
		return []outcome{{false, fmt.Sprintf("%s: GitHub answered %d", repo.Repo, response.StatusCode)}}
	}
	var tree struct{ Tree []treeItem }
	if err := json.NewDecoder(response.Body).Decode(&tree); err != nil {
		return []outcome{{false, fmt.Sprintf("%s: unreadable GitHub answer (%v)", repo.Repo, err)}}
	}
	byName := map[string]treeItem{}
	for _, item := range tree.Tree {
		if skillFile.MatchString(item.Path) {
			byName[path.Base(path.Dir(item.Path))] = item
		}
	}
	names := slices.DeleteFunc(slices.Clone(repo.Skills), func(name string) bool { return name == "*" })
	perSkill := make([][]outcome, len(names))
	var wait sync.WaitGroup
	for i, name := range names {
		item, found := byName[name]
		perSkill[i] = []outcome{{found, fmt.Sprintf("%s: the skill %s no longer exists", repo.Repo, name)}}
		if found && item.Size < 400 {
			wait.Add(1)
			go func() {
				defer wait.Done()
				perSkill[i] = append(perSkill[i], checkWrapper(repo, name, item))
			}()
		}
	}
	wait.Wait()
	return slices.Concat(perSkill...)
}

func (c *checker) online(repos []installer.ExternalRepo) {
	perRepo := make([][]outcome, len(repos))
	var wait sync.WaitGroup
	for i, repo := range repos {
		wait.Add(1)
		go func() {
			defer wait.Done()
			perRepo[i] = checkExternalRepo(repo)
		}()
	}
	wait.Wait()
	for _, each := range slices.Concat(perRepo...) {
		c.check(each.ok, "%s", each.message)
	}
	// Progress of each repo (git from the PATH, no API quota): a warning, not a failure. The diff is read before bumping the sha
	for _, repo := range repos {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		out, _ := exec.CommandContext(ctx, "git", "ls-remote", "https://github.com/"+repo.Repo+".git", "HEAD").Output()
		cancel()
		head, _, _ := strings.Cut(string(out), "\t")
		switch {
		case head == "":
			fmt.Printf("warning: %s: no answer from git ls-remote, cannot tell whether it moved\n", repo.Repo)
		case head != repo.Ref:
			fmt.Printf("warning: %s moved; review https://github.com/%s/compare/%s...%s and bump pinned\n", repo.Repo, repo.Repo, repo.Ref, head)
		}
	}
}
