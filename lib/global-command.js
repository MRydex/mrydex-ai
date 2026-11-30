/**
 * Comando `mrydex-ai` en la terminal. `npx` corre el paquete desde una carpeta temporal y no deja el comando:
 * quien después escribe `mrydex-ai doctor` recibe "no se reconoce". Por eso `install`, cuando corre por npx,
 * instala además el paquete global con npm.
 */

const { opts, pkgVersion, PKG_NAME, logDim, title, errorTail, runNpmCli } = require('./util');

const REPO = `github:MRydex/${PKG_NAME}`;
// npm puede quedar esperando a un proxy o a git: no se cuelga el final de install por eso
const TIMEOUT_MS = 2 * 60 * 1000;
const npm = (npmArgs) => runNpmCli('npm', npmArgs, undefined, TIMEOUT_MS);

// Versión global según `npm ls -g --depth=0 mrydex-ai` (línea "+-- mrydex-ai@2.1.4"), o null.
// No sirve probar `mrydex-ai --version`: npx mete su carpeta temporal en el PATH mientras corre el instalador.
const globalVersionOf = (npmLsOutput) => /^\S+ mrydex-ai@(\d+\.\d+\.\d+\S*)/m.exec(npmLsOutput)?.[1] ?? null;

/**
 * Instala el comando global si `install` corrió por npx.
 * @param {(npmArgs: string[]) => { ok: boolean, output: string }} run npm; se inyecta en las pruebas
 * @returns {string | null} versión que quedó instalada; '' si no quedó (hay que avisar cómo hacerlo a mano);
 *   null si no corresponde (no es npx, o es --dry-run)
 */
function installGlobalCommand(run = npm) {
  if (process.env.npm_command !== 'exec') return null;
  // --no-external y CI: no se escribe en el npm global sin que alguien lo espere
  if (opts.noExternal || process.env.CI) return '';
  // El tag de la versión en ejecución, así el chequeo de versión de doctor queda en verde
  const tagged = ['install', '-g', '--allow-git=root', `${REPO}#v${pkgVersion}`];
  if (opts.dryRun) {
    logDim(`[dry-run] npm ${tagged.join(' ')}`);
    return null;
  }
  const version = () => globalVersionOf(run(['ls', '-g', '--depth=0', PKG_NAME]).output);
  const current = version();
  if (current === pkgVersion) return current;
  const replaces = current ? `, reemplaza la v${current} global` : '';
  title('Comando', `${PKG_NAME} en la terminal (npm install -g)${replaces}...`);
  let result = run(tagged);
  // Sin el tag (versión todavía sin publicar): la rama principal
  if (!result.ok) result = run(['install', '-g', '--allow-git=root', REPO]);
  if (!result.ok) {
    // Sin salida: npm no contestó y lo cortó el tiempo de espera
    logDim(`  No se pudo instalar: ${errorTail(result.output) || 'npm no respondió en 2 minutos'}`);
    return '';
  }
  return version() ?? pkgVersion;
}

// `update`: baja la última versión con npx y corre su `install`, que actualiza lo instalado y reemplaza el comando
// global. Sin límite de tiempo y con la salida en vivo: es una instalación completa y se corta con Ctrl+C.
const npxLive = (npxArgs) => runNpmCli('npx', npxArgs, undefined, 0, 'inherit');

function updateToLatest(installArgs, run = npxLive) {
  const npxArgs = ['-y', '--allow-git=root', REPO, 'install', ...installArgs];
  if (opts.dryRun) {
    logDim(`[dry-run] npx ${npxArgs.join(' ')}`);
    return true;
  }
  title('Actualizar', `última versión de ${PKG_NAME} (npx ${npxArgs.slice(2).join(' ')})...`);
  const result = run(npxArgs);
  // La salida ya se vio en vivo: acá solo queda decir por qué npx no arrancó
  if (!result.ok && result.error) logDim(`  ${result.error}`);
  return result.ok;
}

module.exports = { globalVersionOf, installGlobalCommand, updateToLatest };
