/**
 * Dónde vive la configuración global de cada agente. Un agente cuenta como instalado si su carpeta existe:
 * el instalador nunca la crea para un agente que no está.
 *
 * Rutas de OpenCode, Kilo Code, Qwen Code, Windsurf, Kiro y Copilot CLI revisadas en 2026-11: son las
 * que usa cada agente para skills e instrucciones globales. Al sumar un agente, confirmar su ruta en la
 * documentación del agente (fila "Docs de agentes" de FUENTES.md).
 */

const fs = require('node:fs');
const path = require('node:path');

// XDG_CONFIG_HOME solo si es absoluto, como hace OpenCode
const xdg = (home) => (path.isAbsolute(process.env.XDG_CONFIG_HOME ?? '') ? process.env.XDG_CONFIG_HOME : path.join(home, '.config'));

const ROOTS = {
  claude: (home) => path.join(home, '.claude'),
  // Codex y Copilot CLI aceptan mover su carpeta con una variable de entorno
  codex: (home) => process.env.CODEX_HOME || path.join(home, '.codex'),
  copilot: (home) => process.env.COPILOT_HOME || path.join(home, '.copilot'),
  cursor: (home) => path.join(home, '.cursor'),
  gemini: (home) => path.join(home, '.gemini'),
  antigravity: (home) => path.join(home, '.gemini', 'config'),
  opencode: (home) => path.join(xdg(home), 'opencode'),
  kilo: (home) => path.join(home, '.config', 'kilo'),
  qwen: (home) => path.join(home, '.qwen'),
  windsurf: (home) => path.join(home, '.codeium', 'windsurf'),
  kiro: (home) => path.join(home, '.kiro'),
};
const rootOf = (home, key) => ROOTS[key](home);
// La carpeta raíz de un agente no se borra nunca: que exista es lo que lo da por instalado
// (en Windows las rutas no distinguen mayúsculas)
const samePath = (a, b) => (process.platform === 'win32' ? path.resolve(a).toLowerCase() === path.resolve(b).toLowerCase() : path.resolve(a) === path.resolve(b));
const isAgentRoot = (home, dir) => Object.values(ROOTS).some((root) => samePath(root(home), dir));

// Archivo de instrucciones globales de cada agente: recibe el bloque marcado.
// Windsurf (global_rules.md) queda afuera: su límite de caracteres es menor que el bloque.
const INSTRUCTION_FILES = [
  { label: 'Claude Code', root: 'claude', file: 'CLAUDE.md' },
  { label: 'Codex', root: 'codex', file: 'AGENTS.md' },
  { label: 'Gemini CLI', root: 'gemini', file: 'GEMINI.md' },
  { label: 'OpenCode', root: 'opencode', file: 'AGENTS.md' },
  { label: 'Kilo Code', root: 'kilo', file: 'AGENTS.md' },
  { label: 'Qwen Code', root: 'qwen', file: 'QWEN.md' },
  { label: 'Copilot CLI', root: 'copilot', file: 'copilot-instructions.md' },
];

// Carpetas de skills propias de cada agente, además de las tres de siempre (~/.claude/skills,
// ~/.agents/skills y ~/.gemini/config/skills). Solo con `--agent all` y si el agente está instalado.
const EXTRA_SKILL_ROOTS = [
  { label: 'OpenCode', root: 'opencode' },
  { label: 'Kilo Code', root: 'kilo' },
  { label: 'Qwen Code', root: 'qwen' },
  { label: 'Windsurf', root: 'windsurf' },
  { label: 'Kiro', root: 'kiro' },
  { label: 'Cursor', root: 'cursor' },
  { label: 'Gemini CLI', root: 'gemini' },
  { label: 'Copilot CLI', root: 'copilot' },
];

// Carpetas globales de skills de los agentes que se pueden elegir con --agent. `all` (y cursor, windsurf,
// universal, copilot) usa las tres.
const SKILL_DIRS = {
  antigravity: [['.gemini', 'config', 'skills'], 'Antigravity'],
  claude: [['.claude', 'skills'], 'Claude Code'],
  // Carpeta de skills de usuario de Codex (documentada: $HOME/.agents/skills)
  codex: [['.agents', 'skills'], 'Codex'],
};

/**
 * Carpetas de skills globales de los agentes elegidos, como pares [carpeta, nombre del agente].
 * @param {string} home
 * @param {'all' | string[]} agents
 * @returns {string[][]}
 */
function skillDirs(home, agents) {
  const all = agents === 'all';
  // Con todos los agentes, también la carpeta de skills propia de cada agente que esté instalado
  const extraDirs = all
    ? EXTRA_SKILL_ROOTS.filter(({ root }) => fs.existsSync(rootOf(home, root))).map(({ root, label }) => [path.join(rootOf(home, root), 'skills'), label])
    : [];
  // Con todos los agentes, Antigravity solo si está: crear ~/.gemini haría pasar a Gemini CLI por instalado
  const coreAgents = (all ? Object.keys(SKILL_DIRS) : agents).filter((agent) => !all || agent !== 'antigravity' || fs.existsSync(rootOf(home, 'gemini')));
  return [...coreAgents.map((agent) => [path.join(home, ...SKILL_DIRS[agent][0]), SKILL_DIRS[agent][1]]), ...extraDirs];
}

// Archivo donde cada agente lee sus hooks de inicio de sesión (rutas y formato revisados en 2026-11 en la
// documentación de cada uno). `dedicated`: el archivo es solo de hooks, así que vacío se borra; el de Gemini CLI
// es su settings.json. Windsurf no documenta un hook de inicio y OpenCode solo los acepta como plugin.
// `agent`: el nombre de `--agent` que lo incluye. Sin él, solo con todos los agentes: `--agent cursor` y
// `--agent universal` ya instalan en todos.
const NOTICE_HOOKS = [
  { key: 'codex', label: 'Codex', root: 'codex', file: ['hooks.json'], dedicated: true, agent: 'codex' },
  { key: 'gemini', label: 'Gemini CLI', root: 'gemini', file: ['settings.json'], dedicated: false },
  { key: 'cursor', label: 'Cursor', root: 'cursor', file: ['hooks.json'], dedicated: true },
  { key: 'copilot', label: 'Copilot CLI', root: 'copilot', file: ['hooks', 'mrydex-ai.json'], dedicated: true },
  { key: 'antigravity', label: 'Antigravity', root: 'antigravity', file: ['hooks.json'], dedicated: true, agent: 'antigravity' },
];

// Carpetas que aparecieron después de calcular `known`: un agente cuya carpeta se creó a mitad de la corrida
const lateSkillDirs = (home, agents, known) => skillDirs(home, agents).filter(([dir]) => !known.some(([seen]) => seen === dir));

module.exports = { rootOf, isAgentRoot, NOTICE_HOOKS, INSTRUCTION_FILES, EXTRA_SKILL_ROOTS, SKILL_DIRS, skillDirs, lateSkillDirs };
