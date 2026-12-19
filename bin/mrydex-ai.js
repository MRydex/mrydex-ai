#!/usr/bin/env node

/**
 * Lanzador de npm: `npx github:MRydex/mrydex-ai` y el comando global que deja `npm install -g`.
 * El instalador es un binario de Go (cmd/mrydex-ai). Este archivo consigue el de esta versión y esta plataforma
 * y le pasa los argumentos. Lo busca en este orden:
 *   1. el que ya está en la máquina (el instalado o el de una corrida anterior), si es de esta versión;
 *   2. el del release de GitHub, verificado contra el SHA-256 de checksums.txt del mismo release;
 *   3. compilado acá con Go, si está en el PATH (el paquete trae el código);
 *   4. el del último release publicado, si el de esta versión todavía no salió (minutos después de un merge).
 * Sin dependencias y sin importar nada del paquete: corre con el Node que haya (18 o más).
 */

const crypto = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const { fileURLToPath } = require('node:url');

const root = path.join(__dirname, '..');
const { name, version } = JSON.parse(fs.readFileSync(path.join(root, 'package.json'), 'utf8'));
const PLATFORMS = { win32: 'windows', linux: 'linux', darwin: 'darwin' };
const ARCHS = { x64: 'amd64', arm64: 'arm64' };
const goos = PLATFORMS[process.platform];
const goarch = ARCHS[process.arch];
const exe = process.platform === 'win32' ? '.exe' : '';
const assetOf = (wanted) => `${name}_${wanted}_${goos}_${goarch}${exe}`;
const stateDir = process.env.MRYDEX_AI_HOME || path.join(os.homedir(), '.mrydex-ai');
const cacheOf = (wanted) => path.join(stateDir, 'cache', assetOf(wanted));
const cached = cacheOf(version);
const releases = (process.env.MRYDEX_AI_RELEASE_URL || `https://github.com/MRydex/${name}/releases/download`).replace(/\/+$/, '');
const latestUrl = process.env.MRYDEX_AI_VERSION_URL || `https://github.com/MRydex/${name}/releases/latest/download/package.json`;
const DOWNLOAD_TIMEOUT = 120_000;
const notes = [];
// El release de esta versión no está (404): `main` ya la trae y todavía no se publicó
let unpublished = false;

// El binario corre y es de esa versión
function works(file, wanted = version) {
  if (!fs.existsSync(file)) return false;
  const result = spawnSync(file, ['--version'], { encoding: 'utf8', timeout: 60_000, windowsHide: true });
  return result.status === 0 && result.stdout.trim() === `v${wanted}`;
}

async function fetchBytes(url) {
  // Un release copiado a una carpeta (`file://`): sin red
  if (url.startsWith('file:')) {
    try {
      return fs.readFileSync(fileURLToPath(url));
    } catch (error) {
      throw Object.assign(new Error(`${url}: ${error.code || error.message}`), { status: error.code === 'ENOENT' ? 404 : 0 });
    }
  }
  const response = await fetch(url, { redirect: 'follow', signal: AbortSignal.timeout(DOWNLOAD_TIMEOUT) });
  if (!response.ok) throw Object.assign(new Error(`${url} respondió ${response.status}`), { status: response.status });
  return Buffer.from(await response.arrayBuffer());
}

// Deja el contenido en `target` sin pasar por un archivo a medias
function place(target, write) {
  fs.mkdirSync(path.dirname(target), { recursive: true });
  const tmp = `${target}.${process.pid}.tmp`;
  try {
    write(tmp);
    fs.chmodSync(tmp, 0o755);
    fs.rmSync(target, { force: true });
    fs.renameSync(tmp, target);
  } finally {
    fs.rmSync(tmp, { force: true });
  }
}

// Baja el binario de esa versión a su lugar de la caché
async function download(wanted = version) {
  const asset = assetOf(wanted);
  try {
    const [binary, sums] = await Promise.all([fetchBytes(`${releases}/v${wanted}/${asset}`), fetchBytes(`${releases}/v${wanted}/checksums.txt`)]);
    const line = sums.toString('utf8').split(/\r?\n/).map((each) => each.trim().split(/\s+/)).find((fields) => fields.length === 2 && fields[1].replace(/^\*/, '') === asset);
    if (!line) throw new Error(`checksums.txt no trae ${asset}`);
    if (crypto.createHash('sha256').update(binary).digest('hex') !== line[0].toLowerCase()) throw new Error('el binario descargado no coincide con su SHA-256 publicado');
    place(cacheOf(wanted), (tmp) => fs.writeFileSync(tmp, binary));
    if (works(cacheOf(wanted), wanted)) return true;
    // Visto con un antivirus corporativo: frena y borra un ejecutable recién bajado que todavía no conoce
    notes.push('el binario del release se bajó bien pero no corrió (¿lo frenó el antivirus?)');
  } catch (error) {
    if (wanted === version && error.status === 404) unpublished = true;
    notes.push(`sin binario del release v${wanted}: ${error.message}`);
  }
  return false;
}

function build() {
  if (!fs.existsSync(path.join(root, 'go.mod'))) return false;
  if (spawnSync('go', ['version'], { encoding: 'utf8', windowsHide: true }).status !== 0) {
    notes.push('Go no está en el PATH: no se pudo compilar acá');
    return false;
  }
  console.error(`${name}: compilando el binario con Go (una sola vez por versión)...`);
  try {
    place(cached, (tmp) => {
      const result = spawnSync('go', ['build', '-trimpath', '-o', tmp, './cmd/mrydex-ai'], { cwd: root, encoding: 'utf8', env: { ...process.env, CGO_ENABLED: '0' }, windowsHide: true });
      if (result.status !== 0) throw new Error((result.stderr || result.error?.message || 'go build falló').trim().split(/\r?\n/).slice(-3).join(' | '));
    });
  } catch (error) {
    notes.push(`go build: ${error.message}`);
    return false;
  }
  if (works(cached)) return true;
  notes.push('el binario compilado no corrió');
  return false;
}

const older = (a, b) => {
  const [x, y] = [a, b].map((each) => each.split('.').map(Number));
  for (let i = 0; i < 3; i++) if (x[i] !== y[i]) return x[i] < y[i];
  return false;
};

// La versión del último release publicado, si es anterior a esta
async function latestRelease() {
  try {
    const latest = JSON.parse((await fetchBytes(latestUrl)).toString('utf8')).version;
    // El valor viene de la red y termina en una URL, una ruta y la terminal: solo un número de versión
    return typeof latest === 'string' && /^\d+\.\d+\.\d+$/.test(latest) && older(latest, version) ? latest : null;
  } catch (error) {
    notes.push(`sin último release que usar en su lugar: ${error.message}`);
    return null;
  }
}

async function resolve() {
  if (!goos || !goarch) {
    console.error(`${name}: no hay binario para ${process.platform}-${process.arch}.`);
    return null;
  }
  const installed = path.join(stateDir, 'bin', `${name}${exe}`);
  for (const file of [installed, cached]) if (works(file)) return file;
  if (await download() || build()) return cached;
  // `main` ya trae esta versión y su release todavía no se publicó: mientras tanto sirve el último que hay
  const latest = unpublished ? await latestRelease() : null;
  if (latest && (works(cacheOf(latest), latest) || await download(latest))) {
    console.error(`${name}: el release v${version} todavía no está publicado; se usa v${latest}, el último. Repetir el comando en unos minutos trae v${version}.`);
    return cacheOf(latest);
  }
  console.error(`${name}: no se pudo conseguir el binario v${version} para ${goos}-${goarch}.`);
  for (const note of notes) console.error(`  - ${note}`);
  if (unpublished) console.error(`Si v${version} es de recién, su release tarda unos minutos en publicarse: repetir el comando.`);
  console.error(`Otras opciones: instalar Go (https://go.dev/dl) y repetir el comando, o \`go install github.com/MRydex/${name}/cmd/${name}@main\`.`);
  return null;
}

async function main() {
  const binary = await resolve();
  if (!binary) return 1;
  // La marca le dice al binario que `update` y el comando global pasan por npm
  const result = spawnSync(binary, process.argv.slice(2), { stdio: 'inherit', env: { ...process.env, MRYDEX_AI_LAUNCHER: 'npm' }, windowsHide: false });
  if (result.error) {
    console.error(`${name}: no se pudo correr ${binary}: ${result.error.message}`);
    return 1;
  }
  return result.status ?? 1;
}

main().then((code) => { process.exitCode = code; }, (error) => { // NOSONAR: CommonJS no admite await de nivel superior
  console.error(`${name}: ${error.message}`);
  process.exitCode = 1;
});
