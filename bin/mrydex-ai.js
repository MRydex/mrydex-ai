#!/usr/bin/env node

/**
 * npm launcher: `npx github:MRydex/mrydex-ai` and the global command that `npm install -g` leaves.
 * The installer is a Go binary (cmd/mrydex-ai). This file gets the one for this version and this platform
 * and passes it the arguments. It looks for it in this order:
 *   1. the one already on the machine (the installed one or one from an earlier run), if it is this version;
 *   2. the one from the GitHub release, verified against the SHA-256 in the same release's checksums.txt;
 *   3. built here with Go, if it is on the PATH (the package carries the code);
 *   4. the one from the latest published release, if this version's has not come out yet (minutes after a merge).
 * No dependencies and importing nothing from the package: runs with whatever Node there is (18 or later).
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
// This version's release is not there (404): `main` already carries it and it has not been published yet
let unpublished = false;

// The binary runs and is of that version
function works(file, wanted = version) {
  if (!fs.existsSync(file)) return false;
  const result = spawnSync(file, ['--version'], { encoding: 'utf8', timeout: 60_000, windowsHide: true });
  return result.status === 0 && result.stdout.trim() === `v${wanted}`;
}

async function fetchBytes(url) {
  // A release copied to a folder (`file://`): no network
  if (url.startsWith('file:')) {
    try {
      return fs.readFileSync(fileURLToPath(url));
    } catch (error) {
      throw Object.assign(new Error(`${url}: ${error.code || error.message}`), { status: error.code === 'ENOENT' ? 404 : 0 });
    }
  }
  const response = await fetch(url, { redirect: 'follow', signal: AbortSignal.timeout(DOWNLOAD_TIMEOUT) });
  if (!response.ok) throw Object.assign(new Error(`${url} answered ${response.status}`), { status: response.status });
  return Buffer.from(await response.arrayBuffer());
}

// Leaves the content in `target` without going through a half-written file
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

// Downloads that version's binary to its place in the cache
async function download(wanted = version) {
  const asset = assetOf(wanted);
  try {
    const [binary, sums] = await Promise.all([fetchBytes(`${releases}/v${wanted}/${asset}`), fetchBytes(`${releases}/v${wanted}/checksums.txt`)]);
    const line = sums.toString('utf8').split(/\r?\n/).map((each) => each.trim().split(/\s+/)).find((fields) => fields.length === 2 && fields[1].replace(/^\*/, '') === asset);
    if (!line) throw new Error(`checksums.txt does not have ${asset}`);
    if (crypto.createHash('sha256').update(binary).digest('hex') !== line[0].toLowerCase()) throw new Error('the downloaded binary does not match its published SHA-256');
    place(cacheOf(wanted), (tmp) => fs.writeFileSync(tmp, binary));
    if (works(cacheOf(wanted), wanted)) return true;
    // Seen with a corporate antivirus: it blocks and deletes a freshly downloaded executable it does not know yet
    notes.push('the release binary downloaded fine but did not run (did the antivirus stop it?)');
  } catch (error) {
    if (wanted === version && error.status === 404) unpublished = true;
    notes.push(`no release binary for v${wanted}: ${error.message}`);
  }
  return false;
}

function build() {
  if (!fs.existsSync(path.join(root, 'go.mod'))) return false;
  if (spawnSync('go', ['version'], { encoding: 'utf8', windowsHide: true }).status !== 0) {
    notes.push('Go is not in the PATH: could not build here');
    return false;
  }
  console.error(`${name}: building the binary with Go (once per version)...`);
  try {
    place(cached, (tmp) => {
      const result = spawnSync('go', ['build', '-trimpath', '-o', tmp, './cmd/mrydex-ai'], { cwd: root, encoding: 'utf8', env: { ...process.env, CGO_ENABLED: '0' }, windowsHide: true });
      if (result.status !== 0) throw new Error((result.stderr || result.error?.message || 'go build failed').trim().split(/\r?\n/).slice(-3).join(' | '));
    });
  } catch (error) {
    notes.push(`go build: ${error.message}`);
    return false;
  }
  if (works(cached)) return true;
  notes.push('the built binary did not run');
  return false;
}

const older = (a, b) => {
  const [x, y] = [a, b].map((each) => each.split('.').map(Number));
  for (let i = 0; i < 3; i++) if (x[i] !== y[i]) return x[i] < y[i];
  return false;
};

// The version of the latest published release, if it is older than this one
async function latestRelease() {
  try {
    const latest = JSON.parse((await fetchBytes(latestUrl)).toString('utf8')).version;
    // The value comes from the network and ends up in a URL, a path and the terminal: only a version number
    return typeof latest === 'string' && /^\d+\.\d+\.\d+$/.test(latest) && older(latest, version) ? latest : null;
  } catch (error) {
    notes.push(`no latest release to use instead: ${error.message}`);
    return null;
  }
}

async function resolve() {
  if (!goos || !goarch) {
    console.error(`${name}: there is no binary for ${process.platform}-${process.arch}.`);
    return null;
  }
  const installed = path.join(stateDir, 'bin', `${name}${exe}`);
  for (const file of [installed, cached]) if (works(file)) return file;
  if (await download() || build()) return cached;
  // `main` already carries this version and its release has not been published yet: meanwhile the latest one available serves
  const latest = unpublished ? await latestRelease() : null;
  if (latest && (works(cacheOf(latest), latest) || await download(latest))) {
    console.error(`${name}: the v${version} release is not published yet; using v${latest}, the latest. Repeating the command in a few minutes brings v${version}.`);
    return cacheOf(latest);
  }
  console.error(`${name}: could not get the v${version} binary for ${goos}-${goarch}.`);
  for (const note of notes) console.error(`  - ${note}`);
  if (unpublished) console.error(`If v${version} is brand new, its release takes a few minutes to publish: repeat the command.`);
  console.error(`Other options: install Go (https://go.dev/dl) and repeat the command, or \`go install github.com/MRydex/${name}/cmd/${name}@main\`.`);
  return null;
}

async function main() {
  const binary = await resolve();
  if (!binary) return 1;
  // The mark tells the binary that `update` and the global command go through npm
  const result = spawnSync(binary, process.argv.slice(2), { stdio: 'inherit', env: { ...process.env, MRYDEX_AI_LAUNCHER: 'npm' }, windowsHide: false });
  if (result.error) {
    console.error(`${name}: could not run ${binary}: ${result.error.message}`);
    return 1;
  }
  return result.status ?? 1;
}

main().then((code) => { process.exitCode = code; }, (error) => { // NOSONAR: CommonJS does not support top-level await
  console.error(`${name}: ${error.message}`);
  process.exitCode = 1;
});
