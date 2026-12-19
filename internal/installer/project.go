package installer

// Copia de las skills (global y en el repo), archivos puente y .gitignore del proyecto.

import (
	"bytes"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	mrydexai "github.com/MRydex/mrydex-ai"
	"github.com/MRydex/mrydex-ai/internal/jsre"
)

// assets son las skills, los templates y el mod que lleva el binario. Las rutas van con `/`.
var assets fs.FS = mrydexai.Files

// assetFiles son los archivos de una carpeta de assets, relativos a ella y con `/`.
func assetFiles(root string) []string {
	var files []string
	check(fs.WalkDir(assets, root, func(file string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			files = append(files, strings.TrimPrefix(file, root+"/"))
		}
		return err
	}))
	return files
}

// copyAssets copia una carpeta de assets al disco. skip, si no es nil, saltea los archivos que acepta.
func copyAssets(root, target string, skip func(rel string) bool) {
	for _, rel := range assetFiles(root) {
		if skip != nil && skip(rel) {
			continue
		}
		dest := filepath.Join(target, filepath.FromSlash(rel))
		check(os.MkdirAll(filepath.Dir(dest), 0o755))
		check(os.WriteFile(dest, must(fs.ReadFile(assets, root+"/"+rel)), 0o644))
	}
	check(os.MkdirAll(target, 0o755))
}

// Mismos archivos con el mismo contenido: reinstalar la misma versión no reescribe nada
func sameFolder(root, target string) bool {
	source := assetFiles(root)
	var installed []string
	err := filepath.WalkDir(target, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// Un enlace a una carpeta cuenta como archivo, y leerlo falla: la carpeta no es igual
		if !entry.IsDir() {
			rel, err := filepath.Rel(target, file)
			if err != nil {
				return err
			}
			installed = append(installed, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil || len(source) != len(installed) {
		return false
	}
	sort.Strings(source)
	sort.Strings(installed)
	for i, rel := range source {
		if rel != installed[i] {
			return false
		}
		content, err := os.ReadFile(filepath.Join(target, filepath.FromSlash(rel)))
		if err != nil || !bytes.Equal(content, must(fs.ReadFile(assets, root+"/"+rel))) {
			return false
		}
	}
	return true
}

// Un repo ajeno puede traer `CLAUDE.md`, `.gitignore` o `skills/` como symlink a un archivo del
// usuario: escribir ahí lo pisaría fuera del repo. Dentro del repo no se sigue ningún link.
func isLinkedRepoPath(repoRoot, target string) bool {
	rel, err := filepath.Rel(repoRoot, target)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return false
	}
	current := repoRoot
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		current = filepath.Join(current, part)
		if _, err := os.Lstat(current); err != nil {
			return false // no existe: se crea como archivo/carpeta real
		}
		if isSymlink(current) {
			logWarn("%s es un symlink: se omite para no escribir fuera del repo.", current)
			return true
		}
	}
	return false
}

// Raíz del repo git que contiene `dir`, o "". El home nunca cuenta como proyecto.
func getRepoRoot(dir string) string {
	result := runIn(dir, "git", "rev-parse", "--show-toplevel") // usa el git del PATH del usuario a propósito
	if !result.ok {
		return ""
	}
	root := absPath(filepath.FromSlash(jsTrim(result.stdout)))
	if root == absPath(homeDir()) {
		return ""
	}
	return root
}

// Instalación propia: SKILL.md con `name: <alguna skill del equipo>` (o su nombre anterior). Otra skill
// (que también tiene SKILL.md) no se toca.
var ownSkillNames = func() []string {
	var names []string
	for _, key := range stackKeys {
		names = append(names, stacks[key].skill)
		if stacks[key].oldSkill != "" {
			names = append(names, stacks[key].oldSkill)
		}
	}
	return names
}()

var ownSkillName = jsre.Compile(`^name:\s*(`+strings.Join(ownSkillNames, "|")+`)\s*$`, "m")

func isOwnInstall(dir string) bool {
	content, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
	return err == nil && ownSkillName.MatchString(lineEnds(string(content)))
}

// lineEnds deja `\n` como único fin de línea, sin cambiar el largo del texto: así `^` y `$` de una regla con la
// opción `m` valen en los mismos lugares que en JavaScript, que también corta en `\r`, U+2028 y U+2029. Solo
// para reglas que no nombran `\r` ni `\n`.
func lineEnds(text string) string {
	return strings.ReplaceAll(jsre.LineNorm(text), "\r", "\n")
}

// La carpeta de skills del repo de mrydex-ai: copiar ahí pisaría la fuente con lo que trae el binario. El go.mod
// de un checkout con core.autocrlf trae CRLF.
func isSourceRepo(skillsDir string) bool {
	content, err := os.ReadFile(filepath.Join(filepath.Dir(skillsDir), "go.mod"))
	return err == nil && filepath.Base(skillsDir) == "skills" && splitLines(string(content))[0] == "module github.com/MRydex/"+pkgName
}

// Copia la skill de un stack a `<skillsDir>/<nombre>`. Devuelve false si el destino es de otro.
func installSkill(st *stack, skillsDir, label string) bool {
	source := path.Join("skills", st.skill)
	destDir := filepath.Join(skillsDir, st.skill)
	// Destino = carpeta fuente (`-w` o `-t` dentro de este repo): reemplazarla dejaría el repo con la skill del binario
	if isSourceRepo(skillsDir) {
		say("  %s%s es la carpeta fuente de la skill: no se toca.%s", dim, destDir, reset)
		return true
	}
	isUpdate := exists(destDir)
	// Solo se borra una instalación previa de la skill, nunca otra carpeta
	if isUpdate && len(dirNames(destDir)) > 0 && !isOwnInstall(destDir) {
		sayErr("%s✖ %s no está vacía y no es una instalación de la skill: no se toca.%s", red, destDir, reset)
		return false
	}
	track(destDir)

	// La skill cambió de nombre: la carpeta con el nombre anterior quedaría duplicada al lado
	if oldDir := filepath.Join(skillsDir, st.oldSkill); st.oldSkill != "" && isOwnInstall(oldDir) {
		if !opts.dryRun {
			check(os.RemoveAll(oldDir))
		}
		say("  %s%s la carpeta con el nombre anterior: %s%s", dim, pick(opts.dryRun, "[dry-run] Quitar", "Quitada"), oldDir, reset)
	}

	if sameFolder(source, destDir) {
		recordFolder(destDir)
		say("  %s%s sin cambios: %s%s", dim, st.skill, label, reset)
		return true
	}
	if opts.dryRun {
		say("%s[dry-run] %s %s en %s%s", dim, pick(isUpdate, "Actualizar", "Instalar"), st.skill, destDir, reset)
		return true
	}
	// Limpia la carpeta previa para evitar archivos huérfanos si se renombra alguna referencia
	if isUpdate {
		kept, err := keepEditedFolder(destDir)
		if err != nil {
			logWarn("%s tiene cambios tuyos y no se pudieron copiar (%s): no se actualizó", destDir, errCode(err))
			carryFolder(destDir)
			return true
		}
		if kept != "" {
			logWarn("%s tenía cambios tuyos: quedó una copia en %s", destDir, kept)
		}
		check(os.RemoveAll(destDir))
	}
	copyAssets(source, destDir, nil)
	recordFolder(destDir)
	logOk("%s v%s %s: %s %s%s%s", st.skill, pkgVersion, pick(isUpdate, "actualizada", "instalada"), label, dim, destDir, reset)
	return true
}

var bridges = []struct{ file, desc string }{
	{"AGENTS.md", "Codex / Copilot / Universal"},
	{"CLAUDE.md", "Claude Code"},
	{".cursorrules", "Cursor / Windsurf"},
}

func containsAny(text string, parts []string) bool {
	for _, part := range parts {
		if strings.Contains(text, part) {
			return true
		}
	}
	return false
}

// Archivos puente del repo. Con más de un stack en el mismo repo, van uno debajo del otro.
func copyBridgeFiles(projectRoot string, keys []string) {
	say("\n%s%sArchivos puente en el proyecto:%s %s%s%s", bold, cyan, reset, dim, projectRoot, reset)
	for _, bridge := range bridges {
		destFile := filepath.Join(projectRoot, bridge.file)
		if isLinkedRepoPath(projectRoot, destFile) {
			continue
		}
		before, had := "", exists(destFile)
		if had {
			before = string(must(os.ReadFile(destFile)))
		}
		// Un archivo propio del proyecto (sin el nombre de la skill) no se pisa
		if had && !containsAny(before, ownSkillNames) {
			logWarn("%s ya existe y no es de la skill: no se reemplazó", bridge.file)
			continue
		}
		parts := make([]string, len(keys))
		for i, key := range keys {
			parts[i] = jsre.TrimRight(string(must(fs.ReadFile(assets, path.Join("templates", key, bridge.file)))))
		}
		content := strings.Join(parts, "\n\n---\n\n") + "\n"
		if !writeOwned(destFile, content) || (had && before == content) {
			continue
		}
		if opts.dryRun {
			say("%s[dry-run] Escribir %s (%s)%s", dim, bridge.file, bridge.desc, reset)
		} else {
			logOk("%s%s%s (%s%s%s)", bold, bridge.file, reset, dim, bridge.desc, reset)
		}
	}
}

// Archivos y carpetas de IA/agentes que nunca se commitean en los proyectos (§13.9 de develop-back,
// §10.9 de develop-front)
var aiGitignoreEntries = func() []string {
	entries := []string{".claude/", ".agents/", ".cursor/", ".gemini/", ".codex/", ".windsurf/", ".clinerules/", ".opencode/", ".aider*"}
	for _, key := range stackKeys {
		entries = append(entries, "skills/"+stacks[key].skill+"/")
	}
	return append(entries,
		"CLAUDE.md", "CLAUDE.local.md", "AGENTS.md", "GEMINI.md", ".cursorrules", ".windsurfrules",
		".github/copilot-instructions.md", ".mcp.json", "graphify-out/",
		// Documentos de tarea (ODD, igual que gentle-ai). Lecciones y briefs por nombre: otros .md de `tasks/` son
		// del repo y no se esconden
		"odd/tasks/",
		"tasks/todo.md", // formato anterior (4.0.33 y antes): un plan en curso no se commitea por error
		"tasks/lessons.md",
		"tasks/brief-*.md",
	)
}()

var aiGitignoreHeader = "# IA / agentes (" + pkgName + ")"

var edgeSlash = regexp.MustCompile(`^/|/$`)

func ensureAiGitignore(projectRoot string, extraEntries ...string) {
	gitignorePath := filepath.Join(projectRoot, ".gitignore")
	if isLinkedRepoPath(projectRoot, gitignorePath) {
		return
	}
	hasGitignore := exists(gitignorePath)
	if !hasGitignore && !existsIn(projectRoot, ".git") {
		return
	}

	current := ""
	if hasGitignore {
		current = string(must(os.ReadFile(gitignorePath)))
	}
	existing := map[string]bool{}
	// Una entrada que el repo niega (`!odd/tasks/`, `!/odd/tasks`) no se agrega: abajo de la negación la volvería
	// a ignorar. Se compara sin la barra inicial ni la final.
	bare := func(entry string) string { return edgeSlash.ReplaceAllString(entry, "") }
	negated := map[string]bool{}
	for _, line := range splitLines(current) {
		line = jsTrim(line)
		existing[line] = true
		if strings.HasPrefix(line, "!") {
			negated[bare(line[1:])] = true
		}
	}
	// `odd/tasks/` que el repo ya versiona (equipos con gentle-ai): ignorarla escondería los documentos nuevos
	versioned := func(entry string) bool {
		return entry == "odd/tasks/" && jsTrim(runIn(projectRoot, "git", "ls-files", "--", entry).stdout) != ""
	}
	missing := filter(append(append([]string{}, aiGitignoreEntries...), extraEntries...), func(entry string) bool {
		return !existing[entry] && !negated[bare(entry)] && !versioned(entry)
	})
	if len(missing) == 0 {
		return
	}

	if opts.dryRun {
		say("%s[dry-run] Agregar a .gitignore: %s%s", dim, strings.Join(missing, ", "), reset)
		return
	}

	lines, gap := missing, ""
	// Bloque nuevo: separado por una línea en blanco. Bloque existente: se continúa debajo.
	if !existing[aiGitignoreHeader] {
		lines, gap = append([]string{aiGitignoreHeader}, missing...), "\n"
	}
	prefix := ""
	if current != "" {
		prefix = pick(strings.HasSuffix(current, "\n"), gap, "\n"+gap)
	}
	writeTextSafe(gitignorePath, current+prefix+strings.Join(lines, "\n")+"\n")
	say("\n  %s✔%s .gitignore: %d entradas de IA agregadas", green, reset, len(missing))
	say("  %sSi alguno ya estaba commiteado, sacarlo del índice con: git rm --cached <archivo>%s", dim, reset)
}

// Skill + puentes en la raíz del repo, solo de los stacks que el repo usa.
func installWorkspace(repoRoot string, keys []string) {
	keys = stacksForRepo(repoRoot, keys)
	if len(keys) == 0 {
		// Repo de un stack que no está instalado (un juego que antes se tomaba por backend): no queda sin skill en silencio
		missing := stacksForRepo(repoRoot, stackKeys)
		say("  %s%s: repo de %s, sin instalar. Sumarlo: install --stack %s%s", dim, repoRoot, strings.Join(labelsOf(missing), " + "), strings.Join(missing, ","), reset)
		return
	}
	for _, key := range keys {
		for _, target := range []skillDir{
			{filepath.Join(repoRoot, ".agents", "skills"), "repo (.agents/skills)"},
			{filepath.Join(repoRoot, "skills"), "repo (skills/)"},
		} {
			if !isLinkedRepoPath(repoRoot, filepath.Join(target.dir, stacks[key].skill)) {
				installSkill(stacks[key], target.dir, target.label)
			}
		}
	}
	copyBridgeFiles(repoRoot, keys)
}
