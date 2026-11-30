/**
 * Base compartida por todos los módulos: colores, opciones de la corrida y ejecución de comandos.
 */

const fs = require('node:fs');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

// Windows busca un ejecutable primero en la carpeta actual, que puede ser un repo ajeno: así solo se usa el PATH
process.env.NoDefaultCurrentDirectoryInExePath = '1';

const colors = {
  reset: '\x1b[0m',
  bold: '\x1b[1m',
  dim: '\x1b[2m',
  cyan: '\x1b[36m',
  green: '\x1b[32m',
  yellow: '\x1b[33m',
  blue: '\x1b[34m',
  magenta: '\x1b[35m',
  red: '\x1b[31m',
};

// Opciones de la corrida. Las llena bin/cli.js antes de llamar a cualquier módulo.
const opts = {
  dryRun: false,
  // Saltea lo que baja y corre código de terceros: caveman, skills externas, plugins y el CLI de Claude Code
  noExternal: false,
  // Modo de permisos de Claude Code: 'auto' | 'bypassPermissions' | false (ninguno); undefined = lo recordado
  mode: undefined,
  // Advisor de Claude Code: null = no tocar
  advisor: null,
};

const pkg = JSON.parse(fs.readFileSync(path.join(__dirname, '..', 'package.json'), 'utf8'));
const PKG_NAME = pkg.name;
const INSTALL_CMD = `npx -y --allow-git=root github:MRydex/${PKG_NAME}`;

const logOk = (msg) => console.log(`  ${colors.green}✔${colors.reset} ${msg}`);
const logWarn = (msg) => console.log(`  ${colors.yellow}⚠${colors.reset} ${msg}`);
const logDim = (msg) => console.log(`${colors.dim}${msg}${colors.reset}`);
const title = (name, rest = '') => console.log(`\n${colors.bold}${colors.cyan}${name}:${colors.reset} ${rest}`);

// Avance de la corrida: un paso por fase, contado al terminarla, así el último llega siempre a 100%.
// Son líneas planas (sin redibujar ni mover el cursor): sirven igual en pipes, CI y tests.
const progress = { total: 0, done: 0 };
const BAR_WIDTH = 20;
const startProgress = (total) => {
  progress.total = total;
  progress.done = 0;
};
const stepDone = (label) => {
  progress.done = Math.min(progress.done + 1, progress.total);
  const percent = Math.round((progress.done / progress.total) * 100);
  const filled = Math.round((progress.done / progress.total) * BAR_WIDTH);
  const bar = '█'.repeat(filled) + '░'.repeat(BAR_WIDTH - filled);
  console.log(`
${colors.green}${bar}${colors.reset} ${colors.bold}${String(percent).padStart(3)}%${colors.reset} ${colors.dim}[${progress.done}/${progress.total}] ${label}${colors.reset}`);
};

// Cartel de la consola: MRYDEX-AI
const BANNER = [
  '███╗   ███╗██████╗ ██╗   ██╗██████╗ ███████╗██╗  ██╗       █████╗ ██╗',
  '████╗ ████║██╔══██╗╚██╗ ██╔╝██╔══██╗██╔════╝╚██╗██╔╝      ██╔══██╗██║',
  '██╔████╔██║██████╔╝ ╚████╔╝ ██║  ██║█████╗   ╚███╔╝ █████╗███████║██║',
  '██║╚██╔╝██║██╔══██╗  ╚██╔╝  ██║  ██║██╔══╝   ██╔██╗ ╚════╝██╔══██║██║',
  '██║ ╚═╝ ██║██║  ██║   ██║   ██████╔╝███████╗██╔╝ ██╗      ██║  ██║██║',
  '╚═╝     ╚═╝╚═╝  ╚═╝   ╚═╝   ╚═════╝ ╚══════╝╚═╝  ╚═╝      ╚═╝  ╚═╝╚═╝',
];
const banner = () => console.log(`\n${colors.bold}${colors.cyan}${BANNER.join('\n')}${colors.reset}`);

// Últimas líneas de un error de instalación, en una sola línea
const errorTail = (output) => output.trim().split(/\r?\n/).slice(-3).join(' | ');

// Una red colgada (npx, pip, winget, claude) no deja el instalador esperando para siempre
const COMMAND_TIMEOUT_MS = 10 * 60 * 1000;

// `stdio: 'inherit'` muestra la salida en vivo en vez de devolverla
function runCommand(cmd, cmdArgs, cwd, env, timeout = COMMAND_TIMEOUT_MS, stdio = 'pipe') {
  // Sin shell: pip, python, py, uv y graphify son ejecutables (.exe en Windows), no hace falta
  // y evita DEP0190 (args concatenados sin escapar).
  const result = spawnSync(cmd, cmdArgs, { cwd, encoding: 'utf8', env: env ?? process.env, timeout, stdio });
  // `error`: por qué el comando no arrancó (no está en el PATH) o se cortó por tiempo; '' si corrió
  return { ok: result.status === 0, output: `${result.stdout || ''}${result.stderr || ''}`, error: result.error?.message ?? '' };
}

// Comandos instalados por npm (.cmd en Windows): necesitan shell. Solo se pasan líneas fijas.
function runShell(commandLine, cwd) {
  const result = spawnSync(commandLine, { cwd, shell: true, encoding: 'utf8', timeout: COMMAND_TIMEOUT_MS });
  return { ok: result.status === 0, output: `${result.stdout || ''}${result.stderr || ''}` };
}

// npm y npx son .cmd en Windows y no se pueden lanzar sin shell: se corre su script con node
function runNpmCli(tool, toolArgs, cwd, timeout, stdio) {
  const script = `${tool}-cli.js`;
  const candidates = [
    path.join(path.dirname(process.execPath), 'node_modules', 'npm', 'bin', script),
    path.join(path.dirname(process.execPath), '..', 'lib', 'node_modules', 'npm', 'bin', script),
  ];
  const cli = candidates.find((candidate) => fs.existsSync(candidate));
  return cli ? runCommand(process.execPath, [cli, ...toolArgs], cwd, undefined, timeout, stdio) : runCommand(tool, toolArgs, cwd, undefined, timeout, stdio);
}

const runNpx = (npxArgs, cwd) => runNpmCli('npx', npxArgs, cwd);

module.exports = {
  colors, opts, pkgVersion: pkg.version, PKG_NAME, INSTALL_CMD,
  logOk, logWarn, logDim, title, startProgress, stepDone, banner, errorTail, runCommand, runShell, runNpmCli, runNpx,
};
