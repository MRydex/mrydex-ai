## 19. .NET migration (target framework → net10.0)

Inventory, order, strategy, hosting changes, serialization and routing, and what to do if something fails. Read only when the user asks to raise the target framework.

Index: [19.1](#191-inventory-before-touching-anything) Inventory before touching anything ·
[19.2](#192-order-and-strategy) Order and strategy ·
[19.3](#193-packages) Packages ·
[19.4](#194-startupcs--programcs-minimal-hosting) `Startup.cs` → `Program.cs` (minimal hosting) ·
[19.5](#195-serialization-newtonsoft-vs-systemtextjson) Serialization: Newtonsoft vs System.Text.Json ·
[19.6](#196-changes-per-version-jump-that-break-the-most) Changes per version jump that break the most ·
[19.6.1](#1961-csproj-example-before-and-after) `.csproj` example before and after ·
[19.7](#197-verification-per-step) Verification per step ·
[19.8](#198-what-to-do-if-it-fails) What to do if it fails ·
[19.9](#199-migration-checklist) Migration checklist.

**When it applies**: **only** when the user explicitly asks to migrate the `TargetFramework` (for example `netcoreapp2.2`, `netcoreapp3.1`, `net5.0`, `net6.0`, `net8.0` → `net10.0`). Never as part of another task nor "while I'm at it" (§0, §13.5): a repo on another TFM keeps its TFM and its packages. If the project did not ask for a migration, do not propose it beyond one line. It is high risk (§13.3): it changes the `.csproj` and the `Program.cs` pipeline.

### 19.1 Inventory before touching anything

1. Separate branch and clean tree. `dotnet build` and `dotnet test` **green before** starting: if it is already broken, report it, do not mix it with the migration.
2. List the TFM of each project:

   ```bash
   grep -rn --include=*.csproj -E "TargetFramework|PackageReference" .
   ```

3. Build the dependency graph between projects (`ProjectReference`) and the list of packages with `dotnet list package --outdated` and `dotnet list package --deprecated`.
4. Check `global.json` (pinned SDK), `Dockerfile` (base image) and the pipeline (`UseDotNet@2`, `version:`): they must move to 10.x in the same change (§20).
5. Packages from the private feed (`Corp.*`): confirm with the user that a version compatible with `net10.0` or `netstandard2.0` exists. Without that version, that project is not migrated.
6. Write the plan in `odd/tasks/<feature>.md` (§13.2): one project per task, with risk and order.

### 19.2 Order and strategy

- **Order**: leaf projects first (those that do not depend on others: Domain, utilities), then those that depend on them, and last the Api and the test project. A `net10.0` project can reference a `netstandard2.0` / `net8.0` one, but not the other way around.
- **Direct jump vs step by step.** Recommended: go **directly to `net10.0` per project**, but reading the breaking changes guide of **each intermediate version** (from `netcoreapp2.2` to 10 you pass through 3.x, 5, 6, 7, 8, 9 and 10; Microsoft Learn: "Breaking changes in .NET"). Intermediate steps only if the direct jump does not compile and it is not clear why.
- **One migration per commit** (§13.4): one project or one package family per commit, with build and test green. Do not mix with refactors, renames, format changes or features.
- `global.json` with SDK 10 (`"version": "10.0.100", "rollForward": "latestFeature"`) if the repo already pins the SDK; if it does not have one, do not add it.
- **Central Package Management** (`Directory.Packages.props`) only if the repo already uses it or the user asks for it. If it exists, versions are raised there, not in each `.csproj`.
- SDK-style `.csproj`: if it is the old format (`<Project ToolsVersion=...>`), converting it is a separate step before changing the TFM.

### 19.3 Packages

- `<TargetFramework>net10.0</TargetFramework>` in each `.csproj` and the `Microsoft.*` packages (`Extensions`, `AspNetCore`, `EntityFrameworkCore`) on **10.x**, aligned with the TFM (§0, §12: mixing majors is known debt).
- Raise one family at a time: first `Microsoft.*`, build; then EF Core, build; then third parties (Dapper, FluentValidation, Polly, Scrutor...), build. Each with its commit.
- Third-party packages are raised to the latest stable version that supports `net10.0`; major changes (FluentValidation, Polly, Swashbuckle) are read in their migration guide before raising.
- `Microsoft.AspNetCore.App` as a `PackageReference` (2.x) → `<FrameworkReference Include="Microsoft.AspNetCore.App" />` or `Sdk="Microsoft.NET.Sdk.Web"`; the metapackage is no longer referenced.
- Packages with no version for `net10.0` and no replacement: stop and ask (§13.6). Do not copy their code into the repo without agreeing on it.
- When the migration is finished: full dependency audit (§11.4).

### 19.4 `Startup.cs` → `Program.cs` (minimal hosting)

**When it applies**: the repo uses `Startup.cs` / `WebHost.CreateDefaultBuilder`. It is a change **separate** from raising the TFM, in two steps and with their own commits:

1. `WebHost` / `WebHostBuilder` are marked obsolete in .NET 10 (the compiler warns; read the message and the ASP.NET Core 10 breaking change). Intermediate step that keeps `Startup`: `Host.CreateDefaultBuilder(args).ConfigureWebHostDefaults(web => web.UseStartup<Startup>())`.
2. Then, minimal hosting (below).

```csharp
// Program.cs (minimal hosting)
var builder = WebApplication.CreateBuilder(args);

builder.Services.AddApplicationServices();
builder.Services.AddInfrastructureServices(builder.Configuration);
builder.Services.AddControllers();

var app = builder.Build();

app.UseExceptionHandler();
app.UseHttpsRedirection();
app.UseRouting();
app.UseAuthentication();
app.UseAuthorization();
app.MapControllers();

app.Run();
```

- `ConfigureServices(IServiceCollection)` → `builder.Services...`; `Configure(IApplicationBuilder, IWebHostEnvironment)` → `app...`. **The pipeline order is kept exactly**: moving it changes behavior (auth before routing, CORS, exception handler).
- `IHostingEnvironment` / `IApplicationLifetime` (obsolete) → `IWebHostEnvironment` / `IHostApplicationLifetime`. The environment through `IHostEnvironment` (§8).
- Extension methods per layer (`AddApplicationServices`, etc., §8) do not change: they are called the same way.
- Tests with `WebApplicationFactory<Program>`: in net10 the SDK generates `public partial class Program`, it does not need to be declared; in net8 add it (`public partial class Program { }`) only if the tests need it.
- A repo that is already minimal on `net8.0` does not need this step.

### 19.5 Serialization: Newtonsoft vs System.Text.Json

- Since ASP.NET Core 3.0 the default is `System.Text.Json`. A repo coming from 2.x uses Newtonsoft by default; when migrating, the JSON behavior changes.
- **If the contract with the front depends on Newtonsoft** (`[JsonProperty]` attributes, custom `JsonConverter`, `JObject`, `null` and dates with their format), keep it: `builder.Services.AddControllers().AddNewtonsoftJson()` (package `Microsoft.AspNetCore.Mvc.NewtonsoftJson` 10.x, at the floor of §11.8: the runtime does not update it). Removing it is another task, with a request (§12).
- If you migrate to `System.Text.Json`, differences that break contracts:
  - Property names: MVC uses `JsonSerializerDefaults.Web` (camelCase, case-insensitive on deserialization). A `JsonSerializer` used outside MVC is case-sensitive and does not change the casing.
  - Enums: number by default in both; strings only with `JsonStringEnumConverter` (§17.5).
  - `null` in the request: `JsonIgnoreCondition`, `required` and nullability act differently (§17.5).
  - Dates: strict ISO 8601; custom formats need a `JsonConverter`.
  - Private fields, `JObject` / `dynamic`, reference cycles and comments or trailing commas in the JSON: they do not work the same (`ReferenceHandler`, `JsonNode`).
- Verify with the OpenAPI document before/after and a contract test on the main endpoints (§17.8).

### 19.6 Changes per version jump that break the most

| Origin → destination | What to look at |
| :--- | :--- |
| 2.x → 3.x | Endpoint routing (`UseMvc` → `UseRouting` + `UseAuthorization` + `MapControllers`), `AddMvc` → `AddControllers`, Newtonsoft is no longer the default, `Microsoft.AspNetCore.App` as `FrameworkReference`, `IHostingEnvironment` obsolete. |
| 3.x → 5 / 6 | Minimal hosting (optional), nullable enabled by template (new warnings), `Startup` still works. |
| 6 → 8 | `HttpClient` changes, EF Core changes (LINQ translations), stricter `System.Text.Json`. |
| 8 → 9 / 10 | APIs marked `[Obsolete]` that become errors, OpenAPI changes (`AddOpenApi`), EF Core 10, default C# version. |
| 10 → 11 | `Microsoft.OpenApi` 3.x (transformers) and OpenAPI 3.2 document by default, EF Core 11 (`Microsoft.Data.SqlClient` 7.x with the floor of §11.8, split queries, migrations), Kestrel stricter with the HTTP protocol, `ConcurrencyLimiter` middleware and MVC compatibility options removed. |
| Any | Consult "Breaking changes in .NET N" and "Breaking changes in ASP.NET Core N" of **each** version crossed. |

- On reaching 10, what changes with no compile error: EF Core 10 (SQL of `Contains`, parameter names,
  `Application Name`, first migration: §15.1, §15.7); the `IExceptionHandler`s have to log themselves (§7);
  `KeyedService.AnyKey` throws or returns nothing (§8); OpenAPI transformers with `JsonNode` and integers as strings in the
  document (§17.1, §17.5).
- On reaching 11 (only with a request), what changes with no compile error: the OpenAPI document comes out as 3.2 (§17.1);
  a split query with concurrent writes throws and `Migrate()` throws without migrations (§15.1); OIDC with `max_age`
  validates `auth_time` (test the login against the real identity provider; if it fails, fix the provider, do not
  turn the validation off); the hosting emits the OpenTelemetry HTTP tags, `http.route` changes on
  conventional routes and the duration metric adds `error.type` (review dashboards and alerts before the deploy); response
  compression always emits `Vary: Accept-Encoding`; Identity external login keys are compared ordinally;
  a failing `BackgroundService` makes `RunAsync` / `StopAsync` throw and the process exits with a non-zero code
  (review the restart policy of the service or the container); the conversion from `double` to `decimal` changes:
  `[InlineData(0.1)]` on a `decimal` parameter gives `0.1000000000000000055511151231m` and `Assert.Equal(0.1m, …)`
  fails, so those cases go with `TheoryData<decimal>` and `[MemberData]`; after raising EF Core a
  migration is added to regenerate the snapshot (§15.1).
- With the endpoint routing of 3.x, the order `UseRouting` → `UseCors` → `UseAuthentication` → `UseAuthorization` → `UseEndpoints` / `MapControllers` is mandatory.
- Obsolete APIs are replaced with the one the compiler message indicates (`CS0618`): the warning is not suppressed "to make it compile" (§13.7).
- New migration code uses the modern form (§0 master rule) only where the migration already forces touching that line; the rest, untouched (§13.5).

### 19.6.1 `.csproj` example before and after

```xml
<!-- Before: netcoreapp2.2 -->
<Project Sdk="Microsoft.NET.Sdk.Web">
  <PropertyGroup>
    <TargetFramework>netcoreapp2.2</TargetFramework>
  </PropertyGroup>
  <ItemGroup>
    <PackageReference Include="Microsoft.AspNetCore.App" />
    <PackageReference Include="Newtonsoft.Json" Version="12.0.3" />
  </ItemGroup>
</Project>

<!-- After: net10.0 -->
<Project Sdk="Microsoft.NET.Sdk.Web">
  <PropertyGroup>
    <TargetFramework>net10.0</TargetFramework>
  </PropertyGroup>
  <ItemGroup>
    <!-- Microsoft.AspNetCore.App already comes with the Web SDK: remove the PackageReference -->
    <!-- 10.0.16 or higher: 10.0.0 to 10.0.15 have CVE-2026-133292 (§11.8) -->
    <PackageReference Include="Microsoft.AspNetCore.Mvc.NewtonsoftJson" Version="10.0.16" />
  </ItemGroup>
</Project>
```

- Enabling `Nullable` and `ImplicitUsings` (§0) in a migration generates many warnings: do it in a **separate** commit, after everything compiles and the tests pass, and only if the user asked for it. It is not part of raising the TFM.
- Exact version, no wildcards (§11.1 point 8); use the latest stable 10.x available, `10.0.0` is illustrative.
- EF Core: moving from EF Core 2.x/3.x to 10 changes the generated SQL and the tracking; review §15 and run the repository tests against a real database before calling the step done.

### 19.7 Verification per step

For each migrated project or package family:

1. `dotnet restore` and `dotnet build` without errors and **without new warnings** (obsolete ones are noted, not hidden).
2. `dotnet test` of the project's tests and of those that reference it, green (§13.3).
3. When the Api already compiles: start it and test the main endpoints with a real token, or say it could not be done (§13.3).
4. Commit the step (§13.4) with a message like `chore(deps): net6.0 -> net10.0 en Corp.Domain`.
5. On closing: `dotnet list package --vulnerable` and `--deprecated`, the minimums of §11.8 and the Zero Wire feed against the new runtime (§11.4), `Dockerfile` and pipeline on 10.x (§20), and `odd/tasks/<feature>.md` updated.

### 19.8 What to do if it fails

| Failure | What to do |
| :--- | :--- |
| A package has no version for `net10.0` | Look for a new version or an official replacement; if there is none, stop and ask. Do not lower the project TFM nor copy the code without agreeing on it. |
| Compile errors from an obsolete or removed API | Read the breaking change of that version and use the documented replacement. Never mass `#pragma warning disable`. |
| Tests that passed and now fail | Revert the last commit, isolate the change (package, TFM or code) and raise again one piece at a time. The test is not deleted or relaxed (§13.3). |
| The JSON of an endpoint changed | Almost always Newtonsoft ↔ System.Text.Json: keep `AddNewtonsoftJson` or fix the converter (§19.5). Compare OpenAPI (§17.8). |
| 404 / 401 / CORS after moving to endpoint routing | Pipeline order (§19.6). Restore the original order before debugging anything else. |
| An internal dependency (`Corp.*`) does not load | Confirm the compatible version of the private feed with the user. Without it, that project stays on its TFM (multi-target with `<TargetFrameworks>` only if needed and the user approves). |
| It fails only in the pipeline | Compare pipeline SDK vs local (`UseDotNet@2`, `global.json`, Docker image, §20). |
| The origin of the error is not clear | Go back to the last green commit and repeat with a smaller jump. If still stuck: `NEEDS_ADVISOR` / ask the user with the exact error. |

### 19.9 Migration checklist

- [ ] Explicitly requested by the user; done on a separate branch, build and tests green before starting.
- [ ] Inventory of TFMs and packages; leaves first order; plan in `odd/tasks/<feature>.md`.
- [ ] One commit per step; no refactors or format changes mixed in.
- [ ] `Microsoft.*` on 10.x aligned to the TFM; third parties checked against their guide.
- [ ] Newtonsoft kept if the contract depends on it; contract verified before and after.
- [ ] `Program.cs` pipeline order kept.
- [ ] `Dockerfile`, `global.json` and pipeline on 10.x (if they exist).
- [ ] Dependency audit §11.4 run at the end.
