#!/usr/bin/env node

/**
 * Hook Stop de Claude Code de mrydex-ai: revisa lo que cambió en el turno contra las
 * reglas de la skill que más se violan. Solo en repos Angular (`@angular/core` en el `package.json`
 * de la raíz) y solo sobre líneas agregadas (`git diff HEAD`) y archivos nuevos: el código legacy
 * que no se editó no se toca, ni la carpeta de una API NestJS (`nest-cli.json`) del mismo repo. Si encuentra algo devuelve `{"decision":"block"}` con la lista, una
 * sola vez por turno (`stop_hook_active`). Sin hallazgos no imprime nada ni gasta tokens.
 *
 * Manual, otros agentes o CI: `node guard-rules.js --reporte` imprime los hallazgos y sale con 1.
 */

const fs = require('node:fs');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

// Windows busca un ejecutable primero en la carpeta actual, que puede ser un repo ajeno: así solo se usa el PATH
process.env.NoDefaultCurrentDirectoryInExePath = '1';

const EXTENSIONS = new Set(['.ts', '.html', '.scss']);
const IGNORED = /(^|\/)(node_modules|dist|\.angular|\.claude|\.agents|graphify-out)\//;
const LIMITS = { component: 200, html: 200, service: 250, scss: 150 };
const FORMS_MSG = 'usar Signal Forms (06)';

// Reglas por línea agregada: [extensiones, regex, mensaje, versión mínima de Angular, alcance]
// Alcance: 'app' no corre en una librería, 'lib' corre solo en una librería; sin alcance, siempre.
const LINE_RULES = [
  [['.ts'], /(^|[^\w.])effect\s*\(/, 'effect(): computed / linkedSignal / resource, salvo las excepciones de 02 §2.7'],
  [['.ts'], /new\s+BehaviorSubject\b/, 'BehaviorSubject como estado: usar signal (02)'],
  [['.ts'], /\b(FormGroup|FormControl|FormBuilder|UntypedForm\w*|ReactiveFormsModule|FormsModule)\b/, `Reactive Forms / FormsModule: ${FORMS_MSG}`, 22],
  [['.ts'], /\b(ControlValueAccessor|NG_VALUE_ACCESSOR)\b/, 'ControlValueAccessor propio: usar FormValueControl / FormCheckboxControl (06 §6.9)', 22],
  [['.html'], /\[\(?ngModel\)?\]|\(ngModelChange\)|formControlName|\[formGroup\]/, `ngModel / Reactive Forms en el template: ${FORMS_MSG}`, 22],
  [['.html'], /\*ng(If|For|Switch)\b|\[ng(Class|Style)\]/, 'Directiva legacy: @if / @for / @switch y [class.x] / [style.x] (03)', 17],
  [['.ts'], /@(Input|Output)\s*\(/, '@Input / @Output: usar input() / output() (02)', 17],
  [['.html'], /\sstyle="/, 'style inline: va en el SCSS del componente con BEM (07)'],
  [['.html'], /class="(?:[^"]*\s)?(row|col(-(xs|sm|md|lg|xl))?-\d{1,2})(?=[\s"])/, 'Grilla utilitaria (row / col-*): BEM + CSS Grid en el SCSS (07)'],
  [['.scss'], /::ng-deep/, '::ng-deep: theming o clases globales con prefijo (07)'],
  [['.scss'], /\bfont-size:\s*[\d.]+px\b/, 'font-size en px: rem o token clamp() (07 §7.2)', 0, 'app'],
  [['.scss'], /(^|[\s:(,])[\d.]+rem\b/, 'rem en una librería: px, depende del html de cada app consumidora (07 §7.2)', 0, 'lib'],
  [['.scss'], /\bline-height:\s*[\d.]+px\b/, 'line-height en px: valor sin unidad (07 §7.2)'],
  [['.ts'], /standalone:\s*true/, 'standalone: true sobra desde v19', 19],
  [['.ts'], /ChangeDetectionStrategy\.OnPush/, 'OnPush es el default desde v22: no declararlo', 22],
  // Naming (02 §2.3)
  [['.html'], /\((?:click|dblclick|change|input|submit|keyup|keydown|blur|focus)\)="\s*(?!on[A-Z])[A-Za-z_$][\w$]*\(/, 'Handler de evento sin prefijo on: onClickGuardar() (02 §2.3)'],
  [['.ts'], /^\s*private\s+(?:static\s+)?(?:readonly\s+)?(?!_)[A-Za-z$][\w$]*\s*[=:(<;]/, 'Miembro private sin prefijo _ (02 §2.3)'],
  [['.html'], /(?:\{\{|[\])]="|@(?:if|for|switch|let)\b)(?:_|[^\n]*?(?<![\w$.'"-])_)[A-Za-z][\w$]*/, 'Miembro _privado leído en el template: lo que lee el template es protected (02 §2.3)'], // NOSONAR: corre sobre una línea de diff, de largo acotado
];

function git(args, cwd) {
  const result = spawnSync('git', args, { cwd, encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 }); // NOSONAR: usa el ejecutable del PATH del usuario a propósito
  return result.status === 0 ? result.stdout : '';
}

function angularMajor(root) {
  try {
    const pkg = JSON.parse(fs.readFileSync(path.join(root, 'package.json'), 'utf8'));
    const major = /(\d+)/.exec(pkg.dependencies?.['@angular/core'] ?? pkg.devDependencies?.['@angular/core'] ?? '');
    return major ? Number(major[1]) : null;
  } catch {
    return null;
  }
}

// { archivo: [{ line, text }] } con las líneas agregadas respecto de HEAD
function diffChanges(root) {
  const changes = {};
  let file = null;
  let line = 0;
  for (const row of git(['diff', 'HEAD', '-U0', '--no-color', '--no-ext-diff'], root).split('\n')) {
    if (row.startsWith('+++ ')) {
      file = row.startsWith('+++ b/') ? row.slice(6) : null;
      continue;
    }
    const hunk = /^@@ -\d+(?:,\d+)? \+(\d+)/.exec(row);
    if (hunk) {
      line = Number(hunk[1]);
      continue;
    }
    if (file && row.startsWith('+')) {
      changes[file] ??= [];
      changes[file].push({ line, text: row.slice(1) });
      line++;
    }
  }
  return changes;
}

// Las líneas agregadas más los archivos nuevos enteros
function addedLines(root) {
  const changes = diffChanges(root);
  const untracked = git(['ls-files', '--others', '--exclude-standard'], root).split('\n').filter(Boolean);
  for (const name of untracked) {
    if (!EXTENSIONS.has(path.extname(name)) || IGNORED.test(name)) continue;
    try {
      changes[name] = fs.readFileSync(path.join(root, name), 'utf8').split(/\r?\n/).map((text, i) => ({ line: i + 1, text }));
    } catch {}
  }
  return { changes, untracked: new Set(untracked) };
}

// Carpetas de las librerías del workspace (`projectType: "library"` en angular.json). Una librería se
// renderiza dentro de apps cuyo html no controla: sus tamaños van en px y no en rem.
function libraryRoots(root) {
  try {
    const { projects = {} } = JSON.parse(fs.readFileSync(path.join(root, 'angular.json'), 'utf8'));
    return Object.values(projects)
      .filter((project) => project.projectType === 'library' && project.root)
      .map((project) => project.root.replaceAll('\\', '/').replace(/\/?$/, '/'));
  } catch {
    return [];
  }
}

// Archivo de una API NestJS dentro del workspace: entre su carpeta y la raíz aparece `nest-cli.json` antes
// que `angular.json`. Las reglas de Angular no le aplican (su `.ts` es backend).
function inNestProject(root, file) {
  for (let dir = path.dirname(file); ; dir = path.dirname(dir)) {
    if (fs.existsSync(path.join(root, dir, 'angular.json'))) return false;
    if (fs.existsSync(path.join(root, dir, 'nest-cli.json'))) return true;
    if (dir === '.') return false;
  }
}

const finding = (file, line, message) => `${file}:${line}: ${message}`;

function newFileFindings(file, repoUsesSuffixes) {
  const found = [];
  if (!repoUsesSuffixes && /\.(component|service|directive)\.ts$/.test(file)) found.push(finding(file, 1, 'Sufijo en el nombre: user-list.ts exporta UserList (01)'));
  if (/\/components\//.test(file) && !/(^|\/)shared\/components\//.test(file)) found.push(finding(file, 1, 'Carpeta components/ fuera de shared/: anidar en la carpeta del padre (01)'));
  return found;
}

function ruleApplies([exts, regex, , minMajor = 0, only], { ext, angular, scope }, text) {
  return exts.includes(ext) && angular >= minMajor && (!only || only === scope) && regex.test(text);
}

function lineFindings(file, lines, context) {
  const found = [];
  for (const { line, text } of lines) {
    for (const rule of LINE_RULES) {
      if (ruleApplies(rule, context, text)) found.push(finding(file, line, rule[2]));
    }
  }
  return found;
}

function sizeLimit(ext, content) {
  if (ext === '.html') return LIMITS.html;
  if (ext === '.scss') return LIMITS.scss;
  if (/@Component\(/.test(content)) return LIMITS.component;
  return /@(Injectable|Service)\(/.test(content) ? LIMITS.service : null;
}

// Tamaño del archivo completo, solo si se tocó
function sizeFindings(root, file, ext) {
  let content;
  try {
    content = fs.readFileSync(path.join(root, file), 'utf8');
  } catch {
    return [];
  }
  const total = content.split(/\r?\n/).length;
  const limit = sizeLimit(ext, content);
  return limit && total > limit ? [finding(file, total, `${total} líneas, máximo ${limit}: dividir por responsabilidad (01 §1.4)`)] : [];
}

function review(root, angular) {
  const libraries = libraryRoots(root);
  const { changes, untracked } = addedLines(root);
  // Repo que ya usa sufijos: se respeta su convención (SKILL.md, "Versión y forma del repo")
  const repoUsesSuffixes = /\.(component|service)\.ts$/m.test(git(['ls-files', '*.component.ts', '*.service.ts'], root));

  return Object.entries(changes)
    .filter(([file]) => EXTENSIONS.has(path.extname(file)) && !IGNORED.test(file) && !inNestProject(root, file))
    .flatMap(([file, lines]) => {
      const ext = path.extname(file);
      const scope = libraries.some((library) => file.startsWith(library)) ? 'lib' : 'app';
      return [
        ...(untracked.has(file) ? newFileFindings(file, repoUsesSuffixes) : []),
        ...lineFindings(file, lines, { ext, angular, scope }),
        ...sizeFindings(root, file, ext),
      ];
    });
}

function readEvent() {
  try {
    return JSON.parse(fs.readFileSync(0, 'utf8') || '{}');
  } catch {
    return {};
  }
}

const reportMode = process.argv.includes('--reporte');
const event = reportMode ? {} : readEvent();
const root = git(['rev-parse', '--show-toplevel'], event.cwd || process.cwd()).trim();
const angular = root ? angularMajor(root) : null;
if (angular === null) process.exit(0);

const findings = review(root, angular);

if (reportMode) {
  console.log(findings.length ? findings.join('\n') : 'Sin hallazgos.');
  process.exit(findings.length ? 1 : 0);
}

if (findings.length && !event.stop_hook_active) {
  const reason = [
    'guard-rules (develop-front): el cambio rompe reglas de la skill.',
    ...findings,
    'Corregí cada uno. Si alguno es una excepción que pidió el usuario o una convención que el repo ya tenía, decilo en la respuesta final.',
  ].join('\n');
  process.stdout.write(JSON.stringify({ decision: 'block', reason }));
}
