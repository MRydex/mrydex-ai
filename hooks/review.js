#!/usr/bin/env node

/**
 * Revisión con evidencia de mrydex-ai. Ata una revisión al cambio exacto (hash del diff) y deja un recibo:
 * qué riesgo tenía, qué lentes (subagentes) lo miraron, qué comandos corrieron y con qué resultado.
 * Si el código cambia después de congelarlo, el recibo no sale: hay que revisar de nuevo.
 *
 *   assess    riesgo del cambio actual (passive | medium | high). Solo lectura
 *   start     congela el cambio y lista los lentes a correr (--fresh descarta la revisión abierta)
 *   run -- <comando>   corre build o tests y ata el resultado al cambio
 *   record --lens <nombre> --verdict ok|hallazgos [--summary "..."]
 *   approve   escribe el recibo si no falta nada
 *   status    en qué paso está
 *   mode on|off|status
 *   hook-start | hook-stop   hooks SessionStart y Stop de Claude Code
 *
 * Opciones: --cwd <repo>, --base-ref <ref> (revisa <ref>..HEAD en vez del working tree),
 * --escalate-item <1-6> --escalate-reason "<texto>", --json.
 *
 * Un recibo nunca autoriza commit, push ni PR. Archivo suelto a propósito: se copia a ~/.mrydex-ai/ y a
 * los hooks de Claude Code, así que no importa nada de lib/. Las reglas de riesgo nombran rutas de los
 * dos stacks en una sola lista.
 */

const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const crypto = require('node:crypto');
const { spawnSync } = require('node:child_process');

const HOME = process.env.MRYDEX_AI_HOME || path.join(os.homedir(), '.mrydex-ai');
const REVIEWS = path.join(HOME, 'reviews');
const EMPTY_TREE = '4b825dc642cb6eb9a060e54bf8d69288fbee4904';
const MAX_LINES = 400;
const REFUTER = 'refutador';
// Ítems de alto riesgo que un agente puede citar para subir el riesgo (`--escalate-item`)
const ITEMS = ['datos o efectos irreversibles', 'seguridad', 'contratos que consumen otros', 'concurrencia', 'entrega o entorno', 'ningún test lo detectaría'];
const ITEM_HELP = ITEMS.map((text, index) => `${index + 1} ${text}`).join(', ');

// Ruta de solo documentación: no se revisa
const PASSIVE = /\.(md|mdx|rst|adoc|png|jpe?g|gif|svg|webp)$|(^|\/)(LICENSE|CHANGELOG)[^/]*$/i;
// Alto riesgo por ruta: `words` (palabras del nombre, separando camelCase) o `path`. `lens`: el
// especialista que lo revisa; `stack`: solo si ese stack está instalado; `skip`: rutas donde la palabra
// es otra cosa (design tokens). Un interceptor o un guard cuentan por su nombre (auth, token), no por
// serlo: los hay de spinner o de logging, y `Guard.cs` suele ser validación de argumentos.
// Archivos de entrega o entorno (una alternativa por pieza, para que cada una se lea sola)
const DELIVERY_FILES = [
  String.raw`\.env[^/]*`,
  'dockerfile[^/]*',
  'docker-compose[^/]*',
  String.raw`azure-pipelines[^/]*\.ya?ml`,
  String.raw`appsettings[^/]*\.json`,
  String.raw`environment[^/]*\.ts`,
  String.raw`[^/]*\.csproj`,
  String.raw`directory\.(build|packages)\.props`,
  String.raw`package\.json`,
  String.raw`nuget\.config`,
  String.raw`angular\.json`,
];
const DELIVERY_PARTS = [
  String.raw`(^|\/)(${DELIVERY_FILES.join('|')})$`,
  String.raw`(^|\/)\.github\/workflows\/`,
];
const DELIVERY = new RegExp(DELIVERY_PARTS.join('|'), 'i');
const RULES = [
  { code: 'seguridad', lens: 'revisor-auth', notOnly: 'game', words: ['auth', 'authentication', 'authorization', 'authorize', 'login', 'jwt', 'oauth', 'oidc', 'password', 'passwords', 'secret', 'secrets', 'credential', 'credentials', 'crypto', 'cryptography', 'permission', 'permissions', 'cors', 'ldap', 'identity', 'token', 'tokens'], path: /\.guard\.ts$/i, skip: /\.s?css$|design[-_]?tokens/i },
  { code: 'datos', lens: 'auditor-sql', stack: 'back', words: ['migration', 'migrations'], path: /\.sql$/i },
  { code: 'contrato', lens: 'auditor-contrato-api', notOnly: 'game', words: ['controller', 'controllers', 'dto', 'dtos', 'contract', 'contracts', 'request', 'response', 'openapi', 'swagger'], path: /\.proto$|public-api\.ts$/i },
  { code: 'entrega', path: DELIVERY },
];
const CONCURRENCY = /\block\s*\(|\b(SemaphoreSlim|Interlocked\.|Parallel\.|Task\.WhenAll|Task\.Run|ConcurrentDictionary|Mutex|new Worker)\b/;
// Líneas agregadas que abren o cierran una puerta, aunque el archivo no se llame auth
const SECURITY = /\[AllowAnonymous|\[Authorize|IgnoreAntiforgeryToken|DisableCors|ServerCertificateCustomValidationCallback|bypassSecurityTrust|\binnerHTML\b/;
// Un archivo sin trackear más grande que esto entra al hash por tamaño y fecha, sin leerlo
const MAX_READ = 5 * 1024 * 1024;

class Refusal extends Error {}
const refuse = (message) => { throw new Refusal(message); };
const sha = (content) => crypto.createHash('sha256').update(content).digest('hex');
const readJson = (file, fallback = null) => {
  try {
    return JSON.parse(fs.readFileSync(file, 'utf8'));
  } catch {
    return fallback;
  }
};
// Escritura atómica: quien lee nunca encuentra el archivo a medio escribir
function writeJson(file, data) {
  fs.mkdirSync(path.dirname(file), { recursive: true });
  const temp = `${file}.${process.pid}.tmp`;
  fs.writeFileSync(temp, `${JSON.stringify(data, null, 2)}\n`);
  fs.renameSync(temp, file);
}

// Cambia la transacción bajo un candado: los lentes corren en paralelo y sus `record` llegan juntos,
// a veces mientras un `run` largo sigue corriendo. Se relee el archivo adentro para no pisar lo del otro.
function updateTx(txPath, candidate, change) {
  const lock = `${txPath}.lock`;
  for (let attempt = 0; ; attempt += 1) {
    try {
      fs.mkdirSync(lock);
      break;
    } catch (err) {
      const stale = err.code === 'EEXIST' && Date.now() - (fs.statSync(lock, { throwIfNoEntry: false })?.mtimeMs ?? 0) > 10000;
      if (stale) fs.rmSync(lock, { recursive: true, force: true }); // quedó de un proceso que murió
      else if (err.code !== 'EEXIST' || attempt > 200) throw err;
      else Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, 25);
    }
  }
  try {
    const tx = readJson(txPath);
    if (tx?.candidate !== candidate) refuse('la revisión abierta cambió mientras tanto: correr status');
    change(tx);
    writeJson(txPath, tx);
    return tx;
  } finally {
    fs.rmSync(lock, { recursive: true, force: true });
  }
}

// Windows busca un ejecutable primero en la carpeta actual, que puede ser un repo ajeno: git, solo el del PATH.
// La variable se lee en este proceso al lanzar (pasarla en `env` no alcanza) y se repone después: `run -- gradlew
// test` usa a propósito un script de esa carpeta.
function git(cwd, args, encoding = 'utf8') {
  const previous = process.env.NoDefaultCurrentDirectoryInExePath;
  process.env.NoDefaultCurrentDirectoryInExePath = '1';
  let result;
  try {
    result = spawnSync('git', ['-c', 'core.quotepath=off', ...args], { cwd, encoding, maxBuffer: 512 * 1024 * 1024 }); // NOSONAR: usa el git del PATH del usuario a propósito
  } finally {
    if (previous === undefined) delete process.env.NoDefaultCurrentDirectoryInExePath;
    else process.env.NoDefaultCurrentDirectoryInExePath = previous;
  }
  return result.status === 0 ? result.stdout : null;
}
const repoRoot = (cwd) => git(cwd, ['rev-parse', '--show-toplevel'])?.trim() || null;
const repoDir = (root) => path.join(REVIEWS, sha(root.replaceAll('\\', '/').toLowerCase()).slice(0, 12));
const isEnabled = () => readJson(path.join(REVIEWS, 'mode.json'))?.enabled !== false;

// El cambio a revisar: el working tree contra HEAD (con los archivos sin trackear), o <base>..HEAD.
// `id` es el hash de ese contenido exacto; null si no hay cambios.
function readCandidate(root, baseRef) {
  const head = git(root, ['rev-parse', 'HEAD'])?.trim() || null;
  const base = resolveBase(root, baseRef);
  const range = base ? [base, 'HEAD'] : [head ?? EMPTY_TREE];
  const diff = git(root, ['diff', '--binary', '--no-renames', ...range], 'buffer');
  if (diff === null) refuse('git diff falló: no se pudo leer el cambio');
  const hash = crypto.createHash('sha256').update(`${head}\0${base ?? ''}\0`).update(diff);
  const files = changedFiles(root, range);
  const added = addedCodeLines(diff);
  if (!base) {
    for (const file of (git(root, ['ls-files', '--others', '--exclude-standard']) ?? '').split('\n').filter(Boolean)) {
      addUntracked(root, file, hash, files, added);
    }
  }
  return { id: files.length ? hash.digest('hex') : null, head, base, files, added: added.join('\n') };
}

function resolveBase(root, baseRef) {
  if (!baseRef) return null;
  const base = git(root, ['rev-parse', '--verify', `${baseRef}^{commit}`])?.trim();
  if (!base) refuse(`--base-ref: ${baseRef} no es un commit de este repo`);
  return base;
}

function changedFiles(root, range) {
  return (git(root, ['diff', '--numstat', '--no-renames', ...range]) ?? '').split('\n').filter(Boolean).map((line) => {
    const [added, deleted, ...name] = line.split('\t');
    return { path: name.join('\t'), lines: (Number(added) || 0) + (Number(deleted) || 0) };
  });
}

// Líneas agregadas en archivos de código (las de documentación no cuentan para el riesgo)
function addedCodeLines(diff) {
  const added = [];
  let inCode = false;
  for (const line of diff.toString('utf8').split('\n')) {
    const header = /^\+\+\+ (?:b\/(.*)|\/dev\/null)$/.exec(line);
    if (header) inCode = Boolean(header[1]) && !PASSIVE.test(header[1]);
    else if (inCode && line.startsWith('+')) added.push(line);
  }
  return added;
}

// Un archivo sin trackear entra al hash, a la lista de archivos y (si es código) a las líneas agregadas
function addUntracked(root, file, hash, files, added) {
  const full = path.join(root, file);
  const stat = fs.statSync(full, { throwIfNoEntry: false });
  if (!stat) return; // se borró mientras se leía
  hash.update(`\0${file}\0`);
  // Un repo anidado (carpeta) o un archivo enorme: cuenta por nombre, tamaño y fecha
  const readable = stat.isFile() && stat.size <= MAX_READ;
  const content = readable ? fs.readFileSync(full) : Buffer.from(`${stat.size}:${stat.mtimeMs}`);
  hash.update(content);
  const text = !readable || content.includes(0) ? '' : content.toString('utf8');
  files.push({ path: file, lines: text.split('\n').length - (text.endsWith('\n') || !text ? 1 : 0) });
  if (!PASSIVE.test(file)) added.push(text);
}

const wordsOf = (file) => file.replace(/([a-z0-9])([A-Z])/g, '$1 $2').toLowerCase().split(/[^a-z0-9]+/);

// Riesgo del cambio y lentes que le tocan. Determinista: mismas rutas y líneas, mismo resultado.
function ruleHits(rule, file) {
  return !rule.skip?.test(file) && (rule.path?.test(file) || wordsOf(file).some((word) => rule.words?.includes(word)));
}

// `notOnly`: con solo ese stack instalado, el especialista no está
const lensOf = (rule, stacks) => {
  const missing = (rule.stack && !stacks.includes(rule.stack)) || (rule.notOnly && stacks.length === 1 && stacks[0] === rule.notOnly);
  return rule.lens && !missing ? rule.lens : 'revisor-riesgo';
};

// Una razón por regla de ruta, con el lente que le toca
function addRuleReasons(code, stacks, reasons, lenses) {
  for (const rule of RULES) {
    const hit = code.find((file) => ruleHits(rule, file.path));
    if (!hit) continue;
    reasons.push({ code: rule.code, path: hit.path });
    lenses.add(lensOf(rule, stacks));
  }
}

// Razones que salen del contenido del diff, del tamaño o del pedido del agente
function addContentReasons(candidate, code, stacks, escalation, reasons, lenses) {
  const codeLines = code.reduce((sum, file) => sum + file.lines, 0);
  if (!reasons.some((reason) => reason.code === 'seguridad') && SECURITY.test(candidate.added)) {
    reasons.push({ code: 'seguridad', detail: 'el diff toca un atributo o una API de seguridad' });
    lenses.add(lensOf(RULES.find((rule) => rule.code === 'seguridad'), stacks));
  }
  if (CONCURRENCY.test(candidate.added)) reasons.push({ code: 'concurrencia' });
  if (codeLines > MAX_LINES) reasons.push({ code: 'tamano', detail: `${codeLines} líneas de código` });
  if (escalation) reasons.push({ code: 'escalado_por_agente', detail: `${ITEMS[escalation.item - 1]}: ${escalation.reason}` });
  if (reasons.some((reason) => ['concurrencia', 'tamano', 'escalado_por_agente'].includes(reason.code))) lenses.add('revisor-riesgo');
}

function dueReason(candidate, risk, consumed) {
  if (!isEnabled()) return 'disabled';
  if (!candidate.id) return 'no_changes';
  if (consumed) return 'already_reviewed';
  if (risk === 'high') return 'high_risk';
  if (risk === 'passive') return 'passive';
  return 'medium_risk_optional';
}

function assess(root, candidate, escalation) {
  const stacks = readJson(path.join(HOME, 'state.json'))?.stacks ?? [];
  const code = candidate.files.filter((file) => !PASSIVE.test(file.path));
  const reasons = [];
  const lenses = new Set();
  addRuleReasons(code, stacks, reasons, lenses);
  const lines = candidate.files.reduce((sum, file) => sum + file.lines, 0);
  addContentReasons(candidate, code, stacks, escalation, reasons, lenses);

  let risk = 'medium';
  if (reasons.length) risk = 'high';
  else if (!code.length) risk = 'passive';
  const consumed = Boolean(candidate.id && fs.existsSync(path.join(repoDir(root), 'receipts', `${candidate.id}.json`)));
  const due = dueReason(candidate, risk, consumed);
  return {
    schema: 'mrydex-ai.review-assessment/v1',
    risk: candidate.id ? risk : 'none',
    reasons,
    changed_paths: candidate.files.length,
    changed_lines: lines,
    candidate: { id: candidate.id, base_ref: candidate.base, head: candidate.head, consumed },
    review_due: due === 'high_risk',
    review_due_reason: due,
    lenses: risk === 'passive' || !candidate.id ? [] : ['revisor-confiabilidad', ...(risk === 'high' ? lenses : [])],
  };
}

// Lentes con hallazgos, y si el refutador los confirmó
const lensFindings = (tx) => tx.lenses.filter((lens) => tx.results[lens]?.verdict === 'hallazgos');
const hasConfirmed = (tx) => lensFindings(tx).length > 0 && tx.results[REFUTER]?.verdict === 'hallazgos';
// Tope de correcciones seguidas con hallazgos confirmados: después decide la persona, no otra vuelta
const MAX_CORRECTIONS = 2;
const CHAIN_MS = 24 * 3600 * 1000;

// Qué le falta a la transacción para aprobarse
function missing(tx) {
  const out = tx.lenses.filter((lens) => !tx.results[lens]).map((lens) => `falta el lente ${lens}`);
  const findings = lensFindings(tx);
  if (findings.length && !tx.results[REFUTER]) out.push(`hay hallazgos (${findings.join(', ')}): falta el veredicto de ${REFUTER}`);
  else if (hasConfirmed(tx) && (tx.corrections ?? 0) >= MAX_CORRECTIONS) out.push(`hallazgos confirmados después de ${MAX_CORRECTIONS} correcciones: no seguir corrigiendo, informar al usuario lo que queda abierto`);
  else if (hasConfirmed(tx)) out.push('hallazgos confirmados: corregir el código y correr start de nuevo');
  const last = new Map(tx.checks.map((check) => [check.command, check]));
  for (const check of last.values()) if (check.exit !== 0) out.push(`falló (salida ${check.exit}): ${check.command}`);
  if (![...last.values()].some((check) => check.exit === 0)) out.push('falta una verificación que pase: run -- <build o tests>');
  return out;
}

function parse(argv) {
  const split = argv.indexOf('--');
  const own = split === -1 ? argv : argv.slice(0, split);
  const value = (flag) => {
    const index = own.indexOf(flag);
    if (index === -1) return null;
    if (index + 1 >= own.length) refuse(`${flag} necesita un valor`);
    return own[index + 1];
  };
  const item = value('--escalate-item');
  const reason = value('--escalate-reason');
  if (Boolean(item) !== Boolean(reason)) refuse('--escalate-item y --escalate-reason van juntos');
  if (item && !/^[1-6]$/.test(item)) refuse(`--escalate-item: del 1 al 6 (${ITEM_HELP})`);
  if (reason && (reason.includes('\n') || Buffer.byteLength(reason) > 500)) refuse('--escalate-reason: una línea de hasta 500 bytes');
  return {
    command: own[0],
    arg: own[1],
    cwd: path.resolve(value('--cwd') ?? process.cwd()),
    baseRef: value('--base-ref'),
    escalation: item ? { item: Number(item), reason } : null,
    json: own.includes('--json'),
    fresh: own.includes('--fresh'),
    lens: value('--lens')?.replaceAll('_', '-'),
    verdict: value('--verdict'),
    summary: value('--summary') ?? '',
    rest: split === -1 ? [] : argv.slice(split + 1),
  };
}

const short = (id) => id.slice(0, 12);
const ESCAPED_DQ = String.raw`\"`;
const ESCAPED_SQ = String.raw`'\''`;
const quoteArg = process.platform === 'win32'
  ? (arg) => (/[\s"&|<>^()%!;,=]|^$/.test(arg) ? `"${arg.replaceAll('"', ESCAPED_DQ)}"` : arg)
  : (arg) => (/[^\w@%+=:,./-]|^$/.test(arg) ? `'${arg.replaceAll("'", ESCAPED_SQ)}'` : arg);
const describe = (reason) => [reason.code, reason.path, reason.detail].filter(Boolean).join(': ');

// Transacción abierta del repo, y si sigue atada al cambio actual
function openTx(root) {
  const txPath = path.join(repoDir(root), 'tx.json');
  const tx = readJson(txPath);
  const current = tx ? readCandidate(root, tx.base) : null;
  return { txPath, tx, bound: Boolean(tx && current.id === tx.candidate) };
}
function boundTx(root) {
  const { txPath, tx, bound } = openTx(root);
  if (!tx) refuse('no hay una revisión abierta: correr start');
  if (!bound) refuse('el código cambió después de congelarlo: correr start de nuevo');
  return { txPath, tx };
}

const bullets = (lines) => lines.map((line) => `  - ${line}`).join('\n');

function cmdMode(args, print) {
  if (args.arg === 'on' || args.arg === 'off') writeJson(path.join(REVIEWS, 'mode.json'), { enabled: args.arg === 'on' });
  else if (args.arg && args.arg !== 'status') refuse('mode on | off | status');
  return print(`revisión con evidencia: ${isEnabled() ? 'activada' : 'desactivada'}`);
}

function cmdAssess(args, root, print) {
  const result = assess(root, readCandidate(root, args.baseRef), args.escalation);
  if (args.json) return print(JSON.stringify(result, null, 2));
  print(`riesgo: ${result.risk} (${result.changed_paths} archivos, ${result.changed_lines} líneas)`);
  for (const reason of result.reasons) print(`  - ${describe(reason)}`);
  const verdict = result.review_due ? `sí (${result.review_due_reason}); seguir con start` : `no (${result.review_due_reason})`;
  return print(`revisión: ${verdict}`);
}

// Repetir start sobre el mismo cambio devuelve la misma transacción
function assessForStart(root, args, old) {
  const candidate = readCandidate(root, args.baseRef ?? old?.base);
  const sameChange = old?.candidate === candidate.id;
  const result = assess(root, candidate, args.escalation ?? (sameChange ? old.escalation : null));
  return { candidate, result };
}

// Por qué start no abre nada (null si hay algo que revisar)
function startSkipMessage(candidate, result) {
  if (!candidate.id) return 'sin cambios: nada que revisar';
  if (result.candidate.consumed) return `este cambio ya tiene recibo (${short(candidate.id)})`;
  if (result.risk === 'passive') return 'solo documentación: no necesita revisión';
  return null;
}

// El cambio es otro: todos los lentes lo miran de nuevo. Un veredicto sobre el diff anterior no dice
// nada del código que sumó la corrección. `correction_of` deja el rastro en el recibo. `corrections`
// cuenta las vueltas que siguieron a hallazgos confirmados: un start repetido antes de los lentes no suma.
// Sale de la revisión que estaba abierta (`opened`), también con --fresh: descartarla no reinicia el tope.
// Una que quedó abierta hace más de un día no cuenta: era otro trabajo.
function newTx(root, args, candidate, result, old, opened) {
  const previous = opened && Date.now() - Date.parse(opened.started_at) < CHAIN_MS ? opened : null;
  return {
    candidate: candidate.id, repo: root, head: candidate.head, base: candidate.base, risk: result.risk, reasons: result.reasons,
    escalation: args.escalation,
    lenses: result.lenses,
    results: {}, checks: [], correction_of: old?.candidate ?? null,
    corrections: (previous?.corrections ?? 0) + (previous && previous.candidate !== candidate.id && hasConfirmed(previous) ? 1 : 0),
    started_at: new Date().toISOString(),
  };
}

function printFrozen(tx, print) {
  const round = tx.corrections ? ` · correcciones ${Math.min(tx.corrections, MAX_CORRECTIONS)} de ${MAX_CORRECTIONS}` : '';
  const correction = `${tx.correction_of ? ` · corrección de ${short(tx.correction_of)}` : ''}${round}`;
  print(`cambio congelado ${short(tx.candidate)} · riesgo ${tx.risk}${correction}`);
  for (const reason of tx.reasons) print(`  - ${describe(reason)}`);
  print(`lentes (un subagente cada uno, en paralelo, con el diff y el pedido): ${tx.lenses.join(', ')}`);
  return print('después: record por lente, run -- <build o tests>, approve');
}

function cmdStart(args, root, print) {
  const { txPath, tx: opened } = openTx(root);
  // --fresh descarta la revisión abierta (un comando mal escrito que quedó registrado como fallo)
  const old = args.fresh ? null : opened;
  const { candidate, result } = assessForStart(root, args, old);
  const skip = startSkipMessage(candidate, result);
  if (skip) return print(skip);
  let tx = old;
  if (old?.candidate !== candidate.id) {
    tx = newTx(root, args, candidate, result, old, opened);
    writeJson(txPath, tx);
  }
  if (args.json) return print(JSON.stringify(tx, null, 2));
  return printFrozen(tx, print);
}

function nextStep(tx, bound, pending) {
  if (!tx) return 'assess';
  if (!bound) return 'start';
  return pending.length ? pending[0] : 'approve';
}

function cmdStatus(args, root, print) {
  const { tx, bound } = openTx(root);
  const pending = tx && bound ? missing(tx) : [];
  const next = nextStep(tx, bound, pending);
  if (args.json) return print(JSON.stringify({ transaction: tx, bound, missing: pending, next }, null, 2));
  if (!tx) return print('sin revisión abierta. Siguiente: assess');
  print(`revisión ${short(tx.candidate)} · riesgo ${tx.risk} · ${bound ? 'atada al cambio actual' : 'el código cambió: correr start de nuevo'}`);
  for (const line of pending) print(`  - ${line}`);
  return print(`siguiente: ${next}`);
}

// El recibo guarda el comando que verificó el cambio, sin los valores con forma de secreto: argumentos
// (--api-key v, /p:Password=v), asignaciones (TOKEN=v, Password = v;), cabeceras (Authorization, X-Api-Key),
// usuario:clave y tokens de formato conocido. El nombre tiene que cerrar el argumento: --password-stdin o
// --secret-file no llevan un secreto. Un valor entre comillas se tapa hasta la comilla de cierre, o hasta el
// final si no cierra; uno sin comillas termina en el primer espacio.
// También la contraseña de -p en docker login y az login, de -p pegada en mysql, mysqldump y mysqladmin, de
// -P en sqlcmd, osql y bcp, y la clave y el valor de dotnet user-secrets set (redactByProgram).
// Es una reducción, no una garantía: -p valor en otro programa, o un secreto posicional de otro comando, no
// se reconocen (ahí -p suele ser un puerto o un proyecto). Dos comandos que solo difieren en el valor quedan
// con el mismo texto y cuentan como la misma verificación: vale la última corrida. Distinguirlos pediría
// guardar algo derivado del secreto.
const SECRET_NAME = '(?:api[-_]?key|password|pwd|token|secret)';
const SECRET_VALUE = String.raw`(\\?"(?:\\.|[^"\\])*(?:"|$)|'[^']*(?:'|$)|[^\s;&]*[^\s;&"'])`;
const ASSIGNED = String.raw`(\b\w*${SECRET_NAME}\s*=(?!=)\s*)`;
// Dentro de una cadena entre comillas dobles ("Server=a;Password=v 1;") el valor puede traer espacios: se
// tapa hasta el ; o la comilla. Las comillas se cuentan una sola vez, de izquierda a derecha.
const QUOTED_ASSIGNMENT = new RegExp(String.raw`${ASSIGNED}[^;&"'\\\s][^;"\\]*`, 'gi');
function redactQuotedAssignments(text) {
  let from = 0;
  let inside = false;
  return text.replace(QUOTED_ASSIGNMENT, (match, name, offset) => {
    if ((text.slice(from, offset).match(/(?<!\\)"/g) ?? []).length % 2 === 1) inside = !inside;
    from = offset;
    return inside ? `${name}***` : match;
  });
}
// Secretos que dependen del programa. La bandera se busca en todo el comando, desde donde aparece el
// programa, sin mirar comillas ni separadores: así no la esconden un `;` entre comillas, una ruta de Windows
// que termina en \" ("C:\dir\"), una línea continuada ni otro programa delante (docker exec db sqlcmd -P v).
// El costo es tapar de más (docker login ... && docker run -p 80:80 guarda -p ***); dejar a la vista, no.
// Un valor: texto sin espacios, con sus tramos entre comillas y sus caracteres escapados (\ o acento grave,
// también el salto de una línea continuada). \" siempre cuenta como comilla escapada y una comilla sin cerrar
// llega al final: es la lectura más larga. Un tramo entre dos \" (bash -c "sqlcmd -P \"a b\"") también es
// parte del valor. Fuera de comillas, ^ también escapa (cmd: ^&, ^ + salto). Termina en & o |; un ; pegado en
// medio (valor;otro) no lo corta.
const ESCAPED = String.raw`[\\\x60](?:\r\n|[\s\S]|$)`;
const TOKEN = new RegExp(String.raw`(?:\\"(?:(?!\\")[^"\r\n])*\\"|${ESCAPED}|"(?:${ESCAPED}|[^"\\\x60])*(?:"|$)|'[^']*(?:'|$)|\^(?:\r\n|[\s\S]|$)|[^\s"'\\\x60&|^])+`, 'y');
// Lo que queda de un valor que empezó dentro de comillas ("-pvalor con espacios"), hasta la de cierre
const INSIDE = { '"': new RegExp(String.raw`(?:${ESCAPED}|[^"\\\x60])*`, 'y'), "'": /[^']*/y };
// Espacios dentro de un mismo comando: una línea continuada (\, acento grave o ^ de cmd) cuenta, un salto de
// línea solo no
const GAP = /(?:[ \t]|[\\\x60^]\r?\n)+/y;
// El ; con que termina un valor sin comillas se conserva: separa el comando siguiente
const ENDING = /;*$/;
// Lo que sigue a la bandera es otra opción (-Q, --server), no la contraseña
const IS_OPTION = /^(?:-[A-Za-z]|--[A-Za-z][\w-]*)$/;
// -P en sqlcmd, osql y bcp, y -p después de `login` en docker y az: el valor va pegado o separado. En mysql
// solo pegado: -p suelto pide la clave por teclado (lo que sigue es la base) y -P es el puerto.
// El programa: no es parte de otra palabra (mi-sqlcmd, mysql:8) y puede traer ruta, .exe o comillas
const WORD_END = String.raw`["']?(?=[\s\\\x60)}]|$)`;
const programAt = (names) => new RegExp(String.raw`(?<![\w.-])(?:${names})(?:\.(?:exe|cmd|bat))?${WORD_END}`, 'i');
const SQL_PROGRAM = programAt('sqlcmd|osql|bcp');
const MYSQL_PROGRAM = programAt('mysql|mysqldump|mysqladmin');
const LOGIN_PROGRAM = programAt('docker|az');
const DOTNET_PROGRAM = programAt('dotnet');
const LOGIN = new RegExp(String.raw`[\s"']login${WORD_END}`, 'i');
// La bandera, o <<< (docker login --password-stdin <<< valor)
const FLAG = /(^|[\s"'])-([pP])|<<<[ \t]*/g;
const indexOf = (text, regex, from = 0) => {
  const found = from === Infinity ? null : regex.exec(text.slice(from));
  return found ? from + found.index : Infinity;
};

function redactPasswordFlags(text) {
  const sql = indexOf(text, SQL_PROGRAM);
  const mysql = indexOf(text, MYSQL_PROGRAM);
  const login = indexOf(text, LOGIN, indexOf(text, LOGIN_PROGRAM));
  if (sql === Infinity && mysql === Infinity && login === Infinity) return text;
  let out = '';
  let pos = 0;
  FLAG.lastIndex = 0;
  for (let match = FLAG.exec(text); match; match = FLAG.exec(text)) {
    let start = FLAG.lastIndex;
    let value = TOKEN;
    if (!match[2]) {
      if (match.index < login) continue;
    } else {
      const spaced = match.index > (match[2] === 'P' ? sql : login);
      if (!spaced && !(match[2] === 'p' && match.index > mysql)) continue;
      // La bandera puede venir entre comillas, sola ('-p') o con el valor ("-pvalor con espacios")
      const quote = /["']/.test(match[1]) ? match[1] : '';
      const alone = quote !== '' && text[start] === quote;
      if (alone) start += 1;
      if (start >= text.length || /\s/.test(text[start])) {
        GAP.lastIndex = start;
        if (!spaced || !GAP.test(text)) continue;
        start = GAP.lastIndex;
      } else if (quote && !alone) value = INSIDE[quote];
    }
    value.lastIndex = start;
    const found = value.exec(text);
    if (!found || !found[0] || (match[2] && value === TOKEN && IS_OPTION.test(found[0]))) continue;
    out += `${text.slice(pos, start)}***${value === TOKEN ? ENDING.exec(found[0])[0] : ''}`;
    pos = value.lastIndex;
    FLAG.lastIndex = pos;
  }
  return out + text.slice(pos);
}

// dotnet user-secrets [opciones] set [opciones] <clave> <valor>: se tapan la clave y el valor (son
// posicionales); quedan las opciones del comando, el valor de las que lo llevan y las redirecciones con su
// destino. Cualquier otro argumento se tapa, también uno que empieza con guion. Después de `--` todo es
// posicional. Se recorre hasta el salto de línea, & o | (o un ; suelto o al final de un argumento). Si el
// valor entra por un heredoc (<<EOF), se tapa su cuerpo. Vale desde donde aparece dotnet en el comando.
const USER_SECRETS = new RegExp(String.raw`(?<![\w.])user-secrets${WORD_END}`, 'gi');
const OPTION_WITH_VALUE = /^(?:-p|--project|-c|--configuration|--id)$/;
const KNOWN_OPTION = /^(?:(?:-p|--project|-c|--configuration|--id)(?:[=:].*)?|-v|--verbose|-\?|-h|--help)$/;
// <<< no es una redirección a un archivo: lo que sigue puede ser el valor
const REDIRECTION = /(?:\d*(?:>>?|<(?!<<)<?)(?:&\d*)?|&>>?)/y;
function redactUserSecrets(text) {
  let out = '';
  let pos = 0;
  USER_SECRETS.lastIndex = indexOf(text, DOTNET_PROGRAM);
  while (USER_SECRETS.test(text)) {
    let at = USER_SECRETS.lastIndex;
    let isSet = false;
    let keep = false;
    let positional = false;
    let heredoc = false;
    let tag = '';
    let tabs = false;
    for (;;) {
      GAP.lastIndex = at;
      if (GAP.test(text)) at = GAP.lastIndex;
      REDIRECTION.lastIndex = at;
      const redirection = REDIRECTION.exec(text);
      if (redirection) {
        at = REDIRECTION.lastIndex;
        keep = /[<>]$/.test(redirection[0]);
        heredoc = redirection[0].endsWith('<<');
        continue;
      }
      TOKEN.lastIndex = at;
      const found = TOKEN.exec(text);
      if (!found || found[0] === ';') break;
      const start = at;
      const argument = found[0];
      at = TOKEN.lastIndex;
      // El valor de una opción (--project set) no es el subcomando, ni la clave
      const last = argument.endsWith(';');
      if (keep) {
        keep = false;
        if (heredoc) {
          tag = argument.replace(/^-|["';]/g, '');
          tabs = argument.startsWith('-');
        }
        heredoc = false;
      } else if (!isSet) {
        isSet = argument.replace(/^["']|["']$/g, '').toLowerCase() === 'set';
        keep = OPTION_WITH_VALUE.test(argument);
      } else if (!positional && argument === '--') positional = true;
      else if (!positional && KNOWN_OPTION.test(argument)) keep = OPTION_WITH_VALUE.test(argument);
      else {
        out += `${text.slice(pos, start)}***${ENDING.exec(argument)[0]}`;
        pos = at;
      }
      if (last) break;
    }
    const body = tag ? text.indexOf('\n', at) + 1 : 0;
    if (body) {
      // Hasta la línea que es solo la etiqueta (con tabuladores delante si es <<-); sin cierre, hasta el final
      at = text.length;
      for (let line = body; line < text.length; line = text.indexOf('\n', line) + 1) {
        const next = text.indexOf('\n', line);
        const content = text.slice(line, next < 0 ? text.length : next).replace(/\r$/, '');
        if ((tabs ? content.replace(/^\t+/, '') : content) === tag) {
          at = line - (text[line - 2] === '\r' ? 2 : 1);
          break;
        }
        if (next < 0) break;
      }
      if (at > body) {
        out += `${text.slice(pos, body)}***`;
        pos = at;
      }
    }
    USER_SECRETS.lastIndex = at;
  }
  return out + text.slice(pos);
}
const redactByProgram = (text) => redactPasswordFlags(redactUserSecrets(text));
const REDACTIONS = [
  [new RegExp(String.raw`((?:^|\s)(?:--?|/)[\w:.-]*${SECRET_NAME}(?:[ =]+|:\s*))${SECRET_VALUE}`, 'gi'), '$1***'],
  [new RegExp(String.raw`${ASSIGNED}${SECRET_VALUE}`, 'gi'), '$1***'],
  // Clave de JSON o de cabecera: con comillas, también sin espacio tras los dos puntos ({"token":"v"})
  [new RegExp(String.raw`((?<![\w-])[\w-]*${SECRET_NAME}(?:\\?["']\s*:\s*|:\s+))${SECRET_VALUE}`, 'gi'), '$1***'],
  [/(\bAuthorization\\?["']?\s*[:=]\s*(?:\\?["'])?(?:[A-Za-z]+\s+)?)[^\s"'\\]+/gi, '$1***'],
  [/\b(Bearer|Basic)\s+[\w.~+/=-]+/gi, '$1 ***'],
  [/(:\/\/[^/\s:@]+:)[^@\s]+@/g, '$1***@'],
  [/(\s-u\s+[^\s:]+:)\S+/g, '$1***'],
  [/\b(?:gh[pousr]_[A-Za-z0-9]{36,}|github_pat_\w{50,}|sk-ant-[\w-]{20,}|AKIA[0-9A-Z]{16}|xox[abprs]-[A-Za-z0-9-]{10,}|[sr]k_live_[A-Za-z0-9]{20,}|AIza[\w-]{35}|eyJ[\w-]{10,}\.eyJ[\w-]{10,}\.[\w-]{10,})/g, '***'],
];
const redact = (command) => REDACTIONS.reduce((text, [regex, to]) => text.replace(regex, to), redactQuotedAssignments(redactByProgram(command)));

function cmdRun(args, root, print) {
  const { txPath, tx: frozen } = boundTx(root);
  if (!args.rest.length) refuse('run -- <comando>');
  // Un solo argumento es la línea de comando entera. Varios: cada uno vuelve a ir entre comillas si
  // el shell lo partiría o lo interpretaría (espacios, |, &, ;, <, >, vacío)
  const command = args.rest.length === 1 ? args.rest[0] : args.rest.map(quoteArg).join(' ');
  const started = Date.now();
  const result = spawnSync(command, { cwd: args.cwd, shell: true, encoding: 'utf8', maxBuffer: 512 * 1024 * 1024 });
  const output = `${result.stdout ?? ''}${result.stderr ?? ''}`;
  // Solo el final: la salida completa de un build no entra en el contexto del agente
  print(output.trimEnd().split('\n').slice(-40).join('\n'));
  if (readCandidate(root, frozen.base).id !== frozen.candidate) refuse('el comando cambió archivos del repo: no se registró. Correr start de nuevo');
  const exit = result.status ?? 1;
  const check = { command: redact(command), exit, output_sha256: sha(output), ms: Date.now() - started, at: new Date().toISOString() };
  updateTx(txPath, frozen.candidate, (tx) => tx.checks.push(check));
  print(`registrado para ${short(frozen.candidate)}: salida ${exit}`);
  return exit;
}

function cmdRecord(args, root, print) {
  const { txPath, tx: frozen } = boundTx(root);
  const allowed = [...frozen.lenses, REFUTER];
  if (!allowed.includes(args.lens)) refuse(`--lens: uno de ${allowed.join(', ')}`);
  if (!['ok', 'hallazgos'].includes(args.verdict)) refuse('--verdict ok | hallazgos');
  if (args.verdict === 'hallazgos' && !args.summary) refuse('--summary "<una línea>" es obligatorio con hallazgos');
  const result = { verdict: args.verdict, summary: args.summary, at: new Date().toISOString() };
  const pending = missing(updateTx(txPath, frozen.candidate, (tx) => { tx.results[args.lens] = result; }));
  return print(pending.length ? `registrado. Falta:\n${bullets(pending)}` : 'registrado. Nada pendiente: approve');
}

function cmdApprove(args, root, print) {
  const { txPath, tx } = boundTx(root);
  const pending = missing(tx);
  if (pending.length) refuse(`no se puede aprobar:\n${bullets(pending)}`);
  const receipt = { schema: 'mrydex-ai.review-receipt/v1', ...tx, approved_at: new Date().toISOString() };
  receipt.sha256 = sha(JSON.stringify(receipt));
  const receiptPath = path.join(repoDir(root), 'receipts', `${tx.candidate}.json`);
  writeJson(receiptPath, receipt);
  fs.rmSync(txPath, { force: true });
  if (args.json) return print(JSON.stringify(receipt, null, 2));
  print(`recibo ${short(tx.candidate)}: riesgo ${tx.risk}, lentes ${tx.lenses.join(', ')}, ${tx.checks.length} verificaciones`);
  print(receiptPath);
  return print('El recibo no autoriza commit, push ni PR: eso lo decide la persona.');
}

// run, record y approve exigen una revisión abierta atada al cambio actual (boundTx)
const COMMANDS = new Map([
  ['assess', cmdAssess],
  ['start', cmdStart],
  ['status', cmdStatus],
  ['run', cmdRun],
  ['record', cmdRecord],
  ['approve', cmdApprove],
]);

function run(argv, print) {
  const args = parse(argv);
  if (args.command === 'mode') return cmdMode(args, print);
  const handler = COMMANDS.get(args.command);
  if (!handler) refuse('Comandos: assess | start | run -- <comando> | record | approve | status | mode on|off|status');
  if (!isEnabled()) return print('revisión con evidencia desactivada (mode on la activa)');
  const root = repoRoot(args.cwd) ?? refuse(`${args.cwd} no está en un repo git`);
  return handler(args, root, print);
}

const readHookInput = () => {
  try {
    return JSON.parse(fs.readFileSync(0, 'utf8'));
  } catch {
    return null;
  }
};

// Compactar o retomar vuelve a disparar SessionStart: la base es la del primer arranque
function hookStart(root, sessionsDir, sessionPath) {
  if (fs.existsSync(sessionPath)) return;
  writeJson(sessionPath, { baseline: readCandidate(root).id, reminded: [] });
  const week = Date.now() - 7 * 24 * 3600 * 1000;
  for (const file of fs.readdirSync(sessionsDir)) {
    const full = path.join(sessionsDir, file);
    if (fs.statSync(full).mtimeMs < week) fs.rmSync(full, { force: true });
  }
}

function lastReceiptTime(root) {
  const receipts = path.join(repoDir(root), 'receipts');
  if (!fs.existsSync(receipts)) return 0;
  return Math.max(0, ...fs.readdirSync(receipts).map((file) => fs.statSync(path.join(receipts, file)).mtimeMs));
}

function hookStop(root, input, sessionPath) {
  const session = readJson(sessionPath);
  if (!session || input.stop_hook_active) return;
  const candidate = readCandidate(root);
  if (!candidate.id || candidate.id === session.baseline || session.reminded.includes(candidate.id)) return;
  // Ya se recordó en esta sesión y todavía no hubo recibo: se trabaja de a varios turnos sobre lo mismo,
  // y repetirlo en cada uno obligaría a una revisión por turno
  if (session.reminded_at > lastReceiptTime(root)) return;
  const result = assess(root, candidate, null);
  if (!result.review_due) return;
  writeJson(sessionPath, { ...session, reminded: [...session.reminded, candidate.id], reminded_at: Date.now() });
  const script = `node "${__filename.replaceAll('\\', '/')}"`;
  console.log(JSON.stringify({
    decision: 'block',
    reason: `Review with evidence: this session produced a high-risk change without a receipt (${result.reasons.map(describe).join('; ')}). Run \`${script} start\` and follow it (lenses, \`run -- <build or tests>\`, \`approve\`) before reporting the work as done. If the user declined the review, say so and stop.`,
  }));
}

// Hooks de Claude Code. SessionStart anota el cambio con el que arranca la sesión; Stop recuerda la
// revisión solo si el cambio lo produjo esta sesión y es de alto riesgo: una vez, y de nuevo recién
// cuando hubo un recibo y aparece otro cambio de alto riesgo.
function hook(kind) {
  const input = readHookInput();
  const root = input?.cwd && repoRoot(input.cwd);
  if (!root || !input.session_id || !isEnabled()) return;
  const sessionsDir = path.join(REVIEWS, 'sessions');
  const sessionPath = path.join(sessionsDir, `${sha(String(input.session_id)).slice(0, 16)}.json`);
  if (kind === 'hook-start') hookStart(root, sessionsDir, sessionPath);
  else hookStop(root, input, sessionPath);
}

function main(argv) {
  try {
    if (argv[0] === 'hook-start' || argv[0] === 'hook-stop') {
      hook(argv[0]);
      return 0;
    }
    return run(argv, (text) => console.log(text)) ?? 0;
  } catch (err) {
    // Un hook nunca corta la sesión por un error propio
    if (argv[0]?.startsWith('hook-')) return 0;
    if (!(err instanceof Refusal)) throw err;
    console.error(`✖ ${err.message}`);
    return 1;
  }
}

if (require.main === module) process.exit(main(process.argv.slice(2)));

module.exports = { main, assess, redact };
