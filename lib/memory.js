/**
 * Memoria persistente (por defecto en `install`; `--no-memory` la saltea): Engram, un binario local con SQLite que expone
 * herramientas MCP (`mem_save`, `mem_search`, `mem_context`...). Sin cuenta ni servicio pago. Licencia MIT;
 * su repo es la constante REPO.
 *
 * El instalador baja el binario del último release verificando su SHA-256, lo registra como servidor MCP
 * en los agentes instalados y suma al bloque global un protocolo corto. El protocolo que trae Engram son
 * 220 líneas en cada sesión: acá va lo mínimo para que el agente guarde y busque.
 */

const fs = require('node:fs');
const path = require('node:path');
const os = require('node:os');
const crypto = require('node:crypto');
const { colors, opts, logOk, logWarn, logDim, title, runCommand, runShell } = require('./util');
const { writeFileSafe, removeFile } = require('./state');
const { readClaudeSettings } = require('./subagents');
const { download, extractZip, extractFromTarGz } = require('./graphify');

const REPO = 'Gentleman-Programming/engram';
const RELEASES = `https://github.com/${REPO}/releases`;
const exe = process.platform === 'win32' ? 'engram.exe' : 'engram';

// Sección del bloque global. Corta a propósito: cada línea se paga en todas las sesiones.
const MEMORY_BLOCK = `## Memory (Engram, always)

Persistent memory across sessions through the \`engram\` MCP tools. It is your notebook, not the answer: the user never sees what you save.

- **Search first**: when the user refers to past work ("remember", "how did we solve", "last time") or you start something that may have been done before, call \`mem_context\`, then \`mem_search\` with keywords, then \`mem_get_observation\` for the full text. Do not pass \`project\`: Engram detects it from the working directory, and an explicit one fails in a repo with no memories yet. If a result names the wrong project or the error is \`ambiguous_project\`, call \`mem_current_project\` and ask.
- **Save without being asked**, before your final answer, after: a design or tool decision with its trade-off, a bug fix (with root cause), a convention agreed, a non-obvious discovery or gotcha, a user preference. Every one of these goes to Engram, also where the agent has its own file memory (as Claude Code does): that one stays on one machine and one agent, Engram is the one that syncs. At most one \`mem_save\` per request: \`title\` (verb + what), \`type\` (bugfix | decision | architecture | discovery | pattern | config | preference), \`content\` as "What / Why / Where / Learned". Same evolving topic: reuse its \`topic_key\`. The copy of a task document (\`topic_key: odd/<feature>/tasks\`, team skill §13.2 / §11.2) does not count; the never-save rule below still applies to it (secrets, personal data and internal names go as \`[omitido]\`).
- **Resume a large task** (team skill §13.2 / §11.2): read \`odd/tasks/<feature>.md\` and its copy from \`mem_search "odd/"\` (a \`[CERRADA]\` copy whose file is still here: warn and ask); rebuild a missing file from the copy; never overwrite one version with the other.
- Never save secrets, tokens or personal data. A memory is a lead, not a fact: check it against the code before relying on it.
- If a memory tool fails or is missing, continue the task and say so in one line. Project lessons the team shares still go to \`tasks/lessons.md\`.`;

// Carpeta del binario: la misma que usa el instalador oficial de Engram
function installDir() {
  if (process.platform === 'win32') {
    return path.join(process.env.LOCALAPPDATA ?? path.join(os.homedir(), 'AppData', 'Local'), 'engram', 'bin');
  }
  return path.join(os.homedir(), '.local', 'bin');
}

// Ruta del binario si ya corre (PATH o carpeta de instalación), o null
function findEngram() {
  // Siempre por ruta absoluta: por nombre, Windows busca antes en la carpeta actual, que puede ser un
  // repo ajeno; y un agente abierto desde el menú no hereda el PATH de la terminal.
  const dirs = [installDir(), ...(process.env.PATH ?? '').split(path.delimiter).map((dir) => dir.replaceAll('"', '')).filter((dir) => path.isAbsolute(dir))];
  return dirs.map((dir) => path.join(dir, exe)).find((file) => fs.existsSync(file) && runCommand(file, ['version']).ok) ?? null;
}

// Último release: la redirección de /releases/latest trae el tag, sin pasar por la API (que limita por IP)
async function latestVersion() {
  const response = await fetch(`${RELEASES}/latest`, { redirect: 'manual', signal: AbortSignal.timeout(15000) });
  return /\/tag\/v(\d+\.\d+\.\d+)$/.exec(response.headers.get('location') ?? '')?.[1] ?? null;
}

// ¿Hay que bajar el release `latest`? Sí si el binario no dice su versión o es más viejo. `versionOutput` es
// la salida de `engram version`, que puede traer además el aviso "Update available: 2.0.0 -> 3.7.2".
function needsDownload(versionOutput, latest) {
  // Sin la línea del aviso (trae dos versiones) y sin números pegados a otra palabra ("go1.22.1")
  const own = versionOutput.split(/\r?\n/).filter((line) => !line.includes('->')).join('\n');
  const installed = /(?<![\w.])v?(\d{1,9}\.\d{1,9}\.\d{1,9})/.exec(own)?.[1];
  return !installed || installed.localeCompare(latest, undefined, { numeric: true }) < 0;
}

// Deja `write(dest)` en el lugar del binario. Uno en uso (el MCP de una sesión abierta) no se puede pisar,
// pero sí renombrar: el viejo queda como `.old` hasta la próxima corrida. Si la escritura falla, queda a medias
// o el binario nuevo no pasa `works`, vuelve el que estaba.
function replaceBinary(dest, write, works = () => true) {
  const old = `${dest}.old`;
  let moved = false;
  let writing = false;
  try {
    fs.rmSync(old, { force: true });
    if (fs.existsSync(dest)) {
      fs.renameSync(dest, old);
      moved = true;
    }
    writing = true;
    write(dest);
    if (!works(dest)) throw new Error('el binario nuevo no corre');
    return true;
  } catch (err) {
    try {
      // Lo que esta corrida escribió (a medias o que no corre) se quita. El anterior vuelve solo si llegó a
      // moverse: un `.old` de otra corrida no es el binario bueno.
      if (writing) fs.rmSync(dest, { force: true });
      if (moved) fs.renameSync(old, dest);
    } catch {
      // no volvió: se avisa abajo dónde quedó
    }
    logWarn(replaceFailure(dest, old, moved, writing, err.code ?? err.message));
    return false;
  }
}

// Aviso de un reemplazo que no terminó, según hasta dónde llegó
function replaceFailure(dest, old, moved, writing, cause) {
  if (moved) return `No se pudo reemplazar ${dest} (${cause}): ${fs.existsSync(dest) ? 'sigue el anterior' : `el anterior quedó en ${old}`}`;
  if (writing) return `No se pudo escribir ${dest} (${cause}): no se instaló`;
  return `No se pudo reemplazar ${dest} (${cause}): cerrar los agentes abiertos y volver a correr install`;
}

// Deja el último release de esta plataforma en installDir(), verificado contra el SHA-256 de checksums.txt:
// un archivo que no coincide no se instala. Con `current` (ruta de un binario que ya corre) solo
// baja si ese es más viejo que el último release. Devuelve la ruta, o null con el motivo ya mostrado.
async function installEngram(current) {
  const goos = { win32: 'windows', darwin: 'darwin', linux: 'linux' }[process.platform];
  const goarch = { x64: 'amd64', arm64: 'arm64' }[process.arch];
  if (!goos || !goarch) return logWarn(`Engram no publica binario para ${process.platform}-${process.arch}`) ?? null;
  let version = null;
  try {
    version = await latestVersion();
  } catch {
    // sin red: se informa abajo
  }
  if (!version) return logWarn('No se pudo leer el último release de Engram en GitHub (¿sin red o proxy?)') ?? null;
  if (current && !needsDownload(runCommand(current, ['version']).output, version)) {
    logOk(`Engram ${version} al día (${current})`);
    return current;
  }
  const dest = downloadRelease(version, goos, goarch);
  if (dest) logOk(`Engram ${version} ${current ? 'actualizado' : 'instalado'} en ${dest}`);
  // El de otro gestor (brew, scoop) no se toca: el MCP pasa a usar la copia nueva
  if (dest && current && path.resolve(current) !== path.resolve(dest)) logDim(`  La copia vieja sigue en ${current}: actualizarla o quitarla con el gestor que la instaló`);
  return dest;
}

// Baja y verifica el release `version` y lo deja en installDir(). Devuelve la ruta, o null con el motivo mostrado.
function downloadRelease(version, goos, goarch) {
  const archive = `engram_${version}_${goos}_${goarch}.${goos === 'windows' ? 'zip' : 'tar.gz'}`;
  const workDir = fs.mkdtempSync(path.join(os.tmpdir(), 'engram-'));
  try {
    const archivePath = path.join(workDir, archive);
    const sumsPath = path.join(workDir, 'checksums.txt');
    const base = `${RELEASES}/download/v${version}`;
    if (!download(`${base}/${archive}`, archivePath) || !download(`${base}/checksums.txt`, sumsPath)) {
      return logWarn(`No se pudo descargar Engram ${version}`) ?? null;
    }
    const expected = fs.readFileSync(sumsPath, 'utf8').split(/\r?\n/)
      .map((line) => line.trim().split(/\s+/))
      .find(([, name]) => name === archive || name === `*${archive}`)?.[0];
    const actual = crypto.createHash('sha256').update(fs.readFileSync(archivePath)).digest('hex');
    if (!expected || actual !== expected) return logWarn('Engram descargado no coincide con su SHA-256 publicado: no se instaló') ?? null;

    const dest = path.join(installDir(), exe);
    fs.mkdirSync(installDir(), { recursive: true });
    const works = (file) => runCommand(file, ['version']).ok;
    if (goos === 'windows') {
      if (!extractZip(archivePath, workDir)) return logWarn('No se pudo descomprimir Engram') ?? null;
      return replaceBinary(dest, (file) => fs.copyFileSync(path.join(workDir, exe), file), works) ? dest : null;
    }
    const content = extractFromTarGz(archivePath, exe);
    if (!content) return logWarn('El release de Engram no trae el binario esperado') ?? null;
    return replaceBinary(dest, (file) => fs.writeFileSync(file, content, { mode: 0o755 }), works) ? dest : null;
  } finally {
    fs.rmSync(workDir, { recursive: true, force: true });
  }
}

// Agentes que guardan sus servidores MCP en un JSON con la clave `mcpServers`
const JSON_TARGETS = [
  // `dedicated`: el archivo es solo de servidores MCP, así que sin ninguno se borra
  { key: 'cursor', label: 'Cursor', requires: '.cursor', file: ['.cursor', 'mcp.json'], dedicated: true },
  { key: 'gemini', label: 'Gemini CLI', requires: '.gemini', file: ['.gemini', 'settings.json'] },
];
const quote = (text) => `"${text}"`;

// Claude Code y Codex guardan sus MCP en archivos que también cambian ellos: se usa su CLI
const CLIS = [
  { label: 'Claude Code', has: 'claude mcp get engram', add: (cmd) => `claude mcp add --scope user engram -- ${quote(cmd)} mcp --tools=agent`, remove: 'claude mcp remove engram --scope user' },
  { label: 'Codex', has: 'codex mcp get engram', add: (cmd) => `codex mcp add engram -- ${quote(cmd)} mcp --tools=agent`, remove: 'codex mcp remove engram' },
];

// Agentes que reciben el MCP: solo en ellos tiene sentido el protocolo del bloque global
const MCP_AGENTS = [...CLIS, ...JSON_TARGETS].map(({ label }) => label);

// Registra o quita el servidor en el JSON de un agente. Devuelve su nombre si lo cambió, o null.
function setJsonTarget(homeDir, target, command) {
  if (!fs.existsSync(path.join(homeDir, target.requires))) return null;
  const filePath = path.join(homeDir, ...target.file);
  if (!command && !fs.existsSync(filePath)) return null;
  const config = readClaudeSettings(filePath);
  if (!config) {
    logWarn(`${filePath} no es JSON válido: no se tocó`);
    return null;
  }
  if (command) {
    config.mcpServers ??= {};
    config.mcpServers.engram = { command, args: ['mcp', '--tools=agent'] };
    return writeFileSafe(filePath, `${JSON.stringify(config, null, 2)}\n`) ? target.label : null;
  }
  if (!config.mcpServers || typeof config.mcpServers !== 'object' || !('engram' in config.mcpServers)) return null;
  delete config.mcpServers.engram;
  if (!Object.keys(config.mcpServers).length) delete config.mcpServers;
  const changed = target.dedicated && !Object.keys(config).length ? removeFile(filePath) : writeFileSafe(filePath, `${JSON.stringify(config, null, 2)}\n`);
  return changed ? target.label : null;
}

// Registra o quita el servidor con el CLI de un agente. Devuelve si lo cambió.
function setCliTarget(homeDir, cli, command) {
  const current = runShell(cli.has, homeDir);
  const registered = current.ok;
  // Registrado con otro comando (el nombre suelto de una versión anterior): se vuelve a registrar
  const stale = registered && Boolean(command) && !current.output.includes(command);
  if (Boolean(command) === registered && !stale) return false;
  const line = command ? cli.add(command) : cli.remove;
  if (opts.dryRun) logDim(`[dry-run] ${line}`);
  else if (stale && !runShell(cli.remove, homeDir).ok) return false;
  else if (!runShell(line, homeDir).ok) return false; // CLI ausente: ese agente no está
  return true;
}

// Registra (o quita, con command = null) el servidor MCP `engram`. Devuelve los agentes que cambió.
function setMcp(homeDir, command) {
  const done = JSON_TARGETS.map((target) => setJsonTarget(homeDir, target, command)).filter(Boolean);
  for (const cli of CLIS) {
    if (setCliTarget(homeDir, cli, command)) done.push(cli.label);
  }
  return done;
}

// Solo lectura, para doctor: [agente, registrado] de los agentes instalados que guardan el MCP en un JSON
function jsonMcpStatus(homeDir) {
  return JSON_TARGETS.filter((target) => fs.existsSync(path.join(homeDir, target.requires)))
    .map((target) => [target.label, Boolean(readClaudeSettings(path.join(homeDir, ...target.file))?.mcpServers?.engram)]);
}

// `install`: binario + MCP. El protocolo lo escribe el bloque global.
async function installMemory(homeDir) {
  title('Memoria', 'Engram (local, SQLite)...');
  logDim('  Activa por defecto. Para no instalarla o quitarla: install --no-memory');
  const found = findEngram();
  let command = found;
  if (opts.dryRun) logDim(`[dry-run] Bajar Engram de ${RELEASES}/latest a ${installDir()} si falta o es más viejo, y verificar su SHA-256`);
  else {
    // Si la actualización falla (sin red, binario en uso), sigue el que ya estaba, si sigue en su lugar
    const updated = await installEngram(found);
    command = updated ?? (found && fs.existsSync(found) ? found : null);
    if (!updated && command) logDim(`  Sigue el Engram instalado: ${command}`);
  }
  if (!command && !opts.dryRun) {
    logDim(`  Instalar a mano desde ${RELEASES} y volver a correr install`);
    return false;
  }
  const agents = setMcp(homeDir, command ?? path.join(installDir(), exe));
  if (agents.length) logOk(`${opts.dryRun ? '[dry-run] ' : ''}MCP engram registrado: ${agents.join(', ')}`);
  logDim(`  Ver lo guardado: engram tui · buscar: engram search "<texto>" · compartir con el equipo: engram sync`);
  logDim(`  Si \`engram\` no está en el PATH, por su ruta: ${command ?? path.join(installDir(), exe)}`);
  return true;
}

function uninstallMemory(homeDir) {
  const agents = setMcp(homeDir, null);
  if (agents.length) logOk(`${opts.dryRun ? '[dry-run] ' : ''}MCP engram quitado: ${agents.join(', ')}`);
  console.log(`  ${colors.dim}El binario (${installDir()}) y las memorias guardadas no se borran.${colors.reset}`);
}

module.exports = { MEMORY_BLOCK, MCP_AGENTS, findEngram, needsDownload, replaceBinary, installMemory, uninstallMemory, jsonMcpStatus, setJsonTarget, JSON_TARGETS };
