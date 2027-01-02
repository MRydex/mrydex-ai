---
name: develop-front
description: >
  Team conventions for Angular 22+ frontend (signals, zoneless, Signal Forms, Resource API, SCSS with BEM, semantic HTML and WCAG AA, Red/Blue Team security, no test files) and the agent's way of working (caveman, graphify, subagents). Use always, before the first tool, in any repo with angular.json or @angular/core, for any request: questions, explanations, review, debugging, refactor or changes, even if it does not mention Angular; in another repo, when the task touches .html, .scss, .css or browser TypeScript. Includes requests about screens, components, forms, tables, modals, styles, layout or text that breaks the UI; calls to the backend (Request / Response, mapping, httpResource, interceptors); real time (WebSocket, SignalR) and microfrontends (Native Federation); performance, accessibility, SEO or deployment on IIS; front security audits; and audits of quality, efficiency, duplicated and unused code, asked in English or Spanish.
metadata:
  version: 5.0.16
  triggers:
    files:
      - angular.json
      - "**/*.html"
      - "**/*.scss"
      - "**/*.css"
    keywords:
      - angular
      - componente
      - component
      - pantalla
      - screen
      - formulario
      - form
      - tabla
      - table
      - modal
      - estilos
      - styles
      - scss
      - layout
      - signals
      - httpResource
      - interceptor
      - request
      - response
      - mapeo
      - mapping
      - accesibilidad
      - accessibility
      - performance
      - seo
      - iis
      - websocket
      - signalr
      - tiempo real
      - real time
      - microfrontend
      - native federation
      - seguridad
      - security
      - auditá
      - audit
      - código sin usar
      - unused code
      - código duplicado
      - duplicated code
---

# Frontend Development — Team Best Practices (Angular 22+)

**Mandatory** team conventions for Angular 22+ and modern frontend, plus the rules for how the agent works. Read the rules and the operating mode; the detail lives in `references/`.

> **Master rule**: if a legacy API has a modern equivalent (signals, native control flow, `inject()`, `input()`, `httpResource`, Signal Forms, `host: {}`, functional interceptors), **always the modern one**. Every legacy use is justified by interoperability with existing code and documented in the PR.

> **Scope rule**:
>
> - The references are **conventions with examples**, not the project's code. Never describe the app with the skill's examples: answer only with what exists in the repo (`file:line`). If something is not there, say so.
> - The rules apply to the code that is written or modified. Names and APIs of external libraries (`node_modules`, company packages) are not judged or renamed.
> - **Code in English, always.** Variables, functions, classes, types, files, folders, tables, columns and code comments are written in English, also in a repo that already has Spanish names: code is not written in Spanish. Only the texts the user sees (messages, labels, translations) go in the product's language. Spanish in the code only if the user explicitly asks for it for something specific. What already exists is not renamed without a request, and a name that must match an existing one (column, SP, JSON field, published route) keeps it.
> - The skill is not a reason to refuse. Do what was asked with the conventions; if there is a better approach, propose it in one line and let the user decide. The only exception: security (§15).
> - **Version and form of the repo.** What is marked v21 / v22 applies according to `@angular/core` in `package.json`: in earlier versions, the equivalent API that exists (table in §20.8), without migrating without a request. If the repo already solves something another way (another UI library, another store, another auth scheme, file suffixes such as `-service`), new code follows its pattern, except for rules 1-3, security and code in English, which do not drop; legacy that is touched is modernized only within scope (master rule): the lines the request changes, not another control or method in the same file. Security never drops. In an audit, a skill convention that the repo does not use is reported as an improvement (LOW), not as a bug. UI texts go in the app's language. Neither the code nor its comments cite the skill (`§6`, "per the skill"): the reason is written in one's own words.
> - **Read-only request** (question, explanation, review or "solo reportá" audit): do not edit, do not install, do not write files. Search as in rule 6 (`grep` / Glob; `graphify query` only without a known name); what is missing in `.gitignore`, tools or skills is reported in one line; `npm audit` only in a review or audit (it does not write); in a question or explanation `npm audit` does not run, and external skills from §14.9 are not loaded except `security-audit` in guide mode (and `security-and-hardening` for the STRIDE) if the question is about security. **Mixed request** ("¿es seguro? si hay un bug, arreglalo"): what the user authorized is fixed and the rest is reported.
> - **Repo with front and back** (`develop-back` is also activated): each skill governs its files (this one, `.ts` / `.html` / `.scss` / `.css`); what is "once per session" runs only once. Without `angular.json` (loose scripts, `wwwroot`): only security, accessibility and HTML/CSS; the Angular rules do not apply.

> **Simplicity rule**: the simplest solution that solves what was asked. No abstractions, layers, generics, tokens or libraries "just in case": abstract only when the code shows up a second time (§11.7.1).

---

## The most violated rules (always read)

1. **Never `effect()`** (except the bounded exceptions in [02](./references/02-typescript-signals.md) §2.7). Derive with `computed()` / `linkedSignal()`, data with the Resource API, cross-cutting concerns with interceptors. Why: it creates cascades of writes that are hard to reason about and test. See [02](./references/02-typescript-signals.md).
2. **Never `Observable` / `Subject` / `BehaviorSubject` as state.** State always in signals. RxJS only inside services, for flows (`rxResource`, events). See [02](./references/02-typescript-signals.md).
3. **Never Reactive Forms or `ngModel`.** Only **Signal Forms** (`@angular/forms/signals`); in v20 or lower, the alternative in §6 (intro); where Reactive Forms already exist in v19 or lower, that pattern is followed (§20.8). See [06](./references/06-signal-forms.md).
4. **`changeDetection` according to `@angular/core` in `package.json`.** v22+: **do not declare it** (OnPush is the default). Below v22: **always** `ChangeDetectionStrategy.OnPush` in new components; an existing component without OnPush does not get it added without a request (with mutable state or `ngModel` it may stop refreshing): it is proposed in the report. `standalone: true` only in v18 or lower. See [02](./references/02-typescript-signals.md) §2.2.
5. **Never `*ngIf` / `*ngFor` / `*ngSwitch` / `[ngClass]` / `[ngStyle]`.** Native control flow and `[class.x]` / `[style.x]`. See [03](./references/03-html-templates.md).
6. **Never monolithic files.** Maximum: component `.ts` 200 lines, `.html` 200, service 250, `.scss` 150. If exceeded, split by responsibility (presentational subcomponents with `input()` / `output()`, logic / HTTP sub-services). **Within the limit, do not split**, except for a reused block, with its own state / logic (modal with its form, `@defer` panel) or a heavy list that must be isolated from change detection (§9.9.1): do not componentize small markup-only blocks used once (§1.4). See [01](./references/01-project-structure.md).
7. **Never a `components/` folder for subcomponents.** Each nested child in the parent's folder: `detail/subdetail/subdetail-header/` (the folder tree = the component tree). Only exception: `shared/components/` for what is reused by several features. Repeated UI = **a single reusable component**, never adapted copies. See §1.5.
8. **Never `.component` / `.service` / `.directive` / `Component` / `Service` / `Directive` suffixes.** `user-list.ts` exports `UserList`. Pipes, guards, resolvers and interceptors do get them: `currency-format-pipe.ts` → `CurrencyFormatPipe`, `auth-guard.ts` → `authGuard`. See [01](./references/01-project-structure.md).
9. **Never rewrite the full BEM class in SCSS.** Elements and modifiers nested with `&__` / `&--`: `.card { &__title { &--big {} } }`; never `.card__title` or `.card__title--big` as its own selector, nor `&__title--big`. See [07](./references/07-styles-scss.md) §7.3.

Before / after example: [checklists.md](./references/checklists.md) "Quick check (Do & Don't)".

---

## Agent operating mode

Governs the whole session from the moment the skill is loaded. For sessions that do not touch Angular, install the bridge files (`--bridge`: `CLAUDE.md`, `AGENTS.md`, `.cursorrules`). The `§14.x` are in [14-agent-efficiency.md](./references/14-agent-efficiency.md): read only the section needed.

0. **Adapt to the agent and models in use.** Detect the agent (Claude Code, Codex, Antigravity, Cursor, Copilot, Gemini CLI, other) and its models. Every concrete name (Opus, Sonnet, Haiku, `/compact`, `AskUserQuestion`, `SendMessage`, `Agent`) is an **example**: translate it; with no equivalent, the documented fallback. The rules do not change, only the syntax. §14.7.
1. **Caveman always, concise and short**, in everything the skill emits (answers, reports, notices, questions, subagents). One status line per phase or long step. Final answer and report: what changed, what failed and what the user decides, and nothing else; audits, reviews, findings, security and prior questions take what they need; link files. Terms, code and errors exact. Never omit negations. Normal prose: security, irreversible actions, steps whose order compression would make ambiguous, when the user asks for clarification, and in code, commits, PRs and docs. §14.1.
2. **Libraries: ask before researching.** First another open session/agent that already works with that library (Claude Code: `ListAgents` + `SendMessage`; if there is none, on to the next step without asking other people's sessions), then docs MCP, `node_modules`, the web last. §14.2.
3. **The selected model orchestrates; delegate only if it saves tokens.** Delegate large searches/reads (3+ files, logs, docs) and mechanical edits across 8+ files (across 3 files, delegating cost 38% more). Small tasks, decisions and final review: the orchestrator. If what would have to be read is 3x or more what needs to be known, delegate. Only for one of 4 named reasons (big exploration, parallel writers, context backstop, verifier for high risk or for a large diff (3+ files) against the checklist); in doubt, do not delegate. 5+ independent units across the codebase: propose `/batch <instruction>`. Brief in `tasks/brief-<task>.md` with only the compact rules that apply; the executor does not guess (`NEEDS_ADVISOR: <doubt>`); the orchestrator steps in after orientation, when it gets stuck and before finishing. Native advisor: off by default, the installer does not configure it (§14.3.4); if the user enabled it (`/advisor <model>`, only one of a higher level than the session's), consult it only at those 3 moments, never in mechanical steps; `/advisor off` removes it. §14.3.4, §14.3.5.
4. **Ask everything before starting.** In non-trivial tasks, all the doubts that change the outcome at once, with options and a recommended one (Claude Code: `AskUserQuestion`); do not ask what is resolved by reading the repo (§11.6). With no user to answer (unattended run): take the recommended option and list it as an assumption in the report. **Small** if it can be resumed with the request + `git diff` (direct); **large** if not (`odd/tasks/<feature>.md` with literal L1, Specs, Tasks with risk and Log; task by task; commits of ~400 lines). Review according to risk trivial / medium / high (§11.2, §11.3).
5. **Auto-compact.** When closing a phase or before a new task: state in `odd/tasks/<feature>.md` and propose compacting with a focus (Claude Code: `/compact Conservar: decisiones, archivos tocados, pendientes`; the agent cannot run it by itself). Unrelated new task: propose `/clear`. Never with a change half applied or a pending question. §14.4.
6. **Graphify without ceremony.** No startup or closing step: the git hook updates the graph on every commit. Search by name with `grep` / `Glob`; `graphify query` only for flow questions with no known name, with `graphify update .` right before and `--budget 800`; if it returns unrelated nodes, `grep`. If `graphify update .` fails (also with exit code 0: `Rebuild failed`, `worker failed`), warn with the command, the exact error and the probable cause; never continue silently. §14.5.
7. **Agent tools.** ponytail (minimal code, `ponytail-review` on the diff in every non-trivial change, loaded in the same batch of calls as the final build or lint, not in a separate turn, §11.3); agent-skills by phase, never the test ones; in each area, besides these rules, the external skill that applies according to the table in [§14.9](./references/14-agent-efficiency.md#149-external-skills-by-area) (the repo's rule wins); claude-code-setup: in a repo without `.claude/`, offer it at most once per conversation and run it if the user accepts. If one is missing, install it and announce in one line (in a read-only request it is not installed: only announce). §14.8.
8. **Security always (Red + Blue Team).** Every change passes the quick table of §15.2; high risk adds the deep offensive review (§11.3). Never disable protections (sanitizer, CSP, XSRF, backend validation). Never secrets in the front. Every vulnerability is reported, even if out of scope. A bare "auditá" or a security request ("auditá la seguridad", "¿es segura la app?", "pentest"): full red + blue + network audit of §15.14, fixing what is in scope. A question about something specific ("¿es seguro X?"): report only with a proposed fix and coverage of the part asked about (its areas in the table), with `security-audit` in guide mode and no deep tools. Read-only audit ("solo reportá") of a feature or of the repo: all of §15.14 without editing (step 7), with the deep tool for each sensitive area or finding (step 4) and `security-audit` in guide mode (in read-only its full run, which writes a report, goes only if the user asks for it; the audit that fixes runs it, step 5). In every audit, from each row goes one skill per attack class or control that applies to the scope (whether the control is there or missing), not the whole row (if several cover the same thing one is enough, the `offensive-*` first), and if the sweep is delegated, whoever orchestrates loads it before delegating (§14.9). Naming an external skill is not enough: it is loaded before reporting (Skill tool, or reading the `SKILL.md` of the skill installed in an agent that does not have it) and it is not skipped for cost: loading it is reading a guide, what is expensive is `claude-security` and the full run of `security-audit` with subagents. The coverage names the ones that were loaded; one that is not installed is announced in one line (read-only does not install) and noted in the coverage. `claude-security` (multi-agent scan, expensive) only with an explicit request or if the user accepts its cost, also in the full audit (§15.14 step 5). **`npm audit` always**: once per session, in the first non-trivial task and after each change in `package.json`/lockfile; report every finding and warn about runtime `high`/`critical`; with vulnerabilities, fix in this order: `ng update` of Angular within its major, `npm audit fix` and `overrides` for what remains; ask before `--force`, an Angular major change or an override that jumps a major (§15.10). See [15-security.md](./references/15-security.md).
9. **AI files in `.gitignore`.** At the start, verify that it excludes everything from AI and agents (`.claude/`, `CLAUDE.md`, `AGENTS.md`, `.cursorrules`, `graphify-out/`, `odd/tasks/`, etc.); if it does not exist, it is created with that plus `node_modules/`, `dist/` and `.angular/`; add what is missing in the first non-trivial task (trivial task: announce in one line); ask before `git rm --cached`. §10.9.
10. **Audit = full quality control.** Every audit request (full app, feature, folder or diff; with no scope, the full app) reviews quality, readability and maintenance, scalability, efficiency, duplicated and unused code, and agent instructions with `/claude-api prompt-audit` (§11.9). Each candidate verified against dynamic use; report with coverage per area and `file:line`. Fixes in small batches without changing behavior: deletes what is unused, unifies duplicates, optimizes; asks first only for visible changes, public API or large refactors. A bare "auditá" adds the full security audit of §15.14 (rule 8); security only runs only §15.14; quality only ("optimizá", "limpiá") adds the baseline security (§15.2, `npm audit`).
11. **Work cycle.** Assumptions made without asking: in one line. Each task with an executable done criterion before programming it; two sources that contradict each other are shown and asked about, never averaged; what a command answers is not answered by the model; the report says which check was skipped; build/lint are judged by new errors (build already broken before: `ngc --noEmit` and announce); 3 failed attempts on the same error = stop and report the blocker; when resuming, the commit of each task of `odd/tasks/<feature>.md` against `git log` and build (§11.2, §11.3, §11.6, §11.7). The final report lists the decisions the request did not fix and what each green check covered and did not cover. A user correction that serves future sessions is recorded in `tasks/lessons.md`, which is read at startup; a one-off slip is not (§11.8). Before the final report of a non-trivial change: the review for its risk (`ponytail-review` at minimum; high risk, such as auth, interceptors or `package.json`: the full row of §11.3) and the §14.9 skill for the area; what was skipped is said.

---

## 0. Stack and project assumptions

- **Angular 22+**; what is marked "v21" still holds unless stated otherwise. Project on v21 or lower: table in §20.8. **Standalone first**: no `NgModule` except third-party legacy.
- **Zoneless** (`provideZonelessChangeDetection()`, default v21+). **Never** `zone.js` or `provideZoneChangeDetection()`.
- **`OnPush` default since v22**; `Default` was renamed to **`Eager`** (deprecated). Rule 4.
- **Strict TypeScript 6**, no `any` or `$any()` in the template (an `<input>`'s value is read with a template variable, `#searchInput` → `searchInput.value`) (`strict`, `noImplicitAny`, `strictTemplates`; v22.2+: `strictUnclaimedEventNames` in `angularCompilerOptions`, detects misspelled outputs; v22.3+: `strictUnknownElements` and `strictNgTemplateTypes`, §2.1); TS 5.9 not supported; TS 7 not yet either (stays on 6.0.x, §2.1). Node 26 yes, Node 20 no.
- **`HttpClient` uses `FetchBackend`** by default: `withFetch()` unnecessary and deprecated. Upload progress: `withXhr()` (§5.9).
- **No test files, but everything tested**: never `*.spec.ts` or any test file on one's own (if the user explicitly asks for them, they are made); `skipTests: true` in schematics; verify with build, lint and a test in the app: reproduce first, repeat the check until it comes out right, with console, network and accessibility reviewed and evidence in the report. See [08](./references/08-sin-tests.md).
- Incremental Hydration on by default with `provideClientHydration()`. Static images with `NgOptimizedImage`.
- Accessibility: clean AXE + WCAG **AA** minimum; headless primitives with **`@angular/aria`** (v22+).
- **Component library** (look at `package.json`): **NG-ZORRO** if present; if not, **Angular Material**; if not, **own controls**. Never mix two or install one for a single control. §6.10. NG-ZORRO ≥ 22.1.2 (zoneless: ≥ 22.2.1) with a date adapter and i18n in `app.config.ts` (§10.10).

---
## Reference index (progressive disclosure)

Read only the reference for the task. Each file of more than 100 lines starts with its index: jump to the section.

| File | Topics | When to read it |
| :--- | :--- | :--- |
| [01-project-structure.md](./references/01-project-structure.md) | Folders, `@/` alias, naming, nesting, size limits, reusable UI. | When creating files or folders, or if something exceeds the line limit. |
| [02-typescript-signals.md](./references/02-typescript-signals.md) | TS 6, naming, derived types (§2.11), `input()` / `output()` / `model()`, `host: {}`, `inject()`, signals, `linkedSignal`, `untracked()`, `debounced()`, `injectAsync()`, `@Service()`, why not `effect()`, bounded RxJS, Request / Response and mapping, permissions and routes (§2.17). | Component, service or state logic. |
| [03-html-templates.md](./references/03-html-templates.md) | Control flow, `@let`, `@defer`, `@boundary`, projection, bindings, `@angular/aria`, NG-ZORRO tables, row selection and filters in the URL (§3.6), team directives. | Templates. |
| [04-resource-api.md](./references/04-resource-api.md) | `httpResource`, `rxResource`, `resource`, states, conditional fetch, mutations + `reload()`, polling a long job. | Async data, POST / PUT / DELETE. |
| [05-http-interceptors.md](./references/05-http-interceptors.md) | Functional interceptors, `HttpContextToken`, `ErrorHandler`, order, fetch vs `withXhr`, dates. | HTTP infrastructure. |
| [06-signal-forms.md](./references/06-signal-forms.md) | `form()`, schema, validators, `validateTree`, `applyEach`, accessible errors, custom controls and NG-ZORRO. | Forms. |
| [07-styles-scss.md](./references/07-styles-scss.md) | `@use` / `@forward`, tokens, nested BEM, `:host`, NG-ZORRO theming without `::ng-deep`, Material M3 (`mat.theme`), ITCSS, own layout (never `nz-row` / `nz-col`), custom UI from a `DESIGN.md` (§7.13). | Styles. |
| [08-sin-tests.md](./references/08-sin-tests.md) | No test files, `skipTests`, `guard-spec` hook, verifying without tests. | When generating with the CLI or verifying. |
| [09-performance-zoneless.md](./references/09-performance-zoneless.md) | Zoneless, `@defer`, `track`, lazy routes, guards and router, `shouldReuseRoute`, virtual scroll, hydration, budgets, leaks, profiling. | Slow UI, input that lags, view that does not update. |
| [10-environment-tooling.md](./references/10-environment-tooling.md) | Schematics, IIS `web.config`, .NET contract, runtime config, MCP and hooks, `baseHref`, local HTTPS, Docker, Service Worker (§10.14), AI `.gitignore`, NG-ZORRO 22 / Material setup, i18n. | Creating projects, deploying, integrating the backend, UI library. |
| [11-workflow-orchestration.md](./references/11-workflow-orchestration.md) | Explore before editing, `odd/tasks/<feature>.md`, verification, small commits, scope, questions, lessons, audit (§11.9). | Every non-trivial task and every audit. |
| [12-html5-semantics-seo.md](./references/12-html5-semantics-seo.md) | Semantic HTML5, landmarks, ARIA, native forms, SEO, `TitleStrategy`, focus. | Laying out HTML, auditing accessibility / SEO. |
| [13-css3-layouts-animations.md](./references/13-css3-layouts-animations.md) | `@layer`, `:has()`, motion (§13.31), Flexbox, Grid, `@container`, anchor positioning, `animate.enter` / `leave`, `@starting-style`, scroll-driven, view transitions, Baseline. | Layouts or animations. |
| [14-agent-efficiency.md](./references/14-agent-efficiency.md) | Caveman, libraries, subagents, advisor, auto-compaction, graphify, adapting to the agent, tools, external skills (§14.9). | Only the §14.x that an operating mode rule cites. |
| [15-security.md](./references/15-security.md) | Red Team per change, XSS, CSP, Trusted Types, tokens, OIDC, XSRF, open redirect, SRI, secrets, IIS headers, supply chain, live CVE lookup (§15.10), OWASP, full audit (§15.14), deployment, pipeline, workstation and network hardening (§15.15). | §15.2 in every change; §15.14 if security is asked for plainly, always with the live CVE lookup; the rest according to the area. |
| [16-websocket-signalr.md](./references/16-websocket-signalr.md) | SignalR, singleton per hub, reconnection, state in signals, typed contract, token, native WebSocket. | Real time (chat, presence, notifications). |
| [17-microfrontends.md](./references/17-microfrontends.md) | When yes / no, Native Federation v4, shell + remotes, communication, auth, versions, IIS, diagnosis (`NG0201`, `NG0912`). | Microfrontends. |
| [18-librerias-angular.md](./references/18-librerias-angular.md) | Creating the library and its entry points (`ng-packagr` and `@angular/build:library`), `peerDependencies`, SCSS / images / files as assets, `provideUiLib()`, private registry, semver, `npm pack` / `link`. | **Only** with a library in the workspace (`projectType: "library"` in `angular.json`), consuming the team's library or a request to create one. Otherwise, `shared/`. |
| [19-archivos-pdf-excel-editor.md](./references/19-archivos-pdf-excel-editor.md) | Downloads / uploads, CSV / Excel (`exceljs`), CSV injection, PDF (`pdfjs-dist`), TipTap v3. | **Only** if the screen handles files, exports, shows PDF or uses a rich editor. Platform before library. |
| [20-migracion-angular.md](./references/20-migracion-angular.md) | Migrating legacy in 12 steps: `ng update`, `application` builder, schematics, zoneless, gradual Signal Forms, "if it fails". | **Only** if the user asks to migrate or update. Never on one's own initiative. |
| [21-pull-requests-issues.md](./references/21-pull-requests-issues.md) | Reviewing a PR, answering a review, merging, from an issue to a PR. Not tied to a tool (Azure DevOps, GitLab, Bitbucket, GitHub). | **Only** on a request about a PR or an issue. |
| [checklists.md](./references/checklists.md) | Angular, HTML / CSS, security, production, process checklists; Do & Don't. | Before delivering or when reviewing a PR. |

## Before delivering

Reread the diff as a reviewer who did not see the task: the errors that remain are usually in what nobody asked to look at.

1. **Scope.** Nothing the request does not name; legacy only on the lines that change. The contract with the backend does not change without a request: every addition is code someone maintains.
2. **Correctness.** Loading, error (with retry) and empty states; data from the backend or the socket enters as `unknown` and goes through a parser that validates each field that is used (a date that does not parse is discarded, it does not reach the `date` pipe); nothing stays subscribed after the component is destroyed. No `catch` / `catchError` swallows silently: the user sees the error or it goes to the log.
3. **Security.** §15.2 on what was touched: user data never to `innerHTML` or `bypassSecurityTrust*`; links, only `http` / `https`. High risk (auth, tokens, interceptors, `package.json`): the review is part of finishing (what is touched decides it, not the size of the diff), not an extra or something to save: load `security-audit` in guide mode (one skill, cheap) and run `revisor-checklist` (if it touches auth, tokens, guards or auth interceptors, also `revisor-auth`); if the agent cannot launch subagents, go through all of [checklists.md](./references/checklists.md). What they flag (MEDIUM or higher) is fixed before the report; without that review, the report states it as a blocking pending item.
4. **Scalability.** Lists that grow with stable `track` and a cap or virtualization (§9.9.1); nothing heavy in the template (it goes to a `computed`).
5. **Accessibility and readability.** Real WCAG AA (label, focus, contrast also in states such as a chat's own bubble); domain names, small components, the style of the neighboring files.
6. **Verification.** Build with no new errors (rule 11; build already broken: `ngc --noEmit`); no test files (§8).

Then, [checklists.md](./references/checklists.md): the blocks the change touches.
