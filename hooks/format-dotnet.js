#!/usr/bin/env node

/**
 * Hook PostToolUse de Claude Code (Edit | Write | MultiEdit) de mrydex-ai.
 * Corre `dotnet format whitespace --folder` solo sobre el archivo .cs editado y solo si el repo ya
 * define su estilo con un `.editorconfig` (en la carpeta del archivo o arriba, hasta la raíz del repo).
 * `--folder` no carga la solución: es rápido y no necesita restore.
 * No ensucia el diff: si el archivo está versionado y en HEAD no estaba formateado, no lo toca
 * (formatearlo cambiaría líneas que nadie editó, §13.5). Si `dotnet` no está o falla, no hace nada.
 */

const fs = require('node:fs');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

// Windows busca un ejecutable primero en la carpeta actual, que puede ser un repo ajeno: así solo se usa el PATH
process.env.NoDefaultCurrentDirectoryInExePath = '1';

const OPTIONS = { stdio: 'ignore', windowsHide: true, timeout: 27000 };

function readStdin() {
  return new Promise((resolve) => {
    let data = '';
    process.stdin.setEncoding('utf8');
    process.stdin.on('data', (chunk) => { data += chunk; });
    process.stdin.on('end', () => resolve(data));
    process.stdin.on('error', () => resolve(''));
  });
}

// Carpeta con `.editorconfig` más cercana, sin pasar la raíz del repo (.git)
function editorconfigRoot(file) {
  let dir = path.dirname(file);
  for (;;) {
    if (fs.existsSync(path.join(dir, '.editorconfig'))) return dir;
    if (fs.existsSync(path.join(dir, '.git'))) return null;
    const parent = path.dirname(dir);
    if (parent === dir) return null;
    dir = parent;
  }
}

const format = (root, relative, extra = []) =>
  spawnSync('dotnet', ['format', 'whitespace', root, '--folder', '--include', relative, ...extra], { ...OPTIONS, cwd: root }); // NOSONAR: usa el ejecutable del PATH del usuario a propósito

// false solo si el archivo está en HEAD y esa versión no estaba formateada. La versión de HEAD se
// chequea en una copia temporal en una subcarpeta oculta, así le aplica el mismo `.editorconfig` y un
// `dotnet build` en paralelo no la compila (MSBuild ignora las carpetas que empiezan con punto; una copia
// suelta junto al archivo daba CS0101, clase duplicada).
function wasFormatted(root, file) {
  const git = spawnSync('git', ['show', `HEAD:./${path.basename(file)}`], { // NOSONAR: usa el ejecutable del PATH del usuario a propósito
    cwd: path.dirname(file), encoding: 'utf8', windowsHide: true, timeout: 5000, maxBuffer: 20 * 1024 * 1024,
  });
  if (git.status !== 0) return true;
  const tempDir = path.join(path.dirname(file), `.format-head-${process.pid}`);
  const temp = path.join(tempDir, path.basename(file));
  try {
    fs.mkdirSync(tempDir);
    // git guarda LF; con autocrlf la copia de trabajo es CRLF y `end_of_line` la validaría en falso
    const crlf = fs.readFileSync(file, 'utf8').includes('\r\n');
    fs.writeFileSync(temp, crlf ? git.stdout.replace(/\r?\n/g, '\r\n') : git.stdout);
    return format(root, path.relative(root, temp), ['--verify-no-changes']).status === 0;
  } finally {
    fs.rmSync(tempDir, { recursive: true, force: true });
  }
}

async function main() {
  const event = JSON.parse(await readStdin());
  const file = String(event.tool_input?.file_path ?? '');
  if (!/\.cs$/i.test(file)) return;
  const absolute = path.resolve(event.cwd ?? process.cwd(), file);
  const root = editorconfigRoot(absolute);
  if (!root || !wasFormatted(root, absolute)) return;
  format(root, path.relative(root, absolute));
}

main().catch(() => {}); // NOSONAR: CommonJS no admite await de nivel superior
