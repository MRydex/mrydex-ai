## 3. Controllers

Shape of controllers, routes, roles and response codes. Read when creating or modifying an endpoint.

> Clean form. In an MVC repo (§23.1): §23.4.

```csharp
[ApiController]
[Route("api/v{version:apiVersion}/[controller]/[action]")]
[ApiVersion("1.0")]
[ProducesResponseType(typeof(ProblemDetails), StatusCodes.Status401Unauthorized)]
[ProducesResponseType(typeof(ProblemDetails), StatusCodes.Status403Forbidden)]
[ProducesResponseType(typeof(ProblemDetails), StatusCodes.Status400BadRequest)]
[ProducesResponseType(typeof(ProblemDetails), StatusCodes.Status500InternalServerError)]
public class ItemController(IMediator mediator) : ControllerBase
{
    [HttpPost]
    [RoleAuthorization(Roles.ItemAdmin)]
    [ProducesResponseType(StatusCodes.Status201Created)]
    public async Task<ActionResult> CreateItem(CreateItemRequest request, CancellationToken cancellationToken)
    {
        await mediator.Send(request, cancellationToken);
        return CreatedAtAction(nameof(GetItem), new { code = request.Code }, null);
    }

    [HttpGet]
    [RoleAuthorization(Roles.ItemRead)]
    [ProducesResponseType(typeof(ItemResponse), StatusCodes.Status200OK)]
    [ProducesResponseType(typeof(ProblemDetails), StatusCodes.Status404NotFound)]
    public async Task<ActionResult<ItemResponse>> GetItem([FromQuery] GetItemRequest request, CancellationToken cancellationToken)
        => Ok(await mediator.Send(request, cancellationToken));

    [HttpGet]
    [RoleAuthorization(Roles.ItemRead)]
    [ProducesResponseType(typeof(PagedResponse<ItemResponse>), StatusCodes.Status200OK)]
    [ProducesResponseType(StatusCodes.Status204NoContent)]
    public async Task<ActionResult<PagedResponse<ItemResponse>>> GetItems([FromQuery] GetItemsRequest request, CancellationToken cancellationToken)
    {
        var result = await mediator.Send(request, cancellationToken);
        return result is null ? NoContent() : Ok(result);
    }
}
```

- Base `ControllerBase`. Class attributes: `[ApiController]`, `[Route(...)]`, `[ApiVersion]`, `[ProducesResponseType]` for 401/403/400/500.
- Route by `[action]`: the action name = the request name without `Request` (`CreateItem` ↔ `CreateItemRequest`).
- Route prefix: the one the API already uses (`api/v{version:apiVersion}/...` or `v{version:apiVersion}/...`). Do not change it in an existing API: it breaks the frontend. If the request fixes a literal route (`/api/users`) that differs from the versioned convention, the request wins and the report says so.
- New version of an endpoint: folder `Controllers/V2/`, request and handler with the `V2` suffix (`GetItemsRequestV2`, `GetItemsV2Handler`). V1 stays untouched.
- **Every action carries `[RoleAuthorization(...)]`** with roles from `Domain/Structs/Roles.cs`. Anonymous endpoint = explicit decision, documented in the PR (only case today: health check). Without the Corp library: `[Authorize(Roles = Roles.X)]` (§11.2). If the repo uses another auth scheme, the repo's own, and the new endpoint is never less protected than its neighbors.
- Return `Task<ActionResult<T>>` / `Task<ActionResult>`. Codes: `200 Ok`, `201 CreatedAtAction` (pointing to the GET of the created resource: `CreatedAtAction(nameof(GetItem), ...)`; with `null` the `Location` ends up pointing to the same POST; if there is no GET of the resource yet, `StatusCode(StatusCodes.Status201Created, body)` without `Location`), `204 NoContent` on empty lists, `404` by `NotFoundException` on a single resource (§4). Errors **only** by exception → `ProblemDetails`.
- `[ProducesResponseType]` per action with the real type: Swagger is the contract with the frontend.
- Endpoint touched in a refactor ⇒ compare `swagger.json` before and after: routes, verbs, names and
  casing of properties, nullability. The JSON shape does not change without coordinating with the front, and a
  field that goes from `null` to absent (or the other way round) also breaks it.
- Verbs: `GET` read, `POST` create, `PUT` replace, `PATCH` partial or state change (reactivate, approve), `DELETE` remove. Never `GET` with effects.
- Idempotency by verb: `GET` and `DELETE` always (deleting what is already deleted is not a contract error: document whether it returns `204` or `404`). `PUT` replaces the whole resource: what the client does not send is overwritten. `PATCH` changes only what is sent; design it idempotent ("state = X", never "increment"). `POST` is not: if the client can retry (timeout, network) and a duplicate does harm (payments, orders, transfers), the create accepts the `Idempotency-Key` header (detail below). Only idempotent ones are retried ([09](./09-http-integrations.md)).
- **`Idempotency-Key`** (only on creates where a duplicate does harm; not on every `POST`). Contract with the front: header `Idempotency-Key` with a UUID that the front generates **once per user intention** and repeats on every retry of that same intention (another intention, another key). Backend: the key is **reserved atomically with the `INSERT`**, not with a prior `SELECT` (two simultaneous `POST`s with the same key: the `UNIQUE` constraint lets one win):

  ```sql
  CREATE TABLE dbo.IdempotencyKey (
      UserId nvarchar(64) NOT NULL, [Key] uniqueidentifier NOT NULL, BodyHash binary(32) NOT NULL,
      Status tinyint NOT NULL,                                   -- 0 in progress, 1 finished
      StatusCode int NULL, ResponseBody nvarchar(max) NULL,
      CreatedAt datetime2 NOT NULL, ExpiresAt datetime2 NOT NULL,
      CONSTRAINT UQ_IdempotencyKey UNIQUE (UserId, [Key]));
  ```

  ```csharp
  try
  {
      await connection.ExecuteAsync("""
          INSERT INTO dbo.IdempotencyKey (UserId, [Key], BodyHash, Status, CreatedAt, ExpiresAt)
          VALUES (@UserId, @Key, @BodyHash, 0, SYSUTCDATETIME(), DATEADD(HOUR, 24, SYSUTCDATETIME()))
          """, new { UserId = userId, Key = key, BodyHash = SHA256.HashData(body) });
      // won: run the operation, then UPDATE ... SET Status = 1, StatusCode, ResponseBody
  }
  catch (SqlException e) when (e.Number is 2627 or 2601)          // UNIQUE violated: someone else reserved it first
  {
      // read the row (UserId, Key) and decide per the table below
  }
  ```

  | Case | Response |
  | :--- | :--- |
  | New key | Runs, stores `StatusCode` and `ResponseBody`, `Status = 1` |
  | Same key, `Status = 0` (still in progress) | `ConflictException` ⇒ `409` (the front says it is still in progress; the user retries) |
  | Same key, `Status = 1`, same `BodyHash` | The stored response, same status and body, without running again |
  | Same key, different `BodyHash` | `SystemValidationException` ⇒ `400` (the key was reused for another intention; the team's validation status is `400`, [07](./07-errors-responses.md)) |

  The key is scoped by the token's `UserId` (never global: another user could overwrite it). `BodyHash` includes the method and the route besides the body: the same key on another endpoint does not return the first one's response. `ResponseBody` is stored in clear until it expires: if the response carries sensitive data, store only the id of the created resource and rebuild the response. Expiry: `ExpiresAt` (24 h) and a job that deletes `WHERE ExpiresAt < SYSUTCDATETIME()`. If the process dies with the reservation in progress, the row stays at `Status = 0`: after a time longer than the operation's maximum timeout (otherwise the first instance may still be alive and it runs twice) it is taken over with `UPDATE ... SET CreatedAt = SYSUTCDATETIME() WHERE UserId = @UserId AND [Key] = @Key AND Status = 0 AND CreatedAt < @Limit` and affected rows = 1 (only one instance takes it). If the operation fails without effect, delete the reservation so the retry can run.
- Complex queries: `[FromQuery]` on the request record. Body: no attribute (inferred by `[ApiController]`).
- HTTP method `QUERY` (RFC 10008, June 2026): a read like `GET` (safe, idempotent) with the filters in the body,
  for searches that do not fit in the URL. **Not the team default yet.** .NET 10 brings `HttpMethods.Query` and
  `HttpMethod.Query`, but not `[HttpQuery]` or `MapQuery` (declare it with `[AcceptVerbs("QUERY")]` or `MapMethods`), and
  the generated OpenAPI does not include those endpoints, so the contract with the front ([17](./17-contrato-openapi.md)) does not
  see them. Use it only on explicit request and after checking that IIS, the proxy and CORS let the verb through
  (`Access-Control-Allow-Methods: QUERY`); document the endpoint by hand. Otherwise, `GET` + `[FromQuery]`, or `POST`
  when the filters do not fit in the URL.
- New endpoint ⇒ its `.md` in the docs folder the repo already uses (`Documentation/<Feature>/` by default). If the repo does not document endpoints (or is new and the user did not ask), the folder is not created: the OpenAPI is enough.
