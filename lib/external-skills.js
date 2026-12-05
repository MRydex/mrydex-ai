/**
 * Skills de terceros por stack. `skills add` clona el repo en cada instalación, así que siempre queda la
 * última versión. Con los dos stacks se instala la unión, una sola vez por repo de origen.
 * `node bin/check.js --online` verifica que cada una siga existiendo.
 */

// Skills de seguridad de la auditoría por áreas (§11.5, §11.6), globales con el Skills CLI.
// `skills add` clona el repo en cada instalación, así que siempre queda la última versión.
const BACK_SECURITY_SKILLS = [
  { repo: 'cloudflare/security-audit-skill', skills: ['security-audit'] },
  {
    repo: 'mukul975/Anthropic-Cybersecurity-Skills',
    // El repo trae 818 skills (~40k tokens de descripciones por sesión): solo las de APIs, auth y supply chain
    skills: [
      'testing-api-security-with-owasp-top-10', 'testing-cors-misconfiguration',
      'testing-for-json-web-token-vulnerabilities', 'implementing-jwt-signing-and-verification',
      'configuring-oauth2-authorization-flow', 'performing-oauth-scope-minimization-review',
      'performing-web-application-vulnerability-triage', 'implementing-secret-scanning-with-gitleaks',
      'generating-and-analyzing-sboms',
      // Network y Blue Team de la auditoría de seguridad (§11.6)
      'performing-ssl-tls-security-assessment', 'configuring-tls-1-3-for-secure-communications',
      'performing-security-headers-audit', 'testing-for-host-header-injection', 'performing-web-cache-poisoning-attack',
      'testing-websocket-api-security', 'exploiting-websocket-vulnerabilities', 'scanning-network-with-nmap-advanced',
      'performing-api-rate-limiting-bypass', 'implementing-api-rate-limiting-and-throttling',
      'implementing-api-abuse-detection-with-rate-limiting', 'implementing-mtls-for-zero-trust-services',
      'analyzing-web-server-logs-for-intrusion', 'performing-threat-modeling-with-owasp-threat-dragon',
      'performing-clickjacking-attack-test', 'performing-csrf-attack-simulation',
      'detecting-malicious-npm-packages', 'detecting-typosquatting-packages-in-npm-pypi',
    ],
  },
  {
    repo: 'SnailSploit/claude-red',
    // Solo la superficie de una API .NET, como Red Team sobre el código propio (§11.6), nunca contra terceros
    skills: [
      'offensive-sqli', 'offensive-ssrf', 'offensive-ssti', 'offensive-idor', 'offensive-xxe',
      'offensive-deserialization', 'offensive-file-upload', 'offensive-business-logic', 'offensive-open-redirect',
      'offensive-parameter-pollution', 'offensive-race-condition', 'offensive-request-smuggling', 'offensive-graphql',
      'offensive-api-security', 'offensive-jwt', 'offensive-oauth', 'offensive-dependency-confusion',
      'offensive-supply-chain', 'offensive-reporting', 'offensive-tls-attacks', 'offensive-network-attacks',
      'offensive-cloud',
    ],
  },
];

// Skills de terceros que no son de seguridad, misma instalación global
// No se instalan colecciones genéricas de skills de Angular o TypeScript (revisado en 2026-11): se activan en
// las mismas tareas que esta skill y la contradicen (Reactive Forms en producción, effect() para llamadas HTTP,
// uniones de tipos prohibidas); lo útil (Scope Rule, NgOptimizedImage, @defer) ya está en las referencias.
const BACK_EXTERNAL_SKILLS = [
  // Revisión de arquitectura, solo si el usuario la pide (§14.9): `improve-codebase-architecture` llama a las
  // otras tres
  {
    repo: 'mattpocock/skills',
    skills: ['improve-codebase-architecture', 'codebase-design', 'domain-modeling', 'grilling'],
  },
  // Código mínimo: reglas de ponytail en todos los agentes (las 6 skills)
  { repo: 'DietrichGebert/ponytail', skills: ['*'] },
  // Skills de ingeniería por fase; sin browser-testing-with-devtools ni frontend-ui-engineering (no aplican a backend)
  {
    repo: 'addyosmani/agent-skills',
    skills: [
      'api-and-interface-design', 'ci-cd-and-automation', 'code-review-and-quality', 'code-simplification',
      'constraint-driven-development', 'context-engineering', 'debugging-and-error-recovery',
      'deprecation-and-migration', 'documentation-and-adrs', 'doubt-driven-development',
      'git-workflow-and-versioning', 'idea-refine', 'incremental-implementation', 'interview-me',
      'observability-and-instrumentation', 'performance-optimization', 'planning-and-task-breakdown',
      'security-and-hardening', 'shipping-and-launch', 'source-driven-development', 'spec-driven-development',
      'test-driven-development', 'using-agent-skills',
    ],
  },
];

// Frontend: seguridad y el resto en una sola lista (las colecciones genéricas tampoco, ver arriba)
const FRONT_EXTERNAL_SKILLS = [
  { repo: 'cloudflare/security-audit-skill', skills: ['security-audit'] },
  {
    repo: 'mukul975/Anthropic-Cybersecurity-Skills',
    // El repo trae 818 skills: todas juntas suman ~40k tokens de descripciones en cada sesión.
    // Solo las de AppSec web, APIs y supply chain de npm, que aplican a Angular + .NET.
    skills: [
      'testing-for-xss-vulnerabilities', 'testing-cors-misconfiguration', 'performing-csrf-attack-simulation',
      'exploiting-prototype-pollution-in-javascript', 'testing-for-json-web-token-vulnerabilities',
      'implementing-jwt-signing-and-verification', 'configuring-oauth2-authorization-flow',
      'performing-oauth-scope-minimization-review', 'testing-api-security-with-owasp-top-10',
      'performing-web-application-vulnerability-triage', 'detecting-malicious-npm-packages',
      'detecting-typosquatting-packages-in-npm-pypi', 'generating-and-analyzing-sboms',
      'implementing-secret-scanning-with-gitleaks',
      // Network y Blue Team de la auditoría de seguridad (§15.14)
      'performing-ssl-tls-security-assessment', 'configuring-tls-1-3-for-secure-communications',
      'performing-security-headers-audit', 'testing-for-host-header-injection', 'performing-web-cache-poisoning-attack',
      'performing-clickjacking-attack-test', 'testing-websocket-api-security', 'exploiting-websocket-vulnerabilities',
      'scanning-network-with-nmap-advanced', 'analyzing-web-server-logs-for-intrusion',
      'performing-threat-modeling-with-owasp-threat-dragon',
    ],
  },
  {
    repo: 'SnailSploit/claude-red',
    // Librería ofensiva entera (exploit-dev, shellcode, EDR-evasion, C2, AD, k8s, wireless...).
    // Solo la superficie de ataque de una web app Angular + .NET: web, API, auth y supply chain.
    // Se usan como Red Team para endurecer el código propio contra esos ataques (§15.2), nunca
    // contra sistemas de terceros. Fuera: exploit binario, evasión, persistencia, post-explotación.
    skills: [
      'offensive-sqli', 'offensive-xss', 'offensive-ssrf', 'offensive-ssti', 'offensive-idor',
      'offensive-xxe', 'offensive-deserialization', 'offensive-file-upload', 'offensive-business-logic',
      'offensive-open-redirect', 'offensive-parameter-pollution', 'offensive-race-condition',
      'offensive-request-smuggling', 'offensive-graphql', 'offensive-api-security', 'offensive-jwt',
      'offensive-oauth', 'offensive-dependency-confusion', 'offensive-supply-chain', 'offensive-reporting',
      'offensive-tls-attacks', 'offensive-network-attacks',
    ],
  },
  {
    repo: 'emilkowalski/skills',
    // Solo estas 9, las de web sin React. El resto del repo no se instala: nativo (write-swift, animate-expo,
    // mobile-native, apple-design), consultas (ask-emil, ask-sonner, learn-taste) y las que repiten a
    // improve-animations / review-animations (animation-performance, choreograph, gestures, remove-animations)
    skills: [
      'animate', 'animation-vocabulary', 'break-ui', 'emil-design-eng',
      'find-animation-opportunities', 'improve-animations', 'pick-ui-library', 'prototype', 'review-animations',
    ],
  },
  // Web Interface Guidelines de Vercel: audita .html/.scss (a11y + UX) y devuelve archivo:línea (§14.9)
  { repo: 'vercel-labs/agent-skills', skills: ['web-design-guidelines'] },
  // Navegador headless para verificar una pantalla sin dejar archivos de test (§8, §14.9).
  // La skill usa la CLI `agent-browser` de npm, que instala installExternalSkills; Chromium baja con `agent-browser install`.
  { repo: 'vercel-labs/agent-browser', skills: ['agent-browser'] },
  // Interroga al usuario hasta cerrar las decisiones antes de programar (alternativa a interview-me).
  // `grill-me` es solo el comando: su SKILL.md delega en `grilling`, que trae el método. Van las dos.
  // `improve-codebase-architecture` (revisión de arquitectura, solo si el usuario la pide, §14.9) llama a
  // `codebase-design`, `domain-modeling` y `grilling`. No va el plugin `mattpocock-skills`: trae las 27 skills
  // del repo, y varias repiten o contradicen las del equipo (`tdd`, `code-review`, `implement`).
  {
    repo: 'mattpocock/skills',
    skills: ['grill-me', 'grilling', 'improve-codebase-architecture', 'codebase-design', 'domain-modeling'],
  },
  // Busca e instala skills de skills.sh según la tarea (alternativa a using-agent-skills)
  { repo: 'vercel-labs/skills', skills: ['find-skills'] },
  // Código mínimo: reglas de ponytail en todos los agentes (las 6 skills)
  { repo: 'DietrichGebert/ponytail', skills: ['*'] },
  // Skills de ingeniería por fase; sin test-driven-development ni browser-testing-with-devtools (§8 de la skill)
  {
    repo: 'addyosmani/agent-skills',
    skills: [
      'api-and-interface-design', 'ci-cd-and-automation', 'code-review-and-quality', 'code-simplification',
      'constraint-driven-development', 'context-engineering', 'debugging-and-error-recovery',
      'deprecation-and-migration', 'documentation-and-adrs', 'doubt-driven-development', 'frontend-ui-engineering',
      'git-workflow-and-versioning', 'idea-refine', 'incremental-implementation', 'interview-me',
      'observability-and-instrumentation', 'performance-optimization', 'planning-and-task-breakdown',
      'security-and-hardening', 'shipping-and-launch', 'source-driven-development', 'spec-driven-development',
      'using-agent-skills',
    ],
  },
];

// Se quitan en cada instalación (caveman las reinstala): suman descripciones en cada turno y no se usan.
// task-observer: ~11k tokens por sesión. caveman-*: skills de Caveman Cloud, servicio que no se usa.
const UNUSED_SKILLS = [
  'task-observer', 'caveman-setup', 'caveman-discover', 'caveman-evidence-review',
  'caveman-manage', 'caveman-optimize', 'caveman-learn',
];

// Unión de varias listas: un repo aparece una vez, con las skills de todos sin repetir
function mergeSkillLists(lists) {
  const byRepo = new Map();
  for (const { repo, skills } of lists.flat()) byRepo.set(repo, [...new Set([...(byRepo.get(repo) ?? []), ...skills])]);
  return [...byRepo].map(([repo, skills]) => ({ repo, skills }));
}

module.exports = {
  BACK_EXTERNAL: [...BACK_SECURITY_SKILLS, ...BACK_EXTERNAL_SKILLS],
  FRONT_EXTERNAL: FRONT_EXTERNAL_SKILLS,
  UNUSED_SKILLS,
  mergeSkillLists,
};
