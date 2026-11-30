/**
 * ~/.claude/settings.json: hooks, variables, listado de skills, reglas deny y advisor.
 * Cada clave que agrega queda anotada en el estado (`state.settings`), así `uninstall` quita solo lo
 * que puso este instalador y nunca una configuración que ya estaba.
 */

const fs = require('node:fs');
const path = require('node:path');
const { colors, opts, pkgVersion, PKG_NAME, logOk, logWarn } = require('./util');
const { writeFileSafe, removeEmptyParent, track } = require('./state');
const { STACKS, hooksFor } = require('./stacks');
const { readClaudeSettings, remember, LEGACY_MARKERS } = require('./subagents');
const { LEGACY_HEADROOM_URL } = require('./external');
const { mergeSkillLists } = require('./external-skills');

const hooksSource = path.join(__dirname, '..', 'hooks');
const hookDirOf = (homeDir) => path.join(homeDir, '.claude', 'hooks', PKG_NAME);

const AUTOCOMPACT_PCT = 40;
// §14.3.4: un subagente sin `model` (general-purpose, skills, plugins) hereda el modelo de la sesión;
// medido con sesión Fable: $0.90 la corrida contra $0.15 en Sonnet, mismo resultado.
const SUBAGENT_MODEL = 'sonnet';
// Listado de skills que Claude Code manda al modelo: por defecto 1% del contexto. Medido con las dos skills
// instaladas (135 skills en el listado): con 1%, 77 quedaban solo con el nombre y no se activaban solas;
// con 2%, 5; con 2,5%, ninguna. Costo: 11.500 tokens más por sesión (38.600 a 50.100 de prompt inicial).
const SKILL_LISTING_FRACTION = 0.025;
const ENV_DEFAULTS = {
  CLAUDE_AUTOCOMPACT_PCT_OVERRIDE: String(AUTOCOMPACT_PCT),
  CLAUDE_CODE_SUBAGENT_MODEL: SUBAGENT_MODEL,
};
// Modo de permisos: `auto`, un clasificador de Claude Code revisa cada acción y frena las riesgosas. Solo se pone
// si el usuario no eligió un modo; `--bypass` pone el modo sin revisión y `--no-auto` no pone ninguno. Los dos se
// recuerdan. El aviso de primera vez de Claude Code no se saltea: lo acepta la persona. Sin modo auto en la cuenta
// o el modelo, Claude Code arranca en el modo normal.
const PERMISSION_MODE = 'auto';
const BYPASS_MODE = 'bypassPermissions';
const SECRET_DENY = ['Read(~/.ssh/**)', 'Read(~/.aws/credentials)', 'Read(**/.env)', 'Read(**/.env.*)',
  'Read(**/*.pem)', 'Read(**/*.key)', 'Read(**/*.pfx)', 'Read(**/secrets/**)',
  // Credenciales de gh y del sistema, escritura sobre claves y borrados de raíz o del home. Con
  // PERMISSION_MODE son lo único que frena una herramienta: las reglas deny valen en todos los modos.
  'Read(~/.config/gh/hosts.yml)', 'Read(~/.credentials/**)', 'Read(~/Library/Keychains/**)',
  'Edit(~/.ssh/**)', 'Edit(~/.aws/credentials)',
  'Bash(rm -rf /)', 'Bash(rm -rf ~)', 'Bash(sudo rm -rf /)', 'Bash(sudo rm -rf ~)',
  // Las reglas de Bash comparan el comando exacto: las variantes más comunes van aparte
  'Bash(rm -rf /*)', 'Bash(rm -rf ~/)', 'Bash(rm -rf ~/*)', 'Bash(rm -rf $HOME)'];

const hookCommands = (entry) => (entry?.hooks ?? []).map((hook) => hook.command ?? '');
const usesMarker = (entry, markers) => hookCommands(entry).some((command) => markers.some((marker) => command.includes(`/${marker}/`)));

// Quita de settings.hooks las entradas de este paquete y, de los paquetes anteriores, las que se
// reemplazan: las de los stacks pedidos, y siempre session-start y guard-secrets (son el mismo hook en
// todos: dos entradas lo correrían dos veces).
function stripOwnHooks(settings, stackKeys) {
  const replaced = stackKeys.map((key) => STACKS[key].legacyMarker);
  const shared = (entry) => hookCommands(entry).some((command) => LEGACY_MARKERS.some((marker) => command.includes(`/${marker}/session-start.js`) || command.includes(`/${marker}/guard-secrets.js`)));
  for (const event of Object.keys(settings.hooks ?? {})) {
    if (!Array.isArray(settings.hooks[event])) continue;
    settings.hooks[event] = settings.hooks[event].filter((entry) => !usesMarker(entry, [PKG_NAME, ...replaced]) && !shared(entry));
  }
}

function dropEmptyHooks(settings) {
  for (const event of Object.keys(settings.hooks ?? {})) {
    if (Array.isArray(settings.hooks[event]) && settings.hooks[event].length === 0) delete settings.hooks[event];
  }
  if (settings.hooks && Object.keys(settings.hooks).length === 0) delete settings.hooks;
}

// Copia los hooks propios a ~/.claude/hooks/<pkg> y borra las carpetas de los paquetes que este reemplaza
function installHookFiles(claudeDir, hookDir, stackKeys, files) {
  for (const file of [...files, 'version']) track(path.join(hookDir, file));
  if (opts.dryRun) return;
  fs.mkdirSync(hookDir, { recursive: true });
  for (const file of files) fs.copyFileSync(path.join(hooksSource, file), path.join(hookDir, file));
  // Versión instalada: el hook la compara con la de GitHub para avisar que hay una nueva
  fs.writeFileSync(path.join(hookDir, 'version'), pkgVersion);
  // Carpetas de hooks de los paquetes que este reemplaza
  for (const key of stackKeys) fs.rmSync(path.join(claudeDir, 'hooks', STACKS[key].legacyMarker), { recursive: true, force: true });
}

// Reinstalar reemplaza solo las entradas propias; el resto de los hooks no se toca
function addOwnHooks(settings, stackKeys, hookDir, hooks) {
  settings.hooks ??= {};
  stripOwnHooks(settings, stackKeys);
  const command = (file) => `node "${path.join(hookDir, file).replaceAll('\\', '/')}"`;
  settings.hooks.SessionStart = [...(Array.isArray(settings.hooks.SessionStart) ? settings.hooks.SessionStart : []),
    { hooks: [{ type: 'command', command: command('session-start.js'), timeout: 30 }] }];
  for (const hook of hooks) {
    const hookArgs = hook.args ? ` ${hook.args}` : '';
    const hookCommand = `${command(hook.file)}${hookArgs}`;
    settings.hooks[hook.event] = [...(settings.hooks[hook.event] ?? []),
      { matcher: hook.matcher, hooks: [{ type: 'command', command: hookCommand, timeout: hook.timeout }] }];
  }
}

// Hooks de caveman sueltos que versiones anteriores dejaban junto al plugin (cada evento se
// inyectaba dos veces). El de subagentes se queda: el plugin no lo trae. También los hooks
// `headroom init hook ensure` y `graphify hook-guard` de versiones anteriores (§14.5).
function dropStaleHooks(settings) {
  const cavemanPlugin = settings.enabledPlugins?.['caveman@caveman'] === true;
  const stale = (hook) => (cavemanPlugin && /\.claude[\\/]+hooks[\\/]+caveman-(activate|mode-tracker)\.js"?$/.test(hook.command ?? ''))
    || /headroom(\.exe)?"? init hook ensure/i.test(hook.command ?? '')
    || /graphify(\.exe)?"? hook-guard/i.test(hook.command ?? '');
  for (const event of Object.keys(settings.hooks)) {
    if (Array.isArray(settings.hooks[event])) settings.hooks[event] = settings.hooks[event].filter((entry) => !entry.hooks?.some(stale));
  }
  dropEmptyHooks(settings);
}

// Plugin de Headroom de versiones anteriores: sus hooks relanzan el proxy en cada sesión
function dropLegacyHeadroom(settings) {
  if (settings.enabledPlugins) delete settings.enabledPlugins['headroom@headroom-marketplace'];
  if (settings.extraKnownMarketplaces) delete settings.extraKnownMarketplaces['headroom-marketplace'];
  settings.env ??= {};
  if (settings.env.ANTHROPIC_BASE_URL === LEGACY_HEADROOM_URL) delete settings.env.ANTHROPIC_BASE_URL;
}

// Variables de entorno por defecto y listado de skills. Devuelve si hay otra ruta al modelo
function applyEnvAndListing(settings, settingsState) {
  // No pisar un gateway o proveedor propio (variable del sistema, Bedrock o Vertex)
  const ownRoute = ['ANTHROPIC_BASE_URL', 'CLAUDE_CODE_USE_BEDROCK', 'CLAUDE_CODE_USE_VERTEX']
    .some((key) => [settings.env[key], process.env[key]].some((value) => value && value !== LEGACY_HEADROOM_URL));
  // Un valor que el usuario ya configuró no se pisa
  for (const [key, value] of Object.entries(ENV_DEFAULTS)) {
    if (settings.env[key] !== undefined) continue;
    settings.env[key] = value;
    remember(settingsState, 'env', [key]);
  }
  if (settings.skillListingBudgetFraction === undefined) {
    settings.skillListingBudgetFraction = SKILL_LISTING_FRACTION;
    settingsState.listing = true;
  }
  return ownRoute;
}

// Las skills que instala este paquete van al listado solo con el nombre: el nombre ya dice de qué son, y el
// bloque global y las tablas de la skill del equipo indican cuándo cargarlas. Medido con 41 pedidos que no
// nombran la skill: 41 aciertos con descripción completa y 41 con solo nombre, con 14.000 tokens menos por
// sesión (56.300 a 42.200 de prompt inicial). Devuelve la cantidad de skills propias.
function applySkillOverrides(settings, settingsState, claudeDir, stackKeys) {
  settings.skillOverrides ??= {};
  const skillsDir = path.join(claudeDir, 'skills');
  const installedSkills = fs.existsSync(skillsDir) ? fs.readdirSync(skillsDir) : [];
  const external = mergeSkillLists(stackKeys.map((key) => STACKS[key].external));
  const ownSkills = [...stackKeys.map((key) => STACKS[key].skill), ...external.flatMap(({ skills }) => skills)
    // `*` (ponytail): las carpetas que dejó, que empiezan todas con el nombre del repo
    .flatMap((name) => (name === '*' ? installedSkills.filter((dir) => dir.startsWith('ponytail')) : [name]))];
  // La skill de un stack quitado ya no está: su override, si es el que puso este instalador, tampoco
  for (const { skill } of Object.values(STACKS)) {
    if (!ownSkills.includes(skill) && settingsState.overrides?.includes(skill) && settings.skillOverrides[skill] === 'name-only') delete settings.skillOverrides[skill];
  }
  const newOverrides = ownSkills.filter((name) => settings.skillOverrides[name] === undefined);
  for (const name of newOverrides) settings.skillOverrides[name] = 'name-only';
  remember(settingsState, 'overrides', newOverrides);
  return ownSkills.length;
}

// Lista base de secretos que el agente no lee. Suma las reglas nuevas sin quitar las del usuario.
function applyDenyRules(settings, settingsState) {
  settings.permissions ??= {};
  const newDeny = SECRET_DENY.filter((rule) => !(settings.permissions.deny ?? []).includes(rule));
  settings.permissions.deny = [...(settings.permissions.deny ?? []), ...newDeny];
  remember(settingsState, 'deny', newDeny);
}

// `mode` en el estado: el modo que puso este instalador; false = se pidió --no-auto y no se pone ninguno.
// true es de las versiones hasta 2.1.6, que ponían bypassPermissions sin que nadie lo pidiera: pasa a auto.
const ownMode = (settingsState) => (settingsState.mode === true ? BYPASS_MODE : settingsState.mode);

// Aviso de la última corrida: un modo que cambió solo o una opción que no se aplicó
let modeNote = '';

// Devuelve ese aviso ('' si no hay nada que avisar)
function applyPermissionMode(settings, settingsState) {
  modeNote = '';
  const current = settings.permissions.defaultMode;
  const own = ownMode(settingsState);
  const isOurs = Boolean(own) && current === own;
  if (opts.mode === false) {
    if (isOurs) delete settings.permissions.defaultMode;
    settingsState.mode = false;
    return modeNote;
  }
  const remembered = settingsState.mode === true ? PERMISSION_MODE : settingsState.mode;
  const wanted = opts.mode ?? remembered ?? PERMISSION_MODE;
  if (!wanted) return modeNote;
  // Un modo que eligió la persona no se pisa
  if (current !== undefined && !isOurs) {
    if (opts.mode && opts.mode !== current) modeNote = `Claude Code: ya tenías elegido el modo ${current}, no se cambia a ${opts.mode}. Para cambiarlo, borrá permissions.defaultMode de ~/.claude/settings.json y repetí el comando con la misma opción`;
    return modeNote;
  }
  if (isOurs && current === BYPASS_MODE && wanted === PERMISSION_MODE) modeNote = `Claude Code: el modo pasó de ${BYPASS_MODE} a ${PERMISSION_MODE}. Si tu cuenta o modelo no tiene el modo auto, Claude Code usa el modo normal (pide aprobación). Volver al anterior: install --bypass`;
  settings.permissions.defaultMode = wanted;
  settingsState.mode = wanted;
  return modeNote;
}

function logPermissionMode(settings, settingsState) {
  if (modeNote) logWarn(modeNote);
  const mode = settings.permissions.defaultMode;
  if (mode !== settingsState.mode) return;
  if (mode === BYPASS_MODE) logWarn(`Claude Code: modo ${BYPASS_MODE}, las herramientas corren sin pedir aprobación (siguen valiendo las reglas deny). Volver al modo auto: install --auto`);
  if (mode === PERMISSION_MODE) logOk(`Claude Code: modo ${PERMISSION_MODE}, un clasificador revisa cada acción y frena las riesgosas (siguen valiendo las reglas deny). Claude Code pide aceptarlo la primera vez. No ponerlo: install --no-auto`);
}

function logClaudeResult({ settings, settingsState, files, changed, ownRoute, ownSkillCount, advisorNote }) {
  logPermissionMode(settings, settingsState);
  if (opts.dryRun) {
    console.log(`${colors.dim}[dry-run] Claude Code: hooks ${files.join(', ')}; settings.json ${changed ? 'cambiaría' : 'sin cambios'}${colors.reset}`);
    return;
  }
  logOk(`Claude Code: hooks ${files.map((file) => file.replace('.js', '')).join(', ')}`);
  if (ownRoute) console.log(`  ${colors.dim}Ya hay otra ruta al modelo (ANTHROPIC_BASE_URL, Bedrock o Vertex): no se cambió${colors.reset}`);
  logOk(`Claude Code: autocompactación al ${settings.env.CLAUDE_AUTOCOMPACT_PCT_OVERRIDE}%, subagentes sin modelo propio en ${settings.env.CLAUDE_CODE_SUBAGENT_MODEL}, listado de skills con ${settings.skillListingBudgetFraction * 100}% del contexto`);
  logOk(`Claude Code: ${ownSkillCount} skills listadas solo con el nombre (skillOverrides), ${settings.permissions.deny.length} reglas deny de lectura de secretos`);
  console.log(advisorNote);
}

// Hooks (SessionStart: carga tasks/lessons.md del proyecto; edición: secretos, formato y reglas del
// stack), autocompactación, modelo de subagentes, listado de skills y reglas deny. Quita lo que dejó
// Headroom en versiones anteriores (ruta al proxy y sus hooks): sin el proxy, cada llamada al modelo falla.
function applyClaudeSettings(homeDir, stackKeys, settingsState) {
  const claudeDir = path.join(homeDir, '.claude');
  if (!fs.existsSync(claudeDir)) return;
  const settingsPath = path.join(claudeDir, 'settings.json');
  const settings = readClaudeSettings(settingsPath);
  if (!settings) {
    logWarn('~/.claude/settings.json no es JSON válido: no se instalaron los hooks');
    return;
  }

  const hookDir = hookDirOf(homeDir);
  const hooks = hooksFor(stackKeys);
  // update-notice.js va primero: session-start.js lo requiere, y una sesión puede abrirse a mitad de la copia
  const files = [...new Set(['update-notice.js', 'session-start.js', ...hooks.map((hook) => hook.file)])];
  installHookFiles(claudeDir, hookDir, stackKeys, files);

  addOwnHooks(settings, stackKeys, hookDir, hooks);
  dropStaleHooks(settings);
  dropLegacyHeadroom(settings);
  const ownRoute = applyEnvAndListing(settings, settingsState);
  const ownSkillCount = applySkillOverrides(settings, settingsState, claudeDir, stackKeys);
  const advisorNote = configureAdvisor(settings, ownRoute);
  applyDenyRules(settings, settingsState);
  applyPermissionMode(settings, settingsState);

  const changed = writeFileSafe(settingsPath, `${JSON.stringify(settings, null, 2)}\n`);
  logClaudeResult({ settings, settingsState, files, changed, ownRoute, ownSkillCount, advisorNote });
}

// Advisor (§14.3.5): no se configura por defecto. Anthropic (nov 2026) midió que ningún pareo supera
// claramente al ejecutor solo y el equipo midió 10x de costo con un advisor del mismo nivel. Solo con
// `--advisor <modelo>` explícito; `off` quita el que haya. Devuelve la línea a mostrar.
function configureAdvisor(settings, ownRoute) {
  const sessionIsFable = String(settings.model ?? '').includes('fable');
  if (opts.advisor === 'off') {
    delete settings.advisorModel;
    return `  ${colors.green}✔${colors.reset} Claude Code: advisor quitado`;
  }
  if (opts.advisor) settings.advisorModel = opts.advisor;
  if (settings.advisorModel) {
    const warn = ownRoute ? `\n  ${colors.yellow}⚠${colors.reset} El advisor funciona con la API de Anthropic, Claude Platform on AWS y Claude Models on Google Cloud; no con Bedrock, Agent Platform ni Foundry. Si el plan cobra Fable con usage credits, correr /model fable antes` : '';
    return `  ${colors.green}✔${colors.reset} Claude Code: advisor ${settings.advisorModel} (se cobra al precio del advisor; el modelo lo consulta solo al orientarse, al trabarse y antes de terminar; quitar con --advisor off)${warn}`;
  }
  if (sessionIsFable) return `  ${colors.dim}Advisor: la sesión ya es Fable, un advisor del mismo nivel no suma${colors.reset}`;
  return `  ${colors.dim}Advisor: no se configura por defecto (medido: no mejora al ejecutor solo); --advisor fable lo activa${colors.reset}`;
}

// Quita las claves que puso este instalador, solo si siguen con el valor que se les puso
function removeOwnValues(settings, settingsState) {
  for (const key of settingsState.env ?? []) {
    if (settings.env?.[key] === ENV_DEFAULTS[key]) delete settings.env[key];
  }
  const fraction = settings.skillListingBudgetFraction;
  if (settingsState.listing && typeof fraction === 'number' && Math.abs(fraction - SKILL_LISTING_FRACTION) < Number.EPSILON) delete settings.skillListingBudgetFraction;
  for (const name of settingsState.overrides ?? []) {
    if (settings.skillOverrides?.[name] === 'name-only') delete settings.skillOverrides[name];
  }
  const own = ownMode(settingsState);
  if (own && settings.permissions?.defaultMode === own) delete settings.permissions.defaultMode;
  for (const [list, rules] of [['deny', settingsState.deny ?? []], ['allow', settingsState.allow ?? []]]) {
    if (Array.isArray(settings.permissions?.[list])) settings.permissions[list] = settings.permissions[list].filter((rule) => !rules.includes(rule));
  }
}

// Objetos que quedaron vacíos por esta limpieza
function dropEmptyObjects(settings) {
  for (const key of ['env', 'skillOverrides']) if (settings[key] && Object.keys(settings[key]).length === 0) delete settings[key];
  for (const list of ['deny', 'allow']) if (settings.permissions?.[list]?.length === 0) delete settings.permissions[list];
  if (settings.permissions && Object.keys(settings.permissions).length === 0) delete settings.permissions;
}

// Desinstalación: saca los hooks propios y lo que el estado dice que agregó este instalador, solo si
// sigue con el valor que se le puso. Lo que el usuario cambió después queda.
function cleanClaudeSettings(homeDir, settingsState) {
  const settingsPath = path.join(homeDir, '.claude', 'settings.json');
  if (!fs.existsSync(settingsPath)) return;
  const settings = readClaudeSettings(settingsPath);
  if (!settings) {
    logWarn('~/.claude/settings.json no es JSON válido: no se limpió');
    return;
  }
  stripOwnHooks(settings, []);
  dropEmptyHooks(settings);
  removeOwnValues(settings, settingsState);
  dropEmptyObjects(settings);

  if (writeFileSafe(settingsPath, `${JSON.stringify(settings, null, 2)}
`)) {
    logOk(`${opts.dryRun ? '[dry-run] ' : ''}Claude Code: hooks y configuración de ${PKG_NAME} fuera de settings.json`);
  }
  if (!opts.dryRun) fs.rmSync(hookDirOf(homeDir), { recursive: true, force: true });
  removeEmptyParent(homeDir, hookDirOf(homeDir));
}

module.exports = { applyClaudeSettings, cleanClaudeSettings, applyPermissionMode, hookDirOf, SECRET_DENY, PERMISSION_MODE };
