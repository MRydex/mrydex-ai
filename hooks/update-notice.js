#!/usr/bin/env node

/**
 * Aviso de versión nueva de mrydex-ai, una consulta por día.
 * - `newerVersion` la usan el hook SessionStart de Claude Code (session-start.js) y el comando `mrydex-ai`.
 * - Corrido con `--agent <nombre>` es el hook de inicio de sesión de Codex, Gemini CLI, Cursor, Copilot CLI
 *   y Antigravity: imprime el JSON que espera ese agente, `{}` si no hay nada que avisar.
 * Se copia suelto a ~/.mrydex-ai/ y a los hooks de Claude Code: no puede importar nada de lib/.
 */

const fs = require('node:fs');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

// Windows busca un ejecutable primero en la carpeta actual, que puede ser un repo ajeno: así solo se usa el PATH
process.env.NoDefaultCurrentDirectoryInExePath = '1';

const NAME = 'mrydex-ai';
const UPDATE_CHECK_HOURS = 24;
const UPDATE_CHECK_TIMEOUT_MS = 3000;
const VERSION = /^\d+\.\d+\.\d+$/;

function isNewer(remote, local) {
  const [a, b] = [remote, local].map((version) => version.split('.').map(Number));
  for (let i = 0; i < 3; i++) {
    if ((a[i] || 0) !== (b[i] || 0)) return (a[i] || 0) > (b[i] || 0);
  }
  return false;
}

// Versión más alta entre los tags `vX.Y.Z` de la salida de `git ls-remote`, o ''
function highestTag(lsRemoteOutput) {
  const versions = [...lsRemoteOutput.matchAll(/refs\/tags\/v(\d+\.\d+\.\d+)$/gm)].map((match) => match[1]);
  return versions.reduce((best, version) => (isNewer(version, best) ? version : best), '');
}

// Tags del repo leídos con git, o '' si no se pudo
function latestTag(name) {
  const result = spawnSync('git', ['ls-remote', '--tags', '--refs', `https://github.com/MRydex/${name}.git`, 'v*'], // NOSONAR: usa el ejecutable del PATH del usuario a propósito
    { encoding: 'utf8', timeout: UPDATE_CHECK_TIMEOUT_MS * 3, env: { ...process.env, GIT_TERMINAL_PROMPT: '0', GCM_INTERACTIVE: 'never' } });
  return highestTag(result.stdout ?? '');
}

// Última versión publicada, o '' si no se pudo leer. `MRYDEX_AI_NO_UPDATE_CHECK=1` apaga la consulta.
async function publishedVersion(name) {
  if (process.env.MRYDEX_AI_NO_UPDATE_CHECK) return '';
  const response = await fetch(`https://raw.githubusercontent.com/MRydex/${name}/main/package.json`,
    { signal: AbortSignal.timeout(UPDATE_CHECK_TIMEOUT_MS) });
  // Si la lectura pública falla (repo privado: 404), los tags `vX.Y.Z` (los crea `npm version`) se leen con git,
  // que ya tiene las credenciales; sin ellas no pregunta nada y no hay aviso.
  const latest = response.ok ? String((await response.json()).version) : latestTag(name);
  // El valor viene de la red y termina en un aviso que lee el modelo: solo se acepta un número de versión
  return VERSION.test(latest) ? latest : '';
}

// Versión publicada más nueva que `installed`, o ''. `stamp` es el sello de la consulta diaria: se escribe antes
// de consultar, así sin red no se reintenta en cada sesión.
async function newerVersion(name, installed, stamp) {
  if (process.env.MRYDEX_AI_NO_UPDATE_CHECK) return '';
  const last = fs.existsSync(stamp) ? fs.statSync(stamp).mtimeMs : 0;
  if (Date.now() - last < UPDATE_CHECK_HOURS * 3600e3) return '';
  fs.writeFileSync(stamp, '');
  const latest = await publishedVersion(name);
  return latest && isNewer(latest, installed) ? latest : '';
}

const forModel = (text) => `Hay una versión nueva de ${NAME}. Avisale al usuario en una línea al empezar tu primera respuesta: ${text}`;

// Salida del hook de inicio de sesión de cada agente (documentación de cada uno, fila "Docs de agentes" de
// FUENTES.md). Codex y Gemini CLI tienen un canal solo para la persona (`systemMessage`): ahí el aviso no gasta
// tokens del modelo. Los demás solo aceptan contexto para el modelo: unos 100 tokens, solo el día del aviso.
const FORMATS = {
  codex: (text) => ({ systemMessage: text }),
  gemini: (text) => ({ systemMessage: text }),
  cursor: (text) => ({ additional_context: forModel(text) }),
  copilot: (text) => ({ additionalContext: forModel(text) }),
  antigravity: (text) => ({ injectSteps: [{ systemMessage: { systemMessage: forModel(text) } }] }),
};

// La versión instalada sale del estado del instalador, que vive en esta misma carpeta
async function main() {
  const agent = process.argv[process.argv.indexOf('--agent') + 1];
  let output = {};
  try {
    const installed = String(JSON.parse(fs.readFileSync(path.join(__dirname, 'state.json'), 'utf8')).version);
    // El agente llega por argumento y la versión instalada sale de un archivo: solo valores conocidos
    const known = Object.hasOwn(FORMATS, agent) && VERSION.test(installed);
    const latest = known ? await newerVersion(NAME, installed, path.join(__dirname, `update-check-${agent}`)) : '';
    if (latest) output = FORMATS[agent](`${NAME} ${installed} → ${latest}. Actualizar: ${NAME} update (sin ese comando: npx -y --allow-git=root github:MRydex/${NAME} install)`);
  } catch {
    // Sin estado, sin red o respuesta rara: sin aviso. Un error acá no debe mostrar un hook roto
  }
  process.stdout.write(JSON.stringify(output));
}

if (require.main === module) main(); // NOSONAR: CommonJS no admite await de nivel superior

module.exports = { newerVersion, publishedVersion, isNewer, highestTag, FORMATS, VERSION };
