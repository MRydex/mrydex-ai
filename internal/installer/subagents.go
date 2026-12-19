package installer

// Subagentes del equipo en el formato de cada agente de IA y bloque global de instrucciones.
// Formatos verificados en la documentación oficial de cada agente (ver §14.3.2 de las skills).

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
)

func markdown(frontmatter []string, body string) string {
	return "---\n" + strings.Join(frontmatter, "\n") + "\n---\n\n" + body + "\n"
}

// Entre comillas: una descripción con `: ` suelta no es YAML válido y un parser estricto descarta el agente
func descriptionLine(text string) string { return "description: " + jsonx.Quote(text) }

// Dentro de un string básico de TOML
func tomlString(text string) string { return strings.ReplaceAll(text, `"`, `\"`) }

func pick(condition bool, yes, no string) string {
	if condition {
		return yes
	}
	return no
}

// Un escritor por agente: carpeta global, nombre de archivo y contenido en su formato.
// `root` = clave de agents.go: su carpeta indica que el agente está instalado en la máquina.
type subagentTarget struct {
	label, root string
	file        func(role) string
	render      func(role) string
}

func mdFile(r role) string { return r.name + ".md" }

var subagentTargets = []subagentTarget{
	{
		label: "Claude Code",
		root:  "claude",
		file:  mdFile,
		render: func(r role) string {
			description := r.description
			if r.claudeDescription != "" {
				description = r.claudeDescription
			}
			frontmatter := []string{
				"name: " + r.name,
				descriptionLine(description),
				"model: " + pick(r.cheap, "haiku", "sonnet"),
				"effort: " + pick(r.cheap, "low", "medium"),
			}
			if r.readonly {
				frontmatter = append(frontmatter, "tools: Read, Grep, Glob, Bash"+pick(r.web, ", WebFetch, WebSearch", ""))
			}
			return markdown(frontmatter, r.instructions)
		},
	},
	{
		label: "Codex",
		root:  "codex",
		file:  func(r role) string { return strings.ReplaceAll(r.name, "-", "_") + ".toml" },
		// Sin `model`: hereda el del usuario y abarata con menos razonamiento (los ids cambian seguido).
		// Sin `sandbox_mode`: en el archivo de un agente Codex lo ignora, rige el de la sesión (doc de subagents).
		render: func(r role) string {
			return strings.Join([]string{
				`name = "` + strings.ReplaceAll(r.name, "-", "_") + `"`,
				`description = "` + tomlString(r.description) + `"`,
				`model_reasoning_effort = "` + pick(r.cheap, "low", "medium") + `"`,
				`developer_instructions = """` + "\n" + r.instructions + "\n" + `"""`,
				"",
			}, "\n")
		},
	},
	{
		label: "Cursor",
		root:  "cursor",
		file:  mdFile,
		render: func(r role) string {
			return markdown([]string{"name: " + r.name, descriptionLine(r.description), "model: inherit", "readonly: " + strconv.FormatBool(r.readonly)}, r.instructions)
		},
	},
	{
		label: "Gemini CLI",
		root:  "gemini",
		file:  mdFile,
		render: func(r role) string {
			return markdown([]string{"name: " + r.name, descriptionLine(r.description), "model: " + pick(r.cheap, "flash", "inherit")}, r.instructions)
		},
	},
	{
		label: "Antigravity",
		root:  "antigravity",
		file:  mdFile,
		render: func(r role) string {
			return markdown([]string{"name: " + r.name, descriptionLine(r.description), "model: " + pick(r.cheap, "flash", "inherit"), "subagent: true"}, r.instructions)
		},
	},
	{
		label: "Copilot (VS Code)",
		root:  "copilot",
		file:  func(r role) string { return r.name + ".agent.md" },
		render: func(r role) string {
			frontmatter := []string{"name: " + r.name, descriptionLine(r.description)}
			// Alias que valen en el harness Copilot y en el Local (los nombres `search/codebase` son solo del Local, deprecado)
			if r.readonly {
				frontmatter = append(frontmatter, "tools: ['read', 'search', 'web']")
			}
			return markdown(frontmatter, r.instructions)
		},
	},
}

// `--agent claude` / `codex` instalan solo en ese agente; `antigravity` solo recibe la skill
var agentLabels = map[string]string{"claude": "Claude Code", "codex": "Codex"}

var (
	blockStart = "<!-- " + pkgName + ":start -->"
	blockEnd   = "<!-- " + pkgName + ":end -->"
)

// "a", "a or b", "a, b or c"
func orList(items []string) string {
	if len(items) > 1 {
		return strings.Join(items[:len(items)-1], ", ") + " or " + items[len(items)-1]
	}
	return items[0]
}

// Sección del bloque global. Corta a propósito: cada línea se paga en todas las sesiones.
const reviewBlockText = "## Review with evidence (assess every code change before reporting it as done; review when the risk is high)\n" +
	"\n" +
	"`{{run}} <command>` binds a review to the exact change (hash of the diff) and writes a receipt.{{note}}\n" +
	"\n" +
	"1. `assess`: read-only risk of the current change (`passive | medium | high`). If you know the change is riskier than it says, add `--escalate-item <1-6> --escalate-reason \"<why>\"` to it and to `start` (1 data or irreversible effects, 2 security, 3 contracts others consume, 4 concurrency, 5 delivery or environment, 6 no test would catch it).\n" +
	"2. `high`, or the user asks for a review: `start`, then launch every lens it lists as a subagent, in parallel, each with the diff command and the verbatim request. Save each answer with `record --lens <name> --verdict ok|hallazgos --summary \"<one line>\"` (`ok` = no ALTO or MEDIO finding; a specialist that ends with `LISTO` is `ok`, anything else is `hallazgos`). Only what the change adds or makes worse counts: a problem that was already there is `PREVIO`, tell the user and do not fix it unasked. If a lens has findings, pass them to `refutador` and record its verdict the same way. Run build and tests through `run -- <command>` so the result is bound to the change.\n" +
	"3. Confirmed findings: fix them and `start` again (the fixed change is a new review: every lens looks at it again). If findings are still confirmed after two corrections, stop correcting: report what is open and let the user decide. `approve` writes the receipt: quote its id in your final answer. If it refuses, report what is missing; never claim a review without a receipt.\n" +
	"4. A receipt never authorizes commit, push or PR: those stay with the user. `passive` and `medium` need no lens review (`start`) unless asked; `ponytail-review` on a non-trivial change still applies. `status` shows the next step."

// reviewCommand es cómo corre un agente la revisión con evidencia: el binario instalado, por su ruta. Sin
// comillas si la ruta no las necesita, así el comando vale igual en bash y en PowerShell. Si las necesita van
// simples (no expanden nada) y el bloque dice cómo se corre en PowerShell, que pide `&` delante.
func reviewCommand() string {
	command, _ := hookLine(binPath(), "review", false, true)
	return command
}

func reviewCommandNote() string { return powershellNote(reviewCommand()) }

// powershellNote es la aclaración para PowerShell de un comando con la ruta entre comillas simples.
func powershellNote(command string) string {
	switch {
	case strings.Contains(command, `'\''`):
		return " In PowerShell, put `& ` before the quoted path and write each `'\\''` as `''`."
	case strings.HasPrefix(command, "'"):
		return " In PowerShell, put `& ` before the quoted path."
	}
	return ""
}

func reviewBlock() string {
	return strings.NewReplacer("{{run}}", reviewCommand(), "{{note}}", reviewCommandNote()).Replace(reviewBlockText)
}

// Bloque global: cada marca entre llaves dobles recibe lo de los stacks instalados (delegationBlock).
const blockText = "<!-- mrydex-ai:start -->\n" +
	"{{skill}}\n" +
	"\n" +
	"## Graphify (no ceremony, any git repo)\n" +
	"\n" +
	"No startup or closing command: the git `post-commit` hook keeps the graph current. Search by name (symbol, file, literal text) with grep / Glob directly. `graphify query \"<question>\" --budget 800` only for a flow question with no known name, with `graphify update .` right before it; if it returns unrelated nodes, back to grep. Measured: `grep -l` cost 10 to 120 times less than a graph query, also in a 12,600-node repo, where `graphify update .` takes 17 s. If graphify is missing: `pip install graphifyy && graphify install` (outside Claude Code add `--platform <agent>`). If it creates `.gitattributes` or `graphify-out/`, add them to `.gitignore`. If something fails, tell me the exact error.\n" +
	"\n" +
	"## Agent tools\n" +
	"\n" +
	"Installed by mrydex-ai. Each one says when it applies; if one is missing, install it without asking (I chose them with this installer and want them present) and tell me in one line (exact error if it fails); in a read-only request do not install it, only tell me:\n" +
	"\n" +
	"- **ponytail**: write only the code the task needs. Prefer the platform and standard library over new dependencies or abstractions. Before the final answer on a non-trivial code change ({{review}}), run `ponytail-review` on the diff.\n" +
	"- **agent-skills**: use the skill that matches the phase (spec, plan, build, review, ship). {{tests}}\n" +
	"- **External skills by area**: besides the team skill's rules, load the external skill that matches the area of the task (table in {{externalTable}}). On conflict, the repo rule wins.\n" +
	"- **claude-code-setup** (Claude Code): in a repo with no `.claude/` folder, offer `claude-automation-recommender` at most once per conversation and run it only if I accept.\n" +
	"- **Security**: for a vulnerability scan of the code, use the `claude-security` plugin (Claude Code); for focused web/API/{{packages}} checks, the matching Anthropic-Cybersecurity-Skills or claude-red `offensive-*` skill. A security audit of a feature or the repo, also a read-only one, loads `security-audit` and the deep skill of each sensitive area or finding before it reports ({{securityAudit}}), one per attack class or control; naming them is not enough. A read-only audit uses `security-audit` in guide mode (its full run writes a report), the audit that fixes runs it in full, and a question about one part loads only `security-audit` in guide mode. `claude-security` is never one of those deep skills: explicit request or accepted cost only. Use `offensive-*` only to harden the project's own code against that attack surface ({{offensive}}), never against third-party systems.\n" +
	"\n" +
	"## Delegation to subagents (explicit, standing user request)\n" +
	"\n" +
	"You orchestrate. I explicitly authorize and ask you to delegate to subagents, without waiting for me to ask, **only when it lowers total cost**:\n" +
	"\n" +
	"- Exploration where you would read 3+ files you will not edit, or whose location is unknown, \"how does X work\" across modules, and long logs or build / test output: `Explore` in Claude Code (Haiku; one call with the whole question, never pass `model`), `investigador` in other agents. A lookup that one or two greps would settle stays with you. In Claude Code use `investigador` only for web docs, auth or security analysis, or when the `Explore` answer is incomplete.\n" +
	"- After delegating, answer from the report. Do not re-read or re-search what it covered: that pays twice and cancels the saving. Read only the files you will edit, or one exact range for a claim that looks wrong or that a risky decision depends on.\n" +
	"- Mechanical edits across 8+ files once the approach is decided: `ejecutor`. Orient with grep / Glob, write a short brief (files, pattern, one example), hand it off, then review the diff. For fewer files, edit yourself: in a measured test (3 files), delegating cost 38% more.\n" +
	"- Checking a large diff (3+ files) against the checklists: `revisor-checklist` (`revisor_checklist` in Codex, cheap).\n" +
	"{{delegation}}\n" +
	"- Launch independent pieces in parallel.\n" +
	"- Codebase-wide change that splits into 5+ independent units (migrations, a new rule applied to every feature): propose `/batch <instruction>` in Claude Code (one background subagent per unit, each in its own worktree; verify with {{batchVerify}}).\n" +
	"- Rule of thumb: delegate if what you would read is 3x or more what you need to know.\n" +
	"- Name the reason in the brief: big exploration, parallel writers, context backstop, or verifier (a high-risk task, a large diff (3+ files) against the checklist{{verifiers}}). No named reason, or in doubt: do it yourself.\n" +
	"\n" +
	"Do it yourself when: 1-2 known files, small edits, the brief would cost as much as the work, the task needs conversation context, plain answers, decisions and the final review.\n" +
	"\n" +
	"{{reviewBlock}}{{memory}}\n" +
	"<!-- mrydex-ai:end -->"

// Instrucciones globales de usuario: cargar siempre la skill del stack y, en Claude Code y Codex (no
// delegan solos), pedir la delegación en forma explícita. Un solo bloque para todos los stacks
// instalados: las secciones comunes (graphify, herramientas, delegación) van una vez.
func delegationBlock(keys []string, memoryBlock string) string {
	blocks := make([]stackBlock, len(keys))
	for i, key := range keys {
		blocks[i] = stacks[key].block
	}
	each := func(field func(stackBlock) string, separator string) string {
		parts := make([]string, len(blocks))
		for i, block := range blocks {
			parts[i] = field(block)
		}
		return strings.Join(parts, separator)
	}
	var delegation, cross, verifiers []string
	for _, block := range blocks {
		delegation = append(delegation, block.delegation...)
		cross = append(cross, block.crossDelegation...)
		verifiers = append(verifiers, block.verifiers...)
	}
	lines := append(delegation, unique(cross)...)
	for i, line := range lines {
		lines[i] = "- " + line
	}
	matchesVerifier := ""
	if verifiers = unique(verifiers); len(verifiers) > 0 {
		matchesVerifier = ", or a change that matches " + orList(verifiers) + " above"
	}
	memory := ""
	if memoryBlock != "" {
		memory = "\n\n" + memoryBlock
	}
	return strings.NewReplacer(
		"{{skill}}", each(func(b stackBlock) string { return b.skill }, "\n\n"),
		"{{review}}", each(func(b stackBlock) string { return b.review }, " / "),
		"{{tests}}", each(func(b stackBlock) string { return b.tests }, " "),
		"{{externalTable}}", each(func(b stackBlock) string { return b.externalTable }, " / "),
		"{{packages}}", each(func(b stackBlock) string { return b.packages }, "/"),
		"{{securityAudit}}", each(func(b stackBlock) string { return b.securityAudit }, " / "),
		"{{offensive}}", each(func(b stackBlock) string { return b.offensive }, " / "),
		"{{delegation}}", strings.Join(lines, "\n"),
		"{{batchVerify}}", each(func(b stackBlock) string { return b.batchVerify }, "; "),
		"{{verifiers}}", matchesVerifier,
		"{{reviewBlock}}", reviewBlock(),
		"{{memory}}", memory,
	).Replace(blockText)
}

func delegationPaths() []string {
	paths := make([]string, len(instructionFiles))
	for i, entry := range instructionFiles {
		paths[i] = filepath.Join(rootOf(entry.root), entry.file)
	}
	return paths
}

// legacyMarkersOf son los marcadores de los paquetes anteriores de esos stacks.
func legacyMarkersOf(keys []string) []string {
	var markers []string
	for _, key := range keys {
		if marker := stacks[key].legacyMarker; marker != "" {
			markers = append(markers, marker)
		}
	}
	return markers
}

var legacyMarkers = legacyMarkersOf(stackKeys)

// Bloque marcado entero, con las líneas en blanco que lo separan del texto de arriba
func markedBlock(marker string) *regexp.Regexp {
	return regexp.MustCompile(`\n*` + regexp.QuoteMeta("<!-- "+marker+":start -->") + `(?s:.*?)` + regexp.QuoteMeta("<!-- "+marker+":end -->") + `\n?`)
}

func dropBlock(text, marker string) string {
	match := markedBlock(marker).FindStringIndex(text)
	if match == nil {
		return text
	}
	return text[:match[0]] + pick(strings.HasSuffix(text[match[0]:match[1]], "\n"), "\n", "") + text[match[1]:]
}

// Texto con el bloque agregado al final, separado por una línea en blanco de lo que había
func appendBlock(current, block string) string {
	separator := ""
	if current != "" {
		separator = pick(strings.HasSuffix(current, "\n"), "\n", "\n\n")
	}
	return current + separator + block + "\n"
}

// Contenido del archivo con el bloque puesto, reemplazado o quitado (block = ""). ok = false: hay un marcador
// sin su par (editado a mano) y reemplazar borraría texto del usuario.
func withBlock(current, block string) (next string, ok bool) {
	start := strings.Index(current, blockStart)
	end := strings.Index(current, blockEnd)
	if start != -1 && end > start {
		if block != "" {
			return current[:start] + block + current[end+len(blockEnd):], true
		}
		return dropBlock(current, pkgName), true
	}
	if start != -1 || end != -1 {
		return "", false
	}
	if block != "" {
		return appendBlock(current, block), true
	}
	return current, true
}

// Inserta, reemplaza o quita (block = "") el bloque marcado. El resto del archivo no se toca.
// `markers`: bloques de los paquetes anteriores (skills-backend-mrydex, skills-frontend-mrydex) que
// este reemplaza.
func upsertBlock(filePath, block string, markers []string) {
	if !exists(filePath) && block == "" {
		return
	}
	current := ""
	if exists(filePath) {
		current = string(must(os.ReadFile(filePath)))
	}
	for _, marker := range markers {
		current = dropBlock(current, marker)
	}
	next, ok := withBlock(current, block)
	if !ok {
		say("  ⚠ %s: bloque de %s incompleto, no se actualizó", filePath, pkgName)
		return
	}
	// El archivo era solo el bloque: no queda vacío
	if jsTrim(next) == "" {
		removeFile(filePath)
	} else {
		writeTextSafe(filePath, strings.TrimLeft(next, "\n"))
	}
}

// `graphify install` reescribe los archivos globales y se lleva los bloques marcados (el de este paquete
// y los de los anteriores). Se guardan antes y se devuelven los que falten después, tal como estaban.
var anyBlockStart = regexp.MustCompile(`<!-- (` + strings.Join(append([]string{regexp.QuoteMeta(pkgName)}, legacyMarkers...), "|") + `):start -->`)

// markedBlocks son los bloques marcados de un texto, completos y en orden.
func markedBlocks(text string) []string {
	var blocks []string
	for pos := 0; pos < len(text); {
		match := anyBlockStart.FindStringSubmatchIndex(text[pos:])
		if match == nil {
			break
		}
		start := pos + match[0]
		endMarker := "<!-- " + text[pos+match[2]:pos+match[3]] + ":end -->"
		end := strings.Index(text[pos+match[1]:], endMarker)
		if end == -1 {
			pos = start + 1 // marcador sin su par: se sigue buscando después de él
			continue
		}
		stop := pos + match[1] + end + len(endMarker)
		blocks = append(blocks, text[start:stop])
		pos = stop
	}
	return blocks
}

type savedBlocks struct {
	filePath string
	blocks   []string
}

func snapshotBlocks() []savedBlocks {
	var saved []savedBlocks
	for _, filePath := range delegationPaths() {
		if exists(filePath) {
			saved = append(saved, savedBlocks{filePath, markedBlocks(string(must(os.ReadFile(filePath))))})
		}
	}
	return saved
}

func restoreBlock(filePath, block string) {
	current := ""
	if exists(filePath) {
		current = string(must(os.ReadFile(filePath)))
	}
	startMarker, _, _ := strings.Cut(block, "\n")
	if !strings.Contains(current, startMarker) {
		writeTextSafe(filePath, appendBlock(current, block))
	}
}

func restoreBlocks(saved []savedBlocks) {
	for _, file := range saved {
		for _, block := range file.blocks {
			restoreBlock(file.filePath, block)
		}
	}
}

// Claude Code pide aprobación en cada `graphify`; se permite solo ese comando.
var graphifyPermissions = func() []string {
	var rules []string
	for _, cmd := range []string{"query", "update", "explain", "path"} {
		rules = append(rules, "Bash(graphify "+cmd+":*)", "PowerShell(graphify "+cmd+":*)")
	}
	return rules
}()

func allowGraphifyInClaude(settingsState *jsonx.Object) {
	settingsPath := claudeSettingsPath()
	settings := readJSONObject(settingsPath)
	if settings == nil {
		logOk("~/.claude/settings.json no es JSON válido: no se agregaron permisos de graphify")
		return
	}
	permissions := childObject(settings, "permissions")
	// Versiones previas daban `graphify:*` (incluye `graphify install`, que reescribe ~/.claude/CLAUDE.md)
	isLegacy := func(rule any) bool { return rule == "Bash(graphify:*)" || rule == "PowerShell(graphify:*)" }
	hadLegacy := false
	allow := []any{}
	for _, rule := range childList(permissions, "allow") {
		if isLegacy(rule) {
			hadLegacy = true
		} else {
			allow = append(allow, rule)
		}
	}
	missing := filter(graphifyPermissions, func(rule string) bool { return !listHas(allow, rule) })
	if len(missing) == 0 && !hadLegacy {
		return
	}
	permissions.Set("allow", append(allow, jsonx.List(missing)...))
	remember(settingsState, "allow", missing)
	if opts.dryRun {
		return
	}
	writeJSON(settingsPath, settings)
	logOk("Claude Code: graphify permitido sin aprobación (%s)", strings.Join(missing, ", "))
}

// Deja los subagentes y el bloque global de los stacks pedidos en cada agente presente en el home.
// Sin stacks (desinstalación) quita el bloque; los archivos de subagentes los borra la poda del estado.
// memoryBlock es el protocolo de memoria ("" sin memoria), que va solo a memoryAgents.
func installSubagents(keys []string, agents agentSet, settingsState *jsonx.Object, memoryBlock string, memoryAgents []string) {
	selected := func(label string) bool {
		if agents.all {
			return true
		}
		for _, agent := range agents.list {
			if agentLabels[agent] == label {
				return true
			}
		}
		return false
	}
	// Elegido y con su carpeta en el home: el agente está instalado en la máquina
	present := func(label, root string) bool { return selected(label) && exists(rootOf(root)) }
	roles := rolesFor(keys)
	var installed []string
	for _, target := range subagentTargets {
		if len(roles) > 0 && present(target.label, target.root) {
			writeRoles(target, roles)
			installed = append(installed, target.label)
		}
	}

	markers := legacyMarkersOf(keys)
	for _, entry := range instructionFiles {
		if !present(entry.label, entry.root) {
			continue
		}
		block := ""
		if len(keys) > 0 {
			// El protocolo de memoria va solo donde está el MCP: en los demás agentes pediría herramientas que no existen
			block = delegationBlock(keys, pick(contains(memoryAgents, entry.label), memoryBlock, ""))
		}
		upsertBlock(filepath.Join(rootOf(entry.root), entry.file), block, markers)
	}

	if len(keys) > 0 && selected("Claude Code") && exists(rootOf("claude")) {
		allowGraphifyInClaude(settingsState)
	}

	if len(installed) > 0 {
		names := make([]string, len(roles))
		for i, each := range roles {
			names[i] = each.name
		}
		explore := pick(contains(installed, "Claude Code"), " (+ Explore en Haiku en Claude Code)", "")
		logOk("Subagentes %s: %s%s", strings.Join(names, " / "), strings.Join(installed, ", "), explore)
	}
}

func writeRoles(target subagentTarget, roles []role) {
	dir := filepath.Join(rootOf(target.root), "agents")
	// Si el usuario ya tenía un agente con ese nombre (`Explore` es de fábrica), queda en el snapshot de la corrida
	if target.label == "Claude Code" {
		roles = append(append([]role{}, roles...), exploreRole)
	}
	for _, each := range roles {
		writeOwned(filepath.Join(dir, target.file(each)), target.render(each))
	}
}
