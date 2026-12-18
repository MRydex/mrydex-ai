#!/usr/bin/env node

/**
 * Hook de Stop de este repo (no es parte del paquete: los hooks que se instalan viven en `hooks/`).
 * En una sesión en la nube, Claude no termina hasta que `npm test` pasa.
 * Solo en la nube: en la máquina propia la prueba tarda ~80 s por turno y corre fuera de todo sandbox.
 * Salidas: 0 deja terminar; 2 devuelve a Claude a corregir con lo que haya en stderr; cualquier otra la toma
 * Claude Code como hook roto y Claude termina igual.
 */

const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

if (process.env.CLAUDE_CODE_REMOTE !== 'true') process.exit(0);

const MAX_TRIES = 3;
const TAIL_CHARS = 8000;
const root = process.env.CLAUDE_PROJECT_DIR || path.join(__dirname, '..', '..');
const triesFile = path.join(os.tmpdir(), 'mrydex-ai-check.tries');

const run = spawnSync('npm test', { cwd: root, shell: true, encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'], maxBuffer: 64 * 1024 * 1024 });

if (run.status === 0) {
  fs.rmSync(triesFile, { force: true });
  process.exit(0);
}

// Un chequeo que no puede pasar no retiene la sesión: después de tres vueltas, Claude termina y el usuario se entera
fs.appendFileSync(triesFile, 'try\n');
if (fs.readFileSync(triesFile, 'utf8').split('\n').filter(Boolean).length > MAX_TRIES) {
  fs.rmSync(triesFile, { force: true });
  console.log(JSON.stringify({ systemMessage: `npm test sigue fallando después de ${MAX_TRIES} intentos` }));
  process.exit(0);
}

const output = `${run.stdout || ''}${run.stderr || ''}${run.error ? `\n${run.error.message}` : ''}`;
console.error('npm test falló:');
console.error(output.slice(-TAIL_CHARS));
console.error('Si un chequeo está mal o falta acceso a algo, no lo esquives: decí qué te bloquea.');
// Sin esta línea en stdout, un "no such file" en stderr hace que Claude Code crea que falta el script
console.log('Chequeos fallidos');
process.exit(2);
