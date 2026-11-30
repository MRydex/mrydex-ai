#!/usr/bin/env node

/**
 * Hook SessionStart de Claude Code (mrydex-ai), uno solo para las dos skills.
 * Carga `tasks/lessons.md` del proyecto (§13.8 de develop-back, §11.8 de develop-front) como contexto, así las lecciones se aplican
 * sin depender de que el agente lo lea, poda los snapshots diarios de graphify (§14.5) y avisa una vez
 * por día si hay una versión nueva de la skill.
 */

const fs = require('node:fs');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

// Windows busca un ejecutable primero en la carpeta actual, que puede ser un repo ajeno: así solo se usa el PATH
process.env.NoDefaultCurrentDirectoryInExePath = '1';
const { newerVersion } = require('./update-notice');

const LESSONS_MAX_CHARS = 12000;
// graphify copia graph.json entero a graphify-out/AAAA-MM-DD cada día y nunca lo borra (medido: 442 MB en
// 27 carpetas en un repo de 12.600 nodos). Solo se borran carpetas con esos archivos y nada más.
const SNAPSHOTS_KEEP = 2;
const SNAPSHOT_FILES = new Set(['graph.json', 'GRAPH_REPORT.md', 'manifest.json', 'cost.json', '.graphify_labels.json',
  '.graphify_analysis.json', '.graphify_semantic_marker']);
const SKILL_PACKAGES = ['mrydex-ai'];

// Claude Code manda el evento por stdin (incluye `cwd`); sin stdin, el directorio actual
function readCwd() {
  if (process.stdin.isTTY) return Promise.resolve(process.cwd());
  return new Promise((resolve) => {
    let data = '';
    const done = () => {
      try {
        resolve(JSON.parse(data).cwd || process.cwd());
      } catch {
        resolve(process.cwd());
      }
    };
    process.stdin.setEncoding('utf8');
    process.stdin.on('data', (chunk) => { data += chunk; });
    process.stdin.on('end', done);
    process.stdin.on('error', done);
  });
}

// Un tasks/lessons.md versionado vino con el repo (el instalador lo pone en .gitignore): puede traer
// instrucciones de un tercero, así que no se carga solo.
function isTrackedByGit(cwd, file) {
  return spawnSync('git', ['ls-files', '--error-unmatch', file], { cwd, stdio: 'ignore' }).status === 0; // NOSONAR: usa el ejecutable del PATH del usuario a propósito
}

// Un enlace puede apuntar a un archivo que git no ve como versionado en esa ruta
function isLink(file) {
  try {
    return fs.lstatSync(file).isSymbolicLink();
  } catch {
    return false;
  }
}

function lessonsContext(cwd) {
  if (isLink(path.join(cwd, 'tasks')) || isLink(path.join(cwd, 'tasks', 'lessons.md')) || isTrackedByGit(cwd, 'tasks/lessons.md')) return '';
  let text;
  try {
    text = fs.readFileSync(path.join(cwd, 'tasks', 'lessons.md'), 'utf8').trim();
  } catch {
    return '';
  }
  if (!text) return '';
  const cut = text.length > LESSONS_MAX_CHARS;
  return 'Lecciones de este proyecto (tasks/lessons.md). Aplicarlas en esta sesión; '
    + 'si una no sirvió, reformularla ahí mismo:\n\n'
    + (cut ? `${text.slice(0, LESSONS_MAX_CHARS)}\n\n[recortado: leer el resto en tasks/lessons.md]` : text);
}

// Devuelve cuántos snapshots borró. Quedan los SNAPSHOTS_KEEP más nuevos (el nombre es la fecha).
function pruneGraphifySnapshots(cwd) {
  const out = path.join(cwd, 'graphify-out');
  let dated;
  try {
    dated = fs.readdirSync(out).filter((name) => /^\d{4}-\d{2}-\d{2}$/.test(name)).sort();
  } catch {
    return 0;
  }
  let removed = 0;
  for (const name of dated.slice(0, -SNAPSHOTS_KEEP)) {
    const dir = path.join(out, name);
    try {
      if (!fs.readdirSync(dir).every((file) => SNAPSHOT_FILES.has(file))) continue;
      fs.rmSync(dir, { recursive: true });
      removed++;
    } catch {
      // Otro proceso lo tiene abierto: se reintenta en la próxima sesión
    }
  }
  return removed;
}

// Aviso de versión nueva. Este hook es uno solo para las dos skills (el instalador deja una entrada),
// así que revisa las dos carpetas hermanas. Una consulta por día y por skill (`newerVersion`, en update-notice.js,
// que se copia junto a este archivo). Va por `systemMessage` (la terminal lo muestra)
// y por `additionalContext`, para que el modelo lo diga: en la extensión de VS Code `systemMessage` puede no verse.
// Cuesta unos 60 tokens, solo en la sesión con aviso. Nunca actualiza solo.
async function updateNotice(name) {
  const dir = path.join(__dirname, '..', name);
  try {
    const installed = fs.readFileSync(path.join(dir, 'version'), 'utf8').trim();
    const latest = await newerVersion(name, installed, path.join(dir, 'update-check'));
    return latest ? `${name} ${installed} → ${latest}. Actualizar: ${name} update (sin ese comando: npx -y --allow-git=root github:MRydex/${name} install)` : '';
  } catch {
    return ''; // skill no instalada, sin red o respuesta rara: sin aviso
  }
}

async function main() {
  const cwd = await readCwd();
  const output = {};
  const messages = (await Promise.all(SKILL_PACKAGES.map(updateNotice))).filter(Boolean);
  const updateContext = messages.length
    ? `Hay una versión nueva de la skill. Avisale al usuario en una línea al empezar tu primera respuesta:\n${messages.join('\n')}`
    : '';
  const additionalContext = [lessonsContext(cwd), updateContext].filter(Boolean).join('\n\n');
  if (additionalContext) output.hookSpecificOutput = { hookEventName: 'SessionStart', additionalContext };
  const pruned = pruneGraphifySnapshots(cwd);
  if (pruned) messages.push(`graphify: ${pruned} snapshots diarios viejos borrados de graphify-out/ (quedan ${SNAPSHOTS_KEEP})`);
  if (messages.length) output.systemMessage = messages.join('\n');
  if (Object.keys(output).length) process.stdout.write(JSON.stringify(output));
}

// Un error acá no debe mostrar un hook roto al abrir la sesión
main().catch(() => {}); // NOSONAR: CommonJS no admite await de nivel superior
