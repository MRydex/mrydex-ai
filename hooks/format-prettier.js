#!/usr/bin/env node

/**
 * Hook PostToolUse de Claude Code (Edit | Write | MultiEdit) de mrydex-ai.
 * Formatea con Prettier solo el archivo editado y solo si el proyecto ya lo usa: config de Prettier
 * entre el archivo y la raíz del repo, y `prettier` instalado en un node_modules de ese camino
 * (sirve también para librerías en `projects/<lib>/`). Nunca descarga nada (sin npx).
 * No ensucia el diff: si el archivo está versionado y en HEAD no pasaba `prettier --check`, no lo
 * toca (formatearlo cambiaría líneas que nadie editó). Si algo falla, no hace nada.
 */

const fs = require('node:fs');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

// Windows busca un ejecutable primero en la carpeta actual, que puede ser un repo ajeno: así solo se usa el PATH
process.env.NoDefaultCurrentDirectoryInExePath = '1';

const EXTENSIONS = /\.(ts|mts|cts|js|mjs|cjs|html|scss|css|json)$/i;
const CONFIGS = ['.prettierrc', '.prettierrc.json', '.prettierrc.yaml', '.prettierrc.yml', '.prettierrc.json5',
  '.prettierrc.js', '.prettierrc.cjs', '.prettierrc.mjs', '.prettierrc.toml',
  'prettier.config.js', 'prettier.config.cjs', 'prettier.config.mjs', 'prettier.config.ts'];
const OPTIONS = { stdio: 'ignore', windowsHide: true, timeout: 12000 };

function readStdin() {
  return new Promise((resolve) => {
    let data = '';
    process.stdin.setEncoding('utf8');
    process.stdin.on('data', (chunk) => { data += chunk; });
    process.stdin.on('end', () => resolve(data));
    process.stdin.on('error', () => resolve(''));
  });
}

function hasPrettierConfig(dir) {
  if (CONFIGS.some((name) => fs.existsSync(path.join(dir, name)))) return true;
  try {
    return 'prettier' in JSON.parse(fs.readFileSync(path.join(dir, 'package.json'), 'utf8'));
  } catch {
    return false;
  }
}

// Prettier 3 (bin/prettier.cjs) o 2 (bin-prettier.js)
function prettierBin(dir) {
  return ['bin/prettier.cjs', 'bin-prettier.js']
    .map((rel) => path.join(dir, 'node_modules', 'prettier', rel))
    .find((candidate) => fs.existsSync(candidate));
}

// Sube desde la carpeta del archivo hasta la raíz del repo (.git) o del disco
function findPrettier(file) {
  let dir = path.dirname(file);
  let config = false;
  for (;;) {
    config ||= hasPrettierConfig(dir);
    const bin = prettierBin(dir);
    if (bin) return config ? { bin, root: dir } : null;
    if (fs.existsSync(path.join(dir, '.git'))) return null;
    const parent = path.dirname(dir);
    if (parent === dir) return null;
    dir = parent;
  }
}

// Solo se ejecuta el prettier que dejó `npm install`: dentro de un repo git y sin versionar (`ls-files
// --error-unmatch` sale con 1). Uno versionado vino con el clon y es código de un tercero; sin repo git, o si git
// falla, no se puede saber y tampoco se ejecuta.
function isInstalledByUser(file) {
  return spawnSync('git', ['ls-files', '--error-unmatch', path.basename(file)], { // NOSONAR: usa el ejecutable del PATH del usuario a propósito
    cwd: path.dirname(file), stdio: 'ignore', windowsHide: true, timeout: 5000,
  }).status === 1;
}

// false solo si el archivo está en HEAD y esa versión no estaba formateada
function wasFormatted(bin, root, file) {
  const git = spawnSync('git', ['show', `HEAD:./${path.basename(file)}`], { // NOSONAR: usa el ejecutable del PATH del usuario a propósito
    cwd: path.dirname(file), encoding: 'utf8', windowsHide: true, timeout: 5000, maxBuffer: 20 * 1024 * 1024,
  });
  if (git.status !== 0) return true;
  const check = spawnSync(process.execPath, [bin, '--check', '--stdin-filepath', file], {
    ...OPTIONS, cwd: root, input: git.stdout, stdio: ['pipe', 'ignore', 'ignore'],
  });
  return check.status === 0;
}

async function main() {
  const event = JSON.parse(await readStdin());
  const file = String(event.tool_input?.file_path ?? '');
  if (!EXTENSIONS.test(file)) return;
  const absolute = path.resolve(event.cwd ?? process.cwd(), file);
  const found = findPrettier(absolute);
  if (!found || !isInstalledByUser(found.bin) || !wasFormatted(found.bin, found.root, absolute)) return;
  spawnSync(process.execPath, [found.bin, '--write', absolute], { ...OPTIONS, cwd: found.root });
}

main().catch(() => {}); // NOSONAR: CommonJS no admite await de nivel superior
