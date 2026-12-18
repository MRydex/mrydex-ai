/**
 * Mod de Claude Code que muestra el uso del plan arriba del prompt (`mrydex-ai usage on|off`).
 * Se copia a ~/.mrydex-ai/mods/uso-plan y se carga en todas las sesiones por CLAUDE_CODE_PLUGIN_DIRS, en el
 * `env` de ~/.claude/settings.json. Esa variable es una lista: las carpetas del usuario no se tocan.
 */

const fs = require('node:fs');
const path = require('node:path');
const { opts } = require('./util');
const { stateDir } = require('./state');

const ENV_KEY = 'CLAUDE_CODE_PLUGIN_DIRS';
const source = path.join(__dirname, '..', 'mods', 'uso-plan');
const modDir = () => path.join(stateDir(), 'mods', 'uso-plan');

const otherDirs = (settings) => (settings.env?.[ENV_KEY] ?? '').split(path.delimiter).filter((dir) => dir && dir !== modDir());

const isEnabled = (settings) => (settings.env?.[ENV_KEY] ?? '').split(path.delimiter).includes(modDir())
  && fs.existsSync(path.join(modDir(), 'hooks', 'register.tsx'));

function enable(settings) {
  settings.env = { ...settings.env, [ENV_KEY]: [...otherDirs(settings), modDir()].join(path.delimiter) };
  if (opts.dryRun) return;
  // Copia limpia: un archivo que una versión nueva del mod ya no trae no queda cargándose
  fs.rmSync(modDir(), { recursive: true, force: true });
  fs.cpSync(source, modDir(), { recursive: true, filter: (file) => path.basename(file) !== 'tests' });
}

function disable(settings) {
  const others = otherDirs(settings);
  if (others.length) settings.env[ENV_KEY] = others.join(path.delimiter);
  else if (settings.env) {
    delete settings.env[ENV_KEY];
    if (!Object.keys(settings.env).length) delete settings.env;
  }
  if (!opts.dryRun) fs.rmSync(modDir(), { recursive: true, force: true });
}

module.exports = { enable, disable, isEnabled };
