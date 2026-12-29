# Agent Guidelines (AGENTS.md)

This project strictly follows the **.NET 10 Backend Best Practices** defined in the project skills:

👉 **Skill Entrypoint**: [`skills/develop-back/SKILL.md`](./skills/develop-back/SKILL.md) (or [`.agents/skills/develop-back/SKILL.md`](./.agents/skills/develop-back/SKILL.md))

**How to load it (any agent):** at the start of every coding session, read `SKILL.md` fully. Then read only the `references/*.md` file (and section) that matches the current task, as listed in its reference index. Do not load all references at once.

**Code in English, always**: every identifier (variables, functions, classes, types, files, folders, tables, columns) and every code comment is written in English, also in a repo that already has Spanish names. Only user-facing text (messages, labels, translations) follows the product's language. Spanish in code only when the user asks for it explicitly. Never rename what already exists without a request; a name that must match an existing one (column, stored procedure, JSON field, published route) keeps it.

## Reference map

| Task | Reference |
| :--- | :--- |
| **NestJS API** (`nest-cli.json`): any task. Read it first; the .NET rows below do not apply | `references/22-nestjs.md` |
| Architecture shape (Clean or MVC); anything in an MVC repo | `references/23-arquitectura-mvc.md` |
| New files, folders, naming, size limits | `references/01-solution-structure.md` |
| Any C# code | `references/02-csharp-design.md` |
| Endpoint | `references/03-controllers.md` |
| Use case (request + handler) | `references/04-mediator-handlers.md` |
| Request / Response naming and mapping | `references/01-solution-structure.md` §1.2 |
| Repository, SQL, transactions, cache | `references/05-data-access-dapper.md` |
| Repository, LINQ, migrations (EF Core repos) | `references/15-data-access-ef-core.md` |
| Input validation | `references/06-validation.md` |
| Errors and responses | `references/07-errors-responses.md` |
| `Program.cs`, `appsettings`, DI, secrets | `references/08-configuration-di-secrets.md` |
| External HTTP integration | `references/09-http-integrations.md` |
| Logging and tests | `references/10-logging-tests.md` |
| Security review and dependency audit | `references/11-security.md` |
| Touching existing code | `references/12-tech-debt.md` |
| Any non-trivial task | `references/13-workflow-orchestration.md` |
| Delegating, compacting, graphify | `references/14-agent-efficiency.md` |
| Before delivering / reviewing a diff | `references/checklists.md` |

## Golden Rules

The rules below describe the Clean shape. In an MVC repo (a separate data project with `Interfaces/` + `Service/`, controllers and data access on the company library's base types, stored procedures; signs in §23.1), rules 2 and 4 do not apply, rules 1, 5, 6, 8 and 9 apply as adapted, and rule 11 applies only where the repo already has a test project (never create one unasked). The detail is in `references/23-arquitectura-mvc.md` §23.7, whose rules 1 to 9 are numbered as here.

1. **Thin controllers** (03): One action = receive the request, `await mediator.Send(request, cancellationToken)`, map to `ActionResult`. Never business logic, SQL, `try/catch` or validation in a controller. Every action has `[RoleAuthorization(...)]`.
2. **`CancellationToken` end to end** (03, 05): action → `mediator.Send` → handler → repository (`CommandDefinition`) → `HttpClient`. Never `CancellationToken.None` inside a request.
3. **Never SQL concatenated with input** (05, 15, 11): Always parameters or `Dapper.SqlBuilder`. Dynamic `ORDER BY` / column names only from a whitelist.
4. **Validate before touching data** (06): Every write request has its `AbstractValidator<TRequest>`; the handler calls `Guard.AgainstInvalidSpecification(validator, request)` first. Messages from `ErrorMessage`.
5. **Typed exceptions, `ProblemDetails` responses** (07): Never `BadRequest("text")`, empty `catch`, or `ex.Message` / stack trace to the client.
6. **Transactions only through `IUnitOfWork`** (05): Never open `SqlConnection` / `SqlTransaction` by hand in a handler.
7. **Never secrets in code or `appsettings*.json`** (08, 10): the value comes from Azure Key Vault (environment variables only where there is no Key Vault, §8). Never log tokens, connection strings, full CBU/CVU/CUIT or PII.
8. **No monolithic files, no crossed layers** (01): One class per file. Max 150 lines per controller or handler, 250 per repository, 300 per class, 40 per method.
9. **Lists: paged, stable order, empty means `204`** (03, 04, 06): `PagedResponse<T>` with a maximum `PageSize` and a stable `OrderBy` before `Skip` / `Take`. No results: the handler returns `null` and the action answers `NoContent()`.
10. **Security always** (11): Red Team review (§11.1) of every change. Dependency audit with `dotnet list package --vulnerable --include-transitive` when starting, after any package change and before delivering if the task touched packages; flag `High`/`Critical`; on vulnerabilities always fix: bump to the fixed version within the same major and pin a vulnerable transitive as a direct reference or in `Directory.Packages.props`; never bump a major version without asking (§11.4). Never disable protections. Report every vulnerability found, even out of scope. Never disable or exclude antivirus / endpoint protection: if it blocks a build, report it and let the user decide with whoever manages the workstations. Never open a tunnel or remote access to a local service without an explicit request (§11.9). **When asked for security** ("audit security", "is it safe?"; a bare "audit this" also runs the quality pass of §13.10): run §11.6, which reviews every security area (each one OK / finding / N/A), always queries CVEs live for the versions the repo declares (§11.4; the hand-kept tables of minimum versions never replace that query) and goes deeper with that area's skill (`offensive-*`, Anthropic-Cybersecurity-Skills, Cloudflare `security-audit`, `claude-security`) where there is a finding, the area is sensitive or the scope is large. A read-only audit ("only report") runs it too, without editing: it loads `security-audit` in guide mode and that area's skill (never `claude-security`, which needs an explicit request or accepted cost and, read-only, the user's OK to write its report outside the repo) before it reports (naming them is not enough), and a skill that is not installed is reported, not installed.
11. **Tests** (10): xUnit + Moq, `<Method>_When<Condition>_Should<Result>`. Before "done": `dotnet build` without new warnings; from medium risk, `dotnet test` of the UnitTest project green (§13.3). If it could not run, say so.
12. **Known tech debt** (12): Never copy it into new code, never fix it out of scope; report it in one line.
13. **No over-engineering** (13 §13.7.1): Simplest solution that solves today's request. No generic repository, AutoMapper, MediatR, `Result<T>`, layers or packages "just in case".
14. **AI files in `.gitignore`** (13 §13.9): exclude `.claude/`, `CLAUDE.md`, `AGENTS.md`, `.cursorrules`, `graphify-out/`, `odd/tasks/`... Ask before `git rm --cached`.
15. **Delegate only when it saves tokens**: orchestrate yourself; delegate to subagents `investigador` (searches/reads over 3+ files, logs, `dotnet build` / `dotnet test` output, docs), `ejecutor` (mechanical edits across 8+ files; below that, delegating cost more in a measured test) and `revisor-checklist` (large diffs) only if what you would read is 3x or more what you need to know. Small tasks, decisions and final review: do them yourself (§14.3.4).

## Agent Efficiency (always on)

Details in `references/14-agent-efficiency.md`.
0. **Adapt to the agent and models in use**: This file applies to any agent (Codex, Antigravity, Copilot, Cursor, Gemini CLI, Claude Code...). Model and tool names in the skill are examples: detect which agent and models you have and use the equivalent. Rules never change, only syntax (§14.7).

1. **Caveman mode**: Terse replies, no filler: an answer or final report says what changed, what failed and what the user must decide, and stops there. Audits, reviews, findings, security warnings and upfront questions take the space they need. Technical terms, code and errors exact. Normal prose for security warnings, irreversible actions, code, commits, PRs and docs.
2. **Ask before researching libraries**: If another agent session is open and knows the library (`Corp.*` private feed or public NuGet), ask it first. Then code in the repo that already uses it, then docs MCP, then XML docs in `~/.nuget/packages`, then web. `Corp.*` has no public docs: no MCP or web; if that is not enough, ask the user.
3. **Orchestrate (advisor strategy)**: The selected (main) model plans, decides and always reviews. Delegate to cheaper models (e.g. Sonnet/Haiku, mini, Flash) only when it saves tokens (rule 15), in parallel when independent. If the agent cannot spawn subagents, the main model does the whole task itself. Executors never guess: when stuck they return `NEEDS_ADVISOR: <question>`. Briefs carry only the compact skill rules that apply (§14.3.5). Before compacting, add the 5-line session summary (goal, findings, done, next, files) to the `odd/tasks/<feature>.md` Log (§14.4).
4. **Ask upfront**: Before non-trivial work, ask all questions that change the result in one turn, with a recommended option (endpoint contract, required role, target table/SP, cache yes/no). Read-only requests stay read-only. Classify: small if it can be resumed from the request plus `git diff` (work inline); large otherwise (`odd/tasks/<feature>.md` with L1 = verbatim request, Specs, Tasks with risk, Log; one task at a time; commits of ~400 lines). Review by risk: trivial (no behavior change: text, comments, formatting, mechanical rename) = diff + `dotnet build` + §11.1 questions, medium (everything else) = + `ponytail-review` (+ `dotnet test` if there is a test project), high (auth/JWT/permissions, secrets, SQL DDL/migrations, data deletion, `Program.cs` pipeline, `.csproj` packages) = + independent reviewer + deep offensive review with the area's skill (§13.2, §13.3, §11.6). Delegate only for a named reason: big exploration, parallel writers, context backstop, verifier of a high-risk task or of a large diff (3+ files) against the checklist; when in doubt, work inline (§14.3.4).
5. **Auto-compact**: At the end of each phase or before an unrelated task, save state to `odd/tasks/<feature>.md` and suggest the user compact (or start a new chat from `odd/tasks/<feature>.md`). Never mid-change or with a pending question (§14.4).
6. **Graphify (no ceremony)**: no startup or closing command; the git `post-commit` hook keeps the graph current. Search by name (symbol, file, literal text) with grep / Glob directly. `graphify query "<question>" --budget 800` only for a flow question with no known name, running `graphify update .` right before it, and back to grep if it returns unrelated nodes. Measured (§14.5): `grep -l` cost 10 to 120 times less than a graph query, also in a 12,600-node repo; `graphify update .` takes 17 s there, so it runs only before a query. If it fails (`command not found`, `Rebuild failed`, `worker failed`), report the exact error; fixes in §14.5.
7. **Agent tools**: ponytail (minimal code, `ponytail-review` on the diff for every non-trivial change, §13.3); agent-skills by phase; per area, the matching external skill from §14.9 (repo rules win). Claude Code also: claude-code-setup, offered at most once per conversation in a repo with no `.claude/` folder and run only if the user accepts. If one is missing, install it and say so in one line (§14.8); in a read-only request do not install it, only say so.
8. **Working loop**: state the assumptions you made without asking in one line. Before coding each task, define a done-check you can run (test, build, request), and finish only when it passes. When two sources disagree (request vs skill, two instruction files, code vs docs or SP), show both and ask; never pick one silently. Let commands answer what commands can (`graphify query`, grep, compiler, `dotnet test`). Report passed / failed / skipped test counts: "tests green" is false if any were skipped. Judge warnings and tests by new failures only. Tests assert the business intent, not the mock setup; E2E and tests against real services run only when the user asks (§10.2). After 3 failed fixes of the same error, stop and report the blocker with the exact error. When resuming, check the commit of each task in `odd/tasks/<feature>.md` against `git log` and `dotnet build` first (§13.2, §13.3, §13.6). In the final report, list the decisions you made that the request did not fix, and say what each passing check covered and what it did not. Record a user correction in `tasks/lessons.md` when it would help future sessions, not a one-off slip; read it at session start (§13.8).
