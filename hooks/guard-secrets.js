#!/usr/bin/env node

/**
 * Hook PreToolUse de Claude Code (Edit | Write | MultiEdit | NotebookEdit | Bash | PowerShell), de mrydex-ai,
 * compartido por las dos skills: frena la escritura de secretos en archivos del repo (§15 front, §11 back) y en
 * los comandos de terminal.
 * Revisa solo el texto nuevo. En Markdown (las referencias traen ejemplos) y en comandos, solo formatos inconfundibles. Ignora valores que son
 * placeholders (`${VAR}`, `<valor>`, `#{token}#`, `__VAR__`, `{{var}}`, `{0}`, `%VAR%`).
 * Ante un error propio no bloquea: un hook roto no debe frenar el trabajo.
 */

// `{0}` / `{host}` cubren string.Format e interpolación de C#; `%VAR%`, variables de Windows
const PLACEHOLDER = /^(\$\{|\$\(|<|#\{|__|\{\{|\{[\w.:]+\}|%[A-Za-z_]\w*%|\*{3})/;

// [descripción, regex, índice del grupo con el valor (0 = el match entero no se chequea como placeholder), opciones]
// code: la regla también matchea código, así que `(` o `[` en el valor indica código o regex, no un secreto.
// text: un valor solo de letras y espacios es un texto de UI (`"Contraseña"`), no un secreto.
// md: formato inconfundible de un secreto real; se revisa también en Markdown (README, docs).
// cmd: se revisa también en comandos de terminal. La clave privada pide el cuerpo además del encabezado:
// buscar el encabezado con grep es un comando legítimo.
// files: la regla aplica solo a esos archivos. notFiles: no aplica a esos (tests con datos de ejemplo).
// envName: el grupo 1 es el nombre de la variable; uno de configuración (URL, nombre, ruta) no es un secreto.
const TEST_FILE_NAMES = /(?:\.(?:test|spec)\.[jt]sx?|Tests?\.cs)$/;
const TEST_FOLDERS = /[\\/](?:tests?|__tests__|fixtures?)[\\/]/;
const TEST_FILES = new RegExp(`${TEST_FILE_NAMES.source}|${TEST_FOLDERS.source}`, 'i');
// `.env`, `.env.local` (no `.env.example`) y archivos de configuración
const ENV_FILE_NAMES = /(?:^|[\\/])\.env(?:\.(?!example|sample|template)[\w.-]+)?$/;
const CONFIG_FILE_NAMES = /\.(?:ini|cfg|conf|properties|toml)$/;
const ENV_FILES = new RegExp(`${ENV_FILE_NAMES.source}|${CONFIG_FILE_NAMES.source}`, 'i');
// Nombre de la variable (grupo 1) y valor sin comillas (grupo 2) de `API_KEY=valor`
const ENV_VAR_NAME = '([A-Z0-9_]*(?:SECRET|TOKEN|API_?KEY|PASSWORD)[A-Z0-9_]*)';
const ENV_ASSIGNMENT = new RegExp(String.raw`^[ \t]*(?:export[ \t]+)?${ENV_VAR_NAME}[ \t]*=[ \t]*["']?([^\s#"']{8,})`, 'm');
// Variable de configuración (URL, nombre, ruta, duración), no un secreto
const ENV_CONFIG_NAME = /_(?:URL|URI|NAME|FILE|PATH|DIR|TTL|ENDPOINT|ISSUER|AUDIENCE|TYPE|HEADER|EXPIRATION|LIFETIME)$/;
const RULES = [
  ['clave privada', /-----BEGIN (?:RSA |EC |DSA |OPENSSH |ENCRYPTED )?PRIVATE KEY-----/, 0, { md: true }],
  ['clave privada', /-----BEGIN (?:RSA |EC |DSA |OPENSSH |ENCRYPTED )?PRIVATE KEY-----(?:\s|\\n|\\r)+[A-Za-z0-9+/]{20,}/, 0, { cmd: true }],
  ['token de npm en .npmrc', /(?:^|:)_(?:authToken|auth|password)\s*=\s*(\S+)/m, 1, { code: true }],
  // Connection strings en cualquier orden: `...;Password=x` o `"Password=x;...` (sin espacios, pegado
  // a `;`). No matchea código: `Password = request.Password,`, `password = signal('')`.
  ['contraseña en connection string', /;[ \t]*(?:Password|Pwd)[ \t]*=[ \t]*([^;"'\s]+)/i, 1],
  ['contraseña en connection string', /(?:^|["'])(?:Password|Pwd)=([^;"'\s]+);/im, 1],
  ['contraseña en JSON', /"(?:Password|Pwd)"\s*:\s*"([^"]+)"/i, 1, { text: true }],
  // Literal en código: `Password = "x..."` (C#), `password: 'x...'` (TS), `ApiKey = "..."`
  ['contraseña o API key literal', /\b(?:Password|Pwd|ApiKey|Api_Key)\s*[:=]\s*["']([^"'\s]{8,})["']/i, 1, { code: true, notFiles: TEST_FILES }],
  ['clave de Azure Storage', /AccountKey\s*=\s*([A-Za-z0-9+/=]{20,})/, 1, { cmd: true }],
  ['clave de Service Bus / Event Hubs', /SharedAccessKey\s*=\s*([A-Za-z0-9+/=]{20,})/, 1, { cmd: true }],
  ['client secret', /(?:client_?secret|clientsecret)["']?\s*[:=]\s*["']([^"']{8,})["']/i, 1, { code: true }],
  ['access key de AWS', /\bAKIA[0-9A-Z]{16}\b/, 0, { md: true, cmd: true }],
  ['token de GitHub', /\b(?:gh[pousr]_[A-Za-z0-9]{36,}|github_pat_\w{50,})/, 0, { md: true, cmd: true }],
  ['token de Slack', /\bxox[abprs]-[A-Za-z0-9-]{10,}/, 0, { md: true, cmd: true }],
  ['API key de Anthropic', /\bsk-ant-[A-Za-z0-9_-]{20,}/, 0, { md: true, cmd: true }],
  ['clave de Stripe', /\b[sr]k_live_[A-Za-z0-9]{20,}/, 0, { md: true, cmd: true }],
  ['API key de Google', /\bAIza[0-9A-Za-z_-]{35}\b/, 0, { md: true, cmd: true }],
  ['firma SAS de Azure', /[?&]sig=([A-Za-z0-9%+/=]{30,})/, 1, { cmd: true }],
  ['JWT literal', /\beyJ[\w-]{10,}\.eyJ[\w-]{10,}\.[\w-]{10,}/, 0,
    { notFiles: TEST_FILES, cmd: true }],
  // .env y similares: `API_KEY=valor` sin comillas
  ['secreto en archivo de entorno', ENV_ASSIGNMENT, 2, { envName: true, files: ENV_FILES }],
];

function readStdin() {
  return new Promise((resolve) => {
    let data = '';
    process.stdin.setEncoding('utf8');
    process.stdin.on('data', (chunk) => { data += chunk; });
    process.stdin.on('end', () => resolve(data));
    process.stdin.on('error', () => resolve(''));
  });
}

function newText(input) {
  if (typeof input.content === 'string') return input.content;
  if (typeof input.new_source === 'string') return input.new_source; // NotebookEdit
  if (typeof input.new_string === 'string') return input.new_string;
  if (Array.isArray(input.edits)) return input.edits.map((e) => e?.new_string ?? '').join('\n');
  return '';
}

// Clave fija y pública del emulador de Azure Storage (Azurite): no es un secreto
const AZURITE_KEY = 'Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw==';

function looksLikeSecret(value, opts) {
  // Un valor hecho solo de EXAMPLE o X es de documentación, igual que en las reglas sin grupo
  if (PLACEHOLDER.test(value) || value === AZURITE_KEY || /^(?:EXAMPLE|X)+$/i.test(value)) return false;
  // En un .env, una URL o una ruta no es un secreto (`TOKEN_URL=https://...`, `SECRETS_DIR=/run/secrets`)
  if (opts.envName && /^(?:https?:\/\/|\/|[A-Za-z]:\\)/.test(value)) return false;
  // Valor que empieza con `(` o `[`: un regex (`/;Password=([^;]+)/`), no un secreto. En reglas que
  // también matchean código, cualquier `(` o `[` indica una llamada o un índice.
  if (opts.code ? /[([]/.test(value) : /^[([]/.test(value)) return false;
  return !(opts.text && /^[\p{L}\s.]+$/u.test(value));
}

// Markdown trae ejemplos: solo las reglas de formato inconfundible. Un comando, solo las marcadas cmd
function skipRule(opts, isMarkdown, file, isCommand) {
  if (isCommand) return !opts.cmd;
  if (isMarkdown && !opts.md) return true;
  if (opts.files && !opts.files.test(file)) return true;
  return Boolean(opts.notFiles?.test(file));
}

function isSecretMatch(match, group, opts) {
  // Valores de ejemplo de la documentación oficial (`AKIAIOSFODNN7EXAMPLE`)
  if (!group) return !/(?:EXAMPLE|X{8})$/i.test(match[0]);
  if (opts.envName && ENV_CONFIG_NAME.test(match[1])) return false;
  return looksLikeSecret(match[group].replace(/^["']/, ''), opts);
}

// Todas las coincidencias: un placeholder antes no tapa un secreto real después
function ruleFindsSecret(regex, group, opts, text) {
  for (const match of text.matchAll(new RegExp(regex.source, `${regex.flags}g`))) {
    if (isSecretMatch(match, group, opts)) return true;
  }
  return false;
}

/** @returns {string | null} nombre de la regla que encontró un secreto */
function findSecret(text, file, isCommand = false) {
  const isMarkdown = /\.(md|mdx)$/i.test(file);
  for (const [label, regex, group, opts = {}] of RULES) {
    if (skipRule(opts, isMarkdown, file, isCommand)) continue;
    if (ruleFindsSecret(regex, group, opts, text)) return label;
  }
  return null;
}

async function main() {
  const event = JSON.parse(await readStdin());
  const input = event.tool_input ?? {};
  const file = String(input.file_path ?? input.notebook_path ?? '');
  // Bash y PowerShell traen `command` en vez de un archivo
  const isCommand = typeof input.command === 'string';
  // WebFetch y WebSearch: lo que sale de la máquina es la URL, el prompt o la búsqueda
  const web = isCommand || file ? '' : [input.url, input.prompt, input.query].filter((value) => typeof value === 'string').join('\n');
  const outbound = isCommand ? input.command : web;
  const label = outbound ? findSecret(outbound, '', true) : findSecret(newText(input), file);
  if (!label) return;
  const where = isCommand ? 'el comando' : web ? 'el pedido web' : `el cambio en ${file || 'el archivo'}`;
  const instead = isCommand ? 'No lo pases por la terminal' : web ? 'No lo mandes a un sitio ni a un buscador' : 'No lo escribas en el repo';
  process.stdout.write(JSON.stringify({
    hookSpecificOutput: {
      hookEventName: 'PreToolUse',
      permissionDecision: 'deny',
      permissionDecisionReason: `guard-secrets: ${where} trae un posible secreto (${label}). `
        + `${instead}: usá una variable de entorno, user-secrets, Key Vault o la variable secreta del pipeline, `
        + 'y dejá un placeholder como ${VARIABLE}. Si es un falso positivo, avisale al usuario.',
    },
  }));
}

main().catch(() => {}); // NOSONAR: CommonJS no admite await de nivel superior
