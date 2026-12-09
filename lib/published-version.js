/**
 * Última versión publicada de mrydex-ai, para `mrydex-ai version`. Es la única consulta de versión que queda:
 * ni el comando al terminar ni los hooks de los agentes avisan de una versión nueva.
 */

const { spawnSync } = require('node:child_process');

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
  // que ya tiene las credenciales; sin ellas no pregunta nada y no hay respuesta.
  const latest = response.ok ? String((await response.json()).version) : latestTag(name);
  // El valor viene de la red y termina en la terminal: solo se acepta un número de versión
  return VERSION.test(latest) ? latest : '';
}

module.exports = { publishedVersion, isNewer, highestTag };
