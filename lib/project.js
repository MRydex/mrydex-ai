/**
 * Copia de las skills (global y en el repo), archivos puente y .gitignore del proyecto.
 */

const fs = require('node:fs');
const path = require('node:path');
const os = require('node:os');
const { spawnSync } = require('node:child_process');
const { colors, opts, pkgVersion, PKG_NAME, logOk, logWarn } = require('./util');
const { writeFileSafe, writeOwned, track, recordFolder, carryFolder, keepEditedFolder } = require('./state');
const { STACKS, STACK_KEYS, stacksForRepo } = require('./stacks');

const skillsRoot = path.join(__dirname, '..', 'skills');
const templatesRoot = path.join(__dirname, '..', 'templates');

function copyFolderRecursive(source, target) {
  fs.mkdirSync(target, { recursive: true });
  for (const file of fs.readdirSync(source)) {
    const curSource = path.join(source, file);
    const curTarget = path.join(target, file);
    if (fs.lstatSync(curSource).isDirectory()) copyFolderRecursive(curSource, curTarget);
    else fs.copyFileSync(curSource, curTarget);
  }
}

// Mismos archivos con el mismo contenido: reinstalar la misma versión no reescribe nada
function sameFolder(source, target) {
  const list = (dir, base = dir) => fs.readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const full = path.join(dir, entry.name);
    return entry.isDirectory() ? list(full, base) : [path.relative(base, full)];
  });
  try {
    const files = list(source).sort();
    return files.join('\n') === list(target).sort().join('\n')
      && files.every((file) => fs.readFileSync(path.join(source, file)).equals(fs.readFileSync(path.join(target, file))));
  } catch {
    return false;
  }
}

// Un repo ajeno puede traer `CLAUDE.md`, `.gitignore` o `skills/` como symlink a un archivo del
// usuario: escribir ahí lo pisaría fuera del repo. Dentro del repo no se sigue ningún link.
function isLinkedRepoPath(repoRoot, target) {
  const rel = path.relative(repoRoot, target);
  if (rel === '' || rel.startsWith('..') || path.isAbsolute(rel)) return false;
  let current = repoRoot;
  for (const part of rel.split(path.sep)) {
    current = path.join(current, part);
    let stat;
    try {
      stat = fs.lstatSync(current);
    } catch {
      return false; // no existe: se crea como archivo/carpeta real
    }
    if (stat.isSymbolicLink()) {
      logWarn(`${current} es un symlink: se omite para no escribir fuera del repo.`);
      return true;
    }
  }
  return false;
}

// Raíz del repo git que contiene `dir`, o null. El home nunca cuenta como proyecto.
function getRepoRoot(dir) {
  const result = spawnSync('git', ['rev-parse', '--show-toplevel'], { cwd: dir, encoding: 'utf8' }); // NOSONAR: usa el git del PATH del usuario a propósito
  if (result.status !== 0) return null;
  const root = path.resolve(result.stdout.trim());
  return root === path.resolve(os.homedir()) ? null : root;
}

// Instalación propia: SKILL.md con `name: <alguna skill del equipo>` (o su nombre anterior). Otra skill
// (que también tiene SKILL.md) no se toca.
const OWN_SKILL_NAMES = Object.values(STACKS).flatMap((stack) => [stack.skill, stack.oldSkill]).filter(Boolean);
function isOwnInstall(dir) {
  try {
    return new RegExp(String.raw`^name:\s*(${OWN_SKILL_NAMES.join('|')})\s*$`, 'm').test(fs.readFileSync(path.join(dir, 'SKILL.md'), 'utf8'));
  } catch {
    return false;
  }
}

// Copia la skill de un stack a `<skillsDir>/<nombre>`. Devuelve false si el destino es de otro.
function installSkill(stack, skillsDir, label) {
  const source = path.join(skillsRoot, stack.skill);
  const destDir = path.join(skillsDir, stack.skill);
  // Destino = carpeta fuente (`-w` o `-t` dentro de este repo): borrarla antes de copiar dejaría el paquete sin skill
  if (path.resolve(destDir) === path.resolve(source)) {
    console.log(`  ${colors.dim}${destDir} es la carpeta fuente de la skill: no se toca.${colors.reset}`);
    return true;
  }
  const isUpdate = fs.existsSync(destDir);
  // Solo se borra una instalación previa de la skill, nunca otra carpeta
  if (isUpdate && fs.readdirSync(destDir).length > 0 && !isOwnInstall(destDir)) {
    console.error(`${colors.red}✖ ${destDir} no está vacía y no es una instalación de la skill: no se toca.${colors.reset}`);
    return false;
  }
  track(destDir);

  // La skill cambió de nombre: la carpeta con el nombre anterior quedaría duplicada al lado
  const oldDir = stack.oldSkill && path.join(skillsDir, stack.oldSkill);
  if (oldDir && isOwnInstall(oldDir)) {
    if (!opts.dryRun) fs.rmSync(oldDir, { recursive: true, force: true });
    console.log(`  ${colors.dim}${opts.dryRun ? '[dry-run] Quitar' : 'Quitada'} la carpeta con el nombre anterior: ${oldDir}${colors.reset}`);
  }

  if (sameFolder(source, destDir)) {
    recordFolder(destDir);
    console.log(`  ${colors.dim}${stack.skill} sin cambios: ${label}${colors.reset}`);
    return true;
  }
  if (opts.dryRun) {
    console.log(`${colors.dim}[dry-run] ${isUpdate ? 'Actualizar' : 'Instalar'} ${stack.skill} en ${destDir}${colors.reset}`);
    return true;
  }
  // Limpia la carpeta previa para evitar archivos huérfanos si se renombra alguna referencia
  if (isUpdate) {
    let kept;
    try {
      kept = keepEditedFolder(destDir);
    } catch (err) {
      logWarn(`${destDir} tiene cambios tuyos y no se pudieron copiar (${err.code ?? err.message}): no se actualizó`);
      carryFolder(destDir);
      return true;
    }
    if (kept) logWarn(`${destDir} tenía cambios tuyos: quedó una copia en ${kept}`);
    fs.rmSync(destDir, { recursive: true, force: true });
  }
  copyFolderRecursive(source, destDir);
  recordFolder(destDir);
  logOk(`${stack.skill} v${pkgVersion} ${isUpdate ? 'actualizada' : 'instalada'}: ${label} ${colors.dim}${destDir}${colors.reset}`);
  return true;
}

const BRIDGES = [
  { file: 'AGENTS.md', desc: 'Codex / Copilot / Universal' },
  { file: 'CLAUDE.md', desc: 'Claude Code' },
  { file: '.cursorrules', desc: 'Cursor / Windsurf' },
];

// Archivos puente del repo. Con más de un stack en el mismo repo, van uno debajo del otro.
function copyBridgeFiles(projectRoot, stackKeys) {
  console.log(`\n${colors.bold}${colors.cyan}Archivos puente en el proyecto:${colors.reset} ${colors.dim}${projectRoot}${colors.reset}`);
  for (const bridge of BRIDGES) {
    const destFile = path.join(projectRoot, bridge.file);
    if (isLinkedRepoPath(projectRoot, destFile)) continue;
    // Un archivo propio del proyecto (sin el nombre de la skill) no se pisa
    if (fs.existsSync(destFile) && !OWN_SKILL_NAMES.some((name) => fs.readFileSync(destFile, 'utf8').includes(name))) {
      logWarn(`${bridge.file} ya existe y no es de la skill: no se reemplazó`);
      continue;
    }
    const content = stackKeys
      .map((key) => fs.readFileSync(path.join(templatesRoot, key, bridge.file), 'utf8').trimEnd())
      .join('\n\n---\n\n');
    const before = fs.existsSync(destFile) ? fs.readFileSync(destFile, 'utf8') : null;
    if (!writeOwned(destFile, `${content}\n`) || before === `${content}\n`) continue;
    if (opts.dryRun) console.log(`${colors.dim}[dry-run] Escribir ${bridge.file} (${bridge.desc})${colors.reset}`);
    else logOk(`${colors.bold}${bridge.file}${colors.reset} (${colors.dim}${bridge.desc}${colors.reset})`);
  }
}

// Archivos y carpetas de IA/agentes que nunca se commitean en los proyectos (§13.9 de develop-back,
// §10.9 de develop-front)
const AI_GITIGNORE_ENTRIES = [
  '.claude/',
  '.agents/',
  '.cursor/',
  '.gemini/',
  '.codex/',
  '.windsurf/',
  '.clinerules/',
  '.opencode/',
  '.aider*',
  ...Object.values(STACKS).map((stack) => `skills/${stack.skill}/`),
  'CLAUDE.md',
  'CLAUDE.local.md',
  'AGENTS.md',
  'GEMINI.md',
  '.cursorrules',
  '.windsurfrules',
  '.github/copilot-instructions.md',
  '.mcp.json',
  'graphify-out/',
  // Documentos de tarea (ODD, igual que gentle-ai). Lecciones y briefs por nombre: otros .md de `tasks/` son
  // del repo y no se esconden
  'odd/tasks/',
  'tasks/todo.md', // formato anterior (4.0.33 y antes): un plan en curso no se commitea por error
  'tasks/lessons.md',
  'tasks/brief-*.md',
];
const AI_GITIGNORE_HEADER = `# IA / agentes (${PKG_NAME})`;

function ensureAiGitignore(projectRoot, extraEntries = []) {
  const gitignorePath = path.join(projectRoot, '.gitignore');
  if (isLinkedRepoPath(projectRoot, gitignorePath)) return;
  const hasGitignore = fs.existsSync(gitignorePath);
  if (!hasGitignore && !fs.existsSync(path.join(projectRoot, '.git'))) return;

  const current = hasGitignore ? fs.readFileSync(gitignorePath, 'utf8') : '';
  const existing = new Set(current.split(/\r?\n/).map((line) => line.trim()));
  // Una entrada que el repo niega (`!odd/tasks/`, `!/odd/tasks`) no se agrega: abajo de la negación la volvería
  // a ignorar. Se compara sin la barra inicial ni la final.
  const bare = (entry) => entry.replace(/^\/|\/$/g, '');
  const negated = new Set([...existing].filter((line) => line.startsWith('!')).map((line) => bare(line.slice(1))));
  // `odd/tasks/` que el repo ya versiona (equipos con gentle-ai): ignorarla escondería los documentos nuevos
  const versioned = (entry) => entry === 'odd/tasks/'
    && spawnSync('git', ['ls-files', '--', entry], { cwd: projectRoot, encoding: 'utf8' }).stdout?.trim(); // NOSONAR: git del PATH, como getRepoRoot
  const missing = [...AI_GITIGNORE_ENTRIES, ...extraEntries].filter((entry) => !existing.has(entry) && !negated.has(bare(entry)) && !versioned(entry));
  if (missing.length === 0) return;

  if (opts.dryRun) {
    console.log(`${colors.dim}[dry-run] Agregar a .gitignore: ${missing.join(', ')}${colors.reset}`);
    return;
  }

  const lines = existing.has(AI_GITIGNORE_HEADER) ? missing : [AI_GITIGNORE_HEADER, ...missing];
  // Bloque nuevo: separado por una línea en blanco. Bloque existente: se continúa debajo.
  const gap = existing.has(AI_GITIGNORE_HEADER) ? '' : '\n';
  let prefix = '';
  if (current !== '') prefix = current.endsWith('\n') ? gap : `\n${gap}`;
  writeFileSafe(gitignorePath, `${current}${prefix}${lines.join('\n')}\n`);
  console.log(`\n  ${colors.green}✔${colors.reset} .gitignore: ${missing.length} entradas de IA agregadas`);
  console.log(`  ${colors.dim}Si alguno ya estaba commiteado, sacarlo del índice con: git rm --cached <archivo>${colors.reset}`);
}

// Skill + puentes en la raíz del repo, solo de los stacks que el repo usa.
function installWorkspace(repoRoot, stackKeys) {
  const keys = stacksForRepo(repoRoot, stackKeys);
  if (keys.length === 0) {
    // Repo de un stack que no está instalado (un juego que antes se tomaba por backend): no queda sin skill en silencio
    const missing = stacksForRepo(repoRoot, STACK_KEYS);
    console.log(`  ${colors.dim}${repoRoot}: repo de ${missing.map((key) => STACKS[key].label).join(' + ')}, sin instalar. Sumarlo: install --stack ${missing.join(',')}${colors.reset}`);
    return;
  }
  for (const key of keys) {
    for (const [dir, label] of [[path.join(repoRoot, '.agents', 'skills'), 'repo (.agents/skills)'], [path.join(repoRoot, 'skills'), 'repo (skills/)']]) {
      if (!isLinkedRepoPath(repoRoot, path.join(dir, STACKS[key].skill))) installSkill(STACKS[key], dir, label);
    }
  }
  copyBridgeFiles(repoRoot, keys);
}

module.exports = { getRepoRoot, isOwnInstall, installSkill, installWorkspace, copyBridgeFiles, ensureAiGitignore };
