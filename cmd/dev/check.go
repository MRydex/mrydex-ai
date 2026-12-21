package main

// Chequeo del paquete. Sin argumentos revisa lo local: links y anclas de los .md, referencias `§N.M`,
// índice de cada SKILL.md, versión, subagentes citados y formato del código (gofmt). Con `--online` suma GitHub: cada skill externa
// que instala el paquete existe en su repo, en el commit fijado, y no es un envoltorio que delega en otra
// skill que no se instala (así se rompió `grill-me`); avisa qué repos avanzaron desde ese commit. Sale con 1
// si algo falla. Uso: `npm test` o `go run ./cmd/dev check --online`.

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

// walk devuelve los archivos de dir que terminan en ext, sin entrar en las carpetas skip.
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

// Mismo slug que GitHub para los encabezados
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

// Una skill por stack: sus .md, sus secciones numeradas y sus templates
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
	// El código: los .go (sin los datos de prueba ni este archivo, que nombra los patrones que busca) y el lanzador de npm
	var code []string
	for _, dir := range []string{"cmd", "internal"} {
		code = append(code, walk(filepath.Join(root, dir), ".go", "testdata")...)
	}
	code = slices.DeleteFunc(code, func(file string) bool { return c.rel(file) == "cmd/dev/check.go" })
	code = append(code, walk(filepath.Join(root, "bin"), ".js")...)

	// 0. package.json sin scripts de preparación. Con uno, npm corre un segundo `npm install` dentro del clon al
	// instalar desde git (pacote, lib/git.js); en un `npm install -g` ese segundo también es global y deja
	// node_modules/mrydex-ai sin bin/mrydex-ai.js: el comando queda roto ("Cannot find module").
	prepareScript := regexp.MustCompile(`"(postinstall|build|preinstall|install|prepack|prepare)"\s*:`)
	c.check(!prepareScript.MatchString(c.read(filepath.Join(root, "package.json"))),
		"package.json: un script postinstall, build, preinstall, install, prepack o prepare rompe `npm install -g` desde git")

	// 1. Links relativos y anclas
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
			c.check(exists(dest), "%s: link roto %s", c.rel(file), target)
			if len(parts) > 1 && parts[1] != "" && !lineAnchor.MatchString(parts[1]) && exists(dest) && strings.HasSuffix(dest, ".md") {
				slugs := c.headings(dest)
				for i, heading := range slugs {
					slugs[i] = slug(heading)
				}
				c.check(slices.Contains(slugs, parts[1]), "%s: ancla rota %s", c.rel(file), target)
			}
		}
	}

	// 2. `§N.M` apunta a un encabezado numerado (`§08` nombra un archivo, no una sección). Los .md y templates
	// de una skill se revisan contra ella; una skill cita secciones de la otra a propósito ("skill front
	// §10.14"), y el código y los .md de la raíz hablan de las dos: ahí vale cualquiera.
	checkSections := func(files []string) {
		for _, file := range files {
			for _, match := range sectionRef.FindAllStringSubmatch(c.read(file), -1) {
				known := slices.ContainsFunc(skills, func(each *skill) bool { return each.known(match[1]) })
				c.check(known, "%s: §%s no existe", c.rel(file), match[1])
			}
		}
	}
	for _, each := range skills {
		checkSections(slices.Concat(each.docs, each.templates))
	}
	checkSections(slices.Concat(rootDocs, code))

	// 3. Cada SKILL.md lista sus referencias y su versión es la del paquete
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
			c.check(strings.Contains(text, file.Name()), "%s/SKILL.md no lista references/%s", each.name, file.Name())
		}
		c.check(versionRule.MatchString(text), "%s/SKILL.md no tiene la versión %s", each.name, version)
	}

	// 4. Archivos de referencia nombrados en templates (de su skill) y en código (de alguna)
	checkReferences := func(files []string, own []*skill) {
		for _, file := range files {
			for _, match := range referenceRef.FindAllStringSubmatch(c.read(file), -1) {
				c.check(c.hasReference(own, match[1]), "%s: references/%s no existe", c.rel(file), match[1])
			}
		}
	}
	for _, each := range skills {
		checkReferences(each.templates, []*skill{each})
	}
	checkReferences(code, skills)

	// 5. Subagentes citados están definidos
	defined := installer.RoleNames()
	for _, file := range slices.Concat(skillDocs, rootDocs, code) {
		for _, match := range roleRef.FindAllStringSubmatch(c.read(file), -1) {
			c.check(slices.Contains(defined, strings.ReplaceAll(match[1], "_", "-")), "%s: subagente `%s` no está definido", c.rel(file), match[1])
		}
	}

	// 6. Cada repo de skills externas tiene su commit fijado (sha completo): sin él, `skills add` traería HEAD
	externalRepos := installer.ExternalRepos()
	for _, each := range externalRepos {
		c.check(fullSha.MatchString(each.Ref), "internal/installer/externalskills.go: %s sin commit fijado en pinned", each.Repo)
	}
	// Los comandos que citan las skills usan el mismo CLI fijado que el instalador
	for _, file := range skillDocs {
		text := c.read(file)
		c.check(!looseSkills.MatchString(text), "%s: npx skills add sin versión (usar %s)", c.rel(file), installer.SkillsCLI)
		for _, cli := range skillsCli.FindAllString(text, -1) {
			c.check(cli == installer.SkillsCLI, "%s: %s distinto de %s", c.rel(file), cli, installer.SkillsCLI)
		}
		for _, match := range pinnedRef.FindAllStringSubmatch(text, -1) {
			c.check(installer.Pinned(match[1]) == match[2], "%s: %s#%s no es el commit de pinned", c.rel(file), match[1], match[2][:7])
		}
	}
	// La lista de commits fijados de §14.9 trae todos los repos de su stack
	for _, stack := range stacks {
		text := c.read(filepath.Join(root, "skills", stack.Skill, "references", "14-agent-efficiency.md"))
		for _, each := range stack.External {
			c.check(strings.Contains(text, "`"+each.Repo+"#"+each.Ref+"`"), "%s §14.9: falta %s en los commits fijados", stack.Skill, each.Repo)
		}
	}

	// 7. El código está formateado con gofmt. Un checkout de Windows con core.autocrlf trae CRLF: no cuenta
	for _, file := range walk(root, ".go", ".git", "node_modules", "graphify-out") {
		source := strings.ReplaceAll(c.read(file), "\r\n", "\n")
		formatted, err := format.Source([]byte(source))
		c.check(err == nil && string(formatted) == source, "%s: sin formatear (gofmt -w)", c.rel(file))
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

// 8. --online: las skills externas existen y no delegan en una que no se instala.
// Cada pedido devuelve sus resultados sin llamar a `check`: así corren en paralelo y los mensajes salen en el
// mismo orden de siempre.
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
	// Sin token la API da 60 pedidos por hora por IP: con GITHUB_TOKEN, 5000. Solo va a la API de GitHub
	if token := os.Getenv("GITHUB_TOKEN"); token != "" && strings.HasPrefix(url, "https://api.github.com/") {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	return httpClient.Do(request)
}

// SKILL.md mínimo: suele ser un envoltorio que llama a otra skill
func checkWrapper(repo installer.ExternalRepo, name string, item treeItem) outcome {
	response, err := get("https://raw.githubusercontent.com/" + repo.Repo + "/" + repo.Ref + "/" + item.Path)
	if err != nil {
		return outcome{false, fmt.Sprintf("%s: %s sin leer (%v)", repo.Repo, name, err)}
	}
	defer response.Body.Close()
	text, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return outcome{false, fmt.Sprintf("%s: %s sin leer (%v)", repo.Repo, name, err)}
	}
	target := ""
	if match := delegates.FindSubmatch(text); match != nil {
		target = string(match[1])
	}
	return outcome{target == "" || slices.Contains(repo.Skills, target), fmt.Sprintf("%s: %s delega en %s, que no se instala", repo.Repo, name, target)}
}

func checkExternalRepo(repo installer.ExternalRepo) []outcome {
	response, err := get("https://api.github.com/repos/" + repo.Repo + "/git/trees/" + repo.Ref + "?recursive=1")
	if err != nil {
		return []outcome{{false, fmt.Sprintf("%s: sin respuesta de GitHub (%v)", repo.Repo, err)}}
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode > 299 {
		if response.Header.Get("x-ratelimit-remaining") == "0" {
			seconds, _ := strconv.ParseInt(response.Header.Get("x-ratelimit-reset"), 10, 64)
			return []outcome{{false, fmt.Sprintf("%s: sin verificar, límite de la API de GitHub agotado hasta las %s (o definir GITHUB_TOKEN)", repo.Repo, time.Unix(seconds, 0).Format("15:04:05"))}}
		}
		return []outcome{{false, fmt.Sprintf("%s: GitHub respondió %d", repo.Repo, response.StatusCode)}}
	}
	var tree struct{ Tree []treeItem }
	if err := json.NewDecoder(response.Body).Decode(&tree); err != nil {
		return []outcome{{false, fmt.Sprintf("%s: respuesta de GitHub ilegible (%v)", repo.Repo, err)}}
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
		perSkill[i] = []outcome{{found, fmt.Sprintf("%s: la skill %s ya no existe", repo.Repo, name)}}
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
	// Avance de cada repo (git del PATH, sin cuota de la API): aviso, no falla. Se lee el diff antes de subir el sha
	for _, repo := range repos {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		out, _ := exec.CommandContext(ctx, "git", "ls-remote", "https://github.com/"+repo.Repo+".git", "HEAD").Output()
		cancel()
		head, _, _ := strings.Cut(string(out), "\t")
		switch {
		case head == "":
			fmt.Printf("aviso: %s: sin respuesta de git ls-remote, no se sabe si avanzó\n", repo.Repo)
		case head != repo.Ref:
			fmt.Printf("aviso: %s avanzó; revisar https://github.com/%s/compare/%s...%s y subir pinned\n", repo.Repo, repo.Repo, repo.Ref, head)
		}
	}
}
