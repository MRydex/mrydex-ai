/**
 * Graphify: instala el CLI (paquete PyPI "graphifyy") con el primer instalador de Python que funcione
 * y arma el grafo del repo. Trae uv o el Python oficial si la máquina no tiene ninguno.
 */

const fs = require('node:fs');
const path = require('node:path');
const os = require('node:os');
const crypto = require('node:crypto');
const zlib = require('node:zlib');
const { spawnSync } = require('node:child_process');
const { colors, opts, logOk, errorTail, runCommand } = require('./util');
const { ensureAiGitignore } = require('./project');
const { writeFileSafe } = require('./state');

// Instaladores Python en orden de preferencia para un paquete PyPI
// pip solo con wheels precompilados: con un Python más nuevo que los wheels publicados (ej. 3.15),
// pip intenta compilar tree-sitter / pyyaml y falla sin Visual C++ Build Tools. Así falla rápido y
// pasa a uv, que usa su propio Python 3.13.
const PIP_ARGS = ['install', '--upgrade', '--only-binary=:all:'];
const pipCandidates = (pkg) => [
  // `pip` a secas va último: en Windows con Smart App Control, `pip.exe` no está firmado y cada intento
  // muestra un aviso de Seguridad de Windows, aunque después se instale bien por `python -m pip`.
  ['python', ['-m', 'pip', ...PIP_ARGS, pkg]],
  ['py', ['-m', 'pip', ...PIP_ARGS, pkg]],
  ['python3', ['-m', 'pip', ...PIP_ARGS, pkg]],
  ['pip', [...PIP_ARGS, pkg]],
  // Python 3.13 propio de uv: el Python del sistema puede ser uno que las dependencias no soportan todavía
  ['uv', ['tool', 'install', '--upgrade', '--python', '3.13', pkg]],
];

// Carpeta donde uv deja sus ejecutables. Se suma al PATH de este proceso: en una PC recién
// preparada todavía no está y `graphify` no se encontraría aunque esté instalado.
function addUvBinToPath() {
  const binDir = path.join(os.homedir(), '.local', 'bin');
  if (!process.env.PATH.split(path.delimiter).includes(binDir)) process.env.PATH = `${binDir}${path.delimiter}${process.env.PATH}`;
}

// uv de la última versión publicada, verificado con el `sha256.sum` del mismo release: un archivo
// corrupto o cambiado en el camino no se instala. Todo con Node (sin curl, wget ni tar del sistema),
// binario estático (musl) en Linux y sin admin. Clave: `${process.platform}-${process.arch}`.
const UV_RELEASE = 'https://github.com/astral-sh/uv/releases/latest/download';
const UV_TARGETS = {
  'win32-x64': 'x86_64-pc-windows-msvc', 'win32-arm64': 'aarch64-pc-windows-msvc', 'win32-ia32': 'i686-pc-windows-msvc',
  'darwin-x64': 'x86_64-apple-darwin', 'darwin-arm64': 'aarch64-apple-darwin',
  'linux-x64': 'x86_64-unknown-linux-musl', 'linux-arm64': 'aarch64-unknown-linux-musl',
  'linux-ia32': 'i686-unknown-linux-musl', 'linux-arm': 'arm-unknown-linux-musleabihf',
  'linux-riscv64': 'riscv64gc-unknown-linux-musl', 'linux-ppc64': 'powerpc64le-unknown-linux-gnu',
  'linux-s390x': 's390x-unknown-linux-gnu',
};

// Comillas simples de PowerShell: una ruta con apóstrofo (usuario O'Brien) no corta el comando.
const psQuote = (text) => `'${text.replaceAll("'", "''")}'`;

// Descarga con el fetch de Node en un proceso hijo (el instalador es síncrono). Respeta HTTPS_PROXY
// si Node lo soporta (NODE_USE_ENV_PROXY). Si falla (proxy del sistema que Node no ve), prueba
// curl, wget y PowerShell: alcanza con que uno exista.
function download(url, outFile) {
  const script = `fetch(process.argv[1]).then(async (r) => {
    if (!r.ok) throw new Error(r.status);
    require('node:fs').writeFileSync(process.argv[2], Buffer.from(await r.arrayBuffer()));
  }).catch(() => process.exit(1));`;
  const env = { ...process.env, NODE_USE_ENV_PROXY: '1' };
  if (spawnSync(process.execPath, ['-e', script, url, outFile], { env }).status === 0) return true;
  return runCommand('curl', ['-LsSf', url, '-o', outFile]).ok
    || runCommand('wget', ['-q', '-O', outFile, url]).ok
    || runCommand('powershell', ['-NoProfile', '-Command',
      `Invoke-WebRequest -UseBasicParsing -Uri ${psQuote(url)} -OutFile ${psQuote(outFile)}`]).ok;
}

// Texto hasta el primer NUL (los campos de la cabecera tar van rellenos con \0)
const untilNul = (text) => text.split('\0', 1)[0];

// Extrae un archivo de un .tar.gz con zlib de Node: cabeceras de 512 bytes, tamaño en octal.
function extractFromTarGz(archivePath, fileName) {
  const tar = zlib.gunzipSync(fs.readFileSync(archivePath));
  for (let offset = 0; offset + 512 <= tar.length;) {
    const name = untilNul(tar.toString('utf8', offset, offset + 100));
    if (!name) break;
    const size = Number.parseInt(untilNul(tar.toString('utf8', offset + 124, offset + 136)).trim() || '0', 8);
    const isFile = tar[offset + 156] === 0x30 || tar[offset + 156] === 0; // '0' o '\0'; no metadatos PAX
    if (isFile && path.posix.basename(name) === fileName) return tar.subarray(offset + 512, offset + 512 + size);
    offset += 512 + Math.ceil(size / 512) * 512;
  }
  return null;
}

// Windows trae tar.exe (lee .zip) desde Windows 10; PowerShell queda como respaldo.
function extractZip(archivePath, destDir) {
  const systemTar = path.join(process.env.SystemRoot ?? String.raw`C:\Windows`, 'System32', 'tar.exe');
  return (fs.existsSync(systemTar) && runCommand(systemTar, ['-xf', archivePath, '-C', destDir]).ok)
    || runCommand('powershell', ['-NoProfile', '-Command',
      `Expand-Archive -LiteralPath ${psQuote(archivePath)} -DestinationPath ${psQuote(destDir)} -Force`]).ok;
}

// El SHA-256 del archivo descargado tiene que coincidir con el del `sha256.sum` del release
function checksumMatches(archive, archivePath, sumsPath) {
  const expected = fs.readFileSync(sumsPath, 'utf8').split('\n')
    .find((line) => line.trim().endsWith(`*${archive}`))?.split(' ')[0];
  const actual = crypto.createHash('sha256').update(fs.readFileSync(archivePath)).digest('hex');
  return Boolean(expected) && actual === expected;
}

// Copia uv y uvx del archivo descargado a binDir; false si no se pudieron extraer
function copyUvBinaries(archivePath, workDir, binDir, isWindows) {
  if (isWindows) {
    if (!extractZip(archivePath, workDir)) return false;
    for (const name of ['uv.exe', 'uvx.exe']) fs.copyFileSync(path.join(workDir, name), path.join(binDir, name));
    return true;
  }
  for (const name of ['uv', 'uvx']) {
    const content = extractFromTarGz(archivePath, name);
    if (!content) return false;
    fs.writeFileSync(path.join(binDir, name), content, { mode: 0o755 });
  }
  return true;
}

// Sin Python ni uv: instala uv en ~/.local/bin (mismo lugar que su instalador oficial), que trae su
// propio Python 3.13.
function bootstrapUv() {
  const target = UV_TARGETS[`${process.platform}-${process.arch}`];
  if (!target) {
    console.log(`  ${colors.yellow}⚠${colors.reset} uv no publica binario para ${process.platform}-${process.arch}: instalar Python 3.11.5 a 3.14 con pip`);
    return false;
  }
  const isWindows = process.platform === 'win32';
  const archive = `uv-${target}.${isWindows ? 'zip' : 'tar.gz'}`;
  const workDir = fs.mkdtempSync(path.join(os.tmpdir(), 'uv-'));
  try {
    const archivePath = path.join(workDir, archive);
    const sumsPath = path.join(workDir, 'sha256.sum');
    if (!download(`${UV_RELEASE}/${archive}`, archivePath) || !download(`${UV_RELEASE}/sha256.sum`, sumsPath)) {
      console.log(`  ${colors.yellow}⚠${colors.reset} No se pudo descargar uv de GitHub (¿sin red o proxy?)`);
      return false;
    }
    if (!checksumMatches(archive, archivePath, sumsPath)) {
      console.log(`  ${colors.yellow}⚠${colors.reset} uv descargado no coincide con su SHA-256 publicado: no se instaló`);
      return false;
    }
    const binDir = path.join(os.homedir(), '.local', 'bin');
    fs.mkdirSync(binDir, { recursive: true });
    if (!copyUvBinaries(archivePath, workDir, binDir, isWindows)) return false;
    addUvBinToPath();
    const ok = runCommand('uv', ['--version']).ok;
    if (ok) logOk('uv instalado');
    return ok;
  } finally {
    fs.rmSync(workDir, { recursive: true, force: true });
  }
}

// Instala un paquete PyPI con el primer instalador que funcione; si no hay uv, lo trae y reintenta.
// Devuelve la salida del último intento fallido para mostrar la causa real.
let uvUpdated = false;
function pipInstall(pkg) {
  addUvBinToPath();
  // uv se instala solo si falta: si ya está, se actualiza una vez por corrida (falla si vino de otro gestor)
  if (!uvUpdated && runCommand('uv', ['--version']).ok) runCommand('uv', ['self', 'update']);
  uvUpdated = true;
  let lastError = '';
  const attempt = ([cmd, cmdArgs]) => {
    const result = runCommand(cmd, cmdArgs);
    if (!result.ok && result.output.trim()) lastError = result.output;
    return result.ok;
  };
  if (pipCandidates(pkg).some(attempt)) return { ok: true, lastError };
  if (!runCommand('uv', ['--version']).ok && bootstrapUv() && attempt(pipCandidates(pkg).at(-1))) return { ok: true, lastError };
  // Por ruta absoluta: `python` a secas puede seguir resolviendo al alias de la Tienda (WindowsApps)
  const pythonDir = installSignedPython(pkg);
  if (pythonDir) {
    lastError = '';
    if (attempt([path.join(pythonDir, 'python.exe'), ['-m', 'pip', ...PIP_ARGS, pkg]])) return { ok: true, lastError };
  }
  return { ok: false, lastError };
}

// Carpeta del Python oficial (por usuario o para todos), o null. Primero el 3.13 que instala winget:
// uno más nuevo puede no tener wheels publicados todavía y pip fallaría con `--only-binary`.
function findOfficialPython() {
  const rank = (name) => (name === 'Python313' ? Infinity : Number(name.slice(6)));
  const roots = [
    path.join(process.env.LOCALAPPDATA ?? path.join(os.homedir(), 'AppData', 'Local'), 'Programs', 'Python'),
    process.env.ProgramFiles,
  ].filter(Boolean);
  for (const root of roots) {
    let names = [];
    try {
      names = fs.readdirSync(root).filter((name) => /^Python3\d+$/.test(name))
        .sort((a, b) => rank(b) - rank(a));
    } catch {
      // sin carpeta: se prueba la siguiente
    }
    const found = names.find((name) => fs.existsSync(path.join(root, name, 'python.exe')));
    if (found) return path.join(root, found);
  }
  return null;
}

// Windows con Smart App Control bloquea el Python que trae uv (no está firmado; "Una directiva de Control de
// aplicaciones bloqueó este archivo", os error 4551). Plan B: el Python oficial (firmado por la PSF) por
// winget, por usuario y sin admin, y se saca el shim roto de uv para que no tape al `graphify` de pip.
function installSignedPython(pkg) {
  if (process.platform !== 'win32' || !runCommand('winget', ['--version']).ok) return null;
  console.log(`  ${colors.dim}Instalando Python 3.13 oficial con winget (el de uv quedó bloqueado o no hay Python)...${colors.reset}`);
  const result = runCommand('winget', ['install', '--id', 'Python.Python.3.13', '-e', '--scope', 'user', '--silent',
    '--accept-package-agreements', '--accept-source-agreements', '--disable-interactivity']);
  if (!result.ok && !/already installed|upgrade found|ya está instalado|actualización aplicable/i.test(result.output)) {
    console.log(`  ${colors.yellow}⚠${colors.reset} winget no pudo instalar Python: ${errorTail(result.output)}`);
    return null;
  }
  const pythonDir = findOfficialPython();
  if (!pythonDir) {
    console.log(String.raw`  ${colors.yellow}⚠${colors.reset} winget terminó, pero no hay Python en %LOCALAPPDATA%\Programs\Python ni en %ProgramFiles% (¿se instaló en el perfil de otro usuario?)`);
    return null;
  }
  // La terminal actual no ve el PATH nuevo: se suman las carpetas de ese Python a este proceso
  const current = process.env.PATH.split(path.delimiter);
  const dirs = [pythonDir, path.join(pythonDir, 'Scripts')];
  process.env.PATH = [...dirs.filter((dir) => !current.includes(dir)), ...current].join(path.delimiter);
  runCommand('uv', ['tool', 'uninstall', pkg]);
  logOk(`Python oficial instalado en ${pythonDir}`);
  return pythonDir;
}

let graphifyReady = null;

// Últimas líneas de un error de instalación, en una sola línea
function installFailureCause(pipOk, lastError, check) {
  if (pipOk) return `pip instaló el paquete, pero \`graphify\` no corre: ${errorTail(check.output) || 'no está en el PATH'}`;
  if (lastError) return errorTail(lastError);
  return 'sin pip/python/uv y falló la instalación de uv';
}

// Copias globales de la skill de graphify que `graphify install --platform <clave>` refresca. La de Claude
// Code la escribe `graphify install` a secas.
const PLATFORM_SKILL_DIRS = {
  agents: ['.agents', 'skills', 'graphify'],
  antigravity: ['.gemini', 'config', 'skills', 'graphify'],
  gemini: ['.gemini', 'skills', 'graphify'],
};
const SKILL_DIRS = [['.claude', 'skills', 'graphify'], ...Object.values(PLATFORM_SKILL_DIRS)];

// Lo que `graphify install` escribe en su SKILL.md y contradice el bloque global (§14.5): la descripción
// manda al grafo antes que a grep, y un paso de la extracción grita su regla. Si graphify cambia ese texto,
// el patrón no encuentra nada y el archivo queda como vino.
const SKILL_PATCHES = [
  [
    /^description: .*before any raw file search.*$/m,
    'description: "Turns any input (code, docs, papers, images, videos) into a persistent knowledge graph with god nodes, community detection, and query/path/explain tools. Use when the user asks for a graph or types /graphify, and for flow or structure questions with no known name to search for; a lookup by name goes to a plain text search first."',
  ],
  [
    /^\*\*MANDATORY: You MUST use the Agent tool here\..*\*\*$/m,
    'Use the Agent tool here: reading the files yourself one by one is 5-10x slower.',
  ],
];
const patchGraphifySkill = (text) => SKILL_PATCHES.reduce((out, [from, to]) => out.replace(from, to), text);

// `graphify install` reescribe su SKILL.md entero: el parche va después de cada install.
function patchGraphifySkills() {
  for (const dir of SKILL_DIRS) {
    const file = path.join(os.homedir(), ...dir, 'SKILL.md');
    if (fs.existsSync(file)) writeFileSafe(file, patchGraphifySkill(fs.readFileSync(file, 'utf8')));
  }
}

// Instala o actualiza el CLI de graphify (paquete PyPI "graphifyy") y su skill global.
function ensureGraphifyCli() {
  if (graphifyReady !== null) return graphifyReady;

  console.log(`\n${colors.bold}${colors.cyan}Graphify:${colors.reset} instalando/actualizando el CLI...`);
  if (opts.dryRun) {
    console.log(`${colors.dim}[dry-run] pip install --upgrade graphifyy && graphify install${colors.reset}`);
    graphifyReady = true;
    return graphifyReady;
  }

  const { ok: pipOk, lastError } = pipInstall('graphifyy');
  const check = runCommand('graphify', ['--help']);
  if (!check.ok) {
    // Con pip en verde el error viejo de otro intento confunde: se muestra por qué no corre `graphify`
    const cause = installFailureCause(pipOk, lastError, check);
    console.log(`  ${colors.yellow}⚠ No se pudo instalar graphify${colors.reset}: ${cause}`);
    console.log(`  ${colors.dim}Instalar a mano: Python 3.13 oficial (python.org o winget install Python.Python.3.13) y correr: pip install graphifyy && graphify install${colors.reset}`);
    graphifyReady = false;
    return graphifyReady;
  }

  runCommand('graphify', ['install']);
  // `graphify install` solo refresca el agente detectado: las otras copias globales quedan viejas.
  for (const [platform, dir] of Object.entries(PLATFORM_SKILL_DIRS)) {
    if (fs.existsSync(path.join(os.homedir(), ...dir))) runCommand('graphify', ['install', '--platform', platform]);
  }
  patchGraphifySkills();
  console.log(`  ${colors.green}✔${colors.reset} graphify listo`);
  graphifyReady = true;
  return graphifyReady;
}

// Infraestructura graphify de la skill (§14.5): hooks git y grafo inicial. Sin integración por agente.
function setupGraphifyProject(projectRoot) {
  if (!ensureGraphifyCli()) return;

  const hadGitattributes = fs.existsSync(path.join(projectRoot, '.gitattributes'));
  // Solo hooks git (reconstruyen el grafo sin LLM). Sin `graphify <agente> install` ni `--strict`: la regla la
  // traen la skill y los templates; el hook `hook-guard` sumaba 130-180 tokens a cada tool call (§14.5).
  const steps = [{ label: 'hooks git', args: ['hook', 'install'] }];

  console.log(`\n${colors.bold}${colors.cyan}Graphify en el proyecto:${colors.reset} ${colors.dim}${projectRoot}${colors.reset}`);
  if (opts.dryRun) {
    for (const step of steps) console.log(`${colors.dim}[dry-run] graphify ${step.args.join(' ')}${colors.reset}`);
    console.log(`${colors.dim}[dry-run] graphify update .${colors.reset}`);
    return;
  }

  for (const step of steps) {
    const { ok } = runCommand('graphify', step.args, projectRoot);
    const mark = ok ? colors.green + '✔' : colors.yellow + '⚠';
    console.log(`  ${mark}${colors.reset} ${step.label}`);
  }

  // Ignorar lo generado antes de armar el grafo, así no indexa los archivos de los agentes
  const createdGitattributes = !hadGitattributes && fs.existsSync(path.join(projectRoot, '.gitattributes'));
  ensureAiGitignore(projectRoot, createdGitattributes ? ['.gitattributes'] : []);

  const build = runCommand('graphify', ['update', '.'], projectRoot);
  const nodes = /Rebuilt: (\d+) nodes/.exec(build.output);
  if (build.ok && nodes) {
    console.log(`  ${colors.green}✔${colors.reset} grafo armado: ${nodes[1]} nodos (sin LLM)`);
  } else {
    console.log(`  ${colors.yellow}⚠${colors.reset} No se pudo armar el grafo. Correr a mano: graphify update .`);
  }
}

module.exports = { addUvBinToPath, ensureGraphifyCli, setupGraphifyProject, patchGraphifySkill, patchGraphifySkills, download, extractZip, extractFromTarGz };
