#!/usr/bin/env node

/**
 * Chequeo del paquete. Sin argumentos revisa lo local: links y anclas de los .md, referencias `§N.M`,
 * índice de cada SKILL.md, versión y subagentes citados. Con `--online` suma GitHub: cada skill externa
 * que instala el paquete existe en su repo y no es un envoltorio que delega en otra skill que no se
 * instala (así se rompió `grill-me`). Sale con 1 si algo falla. Uso: `npm test` o `node bin/check.js --online`.
 */

const fs = require('node:fs');
const path = require('node:path');
const { STACKS } = require('../lib/stacks');
const { mergeSkillLists } = require('../lib/external-skills');

const root = path.join(__dirname, '..');
const read = (file) => fs.readFileSync(file, 'utf8');
const rel = (file) => path.relative(root, file).replaceAll('\\', '/');
const failures = [];
let checks = 0;
const check = (ok, message) => { checks++; if (!ok) failures.push(message); };

function walk(dir, ext) {
  return fs.readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) return walk(full, ext);
    return full.endsWith(ext) ? [full] : [];
  });
}

const stripCode = (text) => text.replace(/```[\s\S]*?```/g, '');
// Mismo slug que GitHub para los encabezados
const slug = (heading) => heading.trim().toLowerCase().replace(/[`*_]/g, '').replace(/[^\p{L}\p{N}\- ]/gu, '').replaceAll(' ', '-');
const headings = (file) => stripCode(read(file)).split(/\r?\n/).filter((line) => /^#{1,6} /.test(line)).map((line) => line.replace(/^#+/, '').trim());
const sectionsOf = (files) => new Set(files.flatMap(headings).map((heading) => /^(?:§\s*)?(\d+(?:\.\d+)*)\.?\s/.exec(heading)?.[1]).filter(Boolean));

// Una skill por stack: sus .md, sus secciones numeradas y sus templates
const skills = Object.values(STACKS).map((stack) => {
  const dir = path.join(root, 'skills', stack.skill);
  const docs = walk(dir, '.md');
  return { name: stack.skill, dir, docs, sections: sectionsOf(docs), templates: walk(path.join(root, 'templates', stack.key), '') };
});
const rootDocs = [path.join(root, 'README.md'), path.join(root, 'FUENTES.md'), path.join(root, 'FUNCIONAMIENTO.md')];
const code = ['bin', 'lib', 'hooks'].flatMap((dir) => walk(path.join(root, dir), '.js')).filter((file) => file !== __filename);

// 1. Links relativos y anclas
for (const file of [...skills.flatMap((skill) => skill.docs), ...rootDocs]) {
  for (const [, target] of stripCode(read(file)).matchAll(/\[[^[\]]*\]\(([^)\s]+)\)/g)) {
    if (/^(https?:|mailto:)/.test(target)) continue;
    const [filePart, anchor] = target.split('#');
    const dest = filePart ? path.join(path.dirname(file), filePart) : file;
    check(fs.existsSync(dest), `${rel(file)}: link roto ${target}`);
    if (anchor && !/^L\d+/.test(anchor) && fs.existsSync(dest) && dest.endsWith('.md')) {
      check(headings(dest).map(slug).includes(anchor), `${rel(file)}: ancla rota ${target}`);
    }
  }
}

// 2. `§N.M` apunta a un encabezado numerado (`§08` nombra un archivo, no una sección). Los .md y templates
// de una skill se revisan contra ella; una skill cita secciones de la otra a propósito ("skill front
// §10.14"), y el código y los .md de la raíz hablan de las dos: ahí vale cualquiera.
const knownIn = (sections, number) => sections.has(number) || [...sections].some((section) => section.startsWith(`${number}.`));
function checkSections(files, own) {
  for (const file of files) {
    for (const [, number] of read(file).matchAll(/§\s?(\d+(?:\.\d+)+)\b/g)) {
      check(own.some((skill) => knownIn(skill.sections, number)), `${rel(file)}: §${number} no existe`);
    }
  }
}
for (const skill of skills) checkSections([...skill.docs, ...skill.templates], [skill, ...skills.filter((other) => other !== skill)]);
checkSections([...rootDocs, ...code], skills);

// 3. Cada SKILL.md lista sus referencias y su versión es la del paquete
const { version } = JSON.parse(read(path.join(root, 'package.json')));
for (const skill of skills) {
  const text = read(path.join(skill.dir, 'SKILL.md'));
  for (const file of fs.readdirSync(path.join(skill.dir, 'references'))) check(text.includes(file), `${skill.name}/SKILL.md no lista references/${file}`);
  const escapedVersion = version.replaceAll('.', String.raw`\.`);
  check(new RegExp(String.raw`version:\s*"?${escapedVersion}`).test(text), `${skill.name}/SKILL.md no tiene la versión ${version}`);
}

// 4. Archivos de referencia nombrados en templates (de su skill) y en código (de alguna)
const hasReference = (list, name) => list.some((skill) => fs.existsSync(path.join(skill.dir, 'references', name)));
for (const [files, own] of [...skills.map((skill) => [skill.templates, [skill]]), [code, skills]]) {
  for (const file of files) {
    for (const [, name] of read(file).matchAll(/references\/([0-9a-z-]+\.md)/g)) check(hasReference(own, name), `${rel(file)}: references/${name} no existe`);
  }
}

// 5. Subagentes citados están definidos
const defined = new Set([...read(path.join(root, 'lib', 'roles.js')).matchAll(/^\s{4}name: '([a-z0-9-]+)'/gm)].map((match) => match[1]));
for (const file of [...skills.flatMap((skill) => skill.docs), ...rootDocs, ...code]) {
  for (const [, name] of read(file).matchAll(/`((?:investigador|ejecutor|revisor|auditor|migrador|generador|operador)[a-z0-9_-]*)`/g)) {
    check(defined.has(name.replaceAll('_', '-')), `${rel(file)}: subagente \`${name}\` no está definido`);
  }
}

// 6. --online: las skills externas existen y no delegan en una que no se instala
// Cada función devuelve sus resultados `{ ok, message }` sin llamar a `check`: así los pedidos corren en
// paralelo y los mensajes salen en el mismo orden de siempre.
async function checkWrapper(repo, name, item, names) {
  // SKILL.md mínimo: suele ser un envoltorio que llama a otra skill
  const text = await (await fetch(`https://raw.githubusercontent.com/${repo}/HEAD/${item.path}`)).text();
  const target = /Skill tool with ["'`]([a-z0-9-]+)["'`]/.exec(text)?.[1];
  return { ok: !target || names.includes(target), message: `${repo}: ${name} delega en ${target}, que no se instala` };
}

async function checkExternalSkill(repo, name, names, byName) {
  const item = byName.get(name);
  const results = [{ ok: Boolean(item), message: `${repo}: la skill ${name} ya no existe` }];
  if (item && item.size < 400) results.push(await checkWrapper(repo, name, item, names));
  return results;
}

async function checkExternalRepo({ repo, skills: names }) {
  // Sin token la API da 60 pedidos por hora por IP: con GITHUB_TOKEN, 5000
  const headers = { 'User-Agent': 'skills-check', ...(process.env.GITHUB_TOKEN && { Authorization: `Bearer ${process.env.GITHUB_TOKEN}` }) };
  const response = await fetch(`https://api.github.com/repos/${repo}/git/trees/HEAD?recursive=1`, { headers });
  if (!response.ok) {
    const limited = response.headers.get('x-ratelimit-remaining') === '0';
    const reset = new Date(Number(response.headers.get('x-ratelimit-reset')) * 1000).toLocaleTimeString();
    return [{
      ok: false,
      message: limited
        ? `${repo}: sin verificar, límite de la API de GitHub agotado hasta las ${reset} (o definir GITHUB_TOKEN)`
        : `${repo}: GitHub respondió ${response.status}`,
    }];
  }
  const files = (await response.json()).tree.filter((item) => /(^|\/)SKILL\.md$/.test(item.path));
  const byName = new Map(files.map((item) => [path.posix.basename(path.posix.dirname(item.path)), item]));
  const perSkill = await Promise.all(names.filter((name) => name !== '*').map((name) => checkExternalSkill(repo, name, names, byName)));
  return perSkill.flat();
}

async function online() {
  const perRepo = await Promise.all(mergeSkillLists(Object.values(STACKS).map((stack) => stack.external)).map(checkExternalRepo));
  for (const { ok, message } of perRepo.flat()) check(ok, message);
}

async function main() {
  try {
    if (process.argv.includes('--online')) await online();
    for (const failure of failures) console.log(`✗ ${failure}`);
    console.log(`check: ${checks - failures.length}/${checks} OK`);
    process.exit(failures.length ? 1 : 0);
  } catch (error) {
    console.error(error);
    process.exit(1);
  }
}

main(); // NOSONAR: CommonJS no admite await de nivel superior
