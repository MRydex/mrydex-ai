## 12. Known technical debt (do not repeat, do not fix unless asked)

Patterns from the reference repo that new code does not copy. Read when touching existing code.

Frequent patterns in the team's existing repos. New code does **not** copy them. The ones in the shared
infrastructure (`Mediator`, `Guard`, `UnitOfWork`) are **used** as they are in the repo
(examples in §4 and §5); what is not done is reimplementing them that way in a new repo or extending them
with the same defect; fix them only if the user asks or if the task already touches that line, with a one-line notice.

- Controllers without `CancellationToken` and `mediator.Send(request)` without a token.
- `Mediator` resolves handlers by reflection on every request and invokes `Handle` by string.
- `Guard.AgainstInvalidSpecification` returns only the first error and does not receive a `CancellationToken`.
- `UnitOfWork` with synchronous `BeginTransaction` / `Commit` / `Rollback`.
- Query repos that mix `DbSession` and `context.CreateConnection...`.
- `ServerCertificateCustomValidationCallback => true` in HTTP clients of Infrastructure.
- `[AllowAnonymous]` hubs that identify the user by `?username=` in the query; gateways that log `Path + QueryString` (§16).
- CORS with any origin + credentials; `CustomSecurityHeaderMiddleware` exists but is not registered.
- `configuration.GetValue<>` directly in DI and filters instead of Options.
- `Microsoft.Extensions.*` packages of a different major version than the TFM (e.g. 9.x/10.x on `net8.0`).
- Constants in a `struct` instead of a `static class`; typos in method, class and folder names.
- Isolated `ConfigureAwait(false)` in some clients; unnecessary `async/await` in decorator passthroughs.
- `appsettings` keys with spaces or typos.
- MediatR / AutoMapper / Mapster: where they already exist they are respected (new code in that feature uses them
  the same way) and they are not added to a repo that does not use them. Existing profiles are not migrated; in a
  repo without a mapper, project directly to the `Response` (§1.2). The current versions of MediatR and AutoMapper
  require a commercial license key, and AutoMapper has a version floor where it already exists: 15.1.4 or 16.3.0
  (CVE-2026-128081 and CVE-2026-128082, 13/11/2026: `MaxDepth` is not applied in polymorphic maps or constructor
  parameters, and a `StackOverflowException` ends the process). A graph that comes from the request is not mapped
  with AutoMapper without a depth cap. In a repo that uses them, the dependency audit (§11.4) reports it; moving to
  a new major version may change the license, so ask first.
- Validation with `new XValidator().Validate(request)` inside the handler instead of an injected `IValidator<T>` + `Guard`.
- Classic constructors with `_x` fields mixed with primary constructors; `class` requests with `init` instead of `record`.
- Custom `ProblemDetails` that duplicates ASP.NET's; `WebExceptionPresenter` by reflection instead of `IExceptionHandler`.
- Environment by custom key (`AppConfiguration:Environment == "DEV"`) instead of `IHostEnvironment`.
- `Newtonsoft.Json` alongside `System.Text.Json`.
- `SmtpClient` without `using` and mail HTML with unencoded user input.
- Manual `connection.BeginTransaction()` in repos instead of `UnitOfWork`.
- Inline query with `QueryAsync(sql, params)` without `CommandDefinition`, `CancellationToken` or timeout; generic `catch (Exception)` in repos.
- `KeyVault:ClientSecret` or connection strings in the versioned `appsettings.json`.
- Duplicate registrations in DI.
- MVC repos: also the list in §23.8.
