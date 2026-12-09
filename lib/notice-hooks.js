/**
 * Hasta la 4.0.37 el instalador registraba un hook de inicio de sesión (`update-notice.js --agent <nombre>`) en
 * Codex, Gemini CLI, Cursor, Copilot CLI y Antigravity para avisar de una versión nueva. Ya no hay aviso: esto
 * solo quita esa entrada de quien la tiene (las rutas están en `NOTICE_HOOKS` de lib/agents.js), sin tocar los
 * hooks de la persona.
 */

const fs = require('node:fs');
const path = require('node:path');
const { rootOf, NOTICE_HOOKS } = require('./agents');
const { readClaudeSettings: readJsonObject } = require('./subagents');
const { stateDir, writeFileSafe, removeFile, removeEmptyParent, track } = require('./state');
const { opts, logWarn } = require('./util');

const SCRIPT_NAME = 'update-notice.js';
const ENTRY_NAME = 'mrydex-ai-update-notice';

// En el JSON de la entrada: `…update-notice.js\" --agent x` (comando) o `…update-notice.js","--agent"` (Copilot CLI)
const OWN_COMMAND = /update-notice\.js(\\" |",")--agent/;
const isOurs = (item) => OWN_COMMAND.test(JSON.stringify(item));

// Los hooks que ya hay no tienen la forma que usa el agente: el archivo no se toca
class ShapeError extends Error {}

const isObject = (value) => Boolean(value) && typeof value === 'object' && !Array.isArray(value);

const EVENTS = { codex: 'SessionStart', gemini: 'SessionStart', cursor: 'sessionStart', copilot: 'sessionStart' };

// Configuración de un agente sin la entrada propia. Modifica y devuelve `config`.
// Lanza ShapeError si los hooks que ya hay no tienen la forma que usa el agente.
function withoutNotice(key, config) {
  if (key === 'antigravity') {
    delete config[ENTRY_NAME];
    return config;
  }
  const event = EVENTS[key];
  if (config.hooks !== undefined && !isObject(config.hooks)) throw new ShapeError('hooks');
  const list = config.hooks?.[event];
  if (list === undefined) return config;
  if (!Array.isArray(list)) throw new ShapeError(`hooks.${event}`);
  const kept = list.filter((item) => !isOurs(item));
  if (kept.length) config.hooks[event] = kept;
  else delete config.hooks[event];
  if (!Object.keys(config.hooks).length) delete config.hooks;
  return config;
}

// Un archivo que es solo de hooks y quedó sin ninguno (vacío o con solo `version`) se borra
const isEmpty = (config) => Object.keys(config).every((name) => name === 'version');

// Devuelve true si el archivo cambió. Si la entrada está y no se pudo quitar, suma el archivo a `stuck`.
function removeFrom(homeDir, target, stuck) {
  const filePath = path.join(rootOf(homeDir, target.root), ...target.file);
  if (!fs.existsSync(filePath)) return false;
  const config = readJsonObject(filePath);
  const before = JSON.stringify(config);
  try {
    if (!config) throw new ShapeError('JSON');
    withoutNotice(target.key, config);
  } catch (err) {
    if (!(err instanceof ShapeError)) throw err;
    // Un archivo ilegible sin la entrada propia no es asunto de este paso: sin aviso
    if (!fs.readFileSync(filePath, 'utf8').includes(SCRIPT_NAME)) return false;
    logWarn(`${target.label}: ${filePath} no tiene el formato esperado (${err.message}): no se tocó. Quitá a mano el hook que corre ${SCRIPT_NAME}`);
    stuck.push(filePath);
    return false;
  }
  // Sin cambios no se reescribe: el archivo conserva el formato que le dio la persona
  if (JSON.stringify(config) === before) return false;
  if (target.dedicated && isEmpty(config)) {
    const removed = removeFile(filePath);
    removeEmptyParent(homeDir, filePath);
    return removed;
  }
  return writeFileSafe(filePath, `${JSON.stringify(config, null, 2)}\n`);
}

// Agentes a los que se les quitó la entrada (`changed`) y archivos donde sigue porque no se pudieron editar (`stuck`)
function uninstallNoticeHooks(homeDir) {
  const stuck = [];
  const changed = NOTICE_HOOKS
    .filter((target) => fs.existsSync(rootOf(homeDir, target.root)) && removeFrom(homeDir, target, stuck)).map((target) => target.label);
  return { changed, stuck };
}

// La entrada que no se pudo quitar sigue corriendo el script en cada inicio de sesión: en vez de podarlo (hook
// roto) queda uno que no consulta ni avisa. Sin entradas colgadas no se llama, y la poda de archivos propios lo borra.
function keepSilentScript() {
  const script = path.join(stateDir(), SCRIPT_NAME);
  track(script);
  if (!opts.dryRun) fs.writeFileSync(script, "process.stdout.write('{}');\n");
}

module.exports = { uninstallNoticeHooks, keepSilentScript, withoutNotice, ShapeError };
