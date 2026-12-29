package installer

// Third-party skills per stack, each repo pinned to a commit (pinned): a tag or the branch can move, and a
// taken-over repo (TrojanPony) would arrive on its own in the next installation. With several stacks the union is installed, once
// per source repo. `go run ./cmd/dev check --online` verifies that each skill exists at that commit and
// warns when HEAD moved: the diff is read (compare link) and only then is the sha bumped here.

// skills.sh CLI at an exact version: a new version could change how it reads `owner/repo#<sha>` or bring unreviewed
// code. It is bumped by hand, together with the external skills row of FUENTES.md
const skillsCLI = "skills@1.10.1"

// Pinned commit of each source repo (`skills add owner/repo#<sha>`); reviewed on 2026-12-08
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
	// On demand: it is in none of the lists below, the installer does not download it. §14.9 of the front cites this commit
	// in the command proposed to the user; read on 2026-12-17
	"erkamyaman/unslop-anything": "b132a03a9767cb554e83274fcafbc0ab02ce73bc",
}

// skillSource are the skills installed from a repo. `*` = all it brings.
type skillSource struct {
	repo   string
	skills []string
}

// Backend. First the security skills of the area-by-area audit (§11.5, §11.6), global with the Skills
// CLI; then the non-security ones, same global installation.
// Generic collections of Angular or TypeScript skills are not installed (reviewed in 2026-11): they activate on
// the same tasks as this skill and contradict it (Reactive Forms in production, effect() for HTTP calls,
// forbidden type unions); what is useful (Scope Rule, NgOptimizedImage, @defer) is already in the references.
var backExternal = []skillSource{
	{repo: "cloudflare/security-audit-skill", skills: []string{"security-audit"}},
	{
		repo: "mukul975/Anthropic-Cybersecurity-Skills",
		// The repo brings 818 skills (~40k tokens of descriptions per session): only the API, auth and supply chain ones,
		// and the Network and Blue Team ones of the security audit (§11.6)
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
		// Only the surface of a .NET API, as Red Team on the own code (§11.6), never against third parties
		skills: []string{
			"offensive-sqli", "offensive-ssrf", "offensive-ssti", "offensive-idor", "offensive-xxe",
			"offensive-deserialization", "offensive-file-upload", "offensive-business-logic", "offensive-open-redirect",
			"offensive-parameter-pollution", "offensive-race-condition", "offensive-request-smuggling",
			"offensive-graphql", "offensive-api-security", "offensive-jwt", "offensive-oauth",
			"offensive-dependency-confusion", "offensive-supply-chain", "offensive-reporting", "offensive-tls-attacks",
			"offensive-network-attacks", "offensive-cloud",
		},
	},
	// Architecture review, only if the user asks for it (§14.9): `improve-codebase-architecture` calls the
	// other three
	{repo: "mattpocock/skills", skills: []string{
		"improve-codebase-architecture", "codebase-design", "domain-modeling", "grilling",
	}},
	// Minimal code: ponytail rules in all agents (the 6 skills)
	{repo: "DietrichGebert/ponytail", skills: []string{"*"}},
	// Engineering skills by phase; without browser-testing-with-devtools or frontend-ui-engineering (they do not apply to backend)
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

// Frontend: security and the rest in a single list (generic collections neither, see above)
var frontExternal = []skillSource{
	{repo: "cloudflare/security-audit-skill", skills: []string{"security-audit"}},
	{
		repo: "mukul975/Anthropic-Cybersecurity-Skills",
		// The repo brings 818 skills: together they add ~40k tokens of descriptions in every session.
		// Only the web AppSec, API and npm supply chain ones, which apply to Angular + .NET, and the Network and
		// Blue Team ones of the security audit (§15.14)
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
		// The whole offensive library (exploit-dev, shellcode, EDR-evasion, C2, AD, k8s, wireless...).
		// Only the attack surface of an Angular + .NET web app: web, API, auth and supply chain.
		// They are used as Red Team to harden the own code against those attacks (§15.2), never
		// against third-party systems. Out: binary exploitation, evasion, persistence, post-exploitation.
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
		// Only these 9, the web ones without React. The rest of the repo is not installed: native (write-swift, animate-expo,
		// mobile-native, apple-design), queries (ask-emil, ask-sonner, learn-taste) and those that repeat
		// improve-animations / review-animations (animation-performance, choreograph, gestures, remove-animations)
		skills: []string{
			"animate", "animation-vocabulary", "break-ui", "emil-design-eng", "find-animation-opportunities",
			"improve-animations", "pick-ui-library", "prototype", "review-animations",
		},
	},
	// Vercel Web Interface Guidelines: audits .html/.scss (a11y + UX) and returns file:line (§14.9)
	{repo: "vercel-labs/agent-skills", skills: []string{"web-design-guidelines"}},
	// Headless browser to verify a screen without leaving test files (§8, §14.9).
	// The skill uses the npm `agent-browser` CLI, which installNpmGlobals installs; Chromium is downloaded with `agent-browser install`.
	{repo: "vercel-labs/agent-browser", skills: []string{"agent-browser"}},
	// Questions the user until the decisions are closed before coding (alternative to interview-me).
	// `grill-me` is only the command: its SKILL.md delegates to `grilling`, which brings the method. Both go.
	// `improve-codebase-architecture` (architecture review, only if the user asks for it, §14.9) calls
	// `codebase-design`, `domain-modeling` and `grilling`. The `mattpocock-skills` plugin does not go: it brings all 27 skills
	// of the repo, and several repeat or contradict the team's (`tdd`, `code-review`, `implement`).
	{repo: "mattpocock/skills", skills: []string{
		"grill-me", "grilling", "improve-codebase-architecture", "codebase-design", "domain-modeling",
	}},
	// Finds and installs skills from skills.sh according to the task (alternative to using-agent-skills)
	{repo: "vercel-labs/skills", skills: []string{"find-skills"}},
	// Minimal code: ponytail rules in all agents (the 6 skills)
	{repo: "DietrichGebert/ponytail", skills: []string{"*"}},
	// Engineering skills by phase; without test-driven-development (§8: the front does not write test files).
	// browser-testing-with-devtools does go: it tests in the browser with Chrome DevTools MCP, without files (§8.3)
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

// Games: the common process skills and the audit. No web security, web UI or browser skills. Nor
// third-party collections per engine: what is useful is in the develop-game references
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

// Removed in every installation (caveman reinstalls them): they add descriptions on every turn and are not used.
// task-observer: ~11k tokens per session. caveman-*: Caveman Cloud skills, a service that is not used.
var unusedSkills = []string{
	"task-observer", "caveman-setup", "caveman-discover", "caveman-evidence-review", "caveman-manage",
	"caveman-optimize", "caveman-learn",
}

// pinnedSource is a repo with its pinned commit and the skills installed from it.
type pinnedSource struct {
	repo, ref string
	skills    []string
}

// Union of several lists: a repo appears once, with its pinned commit and the skills of all of them without repeats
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

// externalFor is the union of the external skills of the stacks.
func externalFor(keys []string) []pinnedSource {
	lists := make([][]skillSource, len(keys))
	for i, key := range keys {
		lists[i] = stacks[key].external
	}
	return mergeSkillLists(lists...)
}

// skillNames are the skill names of a list of repos, in order.
func skillNames(sources []pinnedSource) []string {
	var names []string
	for _, source := range sources {
		names = append(names, source.skills...)
	}
	return names
}
