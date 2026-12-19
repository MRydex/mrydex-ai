package installer

// Skills de terceros por stack, cada repo fijado a un commit (pinned): un tag o la rama se pueden mover, y un
// repo tomado (TrojanPony) llegaría solo en la próxima instalación. Con varios stacks se instala la unión, una
// sola vez por repo de origen. `go run ./cmd/dev check --online` verifica que cada skill exista en ese commit y
// avisa cuando HEAD avanzó: se lee el diff (enlace de compare) y recién entonces se sube el sha acá.

// CLI de skills.sh en versión exacta: una versión nueva podría cambiar cómo lee `owner/repo#<sha>` o traer código
// sin revisar. Se sube a mano, con la fila de skills externas de FUENTES.md
const skillsCLI = "skills@1.10.1"

// Commit fijado de cada repo de origen (`skills add owner/repo#<sha>`); revisado el 2026-12-08
var pinned = map[string]string{
	"cloudflare/security-audit-skill":         "c1c8a8c1471069fb0e188eeaff69b8e8db6564a8",
	"mukul975/Anthropic-Cybersecurity-Skills": "54a798831d2266a3ca61ce68a7acb80b81160d57",
	"SnailSploit/claude-red":                  "6196ba7464662de34e8744d359f175d1a7bca530",
	"mattpocock/skills":                       "9169c92c5e536f285f006f878095963b4afc675e",
	"DietrichGebert/ponytail":                 "ebd8654c2c627f721eb8f9c0d1bd4090a29f9e10",
	"addyosmani/agent-skills":                 "57d90c8b288b6d87787e6451f24af6e095ef4488",
	"emilkowalski/skills":                     "f2a50de0df80919bea4a498af1c7d2b38bce5ebf",
	"vercel-labs/agent-skills":                "5a37a6329fbad3666c3207392a6a7c0110e92efb",
	"vercel-labs/agent-browser":               "5e837c34b155d745e8d21b3e16726b53feded2b9",
	"vercel-labs/skills":                      "fc1cc73bceaeba2ffa1d1d8f8a0096663f504c6b",
	// Bajo demanda: no está en ninguna lista de abajo, el instalador no la baja. §14.9 del front cita este commit
	// en el comando que se le propone al usuario; leído el 2026-12-17
	"erkamyaman/unslop-anything": "b132a03a9767cb554e83274fcafbc0ab02ce73bc",
}

// skillSource son las skills que se instalan de un repo. `*` = todas las que trae.
type skillSource struct {
	repo   string
	skills []string
}

// Backend. Primero las skills de seguridad de la auditoría por áreas (§11.5, §11.6), globales con el Skills
// CLI; después las que no son de seguridad, misma instalación global.
// No se instalan colecciones genéricas de skills de Angular o TypeScript (revisado en 2026-11): se activan en
// las mismas tareas que esta skill y la contradicen (Reactive Forms en producción, effect() para llamadas HTTP,
// uniones de tipos prohibidas); lo útil (Scope Rule, NgOptimizedImage, @defer) ya está en las referencias.
var backExternal = []skillSource{
	{repo: "cloudflare/security-audit-skill", skills: []string{"security-audit"}},
	{
		repo: "mukul975/Anthropic-Cybersecurity-Skills",
		// El repo trae 818 skills (~40k tokens de descripciones por sesión): solo las de APIs, auth y supply chain,
		// y las de Network y Blue Team de la auditoría de seguridad (§11.6)
		skills: []string{
			"testing-api-security-with-owasp-top-10", "testing-cors-misconfiguration",
			"testing-for-json-web-token-vulnerabilities", "implementing-jwt-signing-and-verification",
			"configuring-oauth2-authorization-flow", "performing-oauth-scope-minimization-review",
			"performing-web-application-vulnerability-triage", "implementing-secret-scanning-with-gitleaks",
			"generating-and-analyzing-sboms", "performing-ssl-tls-security-assessment",
			"configuring-tls-1-3-for-secure-communications", "performing-security-headers-audit",
			"testing-for-host-header-injection", "performing-web-cache-poisoning-attack",
			"testing-websocket-api-security", "exploiting-websocket-vulnerabilities",
			"scanning-network-with-nmap-advanced", "performing-api-rate-limiting-bypass",
			"implementing-api-rate-limiting-and-throttling", "implementing-api-abuse-detection-with-rate-limiting",
			"implementing-mtls-for-zero-trust-services", "analyzing-web-server-logs-for-intrusion",
			"performing-threat-modeling-with-owasp-threat-dragon", "performing-clickjacking-attack-test",
			"performing-csrf-attack-simulation", "detecting-malicious-npm-packages",
			"detecting-typosquatting-packages-in-npm-pypi",
		},
	},
	{
		repo: "SnailSploit/claude-red",
		// Solo la superficie de una API .NET, como Red Team sobre el código propio (§11.6), nunca contra terceros
		skills: []string{
			"offensive-sqli", "offensive-ssrf", "offensive-ssti", "offensive-idor", "offensive-xxe",
			"offensive-deserialization", "offensive-file-upload", "offensive-business-logic", "offensive-open-redirect",
			"offensive-parameter-pollution", "offensive-race-condition", "offensive-request-smuggling",
			"offensive-graphql", "offensive-api-security", "offensive-jwt", "offensive-oauth",
			"offensive-dependency-confusion", "offensive-supply-chain", "offensive-reporting", "offensive-tls-attacks",
			"offensive-network-attacks", "offensive-cloud",
		},
	},
	// Revisión de arquitectura, solo si el usuario la pide (§14.9): `improve-codebase-architecture` llama a las
	// otras tres
	{repo: "mattpocock/skills", skills: []string{
		"improve-codebase-architecture", "codebase-design", "domain-modeling", "grilling",
	}},
	// Código mínimo: reglas de ponytail en todos los agentes (las 6 skills)
	{repo: "DietrichGebert/ponytail", skills: []string{"*"}},
	// Skills de ingeniería por fase; sin browser-testing-with-devtools ni frontend-ui-engineering (no aplican a backend)
	{
		repo: "addyosmani/agent-skills",
		skills: []string{
			"api-and-interface-design", "ci-cd-and-automation", "code-review-and-quality", "code-simplification",
			"constraint-driven-development", "context-engineering", "debugging-and-error-recovery",
			"deprecation-and-migration", "documentation-and-adrs", "doubt-driven-development",
			"git-workflow-and-versioning", "idea-refine", "incremental-implementation", "interview-me",
			"observability-and-instrumentation", "performance-optimization", "planning-and-task-breakdown",
			"security-and-hardening", "shipping-and-launch", "source-driven-development", "spec-driven-development",
			"test-driven-development", "using-agent-skills",
		},
	},
}

// Frontend: seguridad y el resto en una sola lista (las colecciones genéricas tampoco, ver arriba)
var frontExternal = []skillSource{
	{repo: "cloudflare/security-audit-skill", skills: []string{"security-audit"}},
	{
		repo: "mukul975/Anthropic-Cybersecurity-Skills",
		// El repo trae 818 skills: todas juntas suman ~40k tokens de descripciones en cada sesión.
		// Solo las de AppSec web, APIs y supply chain de npm, que aplican a Angular + .NET, y las de Network y
		// Blue Team de la auditoría de seguridad (§15.14)
		skills: []string{
			"testing-for-xss-vulnerabilities", "testing-cors-misconfiguration", "performing-csrf-attack-simulation",
			"exploiting-prototype-pollution-in-javascript", "testing-for-json-web-token-vulnerabilities",
			"implementing-jwt-signing-and-verification", "configuring-oauth2-authorization-flow",
			"performing-oauth-scope-minimization-review", "testing-api-security-with-owasp-top-10",
			"performing-web-application-vulnerability-triage", "detecting-malicious-npm-packages",
			"detecting-typosquatting-packages-in-npm-pypi", "generating-and-analyzing-sboms",
			"implementing-secret-scanning-with-gitleaks", "performing-ssl-tls-security-assessment",
			"configuring-tls-1-3-for-secure-communications", "performing-security-headers-audit",
			"testing-for-host-header-injection", "performing-web-cache-poisoning-attack",
			"performing-clickjacking-attack-test", "testing-websocket-api-security",
			"exploiting-websocket-vulnerabilities", "scanning-network-with-nmap-advanced",
			"analyzing-web-server-logs-for-intrusion", "performing-threat-modeling-with-owasp-threat-dragon",
		},
	},
	{
		repo: "SnailSploit/claude-red",
		// Librería ofensiva entera (exploit-dev, shellcode, EDR-evasion, C2, AD, k8s, wireless...).
		// Solo la superficie de ataque de una web app Angular + .NET: web, API, auth y supply chain.
		// Se usan como Red Team para endurecer el código propio contra esos ataques (§15.2), nunca
		// contra sistemas de terceros. Fuera: exploit binario, evasión, persistencia, post-explotación.
		skills: []string{
			"offensive-sqli", "offensive-xss", "offensive-ssrf", "offensive-ssti", "offensive-idor", "offensive-xxe",
			"offensive-deserialization", "offensive-file-upload", "offensive-business-logic", "offensive-open-redirect",
			"offensive-parameter-pollution", "offensive-race-condition", "offensive-request-smuggling",
			"offensive-graphql", "offensive-api-security", "offensive-jwt", "offensive-oauth",
			"offensive-dependency-confusion", "offensive-supply-chain", "offensive-reporting", "offensive-tls-attacks",
			"offensive-network-attacks",
		},
	},
	{
		repo: "emilkowalski/skills",
		// Solo estas 9, las de web sin React. El resto del repo no se instala: nativo (write-swift, animate-expo,
		// mobile-native, apple-design), consultas (ask-emil, ask-sonner, learn-taste) y las que repiten a
		// improve-animations / review-animations (animation-performance, choreograph, gestures, remove-animations)
		skills: []string{
			"animate", "animation-vocabulary", "break-ui", "emil-design-eng", "find-animation-opportunities",
			"improve-animations", "pick-ui-library", "prototype", "review-animations",
		},
	},
	// Web Interface Guidelines de Vercel: audita .html/.scss (a11y + UX) y devuelve archivo:línea (§14.9)
	{repo: "vercel-labs/agent-skills", skills: []string{"web-design-guidelines"}},
	// Navegador headless para verificar una pantalla sin dejar archivos de test (§8, §14.9).
	// La skill usa la CLI `agent-browser` de npm, que instala installNpmGlobals; Chromium baja con `agent-browser install`.
	{repo: "vercel-labs/agent-browser", skills: []string{"agent-browser"}},
	// Interroga al usuario hasta cerrar las decisiones antes de programar (alternativa a interview-me).
	// `grill-me` es solo el comando: su SKILL.md delega en `grilling`, que trae el método. Van las dos.
	// `improve-codebase-architecture` (revisión de arquitectura, solo si el usuario la pide, §14.9) llama a
	// `codebase-design`, `domain-modeling` y `grilling`. No va el plugin `mattpocock-skills`: trae las 27 skills
	// del repo, y varias repiten o contradicen las del equipo (`tdd`, `code-review`, `implement`).
	{repo: "mattpocock/skills", skills: []string{
		"grill-me", "grilling", "improve-codebase-architecture", "codebase-design", "domain-modeling",
	}},
	// Busca e instala skills de skills.sh según la tarea (alternativa a using-agent-skills)
	{repo: "vercel-labs/skills", skills: []string{"find-skills"}},
	// Código mínimo: reglas de ponytail en todos los agentes (las 6 skills)
	{repo: "DietrichGebert/ponytail", skills: []string{"*"}},
	// Skills de ingeniería por fase; sin test-driven-development (§8: el front no escribe archivos de test).
	// browser-testing-with-devtools sí va: prueba en el navegador con Chrome DevTools MCP, sin archivos (§8.3)
	{
		repo: "addyosmani/agent-skills",
		skills: []string{
			"api-and-interface-design", "browser-testing-with-devtools", "ci-cd-and-automation",
			"code-review-and-quality", "code-simplification", "constraint-driven-development", "context-engineering",
			"debugging-and-error-recovery", "deprecation-and-migration", "documentation-and-adrs",
			"doubt-driven-development", "frontend-ui-engineering", "git-workflow-and-versioning", "idea-refine",
			"incremental-implementation", "interview-me", "observability-and-instrumentation",
			"performance-optimization", "planning-and-task-breakdown", "security-and-hardening", "shipping-and-launch",
			"source-driven-development", "spec-driven-development", "using-agent-skills",
		},
	},
}

// Juegos: lo común de proceso y la auditoría. Nada de skills de seguridad web, UI web ni navegador. Tampoco
// colecciones de terceros por motor: lo que sirve está en las referencias de develop-game
var gameExternal = []skillSource{
	{repo: "cloudflare/security-audit-skill", skills: []string{"security-audit"}},
	{repo: "DietrichGebert/ponytail", skills: []string{"*"}},
	{repo: "mattpocock/skills", skills: []string{
		"improve-codebase-architecture", "codebase-design", "domain-modeling", "grilling",
	}},
	{
		repo: "addyosmani/agent-skills",
		skills: []string{
			"code-review-and-quality", "code-simplification", "debugging-and-error-recovery", "idea-refine",
			"incremental-implementation", "performance-optimization", "planning-and-task-breakdown",
			"spec-driven-development", "test-driven-development",
		},
	},
}

// Se quitan en cada instalación (caveman las reinstala): suman descripciones en cada turno y no se usan.
// task-observer: ~11k tokens por sesión. caveman-*: skills de Caveman Cloud, servicio que no se usa.
var unusedSkills = []string{
	"task-observer", "caveman-setup", "caveman-discover", "caveman-evidence-review", "caveman-manage",
	"caveman-optimize", "caveman-learn",
}

// pinnedSource es un repo con su commit fijado y las skills que se instalan de él.
type pinnedSource struct {
	repo, ref string
	skills    []string
}

// Unión de varias listas: un repo aparece una vez, con su commit fijado y las skills de todos sin repetir
func mergeSkillLists(lists ...[]skillSource) []pinnedSource {
	var merged []pinnedSource
	index := map[string]int{}
	for _, list := range lists {
		for _, source := range list {
			at, seen := index[source.repo]
			if !seen {
				at = len(merged)
				index[source.repo] = at
				merged = append(merged, pinnedSource{repo: source.repo, ref: pinned[source.repo]})
			}
			merged[at].skills = unique(append(merged[at].skills, source.skills...))
		}
	}
	return merged
}

// externalFor es la unión de las skills externas de los stacks.
func externalFor(keys []string) []pinnedSource {
	lists := make([][]skillSource, len(keys))
	for i, key := range keys {
		lists[i] = stacks[key].external
	}
	return mergeSkillLists(lists...)
}

// skillNames son los nombres de skills de una lista de repos, en orden.
func skillNames(sources []pinnedSource) []string {
	var names []string
	for _, source := range sources {
		names = append(names, source.skills...)
	}
	return names
}
