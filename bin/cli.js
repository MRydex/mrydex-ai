#!/usr/bin/env node

/**
 * mrydex-ai CLI
 * Instalador único de las skills del equipo (.NET 10 backend, Angular 22+ frontend y juegos) para
 * Antigravity, Claude Code, Cursor, Windsurf, GitHub Copilot, Codex y el estándar Agent Skills.
 *
 * Comandos: install (por defecto), update, sync, uninstall, doctor, restore, review, usage, version. El estado de lo instalado vive en
 * ~/.mrydex-ai/state.json y cada corrida que cambia archivos del usuario deja un snapshot para `restore`.
 */

const fs = require('node:fs');
const path = require('node:path');
const os = require('node:os');
const readline = require('node:readline');
// lib/util la cambia para todo el proceso; `review run` necesita la que traía (ver más abajo)
const inheritedExeSearch = process.env.NoDefaultCurrentDirectoryInExePath;
const { colors, opts, pkgVersion, PKG_NAME, INSTALL_CMD, logOk, logWarn, logDim, title, startProgress, stepDone, banner, runCommand, runShell, runNpx } = require('../lib/util');
const state = require('../lib/state');
const { STACKS, STACK_KEYS, hooksFor, parseStacks } = require('../lib/stacks');
const project = require('../lib/project');
const subagents = require('../lib/subagents');
const claude = require('../lib/claude');
const external = require('../lib/external');
const graphify = require('../lib/graphify');
const { mergeSkillLists, SKILLS_CLI } = require('../lib/external-skills');
const memory = require('../lib/memory');
const { SKILL_DIRS, skillDirs, lateSkillDirs } = require('../lib/agents');
const { installGlobalCommand, updateToLatest } = require('../lib/global-command');
const { publishedVersion, isNewer } = require('../lib/published-version');
const noticeHooks = require('../lib/notice-hooks');
const usageMod = require('../lib/usage-mod');

const COMMANDS = new Set(['install', 'sync', 'uninstall', 'doctor', 'restore', 'review', 'usage', 'update', 'version', 'help']);
const AGENTS = new Set(['all', 'antigravity', 'claude', 'codex', 'cursor', 'windsurf', 'universal', 'copilot']);
const ADVISOR_ALIASES = ['fable', 'opus', 'sonnet', 'off'];

function pickCommand(list) {
  if (COMMANDS.has(list[0])) return list[0];
  return list.includes('--doctor') ? 'doctor' : 'install';
}

const argv = process.argv.slice(2);
const command = pickCommand(argv);
const args = COMMANDS.has(argv[0]) ? argv.slice(1) : argv;
const has = (...flags) => flags.some((flag) => args.includes(flag));

// Mínimo de `engines` (lo pide `skills@1.10.1`): con npx, npm solo avisa EBADENGINE y seguiría con fallas confusas.
// Corta solo lo que instala; uninstall, restore y doctor tocan archivos y tienen que andar para quien se va
const [nodeMajor, nodeMinor] = process.versions.node.split('.').map(Number);
if (nodeMajor < 22 || (nodeMajor === 22 && nodeMinor < 20)) {
  const message = `mrydex-ai necesita Node 22.20 o superior (tenés ${process.versions.node})`;
  if (['install', 'sync', 'update'].includes(command) && !has('-h', '--help', '-v', '--version')) {
    console.error(`${message}. Actualizá Node (nodejs.org) y volvé a correrlo.`);
    process.exit(1);
  }
  if (['uninstall', 'restore', 'doctor'].includes(command)) console.warn(`${message}: sigo con ${command}.`);
}

// `review` tiene sus propias opciones (y `run -- <comando>` lleva las del comando): no pasa por las de abajo
if (command === 'review' && args.length) {
  // `run -- gradlew test` usa a propósito un script de la carpeta: review.js limita al PATH solo sus llamadas a git
  if (inheritedExeSearch === undefined) delete process.env.NoDefaultCurrentDirectoryInExePath;
  else process.env.NoDefaultCurrentDirectoryInExePath = inheritedExeSearch;
  process.exit(require('../hooks/review').main(args));
}

function printHelp() {
  const c = colors;
  banner();
  console.log(`
${c.bold}${c.cyan}${PKG_NAME} v${pkgVersion}${c.reset}
${c.dim}Skills del equipo (.NET 10 backend, Angular 22+ frontend y juegos) para agentes de IA${c.reset}

${c.bold}USO:${c.reset}
  npx -y --allow-git=root github:MRydex/${PKG_NAME} [comando] [opciones]
  ${PKG_NAME} [comando] [opciones]

${c.bold}COMANDOS:${c.reset}
  ${c.green}install${c.reset}                 Instala o actualiza (por defecto). Suma a lo ya instalado: no quita nada
  ${c.green}update${c.reset}                  Baja la última versión con todos los stacks y actualiza este comando. Acepta las
                          opciones de install
  ${c.green}sync${c.reset}                    Reaplica lo propio (skills, subagentes, bloque global, hooks) según el estado
                          guardado. No baja nada de terceros. Correrlo dos veces no cambia nada la segunda
  ${c.green}uninstall${c.reset}               Quita lo que instaló este paquete. Con --stack, solo ese stack
  ${c.green}doctor${c.reset}                  Chequea qué está instalado, sin escribir nada
  ${c.green}restore${c.reset}                 Devuelve los archivos de un snapshot: --list | latest | <id>
  ${c.green}review${c.reset}                  Revisión con evidencia del cambio del repo actual: assess | start |
                          run -- <comando> | record | approve | status | mode on|off|status
  ${c.green}usage${c.reset}                   Claude Code: uso del plan (sesión de 5 h, semana y semana de Fable) arriba del
                          prompt, en todas las sesiones: on | off | status. Apagado por defecto
  ${c.green}version${c.reset}                 Muestra la versión que tenés y consulta si hay una más nueva
  ${c.green}help${c.reset}                    Muestra esta ayuda: todos los comandos y sus opciones

${c.bold}OPCIONES DE install:${c.reset}
  ${c.green}-s, --stack <nombre>${c.reset}    ${c.bold}back${c.reset} | ${c.bold}front${c.reset} | ${c.bold}game${c.reset} | ${c.bold}all${c.reset} (default: all). Acepta back,front
  ${c.green}-a, --agent <nombre>${c.reset}    Agente objetivo (default: lo ya instalado, o all). Acepta varios: claude,codex
                          ${c.bold}all${c.reset}         (Todos: global + repo actual si hay)
                          ${c.bold}antigravity${c.reset} (Antigravity, global en ~/.gemini/config/skills)
                          ${c.bold}claude${c.reset}      (Claude Code, global)
                          ${c.bold}codex${c.reset}       (Codex, global en ~/.agents/skills)
                          ${c.bold}cursor${c.reset}      (Cursor / Windsurf; alias: windsurf)
                          ${c.bold}universal${c.reset}   (Codex / Copilot con AGENTS.md; alias: copilot)
  ${c.green}-y, --yes${c.reset}               Sin preguntar: todos los stacks y agentes (global + repo actual si hay)
  ${c.green}-g, --global${c.reset}            No suma el repo actual (los repos donde ya instalaste se actualizan igual)
  ${c.green}-w, --workspace${c.reset}         También en el repo actual (raíz del repo git), con archivos puente
  ${c.green}-b, --bridge${c.reset}            Igual que --workspace: skill + AGENTS.md, CLAUDE.md y .cursorrules en el repo
  ${c.green}-t, --target <ruta>${c.reset}     Solo copia las skills a <ruta>/<skill>. No configura nada más
  ${c.green}--no-memory${c.reset}             No instalar la memoria persistente entre sesiones, y quitarla si estaba. Por defecto
                          se instala: baja Engram (binario local, SQLite), lo registra como MCP y suma su
                          protocolo al bloque global de los agentes que lo reciben (Claude Code, Codex,
                          Gemini CLI). --memory la vuelve a poner
  ${c.green}--no-auto${c.reset}               Claude Code: no poner ningún modo de permisos, y sacar el que puso este instalador.
                          Por defecto, si no elegiste un modo, se pone auto: un clasificador revisa cada
                          acción y frena las riesgosas. --auto lo vuelve a poner
  ${c.green}--bypass${c.reset}                Claude Code: modo bypassPermissions, las herramientas corren sin revisión ni
                          aprobación (solo frenan las reglas deny). Queda hasta un --auto o un --no-auto
  ${c.green}--no-external${c.reset}           No baja código de terceros: caveman, skills externas, plugins ni
                          el CLI de Claude Code, ni la memoria, ni instala el comando ${PKG_NAME} global.
                          Quedan las skills, subagentes, hooks y graphify
  ${c.green}--advisor <modelo>${c.reset}      Claude Code: advisor (fable | opus | sonnet | off). Sin el flag no se configura
                          ninguno (medido: no mejora al ejecutor solo); off quita el que haya. Se cobra al
                          precio del advisor; solo API de Anthropic.

${c.bold}OPCIONES DE uninstall:${c.reset}
  ${c.green}-s, --stack <nombre>${c.reset}    Quita solo ese stack y deja los demás
  ${c.green}--all${c.reset}                   También las skills externas, los plugins de Claude Code y el MCP context7
  ${c.green}-y, --yes${c.reset}               Sin pedir confirmación

${c.bold}OPCIONES COMUNES:${c.reset}
  ${c.green}--dry-run${c.reset}               Muestra qué haría, sin escribir cambios
  ${c.green}-v, --version${c.reset}           Muestra la versión del paquete
  ${c.green}-h, --help${c.reset}              Muestra esta ayuda

${c.bold}EJEMPLOS:${c.reset}
  # Todo, sin preguntar
  ${c.dim}${INSTALL_CMD} --yes${c.reset}

  # Solo backend para Claude Code
  ${c.dim}npx -y --allow-git=root github:MRydex/${PKG_NAME} install --stack back --agent claude --global${c.reset}

  # Actualizar lo que ya está instalado
  ${c.dim}${INSTALL_CMD} install${c.reset}

  # Quitar el stack de frontend y deshacer el último cambio
  ${c.dim}${PKG_NAME} uninstall --stack front${c.reset}
  ${c.dim}${PKG_NAME} restore latest${c.reset}

${c.dim}Estado y snapshots: ${state.stateDir()}${c.reset}
`);
}

if (command === 'help' || has('-h', '--help')) {
  printHelp();
  process.exit(0);
}

// El comando va primero: detrás de una opción no se lee, y `--yes uninstall` instalaría
const VALUED = new Set(['-s', '--stack', '-a', '--agent', '-t', '--target', '--advisor']);
const lateCommand = argv[0]?.startsWith('-') ? argv.slice(1).find((arg, i) => COMMANDS.has(arg) && !VALUED.has(argv[i])) : undefined;
if (lateCommand) {
  console.error(`${colors.red}✖ El comando va primero: ${PKG_NAME} ${lateCommand} [opciones]${colors.reset}`);
  process.exit(1);
}

// Una palabra suelta que no es un comando (un error de tipeo) no instala
if (argv[0] && !argv[0].startsWith('-') && !COMMANDS.has(argv[0])) {
  console.error(`${colors.red}✖ Comando desconocido: ${argv[0]}. Ver los comandos: ${PKG_NAME} help${colors.reset}`);
  process.exit(1);
}

if (has('-v', '--version')) {
  console.log(`v${pkgVersion}`);
  process.exit(0);
}

function fail(message) {
  console.error(`${colors.red}✖ ${message}${colors.reset}`);
  process.exit(1);
}

function getArgValue(flags) {
  for (const flag of flags) {
    const idx = args.indexOf(flag);
    if (idx === -1) continue;
    // `-a --global`: el valor falta; tomar el flag siguiente como valor instalaba otra cosa sin avisar
    if (idx + 1 >= args.length || args[idx + 1].startsWith('-')) fail(`${flag} necesita un valor.`);
    return args[idx + 1];
  }
  return null;
}

opts.dryRun = has('--dry-run');
opts.noExternal = has('--no-external');
if (has('--no-auto', '--no-bypass')) opts.mode = false;
else if (has('--bypass')) opts.mode = 'bypassPermissions';
else if (has('--auto')) opts.mode = 'auto';
// Advisor de Claude Code (§14.3.5): no se configura por defecto (medido: no mejora al ejecutor solo).
// `--advisor <modelo>` lo activa y el modelo decide cuándo consultarlo; `off` quita el que haya.
opts.advisor = getArgValue(['--advisor']);
if (opts.advisor && !ADVISOR_ALIASES.includes(opts.advisor) && !opts.advisor.startsWith('claude-')) {
  fail(`--advisor: valor inválido "${opts.advisor}". Usar ${ADVISOR_ALIASES.join(' | ')} o un id completo (claude-...).`);
}

const isYes = has('-y', '--yes');
const homeDir = os.homedir();
const settingsPath = path.join(homeDir, '.claude', 'settings.json');

function stacksArg() {
  const value = getArgValue(['-s', '--stack']);
  if (value === null) return null;
  return parseStacks(value) ?? fail(`Stack desconocido: ${value}. Usar ${STACK_KEYS.join(' | ')} | all.`);
}

const ask = (query) => new Promise((resolve) => {
  const rl = readline.createInterface({ input: process.stdin, output: process.stdout });
  rl.question(query, (answer) => {
    rl.close();
    resolve(answer.trim());
  });
});

const globalSkillDirs = (agents) => skillDirs(homeDir, agents);
const agentList = (value) => (value ?? '').split(',').map((name) => name.trim()).filter(Boolean);
const mergeAgents = (a, b) => (a === 'all' || b === 'all' ? 'all' : [...new Set([...a, ...b])]);

/**
 * Deja la máquina en el estado pedido: skills, repos, subagentes, bloque global y settings de los
 * stacks de `desired`. Lo que el estado anterior tenía y ya no corresponde se borra. Sin stacks,
 * desinstala. `external`: también instala/actualiza las herramientas de terceros y graphify.
 */
async function apply(desired, prev, options) {
  try {
    await applyChanges(desired, prev, options);
  } catch (err) {
    // Corte a mitad de camino: tus archivos vuelven a como estaban antes de esta corrida
    const id = opts.dryRun ? null : state.finishSnapshot();
    if (id) {
      state.restoreSnapshot(id);
      state.finishSnapshot();
      logWarn(`La corrida falló: los archivos que había cambiado volvieron a como estaban (snapshot ${id}).`);
    }
    throw err;
  }
}

function installGlobalSkills(stacks, dirs) {
  if (stacks.length && dirs.length) title('Skills', stacks.map((key) => STACKS[key].label).join(' + '));
  for (const key of stacks) {
    for (const [dir, label] of dirs) {
      if (!project.installSkill(STACKS[key], dir, `${label} (global)`)) throw new Error(`No se pudo instalar ${STACKS[key].skill} en ${dir}`);
    }
  }
}

function installRepoFiles(stacks, repos) {
  if (!stacks.length) return;
  for (const root of repos) project.installWorkspace(root, stacks);
  state.track(subagents.reviewScript());
  if (!opts.dryRun) {
    fs.mkdirSync(state.stateDir(), { recursive: true });
    fs.copyFileSync(path.join(__dirname, '..', 'hooks', 'review.js'), subagents.reviewScript());
  }
}

function installExternalTools(stacks, repos) {
  if (repos.length === 0) graphify.ensureGraphifyCli();
  for (const root of repos) graphify.setupGraphifyProject(root);
  if (opts.noExternal) {
    logDim('\n--no-external: sin caveman, skills externas ni plugins');
    return;
  }
  external.installCaveman(homeDir, repos);
  external.installExternalSkills(homeDir, mergeSkillLists(stacks.map((key) => STACKS[key].external)));
  external.installNpmGlobals(homeDir, stacks.flatMap((key) => STACKS[key].npmGlobal ?? []));
}

function prepareClaudeExternal() {
  if (opts.dryRun) {
    if (!opts.noExternal) logDim(`[dry-run] Claude Code: activar ${external.CLAUDE_PLUGINS.map(({ id }) => id).join(', ')} y el MCP context7`);
    logDim('[dry-run] Claude Code: quitar restos de Headroom');
    return;
  }
  graphify.addUvBinToPath();
  external.removeLegacyHeadroom(homeDir);
  if (!opts.noExternal) external.installClaudePlugins(homeDir);
}

function configureClaude(stacks, withExternal, settingsState) {
  if (!stacks.length) {
    claude.cleanClaudeSettings(homeDir, settingsState);
    return;
  }
  title('Claude Code', 'hooks y configuración...');
  if (withExternal) prepareClaudeExternal();
  claude.applyClaudeSettings(homeDir, stacks, settingsState);
}

// Memoria (por defecto): el binario y el MCP solo en install; el protocolo va en el bloque global.
// sync y --no-external no bajan nada: ahí queda como estaba.
async function resolveMemory(desired, prev, withExternal) {
  let withMemory = Boolean(desired.stacks.length && desired.memory);
  // Si la bajada falla (sin red), lo que ya estaba registrado no se quita: el próximo install reintenta
  if (withMemory && withExternal && !opts.noExternal) withMemory = (await memory.installMemory(homeDir)) || Boolean(prev?.memory);
  else if (withMemory) withMemory = Boolean(prev?.memory);
  if (prev?.memory && !withMemory) memory.uninstallMemory(homeDir);
  return withMemory;
}

// Ya no hay aviso de versión nueva al abrir sesión: se quita el hook que dejó una versión hasta la 4.0.37
function removeNoticeHooks(stacks) {
  const { changed, stuck } = noticeHooks.uninstallNoticeHooks(homeDir);
  state.removeUpdateStamps();
  // En uninstall no queda nada propio: tampoco el script
  if (stuck.length && stacks.length) noticeHooks.keepSilentScript();
  if (changed.length) logOk(`Hook de aviso de versión nueva quitado: ${changed.join(', ')} (la última versión se consulta con ${PKG_NAME} version)`);
}

// Quita un archivo propio del estado anterior que esta corrida ya no escribió
function pruneFile(file, edited) {
  if (fs.statSync(file).isDirectory()) {
    if (!project.isOwnInstall(file)) return; // otra cosa ocupa esa carpeta: no se toca
    let kept;
    try {
      kept = state.keepEditedFolder(file);
    } catch (err) {
      logWarn(`${file} tiene cambios tuyos y no se pudieron copiar (${err.code ?? err.message}): no se quitó. Copiala a mano antes de volver a instalar`);
      // Sigue registrada con su hash anterior: la próxima corrida reintenta la copia
      state.track(file);
      state.carryFolder(file);
      return;
    }
    if (kept) logWarn(`${file} tenía cambios tuyos: ${opts.dryRun ? 'quedaría' : 'quedó'} una copia en ${kept}`);
    if (!opts.dryRun) fs.rmSync(file, { recursive: true, force: true });
  } else if (state.isUserEdited(file)) {
    edited.push(file); // lo editaste vos: deja de ser del paquete y queda donde está
    return;
  } else state.removeFile(file);
  state.removeEmptyParent(homeDir, file);
  logDim(`  ${opts.dryRun ? '[dry-run] Quitar' : 'Quitado'}: ${file}`);
}

// Poda: archivos propios del estado anterior que esta corrida ya no escribió. Devuelve los editados por el usuario
function pruneStale(prev, files) {
  const stale = (prev?.files ?? []).filter((file) => !files.includes(file) && fs.existsSync(file));
  const edited = state.preservedFiles();
  for (const file of stale) pruneFile(file, edited);
  return edited;
}

function reportEdited(edited) {
  if (!edited.length) return;
  logWarn(`${edited.length} archivos del paquete tienen cambios tuyos: no se pisaron ni se borraron.`);
  for (const file of edited) logDim(`    ${file}`);
  logDim('    Para volver a la versión del paquete, borrá el archivo y corré sync.');
}

// Fases de applyChanges que llaman a stepDone: el total sale de acá, así el último paso es siempre 100%
const APPLY_STEPS = 7;

async function applyChanges(desired, prev, { external: withExternal }) {
  const { stacks, agents } = desired;
  const repos = desired.repos.filter((root) => fs.existsSync(root));
  const settingsState = { ...prev?.settings };
  state.useLedger(prev);
  state.watch([...subagents.delegationPaths(homeDir), settingsPath]);

  const firstDirs = globalSkillDirs(agents);
  startProgress(APPLY_STEPS);
  installGlobalSkills(stacks, firstDirs);
  installRepoFiles(stacks, repos);

  // Subagentes y bloque global se escriben al final: `graphify install` reescribe ~/.claude/CLAUDE.md y
  // borraría el bloque si corriera después. Los bloques que ya estaban se guardan antes y se devuelven después.
  const savedBlocks = opts.dryRun ? [] : subagents.snapshotBlocks(homeDir);
  if (stacks.length) for (const root of repos) project.ensureAiGitignore(root);
  stepDone('Skills y archivos del repo');

  if (withExternal) {
    installExternalTools(stacks, repos);
    // Una herramienta de terceros puede crear la carpeta de un agente que está en el PATH (visto: ~/.gemini).
    // Sus skills van en esta misma corrida: si no, doctor las marca en falta hasta el próximo install
    installGlobalSkills(stacks, lateSkillDirs(homeDir, agents, firstDirs));
  } else if (stacks.length) {
    // sync no corre `graphify install`, pero alguien pudo correrlo a mano: su SKILL.md vuelve a quedar parchado
    graphify.patchGraphifySkills();
  }
  stepDone('Herramientas de terceros');
  configureClaude(stacks, withExternal, settingsState);
  stepDone('Claude Code');
  const withMemory = await resolveMemory(desired, prev, withExternal);
  stepDone('Memoria');
  removeNoticeHooks(stacks);
  stepDone('Avisos de versión');

  if (!opts.dryRun) subagents.restoreBlocks(savedBlocks);
  subagents.installSubagents({ homeDir, stacks, agents, settingsState, memoryBlock: withMemory ? memory.MEMORY_BLOCK : '', memoryAgents: memory.MCP_AGENTS, log: logOk });
  stepDone('Subagentes y bloque global');

  const files = state.trackedFiles();
  reportEdited(pruneStale(prev, files));

  if (stacks.length) state.writeState({ stacks, agents, repos, files: state.trackedFiles(), hashes: state.trackedHashes(), settings: settingsState, memory: withMemory, memoryOff: Boolean(desired.memoryOff) });
  else state.removeState();
  stepDone('Limpieza y estado');
  const snapshotId = opts.dryRun ? null : state.finishSnapshot();
  if (snapshotId) logDim(`\nSnapshot ${snapshotId} guardado. Deshacer los cambios en tus archivos: ${PKG_NAME} restore ${snapshotId}`);
}

function cancelInstall() {
  console.log(`${colors.yellow}Instalación cancelada.${colors.reset}`);
}

// Devuelve los stacks elegidos, o null si se canceló
async function askStacks() {
  console.log(`${colors.bold}¿Qué querés instalar?${colors.reset}`);
  console.log(`  ${colors.green}1)${colors.reset} ${colors.bold}Todo${colors.reset}`);
  STACK_KEYS.forEach((key, index) => console.log(`  ${colors.green}${index + 2})${colors.reset} ${STACKS[key].label}`));
  const answer = await ask(`${colors.cyan}Opción [1-${STACK_KEYS.length + 1}], o varias con coma: 2,3 (default 1): ${colors.reset}`) || '1';
  const picked = answer.split(',').map(Number);
  if (picked.includes(1)) return [...STACK_KEYS];
  if (!picked.every((number) => STACK_KEYS[number - 2])) {
    cancelInstall();
    return null;
  }
  return STACK_KEYS.filter((key, index) => picked.includes(index + 2));
}

// Devuelve el agente elegido, o null si se canceló
async function askAgent(repoRoot) {
  const projectHint = repoRoot ? `Global + repo ${repoRoot}` : 'Global (no estás en un repo)';
  console.log(`\n${colors.bold}¿Dónde?${colors.reset}`);
  console.log(`  ${colors.green}1)${colors.reset} ${colors.bold}Todos los agentes instalados${colors.reset} ${colors.dim}(Claude Code, Codex, Cursor, Copilot, Gemini CLI y los demás. ${projectHint})${colors.reset}`);
  console.log(`  ${colors.green}2)${colors.reset} Antigravity global ${colors.dim}(~/.gemini/config/skills/)${colors.reset}`);
  console.log(`  ${colors.green}3)${colors.reset} Claude Code global ${colors.dim}(~/.claude/skills/)${colors.reset}`);
  console.log(`  ${colors.green}4)${colors.reset} Codex global ${colors.dim}(~/.agents/skills/)${colors.reset}`);
  console.log(`  ${colors.green}5)${colors.reset} Cancelar\n`);
  const agentArg = ['all', 'antigravity', 'claude', 'codex'][Number(await ask(`${colors.cyan}Opción [1-5] (default 1): ${colors.reset}`) || '1') - 1];
  if (!agentArg) {
    cancelInstall();
    return null;
  }
  return agentArg;
}

async function promptSelection(repoRoot) {
  const stacks = await askStacks();
  if (!stacks) return null;
  const agentArg = await askAgent(repoRoot);
  return agentArg ? { stacks, agentArg } : null;
}

// Primera vez, sin opciones y con alguien delante: se pregunta
function shouldPrompt(stacks, agentArg, prev) {
  const explicit = stacks || agentArg || has('-g', '--global') || has('-w', '--workspace', '-b', '--bridge') || isYes
    || has('--memory', '--no-memory', '--auto', '--no-auto', '--bypass', '--no-bypass');
  return !explicit && !prev && Boolean(process.stdin.isTTY);
}

function installCustomTarget(customTarget, agentArg, stacks, cwd) {
  if (agentArg) logDim(`Aviso: --target tiene prioridad; se ignora --agent ${agentArg}.`);
  const targetDir = path.resolve(cwd, customTarget);
  for (const key of stacks ?? STACK_KEYS) {
    if (!project.installSkill(STACKS[key], targetDir, 'directorio personalizado')) process.exit(1);
  }
}

function resolveAgents(prev, agentArg) {
  const agent = !agentArg && (!prev || isYes) ? 'all' : agentArg;
  const agents = prev?.agents ?? [];
  if (!agent) return { agentArg: agent, agents };
  // cursor, windsurf, universal y copilot no tienen carpeta propia en SKILL_DIRS: usan las de todos
  const picked = agentList(agent);
  return { agentArg: agent, agents: mergeAgents(agents, picked.every((name) => SKILL_DIRS[name]) ? picked : 'all') };
}

function resolveRepos(prev, repoRoot, agentArg, agents) {
  const repoAgent = agentArg ? agentList(agentArg).some((name) => ['all', 'cursor', 'windsurf', 'universal', 'codex', 'copilot'].includes(name)) : agents === 'all';
  const repos = new Set(prev?.repos ?? []);
  const wantsRepo = has('-w', '--workspace', '-b', '--bridge');
  if (repoRoot && (wantsRepo || (!has('-g', '--global') && repoAgent))) repos.add(repoRoot);
  return [...repos];
}

// install suma: nunca achica lo que ya estaba (para quitar, uninstall). Sin --stack van todos los stacks, también con
// estado previo: `update` corre este install, y así un stack nuevo llega solo, aun desde un `update` de una versión vieja
function buildDesired({ prev, stacks: stacksValue, agentArg: agentValue, repoRoot }) {
  const stacks = stacksValue ?? STACK_KEYS;
  const { agentArg, agents } = resolveAgents(prev, agentValue);
  const memoryOff = has('--no-memory') || (Boolean(prev?.memoryOff) && !has('--memory'));
  return {
    stacks: STACK_KEYS.filter((key) => stacks.includes(key) || prev?.stacks.includes(key)),
    agents,
    repos: resolveRepos(prev, repoRoot, agentArg, agents),
    // Activa por defecto. --no-memory la quita y se recuerda; --memory la vuelve a poner
    memory: !memoryOff,
    memoryOff,
  };
}

function printInstallDone(desired) {
  const where = globalSkillDirs(desired.agents).map(([, label]) => label).join(', ');
  const repos = desired.repos.length ? ` ${colors.dim}· repos: ${desired.repos.join(', ')}${colors.reset}` : '';
  const skills = desired.stacks.map((key) => `/${STACKS[key].skill}`).join(' y ');
  console.log(`
${colors.bold}${colors.green}✔ ¡Configuración completada!${colors.reset} ${colors.dim}Stacks: ${desired.stacks.join(', ')}${colors.reset}

${colors.bold}Skills en:${colors.reset} ${where}${repos}
${colors.dim}Se cargan solas en un repo de su stack. A mano: ${skills}${colors.reset}
`);
  // Con npx el paquete corre desde una carpeta temporal: el comando no queda en el PATH si no se instala
  const globalCommand = installGlobalCommand();
  if (globalCommand) {
    console.log(`${colors.green}✔${colors.reset} Comando ${colors.cyan}${PKG_NAME}${colors.reset} v${globalCommand} instalado. Chequear la instalación: ${colors.cyan}${PKG_NAME} doctor${colors.reset}
${colors.dim}Si la terminal no lo reconoce, abrí una nueva. Los demás comandos: ${PKG_NAME} help${colors.reset}
`);
  } else if (globalCommand === '') {
    console.log(`${colors.yellow}El comando "${PKG_NAME}" no quedó instalado (npx no deja el comando): escribirlo a secas da "no se reconoce".${colors.reset}
  Chequear la instalación:      ${colors.cyan}${INSTALL_CMD} doctor${colors.reset}
  Dejar el comando ${PKG_NAME}:   ${colors.cyan}npm install -g --allow-git=root github:MRydex/${PKG_NAME}${colors.reset}
${colors.dim}sync, restore y uninstall se corren igual que doctor.${colors.reset}
`);
  }
}

async function install() {
  banner();
  console.log(`\n${colors.bold}${colors.magenta}=== ${PKG_NAME} v${pkgVersion}: skills del equipo para agentes de IA ===${colors.reset}`);
  logDim('Compatible con Antigravity, Claude Code, Cursor, Windsurf, Copilot & Codex\n');

  const cwd = process.cwd();
  // Fuera de un repo git todo se instala global; dentro, además en la raíz del repo.
  const repoRoot = project.getRepoRoot(cwd);
  const prev = state.readState();
  let stacks = stacksArg();
  let agentArg = getArgValue(['-a', '--agent'])?.toLowerCase() ?? null;
  const picked = agentList(agentArg);
  const unknown = picked.find((name) => !AGENTS.has(name));
  if (agentArg !== null && (unknown || !picked.length)) fail(`Agente desconocido: ${unknown ?? (agentArg || '(vacío)')}. Ver --help.`);

  const customTarget = getArgValue(['-t', '--target']);
  if (customTarget) {
    installCustomTarget(customTarget, agentArg, stacks, cwd);
    return;
  }

  if (shouldPrompt(stacks, agentArg, prev)) {
    const picked = await promptSelection(repoRoot);
    if (!picked) return;
    ({ stacks, agentArg } = picked);
  }

  const desired = buildDesired({ prev, stacks, agentArg, repoRoot });
  await apply(desired, prev, { external: true });
  printInstallDone(desired);
}

// Las opciones que siguen a `update` pasan tal cual al `install` de la versión nueva
function update() {
  if (!updateToLatest(args.filter((arg) => arg !== '--dry-run'))) fail(`No se pudo actualizar. A mano: ${INSTALL_CMD} install`);
}

// Solo lectura: versión de este comando, la de lo instalado y la última publicada (consulta la red cada vez)
async function version() {
  const prev = state.readState();
  console.log(`${colors.bold}${PKG_NAME} v${pkgVersion}${colors.reset}`);
  if (!prev) logDim(`Sin instalación registrada. Instalar: ${PKG_NAME} install`);
  else if (prev.version !== pkgVersion) logWarn(`Lo instalado quedó en v${prev.version}. Ponerlo al día: ${PKG_NAME} install`);
  const latest = await publishedVersion(PKG_NAME).catch(() => '');
  if (!latest) logDim('No se pudo consultar la última versión (sin red, sin acceso al repo o consulta apagada).');
  else if (isNewer(latest, pkgVersion)) logWarn(`Hay una versión nueva: v${latest}. Actualizar: ${PKG_NAME} update`);
  else logOk(`Estás en la última versión (publicada: v${latest}).`);
}

async function sync() {
  const prev = state.readState();
  if (!prev) fail(`No hay una instalación de ${PKG_NAME} registrada. Correr primero: ${PKG_NAME} install`);
  console.log(`\n${colors.bold}${colors.magenta}=== ${PKG_NAME} sync ===${colors.reset} ${colors.dim}${prev.stacks.join(', ')}${colors.reset}`);
  await apply(prev, prev, { external: false });
  console.log(`\n${colors.bold}${colors.green}✔ Sincronizado.${colors.reset} ${colors.dim}Herramientas de terceros (caveman, skills externas, plugins, graphify): ${PKG_NAME} install${colors.reset}`);
}

// Con --yes o --dry-run no pregunta; sin terminal no hay a quién preguntar
async function confirmUninstall() {
  if (isYes || opts.dryRun) return true;
  if (!process.stdin.isTTY) fail('Sin terminal interactiva: confirmar con --yes.');
  return /^(s|si|sí|y|yes)$/i.test(await ask(`${colors.cyan}¿Continuar? [s/N]: ${colors.reset}`));
}

async function uninstall() {
  const prev = state.readState();
  if (!prev) fail(`No hay una instalación de ${PKG_NAME} registrada (${state.stateDir()}). Los paquetes anteriores (skills-backend-mrydex, skills-frontend-mrydex) no dejaban estado: no se quitan desde acá.`);
  const removed = (stacksArg() ?? prev.stacks).filter((key) => prev.stacks.includes(key));
  if (removed.length === 0) fail(`Ese stack no está instalado. Instalado: ${prev.stacks.join(', ')}`);
  const remaining = prev.stacks.filter((key) => !removed.includes(key));
  const withExternal = has('--all');
  // Sin poder leerlo no se pueden quitar los hooks: borrar el resto los dejaría apuntando a scripts que ya no están
  if (fs.existsSync(settingsPath) && !subagents.readClaudeSettings(settingsPath)) fail(`${settingsPath} no es JSON válido: no se quitó nada. Corregilo y volvé a correr uninstall.`);

  console.log(`\n${colors.bold}${colors.magenta}=== ${PKG_NAME} uninstall ===${colors.reset}`);
  const remainingNote = remaining.length ? ` (queda ${remaining.join(', ')})` : '';
  console.log(`Se quita: ${colors.bold}${removed.map((key) => STACKS[key].label).join(', ')}${colors.reset}${remainingNote}`);
  console.log(`${colors.dim}Skills, subagentes, bloque global, hooks y la configuración que agregó este instalador${withExternal ? ', más skills externas, plugins y context7' : ''}.${colors.reset}`);
  if (!(await confirmUninstall())) return console.log(`${colors.yellow}Cancelado.${colors.reset}`);

  await apply({ ...prev, stacks: remaining }, prev, { external: false });
  if (withExternal) uninstallExternal(removed, remaining);

  console.log(`\n${colors.bold}${colors.green}✔ ${opts.dryRun ? "[dry-run] Nada se quitó." : "Desinstalado."}${colors.reset}`);
  logDim(`No se tocan: graphify (uv tool uninstall graphifyy / pip uninstall graphifyy), caveman (claude plugin uninstall caveman@caveman)${withExternal ? '' : ', skills externas y plugins (--all los quita)'}.`);
  // El comando global no se quita solo: desinstalarse a sí mismo mientras corre no es seguro
  if (remaining.length === 0) logDim(`Para quitar también el comando ${PKG_NAME}: npm uninstall -g ${PKG_NAME}`);
}

// Skills externas que ya no usa ningún stack instalado; plugins y context7 solo si no queda ninguno
function uninstallExternal(removed, remaining) {
  const kept = new Set(mergeSkillLists(remaining.map((key) => STACKS[key].external)).flatMap(({ skills }) => skills));
  const skillsDirs = ['.claude', '.agents'].map((dir) => path.join(homeDir, dir, 'skills'));
  const ponytail = [...new Set(skillsDirs.flatMap((dir) => (fs.existsSync(dir) ? fs.readdirSync(dir).filter((name) => name.startsWith('ponytail')) : [])))];
  // Sin stacks instalados se quitan las de todos: las de un stack quitado antes sin --all siguen ahí
  const names = mergeSkillLists((remaining.length ? removed : STACK_KEYS).map((key) => STACKS[key].external)).flatMap(({ skills }) => skills)
    .filter((name) => !kept.has(name))
    .flatMap((name) => (name === '*' ? ponytail : [name]));
  title('Skills externas', `${names.length} a quitar`);
  if (names.length) {
    const removeArgs = ['-y', SKILLS_CLI, 'remove', ...names, '--global', '--yes'];
    if (opts.dryRun) logDim(`[dry-run] npx ${removeArgs.join(' ')}`);
    else if (runNpx(removeArgs, homeDir).ok) logOk(`quitadas: ${names.join(', ')}`);
    else logWarn(`no se pudieron quitar. Correr a mano: npx ${removeArgs.join(' ')}`);
  }
  if (remaining.length) return;
  // Cada plugin está activo con el id del marketplace desde el que se instaló (el oficial cambió de nombre)
  const enabled = Object.keys(subagents.readClaudeSettings(settingsPath)?.enabledPlugins ?? {});
  const plugins = external.CLAUDE_PLUGINS.flatMap(({ id }) => enabled.filter((key) => key.split('@')[0] === id.split('@')[0]));
  const commands = [...plugins.map((id) => `claude plugin uninstall ${id} --scope user`),
    ...(runShell('claude mcp get context7', homeDir).ok ? ['claude mcp remove context7 --scope user'] : [])];
  for (const line of commands) {
    if (opts.dryRun) logDim(`[dry-run] ${line}`);
    else if (runShell(line, homeDir).ok) logOk(line);
    else logWarn(`falló: ${line}`);
  }
}

// doctor: skills y restos de un stack. Las carpetas son las mismas que escribe install para esos agentes
function stackChecks(key, agents, hooksJson) {
  const { skill, oldSkill, doctorAgents, legacyMarker } = STACKS[key];
  const checks = globalSkillDirs(agents).map(([dir, label]) => [`${skill} en ${label}`, fs.existsSync(path.join(dir, skill, 'SKILL.md'))]);
  if (agents === 'all' || agents.includes('claude')) checks.push([`subagentes de ${key} en Claude Code`, doctorAgents.every((agent) => fs.existsSync(path.join(homeDir, '.claude', 'agents', `${agent}.md`)))]);
  if (oldSkill) checks.push([`sin carpeta con el nombre anterior (${oldSkill})`, !['.claude', '.agents'].some((dir) => fs.existsSync(path.join(homeDir, dir, 'skills', oldSkill)))]);
  // Paquete anterior todavía registrado: install lo migra
  if (legacyMarker) checks.push(
    [`sin restos de ${legacyMarker} (bloque global o hooks)`, !hooksJson.includes(`/${legacyMarker}/`)
      && !subagents.delegationPaths(homeDir).some((file) => fs.existsSync(file) && fs.readFileSync(file, 'utf8').includes(`<!-- ${legacyMarker}:start -->`))],
  );
  for (const name of STACKS[key].npmGlobal ?? []) checks.push([`CLI ${name}`, runShell(`${name} --version`, homeDir).ok]);
  return checks;
}

// doctor: lo que install configura en Claude Code. Sin ~/.claude no hay nada que chequear
function claudeChecks(stacks, agents, settings, hooksJson) {
  if (!fs.existsSync(path.join(homeDir, '.claude'))) return [];
  const claudeMd = path.join(homeDir, '.claude', 'CLAUDE.md');
  const block = agents === 'all' || agents.includes('claude')
    ? [['bloque global en ~/.claude/CLAUDE.md', fs.existsSync(claudeMd) && fs.readFileSync(claudeMd, 'utf8').includes(`<!-- ${PKG_NAME}:start -->`)]]
    : [];
  return [
    ...block,
    ['hook SessionStart', hooksJson.includes(`/${PKG_NAME}/session-start.js`)],
    ['hooks de edición', hooksFor(stacks).every(({ file }) => hooksJson.includes(`/${PKG_NAME}/${file}`))],
    ['permissions.deny de secretos', claude.SECRET_DENY.every((rule) => (settings.permissions?.deny ?? []).includes(rule))],
    ['MCP context7', claudeHasMcp('context7')],
  ];
}

// CLI de Claude Code roto o ausente: el MCP de usuario se lee de ~/.claude.json
const claudeHasMcp = (name) => runShell(`claude mcp get ${name}`, homeDir).ok
  || Boolean(subagents.readClaudeSettings(path.join(homeDir, '.claude.json'))?.mcpServers?.[name]);

// doctor: binario y registro del MCP en los agentes que están en la máquina
function memoryChecks(prev) {
  if (!prev) return [];
  if (!prev.memory) return prev.memoryOff ? [] : [['memoria: instalada (correr install)', false]];
  const checks = [['memoria: binario engram', Boolean(memory.findEngram())]];
  if (fs.existsSync(path.join(homeDir, '.claude'))) checks.push(['memoria: MCP engram en Claude Code', claudeHasMcp('engram')]);
  return [...checks, ...memory.jsonMcpStatus(homeDir).map(([label, ok]) => [`memoria: MCP engram en ${label}`, ok])];
}

// Chequeo de solo lectura: qué quedó instalado y qué falta, según los agentes elegidos y los que están
// en la máquina. No escribe nada.
function doctor() {
  const prev = state.readState();
  const repoRoot = project.getRepoRoot(process.cwd());
  // Sin settings.json válido: los chequeos de Claude Code salen en falta
  const settings = subagents.readClaudeSettings(settingsPath) ?? {};
  const hooksJson = JSON.stringify(settings.hooks ?? {});
  const stacks = prev?.stacks ?? STACK_KEYS;
  // Estado sin agentes (versión anterior): se chequean los de siempre, no ninguno
  const agents = prev?.agents?.length ? prev.agents : 'all';
  const installedNote = prev ? `instalado: v${prev.version}, stacks ${prev.stacks.join(', ')}` : 'sin estado guardado: se chequean todos los stacks';
  banner();
  console.log(`\n${colors.bold}${PKG_NAME} v${pkgVersion}${colors.reset} ${colors.dim}${installedNote}${colors.reset}`);

  const checks = [[`estado en ${state.stateDir()}`, Boolean(prev)]];
  if (prev) checks.push([`instalado en la versión de este paquete (v${pkgVersion})`, prev.version === pkgVersion]);
  checks.push(
    ...stacks.flatMap((key) => stackChecks(key, agents, hooksJson)),
    ['graphify', runCommand('graphify', ['--help']).ok],
    ['revisión con evidencia (review.js)', fs.existsSync(subagents.reviewScript())],
    ...claudeChecks(stacks, agents, settings, hooksJson),
    ...memoryChecks(prev),
  );
  if (prev?.settings.usageMod) checks.push(['uso del plan (mod en CLAUDE_CODE_PLUGIN_DIRS)', usageMod.isEnabled(settings)]);
  if (repoRoot) checks.push(['grafo del repo', fs.existsSync(path.join(repoRoot, 'graphify-out', 'graph.json'))]);
  for (const [label, ok] of checks) {
    const mark = ok ? colors.green + '✔' : colors.yellow + '✗';
    console.log(`  ${mark}${colors.reset} ${label}`);
  }
  const snapshots = state.listSnapshots();
  const lastSnapshot = snapshots.length ? ` (último ${snapshots[0].id})` : '';
  logDim(`Snapshots: ${snapshots.length}${lastSnapshot}`);
  if (checks.some(([, ok]) => !ok)) {
    logDim(`Para completar: ${INSTALL_CMD} install`);
    process.exitCode = 1; // un script o un pipeline lo detecta sin leer la salida
  }
}

function printSnapshots(snapshots) {
  if (snapshots.length === 0) {
    console.log('Sin snapshots todavía.');
    return;
  }
  for (const item of snapshots) {
    console.log(`${colors.bold}${item.id}${colors.reset} ${colors.dim}v${item.version}, ${item.entries.length} archivos${colors.reset}`);
    for (const entry of item.entries) console.log(`  ${colors.dim}${entry.existed ? 'vuelve a como estaba' : 'se borra (no existía)'}: ${entry.path}${colors.reset}`);
  }
  console.log(`\nRestaurar: ${PKG_NAME} restore latest | <id>`);
}

function restore() {
  const snapshots = state.listSnapshots();
  const id = args.find((arg) => !arg.startsWith('-'));
  if (!id || has('--list')) {
    printSnapshots(snapshots);
    return;
  }
  const target = id === 'latest' ? snapshots[0]?.id : id;
  const changed = target ? state.restoreSnapshot(target) : null;
  if (changed === null) fail(`No existe el snapshot ${id}. Ver: ${PKG_NAME} restore --list`);
  const undo = opts.dryRun ? null : state.finishSnapshot();
  logOk(`${opts.dryRun ? '[dry-run] ' : ''}Snapshot ${target}: ${changed} archivos restaurados`);
  if (undo) logDim(`Estado anterior guardado en el snapshot ${undo}.`);
  logDim(`restore devuelve tus archivos (settings.json, CLAUDE.md, AGENTS.md, .gitignore...). Las skills y subagentes propios se reponen con: ${PKG_NAME} sync (o ${PKG_NAME} install, si habías desinstalado)`);
}

// Prende o apaga el mod del uso del plan. No reinstala nada más: conserva la versión del estado
function usage() {
  const action = args.find((arg) => !arg.startsWith('-')) ?? 'status';
  if (!['on', 'off', 'status'].includes(action)) fail(`usage: opción desconocida "${action}". Usar on | off | status`);
  const prev = state.readState();
  if (action === 'status') {
    console.log(`Uso del plan en Claude Code: ${prev?.settings.usageMod ? 'activado' : 'desactivado'}. Cambiarlo: ${PKG_NAME} usage on | off`);
    return;
  }
  if (!prev) fail(`No hay una instalación de ${PKG_NAME} registrada. Correr primero: ${PKG_NAME} install`);
  const settings = fs.existsSync(settingsPath) ? subagents.readClaudeSettings(settingsPath) : {};
  if (!settings) fail(`${settingsPath} no es JSON válido: no se cambió nada.`);
  if (!fs.existsSync(path.dirname(settingsPath))) fail('Claude Code no está instalado (falta ~/.claude).');

  const isOn = action === 'on';
  if (isOn) usageMod.enable(settings);
  else usageMod.disable(settings);
  state.writeFileSafe(settingsPath, `${JSON.stringify(settings, null, 2)}\n`);
  state.writeState({ ...prev, settings: { ...prev.settings, usageMod: isOn } }, prev.version);
  if (!opts.dryRun) state.finishSnapshot();
  logOk(`${opts.dryRun ? '[dry-run] ' : ''}Uso del plan ${isOn ? 'activado' : 'desactivado'}. Vale para las sesiones nuevas de Claude Code`);
}

const review = () => fail('review: assess | start | run -- <comando> | record | approve | status | mode on|off|status');

// Después de un `fetch`, `process.exit` inmediato aborta Node en Windows (aserción de libuv en async.c, visto en
// v24.16): se deja terminar solo al proceso. El temporizador corta si algo lo deja abierto.
let usedFetch = false;
const realFetch = globalThis.fetch;
globalThis.fetch = (...fetchArgs) => {
  usedFetch = true;
  return realFetch(...fetchArgs);
};

function finish() {
  if (!usedFetch) process.exit(process.exitCode ?? 0);
  setTimeout(() => process.exit(process.exitCode ?? 0), 2000).unref();
}

Promise.resolve({ install, sync, uninstall, doctor, restore, review, usage, update, version }[command]()).then(finish).catch((err) => { // NOSONAR: CommonJS no admite await de nivel superior
  console.error(`${colors.red}Error durante la ejecución:${colors.reset}`, err);
  process.exitCode = 1;
  finish();
});
