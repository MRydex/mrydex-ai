/**
 * Código de terceros: caveman, skills externas, plugins de Claude Code y el MCP context7.
 * Nada de esto corre con `--no-external` ni en `sync`.
 */

const fs = require('node:fs');
const path = require('node:path');
const os = require('node:os');
const { colors, opts, logOk, runCommand, runShell, runNpmCli, runNpx } = require('./util');
const { writeFileSafe } = require('./state');
const { readClaudeSettings } = require('./subagents');
const { UNUSED_SKILLS, SKILLS_CLI } = require('./external-skills');

// Ruta al proxy de Headroom que dejaban versiones anteriores del instalador
const LEGACY_HEADROOM_URL = 'http://127.0.0.1:8787';

// Caveman: la skill sola no alcanza (medido: +33% de palabras sin el plugin). Se usa el instalador
// oficial, que detecta los agentes; en un repo, --with-init deja reglas siempre activas.
const CAVEMAN_PKG = 'github:JuliusBrussee/caveman';

// Activa plugins de Claude Code desde settings.json: Claude Code los instala al arrancar.
// `repo` es null para el marketplace oficial (ya conocido por Claude Code).
function enableClaudePlugins(homeDir, plugins) {
  const settingsPath = path.join(homeDir, '.claude', 'settings.json');
  if (!fs.existsSync(path.join(homeDir, '.claude'))) return;
  const settings = readClaudeSettings(settingsPath);
  if (!settings) {
    console.log(`  ${colors.yellow}⚠${colors.reset} ~/.claude/settings.json no es JSON válido: no se activaron plugins`);
    return;
  }
  // Un plugin ya activo desde otro marketplace no se duplica (mismo nombre antes de '@')
  const enabledNames = new Set(Object.entries(settings.enabledPlugins ?? {})
    .filter(([, enabled]) => enabled === true)
    .map(([key]) => key.split('@')[0]));
  const missing = plugins.filter(({ id }) => !enabledNames.has(id.split('@')[0]));
  if (missing.length === 0) return;
  settings.extraKnownMarketplaces ??= {};
  settings.enabledPlugins ??= {};
  for (const { id, repo } of missing) {
    const marketplace = id.split('@')[1];
    if (repo) {
      settings.extraKnownMarketplaces[marketplace] ??= {
        // Mismo formato que `claude plugin marketplace add`: si difiere, el CLI rechaza el marketplace
        source: { source: 'github', repo },
      };
    }
    settings.enabledPlugins[id] = true;
  }
  writeFileSafe(settingsPath, `${JSON.stringify(settings, null, 2)}
`);
  logOk(`Claude Code: ${missing.map(({ id }) => id).join(', ')} activado en ~/.claude/settings.json`);
}

// Si el instalador oficial no encuentra el CLI `claude`, se activa el plugin desde settings.json
function enableCavemanInClaude(homeDir) {
  enableClaudePlugins(homeDir, [{ id: 'caveman@caveman', repo: 'JuliusBrussee/caveman' }]);
}

function installCaveman(homeDir, repoRoots) {
  console.log(`
${colors.bold}${colors.cyan}Caveman:${colors.reset} instalando el plugin para los agentes detectados...`);
  // --no-hooks: en Claude Code los hooks los trae el plugin; sumarlos en settings.json los duplica
  // --allow-git=root: npm 12 no baja de un origen git por defecto (EALLOWGIT); npm 10 y 11 ignoran el flag
  const base = ['-y', '--allow-git=root', CAVEMAN_PKG, '--', '--non-interactive', '--no-color', '--no-hooks'];
  if (opts.dryRun) {
    console.log(`${colors.dim}[dry-run] npx ${base.join(' ')}${colors.reset}`);
    for (const root of repoRoots) console.log(`${colors.dim}[dry-run] (en ${root}) npx ${base.join(' ')} --with-init${colors.reset}`);
    return;
  }

  const global = runNpx(base, homeDir);
  const agents = [...global.output.matchAll(/→ (.+?) detected/g)].map((match) => match[1]);
  let globalOk = global.ok;
  if (!globalOk) {
    // En Windows el instalador de caveman no logra lanzar sus propios `npx skills add`:
    // se reintentan directo los mismos comandos que listó.
    const commands = [...global.output.matchAll(/^[ \t]*\$ npx (.+)$/gm)]
      .map((match) => match[1].trim().split(/\s+/).filter((arg) => arg !== '-y'))
      .filter((cmdArgs) => cmdArgs[0] === 'skills' && cmdArgs[1] === 'add' && /^JuliusBrussee\/caveman(?:[@#][\w.-]+)?$/.test(cmdArgs[2] ?? ''));
    globalOk = commands.length > 0 && commands.every((cmdArgs) => runNpx(['-y', SKILLS_CLI, ...cmdArgs.slice(1)], homeDir).ok);
  }
  if (globalOk) logOk(`caveman global: ${agents.length > 0 ? agents.join(', ') : 'sin agentes detectados'}`);
  else console.log(`  ${colors.yellow}⚠${colors.reset} caveman global falló. Correr a mano: npx -y --allow-git=root ${CAVEMAN_PKG}`);
  enableCavemanInClaude(homeDir);

  for (const root of repoRoots) {
    const repo = runNpx([...base, '--with-init'], root);
    if (repo.ok) logOk(`caveman: reglas siempre activas en ${root}`);
    else console.log(`  ${colors.yellow}⚠${colors.reset} caveman --with-init falló en ${root}`);
  }
}

// Sin enlaces: uno dentro de un repo de terceros puede apuntar a cualquier archivo de la máquina
const isLink = (file) => fs.lstatSync(file).isSymbolicLink();
const copyWithoutLinks = (source, dest) => fs.cpSync(source, dest, { recursive: true, filter: (file) => !isLink(file) });

// Skills que su autor marcó solo para `/nombre` (`disable-model-invocation: true`): el agente no las ve en su
// listado ni las puede cargar solo. Se quita la marca en la copia instalada, así todas las skills que trae
// el paquete quedan usables por el agente. Devuelve las que cambió.
function enableModelInvocation(homeDir, names) {
  const enabled = new Set();
  for (const name of names) {
    for (const dir of ['.agents', '.claude']) {
      const file = path.join(homeDir, dir, 'skills', name, 'SKILL.md');
      if (!fs.existsSync(file)) continue;
      const text = fs.readFileSync(file, 'utf8');
      const frontmatter = text.match(/^---\r?\n[\s\S]*?\r?\n---/)?.[0];
      if (!frontmatter) continue;
      const fixed = frontmatter.replace(/^disable-model-invocation:\s*true[ \t]*\r?\n/m, '');
      if (fixed === frontmatter) continue;
      fs.writeFileSync(file, fixed + text.slice(frontmatter.length));
      enabled.add(name);
    }
  }
  return [...enabled];
}

// `skills add` sale con 0 aunque saltee una skill: pasa cuando el repo de origen publica el SKILL.md sin
// frontmatter. Esas se copian desde un clon con un frontmatter mínimo (nombre de la carpeta y el párrafo
// de "## Description"), así el agente las lista y las puede cargar. Devuelve las que quedaron instaladas.
function installWithoutFrontmatter(homeDir, repo, ref, names) {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'skills-src-'));
  try {
    // El mismo commit fijado que `skills add`: un clon de HEAD traería código sin revisar
    const git = (...args) => runCommand('git', ['-C', tmp, ...args]).ok;
    if (!(git('init', '--quiet') && git('fetch', '--depth', '1', '--quiet', `https://github.com/${repo}.git`, ref)
      && git('checkout', '--quiet', 'FETCH_HEAD'))) {
      console.log(`  ${colors.yellow}⚠${colors.reset} ${repo}: no se pudo bajar el commit ${ref.slice(0, 7)} (¿se borró del repo?)`);
      return [];
    }
    const sources = new Map(fs.readdirSync(tmp, { recursive: true })
      .filter((file) => path.basename(file) === 'SKILL.md')
      .map((file) => [path.basename(path.dirname(file)), path.join(tmp, path.dirname(file))]));
    const installed = [];
    for (const name of names) {
      const source = sources.get(name);
      if (!source || isLink(path.join(source, 'SKILL.md'))) continue;
      const text = fs.readFileSync(path.join(source, 'SKILL.md'), 'utf8');
      const description = text.match(/^## Description(?:[^\S\r\n]*\r?\n)+([^\r\n]+)/m)?.[1].trim();
      if (text.startsWith('---') || !description) continue;
      for (const dir of ['.agents', '.claude']) {
        if (!fs.existsSync(path.join(homeDir, dir))) continue;
        const dest = path.join(homeDir, dir, 'skills', name);
        copyWithoutLinks(source, dest);
        fs.writeFileSync(path.join(dest, 'SKILL.md'), `---\nname: ${name}\ndescription: ${JSON.stringify(description)}\n---\n\n${text}`);
      }
      installed.push(name);
    }
    return installed;
  } finally {
    fs.rmSync(tmp, { recursive: true, force: true });
  }
}

// Informa qué skills de un repo quedaron instaladas, copiadas sin frontmatter o sin instalar
function reportRepoSkills(homeDir, repo, ref, skills) {
  const isInstalled = (name) => name === '*'
    || ['.agents', '.claude'].some((dir) => fs.existsSync(path.join(homeDir, dir, 'skills', name, 'SKILL.md')));
  const skipped = skills.filter((name) => !isInstalled(name));
  const copied = skipped.length ? installWithoutFrontmatter(homeDir, repo, ref, skipped) : [];
  const missing = skipped.filter((name) => !copied.includes(name));
  logOk(`${repo}: ${skills.filter((name) => !missing.includes(name)).join(', ')}`);
  if (copied.length) console.log(`  ${colors.dim}${repo}: ${copied.length} sin frontmatter en el origen, copiadas con uno mínimo (${copied.join(', ')})${colors.reset}`);
  // En Windows, Defender puede poner en cuarentena un SKILL.md con payloads de ejemplo (falso positivo).
  // No se agregan exclusiones (regla §11.9 / §15.15): se dice dónde mirar y el usuario decide.
  const antivirus = process.platform === 'win32' ? '. Si fue el antivirus: Seguridad de Windows > Protección contra virus y amenazas > Historial de protección' : '';
  if (missing.length) console.log(`  ${colors.yellow}⚠${colors.reset} ${repo}: no se instalaron ${missing.join(', ')}${antivirus}`);
  const enabled = enableModelInvocation(homeDir, skills);
  if (enabled.length) console.log(`  ${colors.dim}${repo}: el agente ya puede cargar solo ${enabled.join(', ')} (venían solo para /nombre)${colors.reset}`);
}

function installRepoSkills(homeDir, { repo, ref, skills }) {
  const npxArgs = ['-y', SKILLS_CLI, 'add', `${repo}#${ref}`, '--global', '--yes', '--skill', ...skills];
  if (opts.dryRun) {
    console.log(`${colors.dim}[dry-run] npx ${npxArgs.join(' ')}${colors.reset}`);
    return;
  }
  if (runNpx(npxArgs, homeDir).ok) reportRepoSkills(homeDir, repo, ref, skills);
  else console.log(`  ${colors.yellow}⚠${colors.reset} ${repo} falló. Correr a mano: npx ${npxArgs.join(' ')}. Si vuelve a fallar, el commit fijado ${ref.slice(0, 7)} ya no está en el repo: avisar en github.com/MRydex/mrydex-ai`);
}

function installExternalSkills(homeDir, externalSkills) {
  console.log(`
${colors.bold}${colors.cyan}Skills externas:${colors.reset} instalando el commit revisado de cada repo (global)...`);
  for (const entry of externalSkills) installRepoSkills(homeDir, entry);
  const removeArgs = ['-y', SKILLS_CLI, 'remove', ...UNUSED_SKILLS, '--global', '--yes'];
  if (opts.dryRun) console.log(`${colors.dim}[dry-run] npx ${removeArgs.join(' ')}${colors.reset}`);
  else if (runNpx(removeArgs, homeDir).ok) logOk(`sin skills que no se usan: ${UNUSED_SKILLS.join(', ')}`);
}

// Plugins solo de Claude Code (sin equivalente como skill suelta). `repo` null: marketplace oficial.
// claude-mem quedó afuera: su memoria hosteada es paga y, sin suscripción, gasta tokens del plan.
const CLAUDE_PLUGINS = [
  { id: 'claude-code-setup@claude-plugins-official', repo: null },
  // Escaneo profundo de vulnerabilidades del código propio, con verificación de cada hallazgo
  { id: 'claude-security@claude-plugins-official', repo: null },
];

// Headroom de versiones anteriores fuera de settings.json (MCP, variables de usuario, tarea programada).
// La variable de usuario ANTHROPIC_BASE_URL al proxy sigue desviando cada sesión aunque settings.json esté
// limpio, y la tarea relanza el proxy cada 2 min. El plugin y su marketplace se desinstalan acá; si el CLI falla,
// applyClaudeSettings (lib/claude.js) igual los saca de settings.json.
function removeLegacyHeadroom(homeDir) {
  if (runCommand('headroom', ['--version']).ok) {
    runCommand('headroom', ['install', 'remove', '--profile', 'init-user']);
    runCommand('headroom', ['unwrap', 'claude']);
  }
  if (runShell('claude mcp get headroom', homeDir).ok) runShell('claude mcp remove headroom --scope user', homeDir);
  runShell('claude plugin uninstall headroom@headroom-marketplace --scope user', homeDir);
  runShell('claude plugin marketplace remove headroom-marketplace', homeDir);
  if (process.platform === 'win32') {
    const script = [
      "[Environment]::GetEnvironmentVariables('User').Keys | Where-Object { $_ -like 'HEADROOM_*' } | ForEach-Object { [Environment]::SetEnvironmentVariable($_, $null, 'User') }",
      `if ([Environment]::GetEnvironmentVariable('ANTHROPIC_BASE_URL', 'User') -eq '${LEGACY_HEADROOM_URL}') { [Environment]::SetEnvironmentVariable('ANTHROPIC_BASE_URL', $null, 'User') }`,
      "Unregister-ScheduledTask -TaskName 'headroom-init-user-health' -Confirm:$false -ErrorAction SilentlyContinue",
    ].join('; ');
    runCommand('powershell', ['-NoProfile', '-NonInteractive', '-Command', script]);
  }
  logOk('Claude Code: restos de Headroom quitados (cerrar el editor y la terminal para que tome las variables)');
}

// Deja el CLI `claude` instalado y actualizado; devuelve si quedó disponible
function ensureClaudeCli(homeDir) {
  // npm 12 no corre el postinstall sin aprobación y el CLI queda sin su binario nativo ("claude native
  // binary not installed"). Se aprueba solo este paquete; npm 10 y 11 aceptan el flag. Un `claude update`
  // por npm 12 lo vuelve a romper (doc de Claude Code, "Fix an npm 12 install"): se reinstala después.
  const installCli = () => runNpmCli('npm', ['install', '-g', '--allow-scripts=@anthropic-ai/claude-code', '@anthropic-ai/claude-code'], homeDir);
  const works = () => runShell('claude --version').ok;
  if (works()) runShell('claude update', homeDir);
  if (!works()) installCli();
  // Con esa versión ya en disco npm no reinstala ni corre el postinstall: se corre a mano
  if (!works()) {
    const root = runNpmCli('npm', ['root', '-g'], homeDir);
    const script = path.join(root.output.trim().split(/\r?\n/).pop(), '@anthropic-ai', 'claude-code', 'install.cjs');
    if (root.ok && fs.existsSync(script)) runCommand(process.execPath, [script], homeDir);
  }
  return works();
}

function installOneClaudePlugin(homeDir, { id, repo }) {
  if (repo) runShell(`claude plugin marketplace add ${repo}`, homeDir);
  let { ok, output } = runShell(`claude plugin install ${id} --scope user`, homeDir);
  // Versiones nuevas de Claude Code renombraron el marketplace oficial
  if (!ok && !repo) ({ ok, output } = runShell(`claude plugin install ${id.split('@')[0]}@anthropic-plugin-directory --scope user`, homeDir));
  // El directorio integrado no lista todos los plugins oficiales (claude-security falta en una instalación
  // nueva): el marketplace del repo oficial sí
  if (!ok && !repo) {
    runShell('claude plugin marketplace add anthropics/claude-plugins-official', homeDir);
    ({ ok, output } = runShell(`claude plugin install ${id} --scope user`, homeDir));
  }
  // `install` sobre un plugin ya instalado no lo actualiza
  if (ok) runShell(`claude plugin update ${id} --scope user`, homeDir);
  if (ok) logOk(`Claude Code: plugin ${id}`);
  else {
    console.log(`  ${colors.yellow}⚠${colors.reset} ${id} falló: ${output.trim().split(/\r?\n/).pop()}`);
  }
}

// Context7: docs vigentes de librerías por MCP (gratis, sin API key). Paso 2 de §14.2.
function installContext7(homeDir) {
  if (runShell('claude mcp get context7', homeDir).ok) return logOk('Claude Code: MCP context7 ya instalado');
  const mcp = runShell(`claude mcp add --transport http --scope user context7 ${CONTEXT7_URL}`, homeDir);
  if (mcp.ok) logOk('Claude Code: MCP context7');
  else console.log(`  ${colors.yellow}⚠${colors.reset} context7 falló: ${mcp.output.trim().split(/\r?\n/).pop()}`);
}

// Plugins con el CLI de Claude Code, que los descarga en el momento: activarlos solo en settings.json
// puede dejarlos registrados sin descargar.
function installClaudePlugins(homeDir) {
  if (!fs.existsSync(path.join(homeDir, '.claude'))) return;
  if (!ensureClaudeCli(homeDir)) {
    console.log(`  ${colors.yellow}⚠${colors.reset} sin CLI de Claude Code: plugins activados en settings.json (se descargan al reiniciar)`);
    enableClaudePlugins(homeDir, CLAUDE_PLUGINS);
    return;
  }
  // Un plugin ya activo desde otro marketplace no se duplica (mismo nombre antes de '@', otro id).
  // El mismo id se reinstala igual: puede estar activo sin descargar.
  // Sin settings.json válido no hay plugins previos que respetar
  const enabled = readClaudeSettings(path.join(homeDir, '.claude', 'settings.json'))?.enabledPlugins ?? {};
  const fromOtherMarketplace = (id) => Object.keys(enabled)
    .some((key) => enabled[key] === true && key !== id && key.split('@')[0] === id.split('@')[0]);
  runShell('claude plugin marketplace update', homeDir);
  for (const plugin of CLAUDE_PLUGINS.filter((candidate) => !fromOtherMarketplace(candidate.id))) installOneClaudePlugin(homeDir, plugin);

  if (enabled['caveman@caveman'] === true) runShell('claude plugin update caveman@caveman --scope user', homeDir);
  installContext7(homeDir);
}

const CONTEXT7_URL = 'https://mcp.context7.com/mcp';

// CLIs de npm que alguna skill necesita para funcionar (agent-browser: Chromium no se baja acá, pesa;
// lo trae `agent-browser install` al usarla). Sin versión fija: cada corrida deja la última.
function installNpmGlobals(homeDir, names) {
  for (const name of names) {
    if (opts.dryRun) console.log(`${colors.dim}[dry-run] npm install -g ${name}${colors.reset}`);
    else if (runNpmCli('npm', ['install', '-g', name], homeDir).ok) logOk(`CLI ${name}`);
    else if (runShell(`${name} --version`, homeDir).ok) logOk(`CLI ${name} ya instalada (no se pudo actualizar: npm install -g ${name})`);
    else console.log(`  ${colors.yellow}⚠${colors.reset} CLI ${name} falló. Correr a mano: npm install -g ${name}`);
  }
}

module.exports = {
  copyWithoutLinks,
  LEGACY_HEADROOM_URL, CLAUDE_PLUGINS, CONTEXT7_URL,
  installCaveman, installExternalSkills, installNpmGlobals, installClaudePlugins, removeLegacyHeadroom,
};
