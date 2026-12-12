/**
 * Subagentes del equipo en el formato de cada agente de IA y bloque global de instrucciones.
 * Formatos verificados en la documentación oficial de cada agente (ver §14.3.2 de las skills).
 */

const fs = require('node:fs');
const path = require('node:path');
const { opts, PKG_NAME } = require('./util');
const { writeFileSafe, removeFile, writeOwned, stateDir } = require('./state');
const { rootOf, INSTRUCTION_FILES } = require('./agents');
const { STACKS, rolesFor } = require('./stacks');
const { EXPLORE_ROLE } = require('./roles');

const markdown = (frontmatter, body) => `---\n${frontmatter.join('\n')}\n---\n\n${body}\n`;

// Entre comillas: una descripción con `: ` suelta no es YAML válido y un parser estricto descarta el agente
const description = (text) => `description: ${JSON.stringify(text)}`;
// Dentro de un string básico de TOML
const tomlString = (text) => text.replaceAll('"', String.raw`\"`);

// Un escritor por agente: carpeta global, nombre de archivo y contenido en su formato.
// `root` = clave de lib/agents.js: su carpeta indica que el agente está instalado en la máquina.
const TARGETS = [
  {
    label: 'Claude Code',
    root: 'claude',
    file: (r) => `${r.name}.md`,
    render: (r) =>
      markdown(
        [
          `name: ${r.name}`,
          description(r.claudeDescription ?? r.description),
          `model: ${r.cheap ? 'haiku' : 'sonnet'}`,
          `effort: ${r.cheap ? 'low' : 'medium'}`,
          ...(r.readonly ? [`tools: Read, Grep, Glob, Bash${r.web ? ', WebFetch, WebSearch' : ''}`] : []),
        ],
        r.instructions,
      ),
  },
  {
    label: 'Codex',
    root: 'codex',
    file: (r) => `${r.name.replaceAll('-', '_')}.toml`,
    // Sin `model`: hereda el del usuario y abarata con menos razonamiento (los ids cambian seguido).
    // Sin `sandbox_mode`: en el archivo de un agente Codex lo ignora, rige el de la sesión (doc de subagents).
    render: (r) =>
      [
        `name = "${r.name.replaceAll('-', '_')}"`,
        `description = "${tomlString(r.description)}"`,
        `model_reasoning_effort = "${r.cheap ? 'low' : 'medium'}"`,
        `developer_instructions = """\n${r.instructions}\n"""`,
        '',
      ].join('\n'),
  },
  {
    label: 'Cursor',
    root: 'cursor',
    file: (r) => `${r.name}.md`,
    render: (r) =>
      markdown(
        [`name: ${r.name}`, description(r.description), 'model: inherit', `readonly: ${r.readonly}`],
        r.instructions,
      ),
  },
  {
    label: 'Gemini CLI',
    root: 'gemini',
    file: (r) => `${r.name}.md`,
    render: (r) =>
      markdown(
        [`name: ${r.name}`, description(r.description), `model: ${r.cheap ? 'flash' : 'inherit'}`],
        r.instructions,
      ),
  },
  {
    label: 'Antigravity',
    root: 'antigravity',
    file: (r) => `${r.name}.md`,
    render: (r) =>
      markdown(
        [`name: ${r.name}`, description(r.description), `model: ${r.cheap ? 'flash' : 'inherit'}`, 'subagent: true'],
        r.instructions,
      ),
  },
  {
    label: 'Copilot (VS Code)',
    root: 'copilot',
    file: (r) => `${r.name}.agent.md`,
    render: (r) =>
      markdown(
        [
          `name: ${r.name}`,
          description(r.description),
          // Alias que valen en el harness Copilot y en el Local (los nombres `search/codebase` son solo del Local, deprecado)
          ...(r.readonly ? ["tools: ['read', 'search', 'web']"] : []),
        ],
        r.instructions,
      ),
  },
];

// `--agent claude` / `codex` instalan solo en ese agente; `antigravity` solo recibe la skill
const AGENT_LABELS = { claude: 'Claude Code', codex: 'Codex' };

const BLOCK_START = `<!-- ${PKG_NAME}:start -->`;
const BLOCK_END = `<!-- ${PKG_NAME}:end -->`;

const list = (items) => (items.length > 1 ? `${items.slice(0, -1).join(', ')} or ${items.at(-1)}` : items[0]);

// Motor de la revisión con evidencia: copia suelta de hooks/review.js, para cualquier agente
const reviewScript = () => path.join(stateDir(), 'review.js');

// Sección del bloque global. Corta a propósito: cada línea se paga en todas las sesiones.
const reviewBlock = () => {
  const run = `node "${reviewScript().replaceAll('\\', '/')}"`;
  return `## Review with evidence (assess every code change before reporting it as done; review when the risk is high)

\`${run} <command>\` binds a review to the exact change (hash of the diff) and writes a receipt.

1. \`assess\`: read-only risk of the current change (\`passive | medium | high\`). If you know the change is riskier than it says, add \`--escalate-item <1-6> --escalate-reason "<why>"\` to it and to \`start\` (1 data or irreversible effects, 2 security, 3 contracts others consume, 4 concurrency, 5 delivery or environment, 6 no test would catch it).
2. \`high\`, or the user asks for a review: \`start\`, then launch every lens it lists as a subagent, in parallel, each with the diff command and the verbatim request. Save each answer with \`record --lens <name> --verdict ok|hallazgos --summary "<one line>"\` (\`ok\` = no ALTO or MEDIO finding; a specialist that ends with \`LISTO\` is \`ok\`, anything else is \`hallazgos\`). Only what the change adds or makes worse counts: a problem that was already there is \`PREVIO\`, tell the user and do not fix it unasked. If a lens has findings, pass them to \`refutador\` and record its verdict the same way. Run build and tests through \`run -- <command>\` so the result is bound to the change.
3. Confirmed findings: fix them and \`start\` again (the fixed change is a new review: every lens looks at it again). If findings are still confirmed after two corrections, stop correcting: report what is open and let the user decide. \`approve\` writes the receipt: quote its id in your final answer. If it refuses, report what is missing; never claim a review without a receipt.
4. A receipt never authorizes commit, push or PR: those stay with the user. \`passive\` and \`medium\` need no review unless asked. \`status\` shows the next step.`;
};

// Instrucciones globales de usuario: cargar siempre la skill del stack y, en Claude Code y Codex (no
// delegan solos), pedir la delegación en forma explícita. Un solo bloque para todos los stacks
// instalados: las secciones comunes (graphify, herramientas, delegación) van una vez.
function delegationBlock(stackKeys, memoryBlock = '') {
  const blocks = stackKeys.map((key) => STACKS[key].block);
  const each = (field, separator = ' / ') => blocks.map((block) => block[field]).join(separator);
  const verifiers = list([...blocks.flatMap((block) => block.verifiers), '`revisor-auth`', '`auditor-contrato-api`']);
  return `${BLOCK_START}
${each('skill', '\n\n')}

## Graphify (no ceremony, any git repo)

No startup or closing command: the git \`post-commit\` hook keeps the graph current. Search by name (symbol, file, literal text) with grep / Glob directly. \`graphify query "<question>" --budget 800\` only for a flow question with no known name, with \`graphify update .\` right before it; if it returns unrelated nodes, back to grep. Measured: \`grep -l\` cost 10 to 120 times less than a graph query, also in a 12,600-node repo, where \`graphify update .\` takes 17 s. If graphify is missing: \`pip install graphifyy && graphify install\` (outside Claude Code add \`--platform <agent>\`). If it creates \`.gitattributes\` or \`graphify-out/\`, add them to \`.gitignore\`. If something fails, tell me the exact error.

## Agent tools

Installed by ${PKG_NAME}. Each one says when it applies; if one is missing, install it without asking (I chose them with this installer and want them present) and tell me in one line (exact error if it fails); in a read-only request do not install it, only tell me:

- **ponytail**: write only the code the task needs. Prefer the platform and standard library over new dependencies or abstractions. Before the final answer on a non-trivial code change (${each('review')}), run \`ponytail-review\` on the diff.
- **agent-skills**: use the skill that matches the phase (spec, plan, build, review, ship). ${each('tests', ' ')}
- **External skills by area**: besides the team skill's rules, load the external skill that matches the area of the task (table in ${each('externalTable')}). On conflict, the repo rule wins.
- **claude-code-setup** (Claude Code): in a repo with no \`.claude/\` folder, offer \`claude-automation-recommender\` at most once per conversation and run it only if I accept.
- **Security**: for a vulnerability scan of the code, use the \`claude-security\` plugin (Claude Code); for focused web/API/${each('packages', '/')} checks, the matching Anthropic-Cybersecurity-Skills or claude-red \`offensive-*\` skill. A security audit of a feature or the repo, also a read-only one, loads \`security-audit\` and the deep skill of each sensitive area or finding before it reports (${each('securityAudit')}), one per attack class or control; naming them is not enough. A read-only audit uses \`security-audit\` in guide mode (its full run writes a report), the audit that fixes runs it in full, and a question about one part loads only \`security-audit\` in guide mode. \`claude-security\` is never one of those deep skills: explicit request or accepted cost only. Use \`offensive-*\` only to harden the project's own code against that attack surface (${each('offensive')}), never against third-party systems.

## Delegation to subagents (explicit, standing user request)

You orchestrate. I explicitly authorize and ask you to delegate to subagents, without waiting for me to ask, **only when it lowers total cost**:

- Exploration where you would read 3+ files you will not edit, or whose location is unknown, "how does X work" across modules, and long logs or build / test output: \`Explore\` in Claude Code (Haiku; one call with the whole question, never pass \`model\`), \`investigador\` in other agents. A lookup that one or two greps would settle stays with you. In Claude Code use \`investigador\` only for web docs, auth or security analysis, or when the \`Explore\` answer is incomplete.
- After delegating, answer from the report. Do not re-read or re-search what it covered: that pays twice and cancels the saving. Read only the files you will edit, or one exact range for a claim that looks wrong or that a risky decision depends on.
- Mechanical edits across 8+ files once the approach is decided: \`ejecutor\`. Orient with grep / Glob, write a short brief (files, pattern, one example), hand it off, then review the diff. For fewer files, edit yourself: in a measured test (3 files), delegating cost 38% more.
- Checking a large diff (3+ files) against the checklists: \`revisor-checklist\` (\`revisor_checklist\` in Codex, cheap).
${blocks.flatMap((block) => block.delegation).map((line) => `- ${line}`).join('\n')}
- API contract drift between the backend and the front (after changing controllers, DTOs or front Request/Response models, or before wiring an endpoint): \`auditor-contrato-api\`.
- Changes to auth (JWT, OIDC, identity provider, guards, auth interceptors, token storage, CORS, LDAP): \`revisor-auth\`.
- Launch independent pieces in parallel.
- Codebase-wide change that splits into 5+ independent units (migrations, a new rule applied to every feature): propose \`/batch <instruction>\` in Claude Code (one background subagent per unit, each in its own worktree; verify with ${each('batchVerify', '; ')}).
- Rule of thumb: delegate if what you would read is 3x or more what you need to know.
- Name the reason in the brief: big exploration, parallel writers, context backstop, or verifier (a high-risk task, a large diff (3+ files) against the checklist, or a change that matches ${verifiers} above). No named reason, or in doubt: do it yourself.

Do it yourself when: 1-2 known files, small edits, the brief would cost as much as the work, the task needs conversation context, plain answers, decisions and the final review.

${reviewBlock()}${memoryBlock ? `

${memoryBlock}` : ''}
${BLOCK_END}`;
}

const delegationPaths = (homeDir) => INSTRUCTION_FILES.map((entry) => path.join(rootOf(homeDir, entry.root), entry.file));

const LEGACY_MARKERS = Object.values(STACKS).map((stack) => stack.legacyMarker);
// Bloque marcado entero, con las líneas en blanco que lo separan del texto de arriba
const markedBlock = (marker) => new RegExp(String.raw`\n*<!-- ${marker}:start -->[\s\S]*?<!-- ${marker}:end -->\n?`);
const dropBlock = (text, marker) => text.replace(markedBlock(marker), (match) => (match.endsWith('\n') ? '\n' : ''));

// Texto con el bloque agregado al final, separado por una línea en blanco de lo que había
function appendBlock(current, block) {
  let separator = '';
  if (current) separator = current.endsWith('\n') ? '\n' : '\n\n';
  return `${current}${separator}${block}\n`;
}

// Contenido del archivo con el bloque puesto, reemplazado o quitado (block = null).
// null: hay un marcador sin su par (editado a mano) y reemplazar borraría texto del usuario.
function withBlock(current, block) {
  const start = current.indexOf(BLOCK_START);
  const end = current.indexOf(BLOCK_END);
  if (start !== -1 && end > start) {
    return block ? current.slice(0, start) + block + current.slice(end + BLOCK_END.length) : dropBlock(current, PKG_NAME);
  }
  if (start !== -1 || end !== -1) return null;
  return block ? appendBlock(current, block) : current;
}

// Inserta, reemplaza o quita (block = null) el bloque marcado. El resto del archivo no se toca.
// `legacyMarkers`: bloques de los paquetes anteriores (skills-backend-mrydex, skills-frontend-mrydex) que
// este reemplaza.
function upsertBlock(filePath, block, legacyMarkers = []) {
  if (!fs.existsSync(filePath) && !block) return;
  let current = fs.existsSync(filePath) ? fs.readFileSync(filePath, 'utf8') : '';
  for (const marker of legacyMarkers) current = dropBlock(current, marker);
  const next = withBlock(current, block);
  if (next === null) {
    console.log(`  ⚠ ${filePath}: bloque de ${PKG_NAME} incompleto, no se actualizó`);
    return;
  }
  // El archivo era solo el bloque: no queda vacío
  if (next.trim() === '') removeFile(filePath);
  else writeFileSafe(filePath, next.replace(/^\n+/, ''));
}

// `graphify install` reescribe los archivos globales y se lleva los bloques marcados (el de este paquete
// y los de los anteriores). Se guardan antes y se devuelven los que falten después, tal como estaban.
const MARKED_BLOCKS = new RegExp(String.raw`<!-- (${[PKG_NAME, ...LEGACY_MARKERS].join('|')}):start -->[\s\S]*?<!-- \1:end -->`, 'g');

function snapshotBlocks(homeDir) {
  const saved = [];
  for (const filePath of delegationPaths(homeDir)) {
    if (!fs.existsSync(filePath)) continue;
    saved.push({ filePath, blocks: fs.readFileSync(filePath, 'utf8').match(MARKED_BLOCKS) || [] });
  }
  return saved;
}

function restoreBlock(filePath, block) {
  const current = fs.existsSync(filePath) ? fs.readFileSync(filePath, 'utf8') : '';
  const startMarker = block.slice(0, block.indexOf('\n'));
  if (!current.includes(startMarker)) writeFileSafe(filePath, appendBlock(current, block));
}

function restoreBlocks(saved) {
  for (const { filePath, blocks } of saved) {
    for (const block of blocks) restoreBlock(filePath, block);
  }
}

// Lee ~/.claude/settings.json: {} si no existe, null si no es un objeto JSON válido.
function readClaudeSettings(settingsPath) {
  if (!fs.existsSync(settingsPath)) return {};
  try {
    // Sin el BOM que agregan PowerShell 5 y algunos editores de Windows
    const settings = JSON.parse(fs.readFileSync(settingsPath, 'utf8').replace(/^\uFEFF/, ''));
    return settings && typeof settings === 'object' && !Array.isArray(settings) ? settings : null;
  } catch {
    return null;
  }
}

// Claude Code pide aprobación en cada `graphify`; se permite solo ese comando.
const GRAPHIFY_PERMISSIONS = ['query', 'update', 'explain', 'path']
  .flatMap((cmd) => [`Bash(graphify ${cmd}:*)`, `PowerShell(graphify ${cmd}:*)`]);

function allowGraphifyInClaude(homeDir, settingsState, log) {
  const settingsPath = path.join(homeDir, '.claude', 'settings.json');
  const settings = readClaudeSettings(settingsPath);
  if (!settings) {
    log('~/.claude/settings.json no es JSON válido: no se agregaron permisos de graphify');
    return;
  }
  settings.permissions ??= {};
  settings.permissions.allow ??= [];
  // Versiones previas daban `graphify:*` (incluye `graphify install`, que reescribe ~/.claude/CLAUDE.md)
  const LEGACY = new Set(['Bash(graphify:*)', 'PowerShell(graphify:*)']);
  const hadLegacy = settings.permissions.allow.some((rule) => LEGACY.has(rule));
  settings.permissions.allow = settings.permissions.allow.filter((rule) => !LEGACY.has(rule));
  const missing = GRAPHIFY_PERMISSIONS.filter((rule) => !settings.permissions.allow.includes(rule));
  if (missing.length === 0 && !hadLegacy) return;
  settings.permissions.allow.push(...missing);
  remember(settingsState, 'allow', missing);
  if (opts.dryRun) return;
  writeFileSafe(settingsPath, `${JSON.stringify(settings, null, 2)}
`);
  log(`Claude Code: graphify permitido sin aprobación (${missing.join(', ')})`);
}

// Reglas que agregó esta función en corridas anteriores: `uninstall` quita solo esas
const remember = (settingsState, key, values) => {
  if (values.length) settingsState[key] = [...new Set([...(settingsState[key] ?? []), ...values])];
};

/**
 * Deja los subagentes y el bloque global de los stacks pedidos en cada agente presente en el home.
 * Sin stacks (desinstalación) quita el bloque; los archivos de subagentes los borra la poda del estado.
 * @param {{ homeDir: string, stacks: string[], agents: 'all' | string[], settingsState: object, memoryBlock?: string, memoryAgents?: string[], log: (msg: string) => void }} options
 */
function installSubagents({ homeDir, stacks, agents, settingsState, memoryBlock, memoryAgents = [], log }) {
  const allowed = agents === 'all' ? null : agents.map((agent) => AGENT_LABELS[agent]).filter(Boolean);
  const selected = (label) => !allowed || allowed.includes(label);
  // Elegido y con su carpeta en el home: el agente está instalado en la máquina
  const present = (entry) => selected(entry.label) && fs.existsSync(rootOf(homeDir, entry.root));
  const roles = rolesFor(stacks);
  const installed = roles.length ? TARGETS.filter(present) : [];
  for (const target of installed) writeRoles(homeDir, target, roles);

  const legacyMarkers = stacks.map((key) => STACKS[key].legacyMarker);
  // El protocolo de memoria va solo donde está el MCP: en los demás agentes pediría herramientas que no existen
  const memoryFor = (label) => (memoryAgents.includes(label) ? memoryBlock : '');
  const blockFor = (label) => (stacks.length ? delegationBlock(stacks, memoryFor(label)) : null);
  for (const entry of INSTRUCTION_FILES.filter(present)) {
    upsertBlock(path.join(rootOf(homeDir, entry.root), entry.file), blockFor(entry.label), legacyMarkers);
  }

  if (stacks.length && selected('Claude Code') && fs.existsSync(path.join(homeDir, '.claude'))) allowGraphifyInClaude(homeDir, settingsState, log);

  if (installed.length > 0) {
    const labels = installed.map((target) => target.label);
    const explore = labels.includes('Claude Code') ? ' (+ Explore en Haiku en Claude Code)' : '';
    log(`Subagentes ${roles.map((role) => role.name).join(' / ')}: ${labels.join(', ')}${explore}`);
  }
}

function writeRoles(homeDir, target, roles) {
  const dir = path.join(rootOf(homeDir, target.root), 'agents');
  // Si el usuario ya tenía un agente con ese nombre (`Explore` es de fábrica), queda en el snapshot de la corrida
  for (const role of target.label === 'Claude Code' ? [...roles, EXPLORE_ROLE] : roles) {
    writeOwned(path.join(dir, target.file(role)), target.render(role));
  }
}

module.exports = {
  PKG_NAME, LEGACY_MARKERS, delegationPaths, delegationBlock, reviewScript,
  installSubagents, readClaudeSettings, snapshotBlocks, restoreBlocks, remember,
};
