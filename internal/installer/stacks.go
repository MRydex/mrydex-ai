package installer

// Los stacks que instala mrydex-ai. Todo lo que cambia entre backend, frontend y juegos está acá, en roles.go y
// en externalskills.go; el resto del instalador es común. Para sumar un stack: su skill en `skills/`, sus
// templates en `templates/<clave>/` y una entrada en stacks. `oldSkill` y `legacyMarker` son solo de los stacks
// que tuvieron un paquete anterior.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func existsIn(root string, parts ...string) bool {
	return exists(filepath.Join(append([]string{root}, parts...)...))
}

func packageHas(root, text string) bool {
	content, err := os.ReadFile(filepath.Join(root, "package.json"))
	return err == nil && strings.Contains(string(content), text)
}

func anyName(dir string, match func(name string) bool) bool {
	for _, name := range dirNames(dir) {
		if match(name) {
			return true
		}
	}
	return false
}

// Carpeta de un proyecto de Godot, Unity o Unreal
func isGameDir(dir string) bool {
	return existsIn(dir, "project.godot") || existsIn(dir, "ProjectSettings", "ProjectVersion.txt") ||
		anyName(dir, func(name string) bool { return strings.HasSuffix(name, ".uproject") })
}

var solutionFile = regexp.MustCompile(`\.slnx?$`)

// Repo de backend: solución o proyecto .NET en la raíz o un nivel abajo (src/Api/Api.csproj),
// o una API NestJS (`nest-cli.json` igual de cerca, o `@nestjs/core` en el `package.json` de la raíz).
// Unity, Unreal y Godot con C# generan `.sln` y `.csproj`: los de la carpeta de un juego no cuentan. Dentro de
// un juego solo es backend una subcarpeta con `Program.cs`, `nest-cli.json` o su propia solución (el servidor, no los
// tests del juego, que son un `.csproj` suelto)
func detectBack(root string) bool {
	isApp := func(name string) bool {
		return solutionFile.MatchString(name) || name == "Program.cs" || name == "nest-cli.json"
	}
	isBackend := func(name string) bool { return strings.HasSuffix(name, ".csproj") || isApp(name) }
	game := isGameDir(root)
	inside := func(dir string) bool {
		if isGameDir(dir) {
			return false
		}
		if game {
			return anyName(dir, isApp)
		}
		return anyName(dir, isBackend)
	}
	return anyName(root, func(name string) bool { return (!game && isBackend(name)) || inside(filepath.Join(root, name)) }) ||
		packageHas(root, `"@nestjs/core"`)
}

func detectFront(root string) bool {
	return existsIn(root, "angular.json") || packageHas(root, `"@angular/core"`)
}

// Proyecto del motor en la raíz o un nivel abajo (dev/project.godot, con el diseño y las herramientas al lado)
func detectGame(root string) bool {
	return isGameDir(root) || anyName(root, func(name string) bool { return isGameDir(filepath.Join(root, name)) })
}

// hook es una entrada de hooks de ~/.claude/settings.json que corre un subcomando de este binario.
type hook struct {
	event, matcher string
	// Subcomando: `hook <name>`, o `review <args>` si name es "review"
	name, args string
	timeout    int
}

// command es lo que sigue a la ruta del binario en settings.json.
func (h hook) command() string {
	if h.name == "review" {
		return "review " + h.args
	}
	return "hook " + h.name
}

// stackBlock es lo que un stack pone en el bloque global de instrucciones (subagents.go).
type stackBlock struct {
	skill, review, tests, externalTable, packages, offensive, securityAudit, batchVerify string
	delegation, crossDelegation, verifiers                                               []string
}

type stack struct {
	key, label, skill string
	oldSkill          string
	// Paquete anterior: se migran su bloque global y sus hooks
	legacyMarker string
	// Dice si un repo es de este stack
	detect     func(root string) bool
	roles      []role
	crossRoles []role
	external   []skillSource
	// Hooks de edición
	hooks []hook
	// Subagentes que instala este stack: `doctor` los busca
	doctorAgents []string
	// CLIs de npm que alguna skill del stack necesita
	npmGlobal []string
	block     stackBlock
}

// Delegación que cruza back y front: la piden los dos stacks y el bloque la escribe una vez
var (
	webCross = []string{
		"API contract drift between the backend and the front (after changing controllers, DTOs or front Request/Response models, or before wiring an endpoint): `auditor-contrato-api`.",
		"Changes to auth (JWT, OIDC, identity provider, guards, auth interceptors, token storage, CORS, LDAP): `revisor-auth`.",
	}
	webVerifiers = []string{"`revisor-auth`", "`auditor-contrato-api`"}
)

const editTools = "Edit|Write|MultiEdit"

var stackKeys = []string{"back", "front", "game"}

var stacks = map[string]*stack{
	"back": {
		key:          "back",
		label:        "Backend (.NET 10)",
		skill:        "develop-back",
		oldSkill:     "desarrollo-backend-buenas-practicas",
		legacyMarker: "skills-backend-mrydex",
		detect:       detectBack,
		roles:        backRoles,
		crossRoles:   crossRoles,
		external:     backExternal,
		// Hooks de edición (§11, §13 de develop-back)
		hooks: []hook{
			{event: "PostToolUse", matcher: editTools, name: "format-dotnet", timeout: 75},
			// El TypeScript de una API NestJS: solo actúa si el repo ya usa Prettier
			{event: "PostToolUse", matcher: editTools, name: "format-prettier", timeout: 40},
		},
		doctorAgents: []string{"ejecutor", "auditor-sql"},
		block: stackBlock{
			skill: "## Backend skill (always)\n" +
				"\n" +
				"In any repo with `*.sln`, `*.csproj` or `Program.cs` (.NET backend: C#, SQL, appsettings, pipelines, tests), load the `develop-back` skill before your first tool call, for every request: questions, explanations, reviews, debugging and code changes. If it is not available as a skill, read its `SKILL.md`.\n" +
				"\n" +
				"A NestJS API (`nest-cli.json`, or `@nestjs/core` in `package.json`) is a backend repo too: load `develop-back` and follow its reference `22-nestjs.md`. Its TypeScript does not make it a frontend repo.\n" +
				"\n" +
				"Not for a game project (`project.godot`, `ProjectSettings/ProjectVersion.txt` or `*.uproject`): its `.sln` and `.csproj` are generated by the engine.",
			review:        "`develop-back` §13.3",
			tests:         "In .NET repos tests are part of the work (xUnit + Moq, `develop-back` §10.2); in NestJS repos too, with the runner the repo has (§22.11).",
			externalTable: "`develop-back` §14.9",
			packages:      "NuGet",
			offensive:     "`develop-back` §11.6",
			securityAudit: "`develop-back` §11.6",
			delegation: []string{
				"Changes to stored procedures, `.sql` scripts, ADO.NET or Dapper queries: `auditor-sql`.",
				"Only when I ask for it, `ejecutor` with a brief that names the kind of work: a target framework or package upgrade (project by project), missing unit tests or coverage, or a pipeline, Dockerfile or NuGet publish.",
			},
			batchVerify:     "`dotnet build` and `dotnet test` in .NET repos; the `build` and `test` scripts in NestJS repos",
			crossDelegation: webCross,
			verifiers:       append([]string{"`auditor-sql`"}, webVerifiers...),
		},
	},
	"front": {
		key:          "front",
		label:        "Frontend (Angular 22+)",
		skill:        "develop-front",
		oldSkill:     "desarrollo-buenas-practicas",
		legacyMarker: "skills-frontend-mrydex",
		detect:       detectFront,
		crossRoles:   crossRoles,
		external:     frontExternal,
		// Hooks de edición (§08, §10, §15 de develop-front)
		hooks: []hook{
			{event: "PreToolUse", matcher: "Write", name: "guard-spec", timeout: 10},
			{event: "PostToolUse", matcher: editTools, name: "format-prettier", timeout: 40},
			{event: "Stop", name: "guard-rules", timeout: 30},
		},
		// Front no tiene rol propio: `doctor` busca el `ejecutor`, que va con cualquier stack
		doctorAgents: []string{"ejecutor"},
		// La skill `agent-browser` es solo un índice: el método lo sirve la CLI de npm
		npmGlobal: []string{"agent-browser"},
		block: stackBlock{
			skill: "## Frontend skill (always)\n" +
				"\n" +
				"In any repo with `angular.json` (at the root or in a subfolder) or `@angular/core` in `package.json`, load the `develop-front` skill before your first tool call, for every request: questions, explanations, reviews, debugging and code changes. In any other repo, load it only when the task touches frontend files (HTML, SCSS/CSS, TypeScript that runs in the browser). If it is not available as a skill, read its `SKILL.md`. Not in a NestJS API (`nest-cli.json`, or `@nestjs/core` in `package.json`): that is a backend repo.",
			review:        "`develop-front` §11.3",
			tests:         "In Angular repos never the ones that write tests: team rules forbid test files unless the user asks for them.",
			externalTable: "`develop-front` §14.9",
			packages:      "npm",
			offensive:     "`develop-front` §15.2",
			securityAudit: "`develop-front` §15.14",
			delegation: []string{
				"Upgrading or migrating an Angular project, only when I ask for it: `ejecutor` with a migration brief, one step at a time.",
			},
			batchVerify:     "build and lint, no new tests, in Angular repos",
			crossDelegation: webCross,
			verifiers:       webVerifiers,
		},
	},
	"game": {
		key:      "game",
		label:    "Juegos (Godot, Unity, Unreal)",
		skill:    "develop-game",
		detect:   detectGame,
		external: gameExternal,
		// C# de Unity y de Godot: solo actúa si el repo tiene `.editorconfig`
		hooks: []hook{
			{event: "PostToolUse", matcher: editTools, name: "format-dotnet", timeout: 75},
		},
		doctorAgents: []string{"ejecutor"},
		block: stackBlock{
			skill: "## Game skill (always)\n" +
				"\n" +
				"In any repo with `project.godot` (Godot), `ProjectSettings/ProjectVersion.txt` (Unity) or `*.uproject` (Unreal), at the root or in a subfolder, load the `develop-game` skill before your first tool call, for every request, and only the reference of that engine. Do not load `develop-back` or `develop-front` for the game's files. If it is not available as a skill, read its `SKILL.md`.",
			review:        "`develop-game` §10.3",
			tests:         "In game repos tests cover the rules, the data and the save files, with the runner the repo has (`develop-game` §5.1).",
			externalTable: "`develop-game` §14.9",
			packages:      "engine plugin",
			offensive:     "`develop-game` §6.2",
			securityAudit: "`develop-game` §6",
			delegation: []string{
				"Upgrading the engine version of a game, only when I ask for it: `ejecutor` with a migration brief, one minor version at a time.",
			},
			batchVerify: "headless import and the repo tests in game repos",
		},
	},
}

// Hooks que van con cualquier stack
var sharedHooks = []hook{
	{event: "PreToolUse", matcher: "Edit|Write|MultiEdit|NotebookEdit|Bash|PowerShell|WebFetch|WebSearch", name: "guard-secrets", timeout: 10},
	// Revisión con evidencia: anota el cambio con el que arranca la sesión y recuerda la revisión al terminar
	{event: "SessionStart", name: "review", args: "hook-start", timeout: 20},
	{event: "Stop", name: "review", args: "hook-stop", timeout: 30},
}

// Un hook que traen dos stacks (format-prettier) se registra una sola vez
func hooksFor(keys []string) []hook {
	all := append([]hook{}, sharedHooks...)
	for _, key := range keys {
		all = append(all, stacks[key].hooks...)
	}
	var out []hook
	seen := map[[3]string]bool{}
	for _, each := range all {
		id := [3]string{each.event, each.name, each.args}
		if !seen[id] {
			seen[id] = true
			out = append(out, each)
		}
	}
	return out
}

// investigador, ejecutor y revisor-checklist (uno solo, con el texto de los stacks pedidos), los del stack,
// los que cruzan back y front (una vez, y solo con alguno de esos dos)
func rolesFor(keys []string) []role {
	if len(keys) == 0 {
		return nil
	}
	roles := append(append([]role{}, investigador...), sharedRoles(keys)...)
	var cross []role
	seen := map[string]bool{}
	for _, key := range keys {
		roles = append(roles, stacks[key].roles...)
		for _, each := range stacks[key].crossRoles {
			if !seen[each.name] {
				seen[each.name] = true
				cross = append(cross, each)
			}
		}
	}
	return append(append(roles, cross...), reviewRoles...)
}

// Stacks del repo: los que usa (detectados) entre los pedidos. Un repo Angular no recibe la skill de backend
// aunque sea la única instalada. Si no se reconoce ningún stack (repo vacío, monorepo raro), van los pedidos.
func stacksForRepo(repoRoot string, keys []string) []string {
	detected := filter(stackKeys, func(key string) bool { return stacks[key].detect(repoRoot) })
	if len(detected) == 0 {
		return keys
	}
	return filter(keys, func(key string) bool { return contains(detected, key) })
}

var stackAlias = map[string]string{"backend": "back", "frontend": "front", "games": "game", "juegos": "game"}

// `--stack back,front,game` | `all` → claves válidas, o nil si alguna no existe
func parseStacks(value string) []string {
	if value == "" || value == "all" {
		return append([]string{}, stackKeys...)
	}
	var keys []string
	for _, item := range strings.Split(strings.ToLower(value), ",") {
		key := jsTrim(item)
		if alias, ok := stackAlias[key]; ok {
			key = alias
		}
		if stacks[key] == nil {
			return nil
		}
		keys = append(keys, key)
	}
	return filter(stackKeys, func(key string) bool { return contains(keys, key) })
}

// labelsOf son los nombres para mostrar de los stacks.
func labelsOf(keys []string) []string {
	labels := make([]string, len(keys))
	for i, key := range keys {
		labels[i] = stacks[key].label
	}
	return labels
}
