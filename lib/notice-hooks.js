/**
 * Aviso de versión nueva dentro de los agentes que no son Claude Code: registra `hooks/update-notice.js` como hook
 * de inicio de sesión en la configuración global de cada agente instalado (las rutas están en `NOTICE_HOOKS` de
 * lib/agents.js). Claude Code tiene el suyo en session-start.js.
 *
 * Cada agente tiene su formato; la entrada propia se reconoce porque corre el script con `--agent`, así se
 * reemplaza o se quita sin tocar los hooks de la persona. El comando usa `node` del PATH, igual que los hooks de
 * Claude Code: un agente abierto sin `node` en su PATH no muestra el aviso.
 */

const fs = require('node:fs');
const path = require('node:path');
const { rootOf, NOTICE_HOOKS } = require('./agents');
const { readClaudeSettings: readJsonObject } = require('./subagents');
const { stateDir, writeFileSafe, removeFile, removeEmptyParent, track } = require('./state');
const { opts, logWarn } = require('./util');

const SCRIPT_NAME = 'update-notice.js';
const ENTRY_NAME = 'mrydex-ai-update-notice';
const noticeScript = () => path.join(stateDir(), SCRIPT_NAME);

// En el JSON de la entrada: `…update-notice.js\" --agent x` (comando) o `…update-notice.js","--agent"` (Copilot CLI)
const OWN_COMMAND = /update-notice\.js(\\" |",")--agent/;
const isOurs = (item) => OWN_COMMAND.test(JSON.stringify(item));

// Los hooks que ya hay no tienen la forma que usa el agente: el archivo no se toca
class ShapeError extends Error {}

const isObject = (value) => Boolean(value) && typeof value === 'object' && !Array.isArray(value);

// Hooks de `event`, los propios incluidos. Una forma que no es la del agente no se toca: avisa quien llama.
function eventHooks(config, event) {
  if (config.hooks !== undefined && !isObject(config.hooks)) throw new ShapeError('hooks');
  const list = config.hooks?.[event];
  if (list !== undefined && !Array.isArray(list)) throw new ShapeError(`hooks.${event}`);
  return list ?? [];
}

// Deja en `config.hooks[event]` los hooks de la persona más `entry`; con `entry` null quita la propia y lo vacío
function setEvent(config, event, entry) {
  const list = eventHooks(config, event);
  const kept = list.filter((item) => !isOurs(item));
  if (entry) {
    // La entrada propia se reemplaza en su lugar: si la persona sumó hooks después, el orden no cambia
    const at = list.findIndex(isOurs);
    const before = at < 0 ? kept.length : list.slice(0, at).filter((item) => !isOurs(item)).length;
    config.hooks ??= {};
    config.hooks[event] = [...kept.slice(0, before), entry, ...kept.slice(before)];
    return;
  }
  if (!config.hooks || !(event in config.hooks)) return;
  if (kept.length) config.hooks[event] = kept;
  else delete config.hooks[event];
  if (!Object.keys(config.hooks).length) delete config.hooks;
}

const EVENTS = { codex: 'SessionStart', gemini: 'SessionStart', cursor: 'sessionStart', copilot: 'sessionStart' };

// Entrada de cada agente, con las unidades de tiempo que usa cada uno (segundos, salvo Gemini CLI: milisegundos).
// `command` null quita la entrada. Copilot CLI corre `exec` sin shell: no hay comillas que escapar.
const ENTRIES = {
  codex: (command) => ({ matcher: 'startup', hooks: [{ type: 'command', command, timeout: 30 }] }),
  gemini: (command) => ({ matcher: 'startup', hooks: [{ name: ENTRY_NAME, type: 'command', command, timeout: 30000 }] }),
  cursor: (command) => ({ command, timeout: 30 }),
  copilot: (command, script) => ({ type: 'command', exec: 'node', args: [script, '--agent', 'copilot'], timeoutSec: 30 }),
  antigravity: (command) => ({ SessionStart: [{ type: 'command', command, timeout: 30 }] }),
};
// Cursor y Copilot CLI exigen `version` en su archivo de hooks
const VERSIONED = new Set(['cursor', 'copilot']);

// Configuración de un agente con el hook puesto (`script`) o quitado (`script` null). Modifica y devuelve `config`.
// Lanza ShapeError si los hooks que ya hay no tienen la forma que usa el agente.
function noticeConfig(key, config, script) {
  const entry = script ? ENTRIES[key](`node "${script.replaceAll('\\', '/')}" --agent ${key}`, script) : null;
  if (key === 'antigravity') {
    if (entry) config[ENTRY_NAME] = entry;
    else delete config[ENTRY_NAME];
    return config;
  }
  if (entry && VERSIONED.has(key)) config.version ??= 1;
  setEvent(config, EVENTS[key], entry);
  return config;
}

const hasNotice = (key, config) => (key === 'antigravity'
  ? isOurs(config[ENTRY_NAME] ?? {})
  : isObject(config.hooks) && Array.isArray(config.hooks[EVENTS[key]]) && config.hooks[EVENTS[key]].some(isOurs));

// Un archivo que es solo de hooks y quedó sin ninguno (vacío o con solo `version`) se borra
const isEmpty = (config) => Object.keys(config).every((name) => name === 'version');

const fileOf = (homeDir, target) => path.join(rootOf(homeDir, target.root), ...target.file);
const present = (homeDir) => NOTICE_HOOKS.filter((target) => fs.existsSync(rootOf(homeDir, target.root)));
// `agents`: 'all' o la lista de `--agent` con la que se instaló. Un estado viejo sin agentes (lista vacía) vale por todos.
const chosen = (agents) => (target) => !Array.isArray(agents) || !agents.length || agents.includes(target.agent);

// ¿El config.toml declara hooks? Como tabla (`[hooks]`, `[[hooks.SessionStart]]`) o, antes de la primera tabla,
// como clave (`hooks = {…}`, `hooks.SessionStart = […]`). `hooks = false` dentro de `[features]` no cuenta.
function tomlHasHooks(text) {
  let root = true;
  for (const raw of text.split('\n')) {
    const line = raw.trim();
    if (line.startsWith('[')) {
      if (/^\[{1,2} *["']?hooks["']? *[.\]]/.test(line)) return true;
      root = false;
    } else if (root && /^["']?hooks["']? *[.=]/.test(line)) return true;
  }
  return false;
}

// Codex avisa en cada arranque si hay hooks en hooks.json y en config.toml a la vez: a quien los tiene en
// config.toml no se le crea un hooks.json
function codexUsesToml(homeDir, filePath) {
  if (fs.existsSync(filePath)) return false;
  try {
    return tomlHasHooks(fs.readFileSync(path.join(rootOf(homeDir, 'codex'), 'config.toml'), 'utf8'));
  } catch {
    return false; // sin config.toml, o no se puede leer
  }
}

// Devuelve true si el archivo cambió
function setTarget(homeDir, target, script) {
  const filePath = fileOf(homeDir, target);
  if (!script && !fs.existsSync(filePath)) return false;
  if (script && target.key === 'codex' && codexUsesToml(homeDir, filePath)) {
    logWarn(`${target.label}: tus hooks están en config.toml; no se crea hooks.json (Codex avisa si hay hooks en los dos). Sin aviso de versión nueva en ${target.label}`);
    return false;
  }
  const config = readJsonObject(filePath);
  const before = JSON.stringify(config);
  try {
    if (!config) throw new ShapeError('JSON');
    noticeConfig(target.key, config, script);
  } catch (err) {
    if (!(err instanceof ShapeError)) throw err;
    logWarn(`${target.label}: ${filePath} no tiene el formato esperado (${err.message}): no se tocó`);
    return false;
  }
  // Sin cambios no se reescribe: el archivo conserva el formato que le dio la persona
  if (JSON.stringify(config) === before && fs.existsSync(filePath)) return false;
  if (!script && target.dedicated && isEmpty(config)) {
    const removed = removeFile(filePath);
    removeEmptyParent(homeDir, filePath);
    return removed;
  }
  return writeFileSafe(filePath, `${JSON.stringify(config, null, 2)}\n`);
}

// Copia el script a la carpeta de estado y lo registra en cada agente instalado y elegido; en los no elegidos quita
// el que haya dejado una versión anterior. Devuelve los agentes en los que quedó registrado ahora.
function installNoticeHooks(homeDir, agents = 'all') {
  const script = noticeScript();
  track(script);
  if (!opts.dryRun) {
    fs.mkdirSync(stateDir(), { recursive: true });
    fs.copyFileSync(path.join(__dirname, '..', 'hooks', SCRIPT_NAME), script);
  }
  const wanted = chosen(agents);
  // En un agente no elegido solo se toca el archivo si tiene la entrada propia: nada de avisos por un JSON ajeno
  for (const target of present(homeDir)) {
    if (!wanted(target) && hasNotice(target.key, readJsonObject(fileOf(homeDir, target)) ?? {})) setTarget(homeDir, target, null);
  }
  return present(homeDir).filter((target) => wanted(target) && setTarget(homeDir, target, script)).map((target) => target.label);
}

// El script lo quita la poda de archivos propios (ya no queda registrado con `track`)
const uninstallNoticeHooks = (homeDir) => present(homeDir).filter((target) => setTarget(homeDir, target, null)).map((target) => target.label);

// Solo lectura, para doctor: [agente, tiene el hook]. Codex con hooks en config.toml no se chequea: ahí no va.
const noticeStatus = (homeDir, agents = 'all') => present(homeDir).filter(chosen(agents))
  .filter((target) => !(target.key === 'codex' && codexUsesToml(homeDir, fileOf(homeDir, target))))
  .map((target) => [target.label, hasNotice(target.key, readJsonObject(fileOf(homeDir, target)) ?? {})]);

module.exports = { installNoticeHooks, uninstallNoticeHooks, noticeStatus, noticeConfig, noticeScript, tomlHasHooks, ShapeError };
