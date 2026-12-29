## 17. OpenAPI contract

Typed responses, errors, enums, dates and compatible changes of the OpenAPI document. Read when creating, modifying or versioning an endpoint, or when touching the OpenAPI configuration.

Index: [17.1](#171-minimal-registration-net-10) Minimal registration (.NET 10) ·
[17.2](#172-declared-responses) Declared responses ·
[17.3](#173-errors-as-problemdetails) Errors as `ProblemDetails` ·
[17.4](#174-stable-operationid) Stable `operationId` ·
[17.5](#175-enums-nullables-and-types) Enums, nullables and types ·
[17.6](#176-dates) Dates ·
[17.7](#177-paging-and-comments) Paging and comments ·
[17.8](#178-compatible-changes-and-breaking-changes) Compatible changes and breaking changes ·
[17.9](#179-security-of-the-document-and-the-ui) Security of the document and the UI ·
[17.10](#1710-deprecating-and-retiring) Deprecating and retiring ·
[17.11](#1711-generated-typescript-clients) Generated TypeScript clients ·
[17.12](#1712-deployment-with-open-tabs-old-front-against-new-api) Deployment with open tabs (old front against new API) ·
[17.13](#1713-contract-checklist) Contract checklist.

**When it applies**: the API already exposes OpenAPI (`Microsoft.AspNetCore.OpenApi` with `AddOpenApi` / `MapOpenApi`, or Swashbuckle where it already exists) or the user asks for it. If the project does not use it, do not add it. Do not switch libraries (Swashbuckle ↔ `Microsoft.AspNetCore.OpenApi`) without an explicit request: it is a project change, not a feature change. The basics of controllers and `[ProducesResponseType]` are in §3; the full contract is here.

> The OpenAPI document **is** the contract with the front. What appears in the generated JSON is what the client consumes, not what the C# "meant".

### 17.1 Minimal registration (.NET 10)

```csharp
builder.Services.AddOpenApi();            // OpenAPI 3.1 by default

var app = builder.Build();

if (!app.Environment.IsProduction())      // the condition the repo already uses (§0: may include QA/Test); never in Production
{
    app.MapOpenApi();                     // /openapi/v1.json
    // UI (Swagger UI, Scalar...) only here, with the library the repo already uses
}
```

- With Swashbuckle already installed: `AddSwaggerGen` / `UseSwagger` / `UseSwaggerUI` the same way, with the same environment condition (document at `/swagger/v1/swagger.json`). Do not migrate.
- With URL versioning (§0, `Asp.Versioning.Mvc`): one document per version (`AddOpenApi("v1")`, `AddOpenApi("v2")`), not a mixed one.
- Transformers in .NET 10 (`Microsoft.OpenApi` 2.0): values are `JsonNode`, not `OpenApiAny`
  (`schema.Example = new JsonObject { ["total"] = 0 };`), and `Nullable` is gone from `OpenApiSchema`: nullability is
  `JsonSchemaType.Null` inside `schema.Type`. A transformer written for .NET 9 does not compile without that change.
- When migrating to .NET 11 (only on request, [19](./19-migracion-dotnet.md) §19.6): `AddOpenApi()` generates OpenAPI 3.2 and
  `Microsoft.OpenApi` goes up to 3.x (a transformer that does more than read is reviewed against the upgrade guide). If the
  front or a tool generates its client against 3.1, pin the version:
  `options.OpenApiVersion = OpenApiSpecVersion.OpenApi3_1`. Before telling the front (§17.8), diff the document
  against the previous one: version, responses per status (all `ProducesResponseType` entries of the same
  status come out) and server URL (no trailing slash with an empty `PathBase`).
- An endpoint that must stay out of the document: `[ApiExplorerSettings(IgnoreApi = true)]` (controllers) or `.ExcludeFromDescription()` (minimal API).

### 17.2 Declared responses

Every action declares **all** the responses it can return, with the real type. A `200` with no type generates `object` in the front's client.

```csharp
[HttpGet("{id:int}", Name = "GetItem")]
[ProducesResponseType<ItemResponse>(StatusCodes.Status200OK)]
[ProducesResponseType<ProblemDetails>(StatusCodes.Status404NotFound)]
public async Task<ActionResult<ItemResponse>> GetItem(int id, CancellationToken cancellationToken)
    => Ok(await mediator.Send(new GetItemRequest(id), cancellationToken));
```

- Generic attribute `[ProducesResponseType<T>(status)]` (since .NET 7) in new code; in an existing controller, the form it already uses (`typeof(T)`, §3).
- The common 400 / 401 / 403 / 500 go at class level (§3); on the action, only its own (`404`, `409`, `201`, `204`).
- `204` with no type: `[ProducesResponseType(StatusCodes.Status204NoContent)]`. Applies to empty lists (§3, §4).
- In minimal APIs (only where the repo already uses them): `TypedResults` and `Results<Ok<ItemResponse>, NotFound<ProblemDetails>>` as the return type; the document comes out by itself, with no attributes.
- Downloads (PDF, Excel): `[Produces("application/pdf")]` so it does not show up as JSON.

### 17.3 Errors as `ProblemDetails`

- Every documented error is `ProblemDetails` (§7): same format in `400`, `401`, `403`, `404`, `409`, `5xx`. Do not document a `string` or a custom error object.
- Validation (400): `ValidationProblemDetails` if the repo returns it that way; otherwise `ProblemDetails`. The document matches what the `IExceptionHandler` actually responds.
- Each new exception with a handler (§7) adds its code to the `[ProducesResponseType]` of the actions that throw it.

### 17.4 Stable `operationId`

The `operationId` is the method name in the front's generated client. Changing it breaks the front even if the JSON does not change.

```csharp
[HttpPost(Name = "CreateItem")]                           // controllers
public async Task<ActionResult<ItemResponse>> CreateItem(CreateItemRequest request, CancellationToken cancellationToken) { ... }

app.MapGet("/items/{id}", GetItem).WithName("GetItem");   // minimal API
// or [EndpointName("GetItem")] on the method
```

- Name = `<Action><Entity>` (same as the request, §3 and §1.2), unique across the whole API and per version (`GetItemsV2`, §3).
- Renaming an action or a method must **not** change the `operationId`: set it explicitly on endpoints the front already consumes. Existing endpoint with no fixed name: do not touch it, tell the user.

### 17.5 Enums, nullables and types

- **Enums as string** if the front expects them that way: `JsonStringEnumConverter` registered once (`AddControllers().AddJsonOptions(...)` or `ConfigureHttpJsonOptions`). The document shows `enum: ["Active", "Blocked"]` and not `integer`. Coordinate with the front **before** changing the format of an existing enum: going from number to string breaks the client.
- An enum that travels as a number is never renumbered or reordered. New values only at the end.
- **Nullable reference types** (`Nullable` enabled, §0): `string?` comes out as `nullable` in the schema. Nullability does **not** mark a field as required: the schema marks it required only with `required` (C# 11), `[Required]` or `[JsonRequired]`. What is mandatory is defined by the validator (§6) and the type (positional records, §4); if the front needs `required` in the schema, use one of those three, only if the repo already uses them. With Swashbuckle, treating a non-nullable `string` as required needs `NonNullableReferenceTypesAsRequired()`.
- A field that goes from nullable to non-nullable (or the other way) is a contract change (§17.8).
- `decimal` for amounts (§2): the schema shows it as `number`; if the front needs scale or currency, leave it in the XML comment.
- `int` / `long` in OpenAPI 3.1: with the web default (`NumberHandling = AllowReadingFromString`) they may come out as
  string with `pattern` instead of `type: integer`. Tell the front if it generates its client. Do not set
  `NumberHandling = Strict` to "fix" the schema without agreeing on it: it rejects the clients that today send numbers
  as strings (§17.8).
- No anonymous types, `object` or `dynamic` in responses: the schema ends up empty.

### 17.6 Dates

The shape of the date is part of the contract and is **agreed with the front**; it is not decided on the API side alone.

| Contract | C# type | How it travels | Notes |
| :--- | :--- | :--- | :--- |
| Absolute instant (default) | `DateTimeOffset` or UTC `DateTime` | ISO 8601 with offset / `Z` (`2026-05-01T14:30:00Z`) | The §2 rule. The front converts to local time zone on display. |
| Calendar date (no time) | `DateOnly` | `2026-05-01` | Due dates, birth dates. Do not use `DateTime` at midnight. |
| Local date with no zone | `DateTime` with `Kind=Unspecified` | `2026-05-01T00:00:00` | Only if the contract is already like that. |

- Local date with no zone: the front needs its local-dates interceptor (frontend skill). With UTC instants and `DateOnly` it is not needed and gets in the way. Do not mix the two criteria in one API.
- `DateTime.Now` without `TimeProvider` is forbidden in logic (§2).
- Ranges (`From` / `To`): validate `From <= To` (§6) and document whether the upper bound is inclusive.
- Changing the date criterion of an existing endpoint is a contract change (§17.8).

### 17.7 Paging and comments

- Single shape for paged lists: `PagedResponse<T>` (§7), with a maximum `PageSize` (§6). A new endpoint does not invent another shape (`items` / `total` / `results`). If the repo already uses another, follow that one (§13.5). Only exception: keyset paging (§15.3), agreed with the front, which carries no page or total.
- XML comments (`/// <summary>`): with `GenerateDocumentationFile` in the `.csproj`, `Microsoft.AspNetCore.OpenApi` takes them for the `description` of operations and schemas. Only if the repo already uses them; do not add them in bulk to existing code.
- Examples and descriptions with no real or internal data (§11.1 point 5): no client names, no IDs, no hosts.

### 17.8 Compatible changes and breaking changes

**Additive changes only** on a published version. Anything that is not additive goes in a new version (§3: `Controllers/V2/`, requests and handlers with the `V2` suffix), with V1 intact.

| Change | Compatible? |
| :--- | :--- |
| New endpoint | Yes |
| New **optional** field in the request | Yes |
| New field in the response | Yes (the front must ignore what it does not know) |
| New value at the end of an enum | Depends: it breaks a client that validates the enum in a closed way. Tell the front. |
| Removing or renaming a field, route, verb or `operationId` | No |
| Optional field that becomes mandatory | No |
| Changing the type, date format or casing of a field | No |
| `null` ↔ absent in a field | No |
| Changing the status code of a case (`200` → `204`) | No |
| Tightening a validation (smaller range, stricter regex) | Not for whoever sends those values today |

Before touching an existing endpoint:

1. Export the document **before** (`curl http://localhost:<port>/openapi/v1.json > before.json`; with Swashbuckle, `/swagger/v1/swagger.json`) and **after**; compare routes, verbs, `operationId`, schemas, `required`, nullability and enums (§3). Additive-only change per the table (optional field, new endpoint): the document after is enough, without starting the API twice.
2. Any non-additive difference: stop, tell the user and propose a new version.
3. If anything changes in enums, dates or nullability, confirm it with the front.
4. Document the endpoint in `Documentation/<Feature>/` if the repo documents endpoints (§3).

### 17.9 Security of the document and the UI

- The document and the UI only outside Production (with the condition the repo already uses, §0), or behind authentication (§11.2, §11.6 exposed surface). Never public in Production.
- OAuth in the UI: **authorization code flow with PKCE**, public `client_id` and **no `client_secret`** in the UI or in versioned config. The UI's exact redirect URI registered in the IdP.
- The document does not expose internal or operations endpoints that should not be known: exclude them (§17.1).
- No credentials, tokens or connection strings in examples or in `servers`.
- Reading a third party's OpenAPI document in YAML: only with the patched reader (`Microsoft.OpenApi.YamlReader` 2.12.0 or 3.10.0; `Microsoft.OpenApi.Readers` 1.6.30; CVE-2026-72923, DoS by YAML alias expansion, §11.8). A document uploaded by a user is not parsed in the API process. It does not apply to an API that only generates its own document with `AddOpenApi`.
- **A third party's OpenAPI is untrusted input for the client generator.** The path, a header or the `content-type`
  of the document can end up as C# code in the generated client, and a `$ref` can read an internal URL or a
  file on the build machine. Refitter 2.1.2 or higher (CVE-2026-63344, CVE-2026-63345, CVE-2026-63346 and
  CVE-2026-63184, §11.8). The third party's document is versioned in the repo, the client is generated by hand, committed
  and its diff is reviewed before building. Never regenerate it on every build from a URL the team does not control.
  Updating the generator does not repair already generated code: regenerate and review.

```xml
<!-- DON'T: regenerates on every build from a remote document -->
<Exec Command="refitter https://provider.example/openapi.json --output Client.cs" />
```

```bash
# DO: versioned copy of the document, manual generation, reviewed diff
refitter ./contracts/provider.openapi.json --output Infrastructure/Clients/ProviderApi.cs
git diff -- Infrastructure/Clients/ProviderApi.cs   # look for ModuleInitializer, classes the contract does not name
```

### 17.10 Deprecating and retiring

- Endpoint replaced by a new version: mark it `[Obsolete]` (or `.WithMetadata(new ObsoleteAttribute())`); the document shows it with `deprecated: true` and the front sees it in its client.
- Do not retire the old version until you confirm with the front (and with usage logs, §11.3) that nobody calls it. Retiring is a non-compatible change (§17.8) and goes in its own PR.
- Leave in the old endpoint's `description` which version it moves to and since when.
- Communicate the retirement date through the channel the team uses; the API does not respond `410` without prior agreement.

### 17.11 Generated TypeScript clients

**When it applies**: only if the team already generates the front's client from the document (NSwag, `openapi-typescript`, etc.). If the front writes its models by hand, do not propose it.

- The generator depends on `operationId`, `required`, nullability and enums: that is why §17.4, §17.5 and §17.8 are strict.
- The client is regenerated in the front's repo with the document of the published version; the API does not commit generated front code.
- Schema names = `Request` / `Response` names (§1.2). Two classes with the same name in different namespaces make the generator produce `ItemResponse2`: avoid it.
- Client generated from a third party's document (not the API's own): versioned document and the generated code's diff reviewed before building (§17.9).

### 17.12 Deployment with open tabs (old front against new API)

The front updates with a Service Worker and asks before reloading (skill `develop-front`
§10.14): after a deploy, tabs with the old front version and the new API live together for hours.
The API has to serve both.

- **§17.8 also applies within the same API version.** A field the old front sends keeps being
  accepted; a new response field is ignored by it. Removing a field, tightening a validation or changing
  a status code is done **in the next deploy**, when nobody has the old version open anymore
  (usage logs, §11.3).
- If the change cannot be additive and there is no new version (§3 `V2`): the API responds
  **`426 Upgrade Required`** as `ProblemDetails`. The front sends its version in the
  `X-App-Version` header on every request and treats the `426` as a mandatory reload. **Without the header it does not
  block**: Swagger, tests, jobs and other clients do not send it.

```csharp
// Options (§8): "Front": { "MinVersion": "1.41.0" }; null or absent = not required
public sealed class FrontOptions
{
    public const string Section = "Front";
    public string? MinVersion { get; init; }
}

public sealed class FrontVersionMiddleware(RequestDelegate next, IOptionsMonitor<FrontOptions> options)
{
    private const string HeaderName = "X-App-Version";

    public async Task InvokeAsync(HttpContext context)
    {
        if (Version.TryParse(options.CurrentValue.MinVersion, out var minVersion)
            && context.Request.Headers.TryGetValue(HeaderName, out var value)
            && Version.TryParse(value, out var version)
            && version < minVersion)
        {
            await Results.Problem(
                    statusCode: StatusCodes.Status426UpgradeRequired,
                    title: "Versión de la aplicación desactualizada",
                    detail: $"Se requiere la versión {minVersion} o superior. Recargá la aplicación.")
                .ExecuteAsync(context);
            return;
        }

        await next(context);
    }
}

// Program.cs: after UseExceptionHandler and before MapControllers
app.UseMiddleware<FrontVersionMiddleware>();
```

- `IOptionsMonitor`: raising `MinVersion` in `appsettings.<Environment>.json` or in the app pool configuration
  (§8) cuts off old clients without a redeploy. Setting it back to `null` turns it off.
- `Version.TryParse` accepts `1.41.0`; a value that does not parse (prerelease, garbage) does not block.
- CORS (§11.7): `X-App-Version` is a custom header, the preflight has to allow it
  (`WithHeaders("Content-Type", "Authorization", "X-App-Version")`). Same origin (API as an
  IIS sub-application): nothing to do.
- OpenAPI: declare the `426` only if the repo already documents global responses; do not add it action by action.
- **App pool recycling** on every deploy: it cuts in-flight requests and SignalR sockets. The front
  retries and reconnects by itself (front skill §5 and §16.6). In the back: `IHostApplicationLifetime.ApplicationStopping`
  to finish work in progress (hosted services that are running), and do not disable IIS's *overlapped recycle*.
- **SignalR is not the deploy-notice mechanism** (§16.1): the front checks the version on reconnect.
  A `ForcedReload` event from an operations endpoint (admin role, §11) only if the team asks for it.

### 17.13 Contract checklist

- [ ] All the action's responses declared with the real type; errors as `ProblemDetails`.
- [ ] Fixed and unique `operationId` on endpoints consumed by the front.
- [ ] Enums, nullability, `required` and dates match what was agreed with the front.
- [ ] Additive-only change; if not, a new version with the previous one intact.
- [ ] Document compared before and after with no non-additive differences.
- [ ] UI and document only outside Production or with auth; PKCE with no secret.
- [ ] Replaced endpoint marked `deprecated` and not retired until it is confirmed nobody uses it (§17.10).
- [ ] Non-additive change with no new version: only in the next deploy, or `426` with `X-App-Version` and `MinVersion` in Options; without the header it does not block (§17.12).
