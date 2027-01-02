---
name: develop-back
description: >
  Team conventions for .NET 10 backend APIs (ASP.NET Core, Clean Architecture or MVC, own mediator, FluentValidation, ProblemDetails, Dapper / EF Core, Key Vault, OWASP security, xUnit + Moq, Azure DevOps with SonarCloud) and the agent's way of working (caveman, graphify, subagents). Use always, before the first tool, in any repo with *.sln, *.csproj or Program.cs, for any request: questions, explanations, review, debugging, refactor or changes, even if it does not mention .NET. Includes requests about endpoints, controllers, handlers, validation or errors; data access (SQL, stored procedures, transactions, cache); the contract with the front (Request / Response, mapping, paging); configuration (appsettings, Options, secrets); integrations (HttpClient, Polly); logging, tests or pipelines; API security audits; and audits of quality, efficiency, duplicated and unused code, asked in English or Spanish. Also NestJS (nest-cli.json). Not in games.
metadata:
  version: 5.0.16
  triggers:
    files:
      - "**/*.sln"
      - "**/*.csproj"
      - "**/Program.cs"
      - "**/*.cs"
      - "**/appsettings*.json"
      - "**/*.sql"
      - "azure-pipelines*.yml"
      - "**/nest-cli.json"
    keywords:
      - dotnet
      - c#
      - asp.net core
      - endpoint
      - controller
      - mvc
      - handler
      - mediator
      - dapper
      - ef core
      - sql
      - stored procedure
      - transacción
      - transaction
      - validación
      - validation
      - fluentvalidation
      - nestjs
      - typeorm
      - signalr
      - websocket
      - hub
      - problemdetails
      - appsettings
      - key vault
      - httpclient
      - polly
      - cache
      - request
      - response
      - mapeo
      - mapping
      - logging
      - xunit
      - pipeline
      - sonarcloud
      - seguridad
      - security
      - auditá
      - audit
      - código sin usar
      - unused code
      - código duplicado
      - duplicated code
---

# Backend Development — Team Best Practices (.NET 10)

**Mandatory** conventions for ASP.NET Core (.NET 10) APIs and rules for how the agent works. Order: rules, operating
mode. Stack in §0; detail in `references/`.

> **NestJS repo** (`nest-cli.json` or `@nestjs/core` in `package.json`): it is backend and is governed by
> [22-nestjs.md](./references/22-nestjs.md); read it before the rest of this file. From this file apply "Skill scope",
> "Simplicity", "Operating mode" and "Before delivering", reading `dotnet build` / `dotnet test` as the `build`, `lint`
> and `test` scripts of `package.json`, xUnit + Moq as the repo's runner (§22.11), `dotnet list package` as
> `npm audit`, and the checklist as its NestJS block. **Do not apply** the master rule, the 9 rules below (their
> translation is in §22.0), §0 or references 01 to 10 and 15 to 20. Still applying: workflow (§13, §14), PR (§21) and
> security: from §11 only the method (§11.1, §11.6), because its examples are C#; the controls, sweeps and minimum
> versions for Nest are in §22.15. The table in §22.0 says which sections of 22 to read according to the request.
> `develop-front` is not loaded just because there is TypeScript.

> **Master rule**: if .NET 10 has a modern and safe way (primary constructors, records, `IExceptionHandler`,
> `ProblemDetails`, Options with `ValidateOnStart`, typed `HttpClient`, `CancellationToken`, Dapper's
> `CommandDefinition`), **always use it**. The legacy form only for interoperability with existing code, justified in
> the PR.

> **Skill scope**:
>
> - The references are **conventions with examples**, not the project's code. Never describe the app with the
>   examples: answer only with what exists in the repo (`file:line`); if it is not there, say so.
> - The rules apply to the code that is written or modified. Names and APIs of external packages (public NuGet,
>   `Corp.*` from the private feed) are not judged or renamed.
> - **Code in English, always.** Variables, functions, classes, types, files, folders, tables, columns and code
>   comments are written in English, also in a repo that already has Spanish names: no programming in Spanish. Only
>   the texts the user sees (messages, labels, translations) go in the product's language. Spanish in code only if the
>   user explicitly asks for it for something specific. What already exists is not renamed without a request, and a
>   name that must match an existing one (column, SP, JSON field, published route) keeps it.
> - `Corp` is a **placeholder** for the company prefix (`Corp.*`, `ICorpLoggerHandler`, `ICorpAuthHttpService`), like
>   `MainDb`. In the repo, use the real names. In MVC, `CorpController`, `RunAsUserAsync`, `CorpException`, `ICorpDb`
>   and the rest of the types in §23 are also placeholders: the real ones are read from the neighboring file.
> - The skill is no reason to refuse. Do what was asked with the conventions; if there is a better approach, propose it
>   in one line and the user decides. Only exception: security (§11).
> - Known technical debt (§12) **is not repeated** in new code nor fixed out of scope: it is reported in one line.
> - **The repo rules on form.** If the repo already solves something another way (Minimal APIs, no mediator, no
>   FluentValidation, no own `IExceptionHandler`, fakes instead of Moq, other test naming, another auth scheme, another
>   docs folder), follow its pattern and do not introduce the skill's; the language of the code is not part of this:
>   new code goes in English. Neither the code nor its comments cite the skill (`§6`, "per the skill"): the reason is
>   written in your own words. The rules below are the default form in new repos or ones that already use it. Security
>   is never lowered: a new endpoint ends up at least as protected as its neighbors. In an audit, a skill convention
>   that the repo does not use is reported as an improvement (LOW), not as a bug.
> - **Read-only request** (question, explanation, review or "solo reportá" audit): do not edit, do not install, do not
>   write files. Search as in rule 6 (`grep` / Glob; `graphify query` only with no known name); what is missing in
>   `.gitignore`, tools or skills is reported in one line; `dotnet list package` with `--no-restore`, only in a review
>   or audit (if it fails for lack of restore: versions from the `.csproj` and warn; in a question or explanation
>   `dotnet list package` does not run, and the external skills of §14.9 are not loaded except `security-audit` in
>   guide mode (and `security-and-hardening` for STRIDE) if the question is about security); what would require
>   touching `.editorconfig` is checked by hand.
> - **Repo with front and back** (`develop-front` is also activated): each skill governs its files (this one, `.cs`,
>   `.sql`, `appsettings`, pipelines); what says "once per session" runs only once.

> **Simplicity**: the simplest solution that solves what was asked. No abstractions, layers, generics, single-use
> interfaces (except repositories and external clients, which carry an interface by convention), patterns or packages
> "just in case": abstract only at the second use. No generic Repository, AutoMapper, MediatR, `Result<T>` or new
> buses if the repo does not use them (§13.7.1). In a new repo: the form chosen in §23.1 is created (Clean, the default
> form: the 4 projects of §1 and the minimal mediator of §4, Onion only if the type of use calls for it, §1.5; MVC: the
> 2 projects of §23.2); what comes from the `dotnet new` template is deleted (WeatherForecast, `UnitTest1`, sample
> comments); no fields or services the request does not name (audit dates, `TimeProvider`); comments in English.

---

## Architecture form: Clean or MVC (always read)

Before the first edit, check which form the repo has (§23.1):

- **Clean** (default, with Onion as a variant, §1.5): `Api` → `Application` (mediator, handlers) → `Domain`,
  `Infrastructure`. The rules below and 01 to 07 apply.
- **MVC**: `<Api>` (controllers over `CorpController`) → `<Data>` (the data project, with whatever name it has in the
  repo: `Interfaces/`, `Service/`, `Models/`) → `ICorpDb` → stored procedures. Governed by
  [23](./references/23-arquitectura-mvc.md), which replaces 01 §1 to §1.2 and §1.4, 03, 04, 05 §5.1 to §5.3, 06 and 07.
  Of the rules below, 1 (via `RunAsUserAsync`, with the repo's `try/catch` in each action), 3, 7, the sizes in 8
  and the stable order in 9 are valid; 5 and 6 are valid adapted (`CorpException` without `ex.Message` to the client,
  `ICorpDb` transaction); the detail is in §23.7.
- **New repo**: ask which one, with the one recommended in §23.1; with no user to answer, Clean. Forms are not mixed
  and nothing is migrated without a request.

---

## The most violated rules (always read)

Clean form. In MVC, see the block above.

1. **Thin controllers.** Action = receive the request, `await mediator.Send(request, cancellationToken)`, map to
   `ActionResult`. Never business logic, SQL, `try/catch` or validation in the controller: it is not tested with the
   handler and duplicates rules. [03](./references/03-controllers.md).
2. **`CancellationToken` end to end.** Every action receives it and passes it to `mediator.Send`, the handler, the
   repository (`CommandDefinition(..., cancellationToken: ...)`) and `HttpClient`. Never `CancellationToken.None`
   except in background work with no request. [03](./references/03-controllers.md),
   [05](./references/05-data-access-dapper.md).
3. **Never SQL concatenated with input.** Always parameters (`@param` + anonymous object / `DynamicParameters`, or
   interpolated `FromSql` in EF) or `Dapper.SqlBuilder` / composed `Where` for dynamic filters. Dynamic `ORDER BY` /
   columns only from a whitelist. [05](./references/05-data-access-dapper.md), [11](./references/11-security.md).
4. **Validate before touching data.** Every write request has an `AbstractValidator<TRequest>` in
   `Dtos/<Feature>Dtos/Validators/`; the handler calls `Guard.AgainstInvalidSpecification(validator, request)` as its
   first line (with `cancellationToken` if the repo's Guard takes it; the team's does not, §12). Messages in
   `Domain/Structs/ErrorMessage.cs`, never loose literals. [06](./references/06-validation.md).
5. **Errors with typed exceptions, `ProblemDetails` response.** Throw `SystemValidationException` /
   `NotFoundException` / `CommandException` / `QueryException` / `ExternalApiException`; its `IExceptionHandler`
   builds the `ProblemDetails` and logs. Never `BadRequest("text")`, never an empty `catch`, never `ex.Message` / stack
   trace to the client. [07](./references/07-errors-responses.md).
6. **Transaction only via `IUnitOfWork`.** Multi-table with Dapper: `BeginTransaction` → command repos → `Commit`,
   with guaranteed `Rollback`; with EF, a single `SaveChangesAsync` (§15.5). Never `SqlConnection` /
   `SqlTransaction` by hand in a handler. [05](./references/05-data-access-dapper.md).
7. **Never secrets in code or in `appsettings*.json`.** `appsettings` stores the **name** of the secret; the value
   comes from Key Vault (`configuration[secretName]`); in an environment without Key Vault, from environment
   variables (§8). Never log tokens, connection strings, full CBU/CVU or PII.
   [08](./references/08-configuration-di-secrets.md), [11](./references/11-security.md).
8. **Never monolithic files or crossed layers.** One class per file (file = class). Maximum: controller 150 lines,
   handler 150, repository 250, class 300, method 40. Dependencies point inward: Api → Application → Domain;
   Infrastructure implements Application interfaces; Domain references no other projects (§1.4). If the domain has
   its own rules or is used by more than one host, the form is Onion (§1.5): decided by type of use when the repo is
   created. In MVC, the layers of §23.2. [01](./references/01-solution-structure.md),
   [02](./references/02-csharp-design.md).
9. **Lists: paginated, with stable order, and empty ⇒ `204`.** `PagedResponse<T>` with a maximum `PageSize` and a
   stable `OrderBy` before `Skip` / `Take` (without order, pages repeat or skip rows). No results: the handler returns
   `null` and the action responds `NoContent()`, with its `[ProducesResponseType(StatusCodes.Status204NoContent)]`.
   [03](./references/03-controllers.md), [04](./references/04-mediator-handlers.md),
   [06](./references/06-validation.md).

---

## Agent operating mode

Governs the whole session from the moment the skill is loaded. For sessions that do not touch .NET: bridge files in
the repo (`--bridge`: `CLAUDE.md`, `AGENTS.md`, `.cursorrules`).

0. **Adapt to the agent and models in use.** Detect the agent and the available models. Concrete names (Opus, Sonnet,
   Haiku, `/compact`, `AskUserQuestion`, `SendMessage`, `Agent`) are **examples**: translate to the equivalent; if
   there is none, documented fallback. The syntax changes, not the rule. §14.7.
1. **Caveman always, concise and short.** Everything the skill emits, also subagent reports. No filler or pleasantries.
   One status line per phase or long step. Final answer and report: what changed, what failed and what the user
   decides, and nothing else; audits, reviews, findings, security and prior questions take what they need; link files,
   do not repeat them. Technical terms, code and errors exact. Never omit negations. Normal prose: security warnings,
   irreversible actions, steps whose order compression would make ambiguous, when the user asks for clarification, and
   in code, commits, PRs and docs. §14.1.
2. **Libraries: ask before researching.** First another open session/agent that already works with that library
   (Claude Code: `ListAgents` + `SendMessage`; if there is none, go to the next step without asking other people's
   sessions) → repo code that already uses it → docs MCP → XML docs in `~/.nuget/packages` → web (Microsoft Learn,
   official repo). `Corp.*` has no public doc: no MCP or web; if that is not enough, ask the user. §14.2.
3. **The selected model orchestrates, decides and always reviews; delegates only if it saves tokens.** Delegate large
   searches/reads (3+ files, build logs, `dotnet test`, docs) and mechanical edits across 8+ files to `Explore`
   (Claude Code; elsewhere `investigador`), `ejecutor`, `revisor-checklist` (with 3 files, delegating cost 38% more,
   §14.3.4). Rule of thumb: delegate if what would have to be read is 3 times or more what needs to be known. Only for
   a named reason (big exploration, parallel writers, context backstop, verifier of a high-risk task or of a large
   diff (3+ files) against the checklist); in doubt, the orchestrator does it. 5+ independent units across the
   codebase: propose `/batch <instruction>`. Shared context in `tasks/brief-<task>.md`, with only the compact rules
   that apply. The executor does not guess: if it gets stuck it returns `NEEDS_ADVISOR: <doubt>`. The orchestrator
   steps in after orientation, when the executor gets stuck and before declaring done; native advisor: off by default,
   the installer does not configure it (§14.3.4); if the user turned it on (`/advisor <model>`, only one of a higher
   tier than the session's), consult it only at those same moments, never in mechanical steps; `/advisor off` removes
   it. §14.3.
4. **Ask everything before starting.** In non-trivial tasks, gather the doubts that change the result (endpoint
   contract, role, table/SP, cache yes/no) and ask them all at once, with options and a recommended one (Claude Code:
   `AskUserQuestion`). Do not ask what the repo resolves (§13.6). With no user to answer (unattended run): take the
   recommended option and list it as an assumption in the report. A task is **small** if it can be resumed with the
   request + `git diff` (directly); **large** if not (`odd/tasks/<feature>.md` with literal L1, Specs, Tasks with risk
   and Log; task by task; commits of ~400 lines). Review according to trivial / medium / high risk (§13.2, §13.3).
5. **Auto-compact.** When closing a phase or before a new task: state in `odd/tasks/<feature>.md` and propose compacting
   with a focus (Claude Code: `/compact Conservar: decisiones, archivos tocados, pendientes`; the agent cannot run it
   alone). Unrelated new task: propose `/clear`. Never with a change half-applied or a pending question. §14.4.
6. **Graphify without ceremony.** No startup or closing step: the git hook updates the graph on every commit. Search by
   name with `grep` / `Glob`; `graphify query` only for flow questions with no known name, with `graphify update .`
   right before and `--budget 800`; if it returns unrelated nodes, `grep`. If `graphify update .` fails (also with exit
   code 0: `Rebuild failed`, `worker failed`), warn with the command, the exact error and the probable cause; never
   continue silently. §14.5.
7. **Agent tools.** ponytail (minimal code; `ponytail-review` on the diff in every non-trivial change, loaded in the
   same batch of calls as the final build, not in a separate turn, §13.3); agent-skills by phase; in each area, besides
   these rules, the external skill that applies according to the table in
   [§14.9](./references/14-agent-efficiency.md#149-external-skills-by-area) (the repo's rule wins); claude-code-setup:
   in a repo without `.claude/`, offer it at most once per conversation and run it if the user accepts. If one is
   missing, install it and warn in one line (in a read-only request it is not installed: only warn). §14.8.
8. **Security always (Red + Blue Team).** Every change goes through §11.1 before delivery; high risk adds deep
   offensive review (§13.3). Never disable protections (token validation, roles, TLS, parameterization). Never secrets
   in code or in `appsettings*.json`. Every vulnerability is reported, even if out of scope. Plain "Auditá" or a
   security request ("auditá la seguridad", "¿es segura la app?", "pentest"): full red + blue + network audit of §11.6,
   fixing what is in scope. Question about something specific ("¿es seguro X?"): report only, with proposed fix and
   coverage of the part asked about (its areas in the table), with `security-audit` in guide mode and no deep tools.
   Read-only audit ("solo reportá") of a feature or of the repo: §11.6 in full without editing (step 7), with the deep
   tool of each sensitive area or one with a finding (step 4) and `security-audit` in guide mode (in read-only, its
   full run, which writes a report, happens only if the user asks for it; the audit that fixes runs it, step 5). In
   every audit, from each row goes one skill per attack class or control that applies to the scope (whether the control
   is there or missing), not the whole row (if several cover the same thing, one is enough, the `offensive-*` first),
   and if the sweep is delegated, whoever orchestrates loads it before delegating (§14.9). Naming an external skill is
   not enough: it is loaded before reporting (Skill tool, or reading the `SKILL.md` of the skill installed in an agent
   that lacks it) and it is not skipped for cost: loading it is reading a guide, what is expensive is `claude-security`
   and the full run of `security-audit` with subagents. The coverage names the ones that were loaded; one that is not
   installed is warned about in one line (read-only does not install) and noted in the coverage. `claude-security`
   (multi-agent scan, expensive) only with an explicit request or if the user accepts its cost, also in the full audit
   (§11.6 step 5). **Dependency audit always**: once per session, in the first non-trivial task, after every package
   change and before delivering if packages were touched; report every finding (§11.4).
   [11](./references/11-security.md).
9. **AI files in `.gitignore`.** When starting in a project, verify that it excludes everything from AI and agents
   (`.claude/`, `CLAUDE.md`, `AGENTS.md`, `.cursorrules`, `graphify-out/`, `odd/tasks/`, etc.) and add what is missing
   in the first non-trivial task (trivial task: warn in one line). Ask before `git rm --cached`. §13.9.
10. **Audit = complete quality control.** Every audit request (complete solution, project, feature or diff; with no
    scope, the complete solution) reviews quality, readability and maintenance, scalability, efficiency, duplicated and
    unused code, and agent instructions with `/claude-api prompt-audit` (§13.10). Each candidate verified against
    dynamic use (assembly scanning, reflection, mapping by name); report with coverage by area and `file:line`.
    Fixes in small batches without changing behavior and with `dotnet test` green: deletes what is unused, unifies
    duplicates, optimizes; asks first only about public contracts, schema or large refactors. Plain "Auditá" adds the
    complete security audit of §11.6 (rule 8); security only runs only §11.6; quality only ("optimizá", "limpiá") adds
    the base security (§11.1, §11.4).
11. **Work cycle.** Assumptions taken without asking: in one line. Each task with an executable definition of done
    before programming it; two sources that contradict each other are shown and asked about, never averaged; what a
    command answers the model does not answer; the report gives tests passed / failed / skipped; warnings and tests
    are judged by new failures; 3 failed attempts on the same error = stop and report the blocker; when resuming, the
    commit of each task of `odd/tasks/<feature>.md` against `git log` and `dotnet build` (§13.2, §13.3, §13.6, §13.7).
    The final report lists the decisions the request did not fix and what each green check covered and what it did
    not. A user correction that serves future sessions is recorded in `tasks/lessons.md`, which is read at startup; a
    one-off stumble is not (§13.8). Before the final report of a non-trivial change: the review of its risk
    (`ponytail-review` at minimum; high risk, such as auth, `Program.cs` pipeline, SQL DDL or `.csproj`: the full row
    of §13.3) and the §14.9 skill of the area; what was skipped is stated.

`§14.x` is in [14-agent-efficiency.md](./references/14-agent-efficiency.md); each `§N.x`, in `references/NN-*.md`.
Read only the section needed.

---
## 0. Stack and project assumptions

- **.NET 10 LTS** (`net10.0`), C# 14, `Nullable` and `ImplicitUsings` enabled in all projects. `Microsoft.*` packages
  (`Extensions`, `AspNetCore`, `EntityFrameworkCore`) on 10.x, aligned with the TFM.
  - Repo on `net8.0`: follow its TFM and 8.x packages. Migrate the TFM only on explicit request (a project change, not
    a feature change). No C# 13/14 features on `net8.0`.
  - `net8.0` and `net9.0` are out of support since 10/11/2026 (no security patches): it is reported as a security
    finding and migrating to `net10.0` is proposed ([19](./references/19-migracion-dotnet.md)), without migrating
    without a request (§11.4).
  - Minimum runtime in production: the one in §11.8. .NET 11 is STS and expires on the same day as .NET 10 LTS
    (14/11/2028): upgrade only if a feature of 11 is needed and on request.
- **ASP.NET Core Web API** with controllers (`ControllerBase` + `[ApiController]`). Do not introduce Minimal APIs in a
  repo with controllers; if the repo already uses Minimal APIs, follow its form ("The repo rules on form").
- **URL versioning**: `Asp.Versioning.Mvc` (+ `.ApiExplorer` with `SubstituteApiVersionInUrl = true` so the OpenAPI
  shows `v1`; with the version in the URL, `AssumeDefaultVersionWhenUnspecified` does not apply; with
  `Microsoft.AspNetCore.OpenApi`, `Asp.Versioning.OpenApi` + `MapOpenApi().WithDocumentPerVersion()`) →
  `api/v{version:apiVersion}/[controller]/[action]`, default `1.0`.
- **Own mediator** (`Application/Mediator`: `IMediator`, `IRequest<T>`, `IRequestHandler<TRequest,T>`). **Not**
  MediatR.
- **MVC** (repos with a data project and no `Application` or mediator, §23): `CorpController` + `I<Feature>Service` +
  `ICorpDb` from the corporate library over stored procedures; no mediator, FluentValidation or Dapper. The rest of §0
  applies the same, except what §23 replaces (§23.7).
- **FluentValidation 12** (`AddValidatorsFromAssembly`, invoked via `Guard`). Culture `es`.
- **Dapper** + `Microsoft.Data.SqlClient` + `Dapper.SqlBuilder` on SQL Server by default. **EF Core 10** only in repos
  that already have a `DbContext`. Do not migrate from one to the other or mix them in a feature without a request.
- **Cache**: `IMemoryCache` via `ICacheService`; Redis (`StackExchangeRedis`) optional by flag. Decorators with
  **Scrutor**.
- **Outgoing HTTP**: typed clients (`AddHttpClient<IX, X>`) + **Polly** (`RetryPolicy`) +
  `Corp.Extensions.HttpClient`. New repo with no precedent: `Microsoft.Extensions.Http.Resilience`
  (`Microsoft.Extensions.Http.Polly` is deprecated, §9).
- **Config and secrets**: `appsettings.{Env}.json` + **Azure Key Vault**
  (`Azure.Extensions.AspNetCore.Configuration.Secrets`).
- **Observability**: `Corp.Artifact.Observability` (`ICorpLoggerHandler`) + OpenTelemetry. **Not** Serilog.
- **Auth**: corporate token validated by `ValidateTokenFilter` (`ICorpAuthHttpService.IsValidAsync`) +
  `[RoleAuthorization(Roles.X)]` per action.
- **OpenAPI**: `Microsoft.AspNetCore.OpenApi` (`AddOpenApi` / `MapOpenApi`, OpenAPI 3.1) + Swagger UI, only outside
  Production. Swashbuckle only where it already exists.
- **Tests**: xUnit + Moq + native `Assert`; E2E with `WebApplicationFactory<Program>`. CI runs only `UnitTest` (§10.2).
- **CI/CD**: Azure DevOps (`*-<Project>.yml` per environment): private feed restore, dependency-check, SonarCloud,
  build, test with coverage, zip artifact. No Docker.

---

## Index of references

Read only the reference (and the `§N.x` section) that fits the task.

| File | Topics | When to read it |
| :--- | :--- | :--- |
| [01-solution-structure.md](./references/01-solution-structure.md) | Layers, location, naming, size limits, when to use Onion (§1.5). | When creating files or folders, setting up a new repo or module, or if something exceeds the line limit. |
| [02-csharp-design.md](./references/02-csharp-design.md) | Records, nullable, async, concurrency (I/O vs CPU, `WhenAll` with a cap), in-process shared state, UTC, `decimal`. | When writing any C# code. |
| [03-controllers.md](./references/03-controllers.md) | Routes, roles, `[ProducesResponseType]`, verbs and idempotency (`Idempotency-Key`), codes. | When creating or modifying an endpoint. |
| [04-mediator-handlers.md](./references/04-mediator-handlers.md) | `record` request, `internal` handler, `null` → 204. | When creating or modifying a use case. |
| [05-data-access-dapper.md](./references/05-data-access-dapper.md) | `UnitOfWork`, parameterized SQL, `SqlBuilder`, SP, bulk, cache, slow queries: plan and indexes (§5.4). | When touching repositories, SQL, transactions or cache, or facing a slow query. |
| [06-validation.md](./references/06-validation.md) | `AbstractValidator`, reusable ones, pagination, dates, free text without tags or code (§6.1). | When creating or modifying an input request. |
| [07-errors-responses.md](./references/07-errors-responses.md) | Exceptions, `ProblemDetails`, `PagedResponse<T>`. | When handling errors or defining responses. |
| [08-configuration-di-secrets.md](./references/08-configuration-di-secrets.md) | Options, secrets, DI, lifetimes, flags, `BackgroundService`, queues and jobs with several instances. | When touching `Program.cs`, `appsettings` or DI, or when creating a worker or job. |
| [09-http-integrations.md](./references/09-http-integrations.md) | Typed `HttpClient`, timeout, Polly, certificates. | When integrating an external system. |
| [10-logging-tests.md](./references/10-logging-tests.md) | Logging (corporate logger or `ILogger` + `[LoggerMessage]`), what is not logged, liveness / readiness, xUnit + Moq, E2E, load tests (§10.3). | When logging, writing tests, verifying a task or claiming performance. |
| [11-security.md](./references/11-security.md) | Red/Blue Team, OWASP API, dependencies, full audit (§11.6), JWT, policies, CORS, rate limiting, own IdP, LDAP and auth migration (§11.7), live CVE lookup (§11.4), current advisories and patched minimum versions (§11.8), hardening of the runtime, the deployment, the workstation and the network (§11.9). | Always: every change and code review; §11.6 if security is requested plainly, with the live CVE lookup always. |
| [12-tech-debt.md](./references/12-tech-debt.md) | Existing patterns that are not copied or fixed without a request. | When touching existing code. |
| [13-workflow-orchestration.md](./references/13-workflow-orchestration.md) | Plan, verification, commits, scope, questions, over-engineering, lessons, `.gitignore`, audit of unused and duplicated code (§13.10), build and environment gotchas (§13.11). | In every non-trivial task and every audit request. |
| [14-agent-efficiency.md](./references/14-agent-efficiency.md) | Caveman, libraries, subagents, advisor, compacting, graphify (failures), agent, tools, external skills by area (§14.9). | When a rule of the operating mode points to a §14.x: read only that section. |
| [15-data-access-ef-core.md](./references/15-data-access-ef-core.md) | `DbContext`, `AsNoTracking`, N+1, `FromSql`, migrations, EF Core 10 changes (§15.1). | When touching data in a repo with EF Core. |
| [16-signalr-hubs.md](./references/16-signalr-hubs.md) | Thin hub, `IHubContext` after commit, auth, groups (BOLA), IIS. | When creating or touching a hub or real-time events. |
| [17-contrato-openapi.md](./references/17-contrato-openapi.md) | Typed responses, `operationId`, enums, dates, additive changes, deploy with open tabs (`426` + `X-App-Version`, §17.12). | Only if the API already exposes OpenAPI/Swagger: when creating, changing or versioning an endpoint; §17.12 in every deploy that changes the contract. |
| [18-stored-procedures-sql.md](./references/18-stored-procedures-sql.md) | SP with Dapper/ADO.NET, output parameters, safe T-SQL, TVP, permissions, paginated SP (§18.10). | Only if the project already uses stored procedures or raw ADO.NET. |
| [19-migracion-dotnet.md](./references/19-migracion-dotnet.md) | Inventory, order, `Startup` → `Program`, Newtonsoft, what to do if it fails. | Only if the user asks to raise the target framework to net10. |
| [20-librerias-nuget-ci.md](./references/20-librerias-nuget-ci.md) | NuGet package, Azure DevOps YAML, Dockerfile, change of the update URL of a desktop app (§20.7), container and Kubernetes hardening (§20.9), the pipeline as an attack surface (§20.10). | Only if the repo publishes a NuGet package, has pipelines/Dockerfile/manifests or changes the update feed of a desktop app. |
| [21-pull-requests-issues.md](./references/21-pull-requests-issues.md) | Review a PR, respond to a review, merge, from an issue to a PR. Not tied to a tool (Azure DevOps, GitLab, Bitbucket, GitHub). | Only for a request about a PR or an issue. |
| [22-nestjs.md](./references/22-nestjs.md) | Modules, `main.ts`, controllers, DTOs and `ValidationPipe`, errors, TypeORM, config and secrets, guards, JWT and roles, tests. | Only in a NestJS repo: in every request. |
| [23-arquitectura-mvc.md](./references/23-arquitectura-mvc.md) | MVC form: when it is MVC and what to choose in a new repo (§23.1), structure, controller, service with `ICorpDb` and SPs, which rules apply (§23.7), debt and checklist. | Before the first edit in an MVC repo and when choosing the form of a new repo. |
| [checklists.md](./references/checklists.md) | Do & Don't; code, security, process. | Before delivering code or when reviewing a PR. |

---

## Before delivering

Reread the diff as a reviewer who did not see the task: the remaining errors tend to be in what nobody asked to look at.

1. **Scope.** Nothing the request does not name (fields, headers, configuration, refactors next door): every addition is
   code someone maintains. If the contract with the front changes, it is documented where the repo documents the
   integration and flagged (§17.8).
2. **Correctness.** Edge and error cases walked through. Every "check and then do" on shared state (counters, balances,
   statuses) is atomic in the database (transaction or `UPDATE ... WHERE` with affected rows): two requests at once, or
   two instances of the API, pass the check together. `lock` only if the app runs on a single instance, stated as an
   assumption. No `catch` swallows silently: it is logged with context (even if it is retried afterwards) or left to
   propagate, because an invisible error is never fixed. The guarantee goes in the code, not in an OS behavior (that
   Windows does not allow deleting an open file, for example): in another environment it disappears.
3. **Security.** §11.1 on what was touched; high risk, the full row of §13.3. Auth includes PIN, passwords, OTP and
   sessions; deleting data includes user files. In high risk (decided by what it touches, not by the size of the diff:
   4 files that delete user files are high risk), the review is part of finishing, not an extra or something to save:
   load `security-audit` in guide mode (one skill, cheap) and run `revisor-checklist` (auth, JWT, OIDC or CORS: also
   `revisor-auth`); if the agent cannot launch subagents, go through [checklists.md](./references/checklists.md) in
   full. What they flag (MEDIUM or higher) is fixed before the report; without that review, the report states it as a
   blocking pending item.
4. **Scalability.** In-process memory state (`static`, `ConcurrentDictionary`, `IMemoryCache` as source of truth) only
   if the app runs on one instance, stated as an assumption; paginated lists; heavy work outside the request.
5. **Readability.** Domain names, short methods with one responsibility, the style of neighboring files; no comments
   that repeat the code and no dead code.
6. **Tests.** They test behavior and each error case with its exact field and message (§10.2). With shared state, a
   test with parallel requests. Isolated: their own temp folders and clock, never real paths or data of the app.

Then, [checklists.md](./references/checklists.md): the blocks the change touches (it starts with the Do & Don't).
