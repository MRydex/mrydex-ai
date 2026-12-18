/**
 * Estado, snapshots y escrituras seguras.
 *
 * ~/.mrydex-ai/state.json guarda qué se instaló (stacks, agentes, repos, archivos propios y qué claves de
 * settings.json agregó el instalador). `sync` y `uninstall` trabajan sobre ese estado.
 *
 * Snapshots: antes de cambiar o borrar un archivo que también es del usuario (settings.json, CLAUDE.md,
 * AGENTS.md, .gitignore...) se copia como estaba a ~/.mrydex-ai/backups/<id>/. La carpeta se crea recién
 * con el primer cambio, así una corrida que no cambia nada no deja snapshot. `restore` los devuelve.
 */

const fs = require('node:fs');
const path = require('node:path');
const os = require('node:os');
const crypto = require('node:crypto');
const { opts, pkgVersion } = require('./util');
const { isAgentRoot } = require('./agents');

// MRYDEX_AI_HOME: otra carpeta de estado (pruebas)
const stateDir = () => process.env.MRYDEX_AI_HOME || path.join(os.homedir(), '.mrydex-ai');
const statePath = () => path.join(stateDir(), 'state.json');
const backupsDir = () => path.join(stateDir(), 'backups');
const SNAPSHOTS_KEEP = 10;

const emptyState = () => ({ stacks: [], agents: [], repos: [], files: [], hashes: {}, settings: {}, memory: false, memoryOff: false });

function readState() {
  try {
    return { ...emptyState(), ...JSON.parse(fs.readFileSync(statePath(), 'utf8')) };
  } catch {
    return null; // sin instalación registrada
  }
}

// `version`: solo la pasa quien cambia una opción sin reinstalar el resto
function writeState(state, version = pkgVersion) {
  if (opts.dryRun) return;
  const content = `${JSON.stringify({ ...state, version }, null, 2)}\n`;
  fs.mkdirSync(stateDir(), { recursive: true });
  // Sin fecha: dos corridas iguales dejan el mismo archivo
  if (fs.existsSync(statePath()) && fs.readFileSync(statePath(), 'utf8') === content) return;
  fs.writeFileSync(statePath(), content);
}

// Sellos de la consulta diaria de versión nueva que dejó una versión hasta la 4.0.37 (`update-check`, `update-check-<agente>`)
function removeUpdateStamps() {
  if (opts.dryRun) return;
  for (const name of fs.existsSync(stateDir()) ? fs.readdirSync(stateDir()) : []) {
    if (name.startsWith('update-check')) fs.rmSync(path.join(stateDir(), name), { force: true });
  }
}

function removeState() {
  if (opts.dryRun) return;
  fs.rmSync(statePath(), { force: true });
  removeUpdateStamps();
}

// --- Snapshot de la corrida ---

let snapshot = null; // { dir, entries: [{ path, existed, file }] }
const watched = new Map(); // archivos que reescriben herramientas de terceros: contenido al empezar

function snapshotEntry(filePath, content) {
  if (!snapshot) {
    // Hora local hasta el segundo: ordena por nombre
    const now = new Date();
    const pad = (n) => String(n).padStart(2, '0');
    const id = `${now.getFullYear()}${pad(now.getMonth() + 1)}${pad(now.getDate())}-${pad(now.getHours())}${pad(now.getMinutes())}${pad(now.getSeconds())}`;
    let dir = path.join(backupsDir(), id);
    let n = 2;
    while (fs.existsSync(dir)) {
      dir = path.join(backupsDir(), `${id}-${n}`);
      n++;
    }
    // Las copias pueden tener tokens (settings.json, mcp.json): solo para el usuario
    fs.mkdirSync(dir, { recursive: true, mode: 0o700 });
    snapshot = { dir, entries: [] };
  }
  if (snapshot.entries.some((entry) => entry.path === filePath)) return;
  const entry = { path: filePath, existed: content !== null, file: null };
  if (content !== null) {
    entry.file = `${snapshot.entries.length}-${path.basename(filePath)}`;
    fs.writeFileSync(path.join(snapshot.dir, entry.file), content, { mode: 0o600 });
  }
  snapshot.entries.push(entry);
  fs.writeFileSync(path.join(snapshot.dir, 'manifest.json'), `${JSON.stringify({ version: pkgVersion, entries: snapshot.entries }, null, 2)}\n`);
}

const readIfExists = (filePath) => (fs.existsSync(filePath) ? fs.readFileSync(filePath) : null);

// Copia el archivo al snapshot antes de cambiarlo. Una vez por archivo y por corrida.
function backup(filePath) {
  snapshotEntry(filePath, watched.has(filePath) ? watched.get(filePath) : readIfExists(filePath));
}

// `graphify install`, caveman y el CLI de Claude Code reescriben estos archivos por su cuenta: se guarda
// cómo estaban al empezar y, al terminar, van al snapshot los que cambiaron.
function watch(filePaths) {
  if (opts.dryRun) return;
  for (const filePath of filePaths) if (!watched.has(filePath)) watched.set(filePath, readIfExists(filePath));
}

function finishSnapshot() {
  for (const [filePath, before] of watched) {
    const after = readIfExists(filePath);
    const same = before === null ? after === null : after !== null && before.equals(after);
    if (!same) snapshotEntry(filePath, before);
  }
  watched.clear();
  const done = snapshot;
  snapshot = null;
  if (!done) return null;
  // La más vieja queda siempre: tiene los archivos como estaban antes de la primera instalación
  for (const old of listSnapshots().slice(SNAPSHOTS_KEEP, -1)) fs.rmSync(path.join(backupsDir(), old.id), { recursive: true, force: true });
  return path.basename(done.dir);
}

// Más nuevo primero
function listSnapshots() {
  let ids = [];
  try {
    ids = fs.readdirSync(backupsDir()).sort().reverse();
  } catch {
    // sin carpeta de backups
  }
  return ids.flatMap((id) => {
    try {
      return [{ id, ...JSON.parse(fs.readFileSync(path.join(backupsDir(), id, 'manifest.json'), 'utf8')) }];
    } catch {
      return []; // carpeta a medio escribir
    }
  });
}

// Devuelve los archivos de un snapshot. Pasa por writeFileSafe / removeFile, así el estado actual queda
// en un snapshot nuevo y el restore se puede deshacer. Devuelve cuántos archivos cambió.
function restoreSnapshot(id) {
  const found = listSnapshots().find((item) => item.id === id);
  if (!found) return null;
  let changed = 0;
  for (const entry of found.entries) {
    const did = entry.existed
      ? writeFileSafe(entry.path, fs.readFileSync(path.join(backupsDir(), id, entry.file)))
      : removeFile(entry.path);
    if (did) changed++;
  }
  return changed;
}

// --- Escrituras ---

// Escribe un archivo que también es del usuario sin riesgo de dejarlo a medias: la versión previa va al
// snapshot y se reemplaza con rename (atómico), así un corte deja el archivo viejo o el nuevo. Única
// excepción: el destino tomado por otro proceso (ver `renameOver`), donde lo recupera el snapshot.
// Un symlink (dotfiles) se sigue hasta el archivo real: el rename no lo reemplaza por una copia.
// Devuelve true si cambió algo.
function writeFileSafe(linkPath, content) {
  const filePath = fs.existsSync(linkPath) ? fs.realpathSync(linkPath) : linkPath;
  const next = Buffer.isBuffer(content) ? content : Buffer.from(content);
  if (fs.existsSync(filePath) && fs.readFileSync(filePath).equals(next)) return false;
  if (opts.dryRun) return true;
  backup(filePath);
  fs.mkdirSync(path.dirname(filePath), { recursive: true });
  const tmpPath = `${filePath}.${process.pid}.tmp`;
  fs.writeFileSync(tmpPath, next);
  renameOver(tmpPath, filePath, next);
  return true;
}

// En Windows el rename falla con EPERM / EBUSY / EACCES mientras otro proceso tiene abierto el destino
// (un editor que mira la carpeta, el antivirus). Suele durar milisegundos: se reintenta, y si sigue
// tomado se escribe sobre el archivo, que ya está en el snapshot.
function renameOver(tmpPath, filePath, content) {
  for (let attempt = 0; ; attempt++) {
    try {
      fs.renameSync(tmpPath, filePath);
      return;
    } catch (error) {
      if (!['EPERM', 'EBUSY', 'EACCES'].includes(error.code)) {
        fs.rmSync(tmpPath, { force: true });
        throw error;
      }
      if (attempt === 5) break;
      Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, 50 * (attempt + 1));
    }
  }
  fs.rmSync(tmpPath, { force: true });
  fs.writeFileSync(filePath, content);
}

// Borra un archivo dejándolo antes en el snapshot
function removeFile(filePath) {
  if (!fs.existsSync(filePath)) return false;
  if (opts.dryRun) return true;
  backup(filePath);
  fs.rmSync(filePath, { force: true });
  return true;
}

// Tras quitar un archivo propio: borra su carpeta si quedó vacía (`agents`, `hooks`...). No la raíz de un agente.
function removeEmptyParent(homeDir, filePath) {
  const dir = path.dirname(filePath);
  if (opts.dryRun || isAgentRoot(homeDir, dir) || path.resolve(dir) === path.resolve(homeDir)) return;
  try {
    // Un enlace (dotfiles: `~/.claude/agents` apuntando a otro lado) es de la persona: en Windows rmdir lo borraría
    if (fs.lstatSync(dir).isSymbolicLink()) return;
    fs.rmdirSync(dir);
  } catch {
    // Con algo adentro (o ya borrada) queda como está
  }
}

// --- Archivos propios (manifest) ---

// Archivos y carpetas que escribió esta corrida. Lo que estaba en el estado anterior y ya no se escribe
// (un subagente que cambió de nombre, un stack desinstalado) se borra al terminar.
const written = new Set();
const track = (target) => { written.add(path.resolve(target)); };
// Mismo orden que `sort()` sin argumentos, igual en cualquier máquina (`localeCompare` depende del idioma)
const byCodeUnit = (a, b) => (a < b ? -1 : Number(a > b));
const trackedFiles = () => [...written].sort(byCodeUnit);

// Ledger: SHA-256 de cada archivo propio tal como lo dejó el instalador. Si el archivo en disco ya no
// coincide con su hash, lo editaste vos: no se pisa ni se borra, se avisa.
const sha256 = (content) => crypto.createHash('sha256').update(content).digest('hex');
let ledger = {};
const hashes = {};
const preserved = [];
const useLedger = (prev) => { ledger = prev?.hashes ?? {}; };
const trackedHashes = () => Object.fromEntries(Object.entries(hashes).sort(([a], [b]) => a.localeCompare(b)));
const preservedFiles = () => [...preserved];
const isUserEdited = (filePath) => {
  const known = ledger[path.resolve(filePath)];
  return Boolean(known) && fs.existsSync(filePath) && sha256(fs.readFileSync(filePath)) !== known;
};

// Carpetas propias (la de cada skill): el ledger guarda un hash de todo su contenido. Se reemplazan enteras, así
// que una con cambios de la persona se copia antes a `~/.mrydex-ai/editadas/`.
// Archivos y enlaces de una carpeta, con `/` en cualquier sistema. Un enlace no se sigue (puede estar roto). A
// mano: la opción `recursive` de readdir no existe antes de Node 18.17.
const folderFiles = (dir, base = '') => fs.readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
  if (entry.isDirectory()) return folderFiles(path.join(dir, entry.name), `${base}${entry.name}/`);
  return entry.isFile() || entry.isSymbolicLink() ? [`${base}${entry.name}`] : [];
});

function folderHash(dir) {
  const hash = crypto.createHash('sha256');
  for (const name of folderFiles(dir).sort(byCodeUnit)) {
    const file = path.join(dir, name);
    // De un enlace cuenta a dónde apunta, no el contenido
    hash.update(`${name}\0`).update(fs.lstatSync(file).isSymbolicLink() ? `-> ${fs.readlinkSync(file)}` : fs.readFileSync(file));
  }
  return hash.digest('hex');
}
const recordFolder = (dir) => { hashes[path.resolve(dir)] = folderHash(dir); };
// La carpeta quedó como estaba (no se pudo copiar): su hash anterior sigue, así la próxima corrida ve los cambios
const carryFolder = (dir) => {
  const key = path.resolve(dir);
  if (ledger[key]) hashes[key] = ledger[key];
};

// Si la carpeta cambió desde que la dejó el instalador, la copia y devuelve dónde; si no, null. Lanza si no puede
// copiar: quien llama deja la carpeta como está.
function keepEditedFolder(dir) {
  const known = ledger[path.resolve(dir)];
  if (!known || !fs.existsSync(dir) || folderHash(dir) === known) return null;
  const prefix = path.join(stateDir(), 'editadas', `${path.basename(dir)}-`);
  if (opts.dryRun) return `${prefix}…`;
  // mkdtemp: la misma skill editada en dos agentes no cae en la misma copia
  fs.mkdirSync(path.dirname(prefix), { recursive: true, mode: 0o700 });
  const copy = fs.mkdtempSync(prefix);
  try {
    fs.cpSync(dir, copy, { recursive: true });
  } catch (err) {
    fs.rmSync(copy, { recursive: true, force: true }); // una copia a medias no sirve y se acumularía
    throw err;
  }
  return copy;
}

// Escribe un archivo propio. Devuelve false si se conservó la versión editada por el usuario.
function writeOwned(filePath, content) {
  const key = path.resolve(filePath);
  track(key);
  if (isUserEdited(key) && sha256(fs.readFileSync(key)) !== sha256(content)) {
    hashes[key] = ledger[key];
    preserved.push(key);
    return false;
  }
  writeFileSafe(key, content);
  hashes[key] = sha256(content);
  return true;
}

module.exports = {
  stateDir, removeUpdateStamps, readState, writeState, removeState, emptyState,
  watch, finishSnapshot, listSnapshots, restoreSnapshot,
  writeFileSafe, removeFile, removeEmptyParent, track, trackedFiles,
  useLedger, writeOwned, isUserEdited, trackedHashes, preservedFiles, recordFolder, carryFolder, keepEditedFolder,
};
