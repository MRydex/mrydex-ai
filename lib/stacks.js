/**
 * Los stacks que instala mrydex-ai. Todo lo que cambia entre backend y frontend está acá; el resto del
 * instalador es común. Para sumar un stack: su skill en `skills/`, sus templates en `templates/<clave>/`
 * y una entrada en STACKS.
 */

const fs = require('node:fs');
const path = require('node:path');
const { INVESTIGADOR, BACK_ROLES, FRONT_ROLES, CROSS_ROLES, REVIEW_ROLES } = require('./roles');
const { BACK_EXTERNAL, FRONT_EXTERNAL } = require('./external-skills');

const exists = (root, ...parts) => fs.existsSync(path.join(root, ...parts));
const packageHas = (root, text) => {
  try {
    return fs.readFileSync(path.join(root, 'package.json'), 'utf8').includes(text);
  } catch {
    return false;
  }
};
const rootFiles = (root) => {
  try {
    return fs.readdirSync(root);
  } catch {
    return [];
  }
};

const STACKS = {
  back: {
    key: 'back',
    label: 'Backend (.NET 10)',
    skill: 'develop-back',
    oldSkill: 'desarrollo-backend-buenas-practicas',
    // Paquete anterior: se migran su bloque global y sus hooks
    legacyMarker: 'skills-backend-mrydex',
    // Repo de este stack: solución o proyecto .NET en la raíz o un nivel abajo (src/Api/Api.csproj),
    // o una API NestJS (`nest-cli.json` igual de cerca, o `@nestjs/core` en el `package.json` de la raíz)
    detect: (root) => {
      const isBackend = (name) => /\.(sln|slnx|csproj)$/.test(name) || name === 'Program.cs' || name === 'nest-cli.json';
      return rootFiles(root).some((name) => isBackend(name) || rootFiles(path.join(root, name)).some(isBackend)) || packageHas(root, '"@nestjs/core"');
    },
    roles: BACK_ROLES,
    external: BACK_EXTERNAL,
    // Hooks de edición (§11, §13 de develop-back)
    hooks: [
      { event: 'PostToolUse', matcher: 'Edit|Write|MultiEdit', file: 'format-dotnet.js', timeout: 75 },
      // El TypeScript de una API NestJS: solo actúa si el repo ya usa Prettier
      { event: 'PostToolUse', matcher: 'Edit|Write|MultiEdit', file: 'format-prettier.js', timeout: 40 },
    ],
    doctorAgent: 'ejecutor-backend',
    block: {
      skill: `## Backend skill (always)

In any repo with \`*.sln\`, \`*.csproj\` or \`Program.cs\` (.NET backend: C#, SQL, appsettings, pipelines, tests), load the \`develop-back\` skill **before your first tool call**, for **every** request: questions, explanations, reviews, debugging and code changes. Even if the request is vague or does not mention .NET. If it is not available as a skill, read its \`SKILL.md\`.

A NestJS API (\`nest-cli.json\`, or \`@nestjs/core\` in \`package.json\`) is a backend repo too: load \`develop-back\` and follow its reference \`22-nestjs.md\`. Its TypeScript does not make it a frontend repo.`,
      review: '`develop-back` §13.3',
      tests: 'In .NET repos tests are part of the work (xUnit + Moq, `develop-back` §10.2); in NestJS repos too, with the runner the repo has (§22.11).',
      externalTable: '`develop-back` §14.9',
      packages: 'NuGet',
      offensive: '`develop-back` §11.6',
      delegation: [
        'Mechanical edits across 8+ files once the approach is decided, in a .NET or NestJS repo: `ejecutor-backend` (`ejecutor_backend` in Codex). Orient with grep / Glob, write a short brief (files, pattern, one example), hand it off, then review the diff. For fewer files, edit yourself: in a measured test (3 files), delegating cost 38% more.',
        'Checking a large .NET or NestJS diff against the checklists: `revisor-checklist-backend` (`revisor_checklist_backend` in Codex, cheap).',
        'Upgrading the target framework or packages, only when I ask for it: `migrador-dotnet`, project by project.',
        'Changes to stored procedures, `.sql` scripts, ADO.NET or Dapper queries: `auditor-sql`.',
        'Writing missing unit tests when I ask for tests or coverage: `generador-tests-backend`.',
        'Creating or fixing pipelines, Dockerfiles or NuGet publishing: `operador-pipeline`.',
      ],
      batchVerify: '`dotnet build` and `dotnet test` in .NET repos; the `build` and `test` scripts in NestJS repos',
      verifiers: ['`auditor-sql`'],
    },
  },
  front: {
    key: 'front',
    label: 'Frontend (Angular 22+)',
    skill: 'develop-front',
    oldSkill: 'desarrollo-buenas-practicas',
    legacyMarker: 'skills-frontend-mrydex',
    detect: (root) => exists(root, 'angular.json') || packageHas(root, '"@angular/core"'),
    roles: FRONT_ROLES,
    external: FRONT_EXTERNAL,
    // Hooks de edición (§08, §10, §15 de develop-front)
    hooks: [
      { event: 'PreToolUse', matcher: 'Write', file: 'guard-spec.js', timeout: 10 },
      { event: 'PostToolUse', matcher: 'Edit|Write|MultiEdit', file: 'format-prettier.js', timeout: 40 },
      { event: 'Stop', file: 'guard-rules.js', timeout: 30 },
    ],
    doctorAgent: 'ejecutor',
    // La skill `agent-browser` es solo un índice: el método lo sirve la CLI de npm
    npmGlobal: ['agent-browser'],
    block: {
      skill: `## Frontend skill (always)

In any repo with \`angular.json\` or frontend code (TypeScript, HTML, SCSS/CSS), load the \`develop-front\` skill **before your first tool call**, for **every** request: questions, explanations, reviews, debugging and code changes. Even if the request is vague or does not mention Angular. If it is not available as a skill, read its \`SKILL.md\`. Not in a NestJS API (\`nest-cli.json\`, or \`@nestjs/core\` in \`package.json\`): that is a backend repo.`,
      review: '`develop-front` §11.3',
      tests: 'In Angular repos never the ones that write tests: team rules forbid test files unless the user asks for them.',
      externalTable: '`develop-front` §14.9',
      packages: 'npm',
      offensive: '`develop-front` §15.2',
      delegation: [
        'Mechanical edits across 8+ files once the approach is decided, in an Angular repo: `ejecutor`. Orient with grep / Glob, write a short brief (files, pattern, one example), hand it off, then review the diff. For fewer files, edit yourself: in a measured test (3 files), delegating cost 38% more.',
        'Checking a large Angular diff against the checklists: `revisor-checklist` (`revisor_checklist` in Codex, cheap).',
        'Upgrading or migrating an Angular project, only when I ask for it: `migrador-angular`, one step at a time.',
      ],
      batchVerify: 'build and lint, no new tests, in Angular repos',
      verifiers: [],
    },
  },
};

const STACK_KEYS = Object.keys(STACKS);

// Hooks que van con cualquier stack
const SHARED_HOOKS = [
  { event: 'PreToolUse', matcher: 'Edit|Write|MultiEdit|NotebookEdit', file: 'guard-secrets.js', timeout: 10 },
  // Revisión con evidencia: anota el cambio con el que arranca la sesión y recuerda la revisión al terminar
  { event: 'SessionStart', file: 'review.js', args: 'hook-start', timeout: 20 },
  { event: 'Stop', file: 'review.js', args: 'hook-stop', timeout: 30 },
];

// Un hook que traen dos stacks (format-prettier.js) se registra una sola vez
const hooksFor = (keys) => {
  const hooks = [...SHARED_HOOKS, ...keys.flatMap((key) => STACKS[key].hooks)];
  return hooks.filter((hook, index) => hooks.findIndex((other) => other.event === hook.event && other.file === hook.file && other.args === hook.args) === index);
};

// Mismo orden que tenían los instaladores: investigador, los del stack, los que cruzan back y front
const rolesFor = (keys) => (keys.length ? [...INVESTIGADOR, ...keys.flatMap((key) => STACKS[key].roles), ...CROSS_ROLES, ...REVIEW_ROLES] : []);

// Stacks del repo: los que usa (detectados) entre los pedidos. Un repo Angular no recibe la skill de backend
// aunque sea la única instalada. Si no se reconoce ningún stack (repo vacío, monorepo raro), van los pedidos.
function stacksForRepo(repoRoot, keys) {
  const detected = STACK_KEYS.filter((key) => STACKS[key].detect(repoRoot));
  return detected.length ? keys.filter((key) => detected.includes(key)) : keys;
}

// `--stack back,front` | `all` → claves válidas, o null si alguna no existe
function parseStacks(value) {
  if (!value || value === 'all') return [...STACK_KEYS];
  const alias = { backend: 'back', frontend: 'front' };
  const keys = [...new Set(value.toLowerCase().split(',').map((item) => alias[item.trim()] ?? item.trim()))];
  return keys.every((key) => STACKS[key]) ? STACK_KEYS.filter((key) => keys.includes(key)) : null;
}

module.exports = { STACKS, STACK_KEYS, hooksFor, rolesFor, stacksForRepo, parseStacks };
