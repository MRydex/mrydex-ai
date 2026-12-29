## 15. Data access with Entity Framework Core and LINQ

`DbContext`, entities and configuration, LINQ queries, writes, transactions, migrations and
errors with EF Core. Read when touching repositories, queries or migrations in a repo that uses EF Core.

**When it applies.** Dapper is the team default ([05-data-access-dapper.md](./05-data-access-dapper.md)).
EF Core is used **only** in repos or bounded contexts that already use it (there is a `DbContext` in
Infrastructure). Do not migrate from Dapper to EF or the other way around without a request. Do not mix the two in the same
repository of a feature; if a specific case needs hand-written SQL inside an EF repo, use
`FromSql` / `SqlQuery` (§15.4) or Dapper over the connection of the same `DbContext`, documented in the PR.

The rules of the skill do not change with EF: thin controllers, `internal` handlers, validation with
`Guard`, typed exceptions, `CancellationToken` end to end and Command / Query repositories.

Index: [15.1](#151-version-and-registration) Version and registration ·
[15.2](#152-entities-and-configuration) Entities and configuration ·
[15.3](#153-linq-queries) LINQ queries ·
[15.4](#154-hand-written-sql-with-ef-equivalent-to-52) Hand-written SQL ·
[15.5](#155-writes-and-transactions) Writes and transactions ·
[15.6](#156-errors-and-concurrency) Errors and concurrency ·
[15.7](#157-migrations) Migrations ·
[15.8](#158-in-memory-linq) In-memory LINQ ·
[15.9](#159-tests) Tests.

### 15.1 Version and registration

- **EF Core 10** (`Microsoft.EntityFrameworkCore.SqlServer` 10.x) on `net10.0`. In repos that
  stay on `net8.0`: EF Core 8.x, without moving up a major version without an explicit decision (`SKILL.md` §0).
- EF Core 10 (only on `net10.0`): `LeftJoin` / `RightJoin` in LINQ instead of
  `GroupJoin` + `SelectMany` + `DefaultIfEmpty`; `ExecuteUpdateAsync` accepts a regular lambda (conditional setters
  without building expressions); named query filters (`HasQueryFilter("Name", ...)`)
  to disable a single one with `IgnoreQueryFilters(["Name"])`.
- **No EF Core 11 in a `net10.0` project**: `FullJoin`, translated `MaxBy` / `MinBy`, `HasVectorIndex` and
  `ExcludeForeignKeyFromMigrations()` require the .NET 11 SDK and runtime; they do not compile or run on EF Core 10. EF Core 11
  also changes the default compatibility level of `UseSqlServer` to 160 (SQL Server 2022): when migrating (only with a
  request, [19](./19-migracion-dotnet.md)) the level of the real server is made explicit. The same holds with PostgreSQL:
  `Npgsql.EntityFrameworkCore.PostgreSQL` 11.0.0 requires `net11.0` and EF Core 11; a `net10.0` project stays on the 10.0.x
  line of the provider. When migrating to `net11.0`, Npgsql 11.0 breaks four things: `Npgsql.DependencyInjection` now ships
  inside `Npgsql` (remove the reference to the package); multiplexing mode and its connection
  string keys are removed (`Multiplexing`, `Write Coalescing Buffer Threshold Bytes`); `NpgsqlLargeObjectManager` and
  `NpgsqlLargeObjectStream` are removed (use the `lo_get` / `lo_put` functions instead); and the pool metric uses
  `Application Name` as `db.client.connection.pool.name` if the data source has no name
  (explicit `NpgsqlDataSourceBuilder.Name` if there are dashboards on that label).
- When migrating to EF Core 11 (only with a request, [19](./19-migracion-dotnet.md) §19.6), also:
  - It brings the 7.x line of `Microsoft.Data.SqlClient` (floor: 7.0.4 or 7.1.2, §11.8; 8.0 is still not raised without a
    request, §11.4): with Entra ID authentication the `Microsoft.Data.SqlClient.Extensions.Azure` package is added.
  - A split query that detects concurrent writes throws `DbQueryConcurrencyException`; before, it silently returned the empty
    collection. It is not swallowed: the query is retried. If the result has to be consistent,
    `AsSingleQuery()` or a snapshot transaction.
  - `Migrate()` / `MigrateAsync()` throw if the assembly has no migrations. If the schema is managed by other
    means, the call is removed.
  - With a snapshot created by an earlier major, `Migrate()` logs `OldMigrationVersionWarning` instead of
    throwing: after raising the version, add a migration to regenerate the snapshot, and read its script
    in full (§15.7). On SQL Server the change of an index can come out as `DROP_EXISTING` in a single statement.
  - `ChangeTracker.GetEntriesForState(...)` does not call `DetectChanges`: in an audit inside
    `SaveChanges` it does not replace `Entries()` without checking who detects the changes.
  - New migration classes carry the id in the name (`_20261118152232_AddBlog`): with CA1707 as an error they do not
    compile. Report it; do not touch `.editorconfig` without a request.
  - `Property()` no longer configures primitive collections: use `PrimitiveCollection()`. `OwnsMany(...).ToJson()` without an
    explicit key is obsolete: use `ComplexCollection(b => b.Posts, b => b.ToJson())`.
  - The model snapshot stores the id of the last migration (`LastMigrationId`): two branches with one migration
    each collide on that line when merging. The conflict is not resolved by picking a side: discard the migration
    of one branch and generate it again on top of the other (doc *Migrations in team environments*, 10/12/2026).
  - `dotnet ef` accepts `--context "*"` in `database update`, `migrations script` and `database drop`. Never
    `dotnet ef database drop --context "*" --force`: it drops the database of every context of the project without confirming and
    `--dry-run` does not preview it. First, `dotnet ef database drop --dry-run --context <Context>` per context.
  - `ExcludeForeignKeyFromMigrations()` only removes the constraint from the schema: a required relationship is still emitted
    with `INNER JOIN` and orphan rows do not show up. If the database can have orphans, use `IsConstrained(false)`
    (`LEFT JOIN`; cascade delete of tracked entities does not change).
  - Tests that replace the provider registered in DI: `services.RemoveDbContext<TContext>()` before the
    `AddDbContext` of the test (registering a second provider does not remove the first).
  - The same owned instance in two navigations throws. `EFOptimizeContext` was removed (`EFScaffoldModelStage`
    and `EFPrecompileQueriesStage` remain). `Microsoft.EntityFrameworkCore.Tools` no longer brings
    `Microsoft.EntityFrameworkCore.Design`: reference it directly. `SqlVector<T>` properties are not loaded when
    materializing the entity: read them with an explicit projection, or go back to automatic loading with
    `Property(b => b.Embedding).Metadata.IsAutoLoaded = true`.
- EF Core 10 changes SQL and connection compared to 8 and 9. When raising the version (only with a request, [19](./19-migracion-dotnet.md)):
  - **Explicit `Application Name`** in the connection string if the repo mixes EF with Dapper or ADO.NET, and a single
    string for all. EF 10 adds it when missing (it does not overwrite an existing one): with different strings SqlClient uses another
    pool and a shared `TransactionScope` can escalate to a distributed transaction.
  - Parameters are now named `@city` (before, `@__city_0`): the deploy recompiles almost all cached plans
    (CPU spike on the database). Mention it in the report and deploy off peak hours. It breaks tests and interceptors that
    read `CommandText` or `ParameterName`.
  - `Contains` over a collection is translated differently and there can be regressions (§15.3).
  - `Microsoft.Data.SqlClient` with an explicit version (§11.4, minimums in §11.8).
  - Migrations: §15.7.
- `DbContext` in `Infrastructure/Persistence/<Name>DbContext.cs`, `internal`, with a primary
  constructor (`(DbContextOptions<XDbContext> options) : DbContext(options)`).
- Registration in `InfrastructureDependency.cs` with `AddDbContext<XDbContext>` (`Scoped` lifetime).
  Connection string by name from Key Vault ([08](./08-configuration-di-secrets.md)). Never in
  `OnConfiguring`.
- `EnableRetryOnFailure()` of the SQL Server provider for transient errors. With retry on, explicit
  transactions go inside `Database.CreateExecutionStrategy().ExecuteAsync(...)`.
- `EnableSensitiveDataLogging()` and `EnableDetailedErrors()` **only** in Development. Never in other
  environments: they log parameter values (§11).
- No lazy loading (`UseLazyLoadingProxies` forbidden): it generates invisible N+1.
- `AddDbContextPool`: only with a measured allocation problem. The context is reused across requests: no
  per-request state in the `DbContext` (tenant, user) or in `OnConfiguring`, which runs once. If the connection was opened
  or ADO.NET state was changed by hand, restore it before returning it. A pooled context
  has a single public constructor, which receives `DbContextOptions`: with another parameter (an `ITenant`) it fails when
  resolving it. Never `EnableThreadSafetyChecks(false)`.

  ```csharp
  // DON'T: pooling + per-request state in the context (it sticks to the next request)
  builder.Services.AddDbContextPool<AppDbContext>(o => o.UseSqlServer(cs));
  public sealed class AppDbContext(DbContextOptions<AppDbContext> o) : DbContext(o)
  {
      public string? TenantId { get; set; }   // assigned by a middleware; the pool does not clear it
  }
  ```

- `DbContext` is never injected into controllers or handlers: only into repositories and `UnitOfWork`.

### 15.2 Entities and configuration

```csharp
// Domain/Entities/Item.cs
public class Item
{
    public int Id { get; private set; }
    public string Code { get; private set; } = string.Empty;
    public string Name { get; private set; } = string.Empty;
    public bool IsActive { get; private set; }
    public byte[] RowVersion { get; private set; } = [];
}

// Infrastructure/Persistence/Configurations/ItemConfiguration.cs
internal class ItemConfiguration : IEntityTypeConfiguration<Item>
{
    public void Configure(EntityTypeBuilder<Item> builder)
    {
        builder.ToTable("Item", "dbo");
        builder.HasKey(x => x.Id);
        builder.Property(x => x.Code).HasMaxLength(3).IsUnicode(false).IsRequired();
        builder.HasIndex(x => x.Code).IsUnique();
        builder.Property(x => x.Name).HasMaxLength(100).IsRequired();
        builder.Property(x => x.RowVersion).IsRowVersion();
    }
}
```

- `RowVersion` is what detects the lost update, but only if the client sends it back: see §15.5 (the `Response` carries it, the `PUT` sends it back). A `RowVersion` re-read in the handler always matches.
- Entities in `Domain/Entities/` without EF attributes or references to EF. The mapping lives in
  `Infrastructure/Persistence/Configurations/`, one `IEntityTypeConfiguration<T>` per entity,
  loaded with `modelBuilder.ApplyConfigurationsFromAssembly(...)`.
- Fluent API, not mapping data annotations. Explicit schema (`dbo`), length and `IsUnicode` on every
  string (avoids `nvarchar(max)` and implicit conversions in indexes). `decimal` always with
  `HasPrecision(p, s)`.
- Entities do not leave the repository toward the controller: the handler returns DTOs ([04](./04-mediator-handlers.md)).
- Enums: `HasConversion<string>()` only if the column is already text; otherwise, the numeric value.
- JSON and table splitting in new code on EF 10: complex types (`ComplexProperty(...).ToJson()`); owned entities
  only if the repo already uses them. A tracking query that projects an owned entity without its owner throws
  ("A tracking query projects owned entity without corresponding owner"): use `AsNoTracking()` or project the
  owner; projecting individual properties does not need it. `ExecuteUpdateAsync` over JSON works with complex types, not with `OwnsOne(...).ToJson()`:

  ```csharp
  modelBuilder.Entity<Blog>().ComplexProperty(b => b.Details, d => d.ToJson());
  await dbContext.Blogs.ExecuteUpdateAsync(s =>
      s.SetProperty(b => b.Details.Views, b => b.Details.Views + 1), cancellationToken);
  ```

### 15.3 LINQ queries

```csharp
internal class ItemQueryRepository(AppDbContext dbContext) : IItemQueryRepository
{
    public Task<ItemResponse?> GetByCodeAsync(string code, CancellationToken cancellationToken) =>
        dbContext.Items
            .AsNoTracking()
            .Where(x => x.Code == code)
            .Select(x => new ItemResponse(x.Code, x.Name, x.IsActive))
            .FirstOrDefaultAsync(cancellationToken);

    public async Task<PagedResponse<ItemResponse>> GetPageAsync(GetItemsRequest request, CancellationToken cancellationToken)
    {
        var query = dbContext.Items.AsNoTracking();
        if (request.IsActive is not null)
            query = query.Where(x => x.IsActive == request.IsActive);

        var total = await query.CountAsync(cancellationToken);
        var items = await query
            .OrderBy(x => x.Code)
            .Skip((request.Page - 1) * request.PageSize)
            .Take(request.PageSize)
            .Select(x => new ItemResponse(x.Code, x.Name, x.IsActive))
            .ToListAsync(cancellationToken);

        return new PagedResponse<ItemResponse>(items, total, request.Page, request.PageSize);
    }
}
```

- `CountAsync` and `ToListAsync` in the paging are two reads without a snapshot: with changing data, the total and the page may not match (acceptable in a listing; do not use it to reconcile accounts).
- Entity with a `RowVersion` that is edited later: the `Response` returns it as `rowVersion` (`Convert.ToBase64String(x.RowVersion)` inside the `Select`; it is evaluated on the client without problem because it is in the final projection).
- Reads **always** with `AsNoTracking()` and a `Select` projection to the `Response`. Never fetch the whole
  entity to use two columns.
- Always the async variant with `CancellationToken` (`ToListAsync`, `FirstOrDefaultAsync`,
  `AnyAsync`, `CountAsync`). Never synchronous `ToList()` / `First()` over an `IQueryable`.
- `IQueryable` **does not leave** the repository. The interface returns `Task<T>`, `Task<List<T>>` or
  `Task<PagedResponse<T>>`, already materialized.
- Dynamic filters by composing `Where` over the `IQueryable`. Dynamic ordering only from a
  whitelist (`switch` over an enum → `OrderBy` with the column), never with the column name from the
  request (§11).
- Paging always with a stable `OrderBy` + `Skip` / `Take` and a maximum `PageSize` ([06](./06-validation.md)).
- Keyset (seek) paging: only with an explicit request or a measured problem (large table with deep pages,
  infinite scroll, batch export). `Skip` makes the database read and discard all the previous rows; keyset filters
  from the last row seen. It requires a unique order (column + `Id` as tiebreaker)
  and an index with those columns in that order:

  ```csharp
  query
      .Where(x => x.CreatedAt > lastCreatedAt || (x.CreatedAt == lastCreatedAt && x.Id > lastId))
      .OrderBy(x => x.CreatedAt).ThenBy(x => x.Id)
      .Take(request.PageSize)
  ```

  It does not allow jumping to page N nor does it return a total: it does not replace `PagedResponse<T>` in listings with
  a pager (§17.7). The response carries the items and the key of the last row (`CreatedAt` + `Id`), which the
  client sends in the next request.
- Export or large listing: no `ToListAsync` of everything. `AsAsyncEnumerable()` (with `AsNoTracking()` and a stable order) streams row by row to the response; it keeps the connection open while the client reads, so no transaction around it and with an agreed row cap.
- Never `ToAsyncEnumerable()` over an EF query: it is the `System.Linq.AsyncEnumerable` method of .NET 10 for
  any `IEnumerable<T>`, it compiles over an `IQueryable` and iterates it **synchronously**, blocking the thread during
  the database I/O (EF Core doc, *Asynchronous programming*, 10/12/2026). Use `AsAsyncEnumerable()`. EF Core 11 brings
  the `EF1004` analyzer that flags it; in EF Core 10 nobody warns: `grep -rn "ToAsyncEnumerable()"` in the repo.

  ```csharp
  // DON'T: iterates the query synchronously
  await foreach (var item in db.Items.AsNoTracking().ToAsyncEnumerable().WithCancellation(ct)) { }
  // DO
  await foreach (var item in db.Items.AsNoTracking().AsAsyncEnumerable().WithCancellation(ct)) { }
  ```

- Existence with `AnyAsync`, not `CountAsync() > 0` or `FirstOrDefaultAsync() != null`.
- **N+1 forbidden**: no queries inside a `foreach`. Use `Select` with navigations
  (EF builds the join), `Include` only when the entity is needed to modify it, and `Contains`
  over a list of ids (`ids.Contains(x.Id)`) for batches.
- `Contains` with a list in EF 10: N scalar parameters with padding (in 8 and 9, a JSON array + `OPENJSON`). With
  small lists, leave the default. If after raising the version a query with a large list gets worse, pick the mode
  **in that query** (`EF.Parameter(ids)`: a JSON parameter as before; `EF.Constant(ids)`: inline values;
  `EF.MultipleParameters(ids)`) and measure with `ToQueryString()` and the real plan. Do not change the global mode
  (`UseParameterizedCollectionMode`) without measuring.

  ```csharp
  .Where(x => EF.Parameter(ids).Contains(x.Id))
  ```

- Several collections included in the same query ⇒ `AsSplitQuery()` to avoid the Cartesian
  product.
- Careful with client evaluation: custom methods inside `Where` / `Select` are not translated.
  If EF throws `could not be translated`, rewrite the query; never `AsEnumerable()` before the
  filter to "fix" it (it pulls the whole table into memory).
- Expensive, repeated read-only queries: cache through a decorator just like in Dapper
  ([05](./05-data-access-dapper.md) §5.3).
- Review the generated SQL in non-trivial queries (`ToQueryString()` in Development or the EF log).
- `EF.CompileAsyncQuery`: only on a hot, measured query. The official guide treats it as a micro-optimization:
  the network and the database weigh more. Simple scalar parameters, a single model, static delegate.

  ```csharp
  private static readonly Func<AppDbContext, string, CancellationToken, Task<ItemResponse?>> ByCode =
      EF.CompileAsyncQuery((AppDbContext db, string code, CancellationToken ct) =>
          db.Items.AsNoTracking()
              .Where(x => x.Code == code)
              .Select(x => new ItemResponse(x.Code, x.Name, x.IsActive))
              .FirstOrDefault());
  ```

### 15.4 Hand-written SQL with EF (equivalent to §5.2)

**First, what already exists.** If the repo already has its way of running SQL or SPs with EF (extension
method, base repository, SP helper, Dapper over the `DbContext` connection), new code
uses it even if this section would do it differently (§13.5). What follows applies when there is no precedent.
Exception: if the existing code concatenates input or does not parameterize, that is not copied: it is reported (§11.3) and
the new code parameterizes.

**When.** LINQ first (§15.3). Hand-written SQL when the logic already lives in an SP, a view or
function is read, or the SQL that LINQ generates is bad and it was measured (`ToQueryString()`).

```csharp
internal class ItemQueryRepository(AppDbContext dbContext) : IItemQueryRepository
{
    // SELECT: EF wraps it in a subquery, it can be composed (FirstOrDefault, Where, paging)
    public Task<ItemResponse?> GetByCodeAsync(string code, CancellationToken cancellationToken) =>
        dbContext.Database
            .SqlQuery<ItemResponse>($"""
                SELECT Code, Name, IsActive
                FROM dbo.Item
                WHERE Code = {code}
                """)
            .FirstOrDefaultAsync(cancellationToken);

    // SP: not composable. Materialize first; the rest, in memory
    public async Task<int> GetCountAsync(bool isActive, CancellationToken cancellationToken)
    {
        var rows = await dbContext.Database
            .SqlQuery<int>($"EXEC dbo.GetItemCount @IsActive = {isActive}")
            .ToListAsync(cancellationToken);
        return rows.Single();
    }
}

internal class ItemCommandRepository(AppDbContext dbContext) : IItemCommandRepository
{
    public async Task CreateAsync(string code, string name, CancellationToken cancellationToken)
    {
        var codeParam = new SqlParameter("@Code", SqlDbType.VarChar, 3) { Value = code };
        try
        {
            await dbContext.Database.ExecuteSqlAsync($"""
                INSERT INTO dbo.Item (Code, Name, CreatedAt)
                VALUES ({codeParam}, {name}, SYSUTCDATETIME());
                """, cancellationToken);
        }
        catch (SqlException ex) when (ex.Number is 2627 or 2601)
        {
            throw new SystemValidationException(ErrorMessage.ItemAlreadyExists);
        }
        catch (SqlException ex) when (!cancellationToken.IsCancellationRequested)
        {
            throw new CommandException(ErrorMessage.CommandFailure, ex, new { Code = code });
        }
    }
}

// ❌ SQL injection: concatenation, or an interpolated string passed to a Raw method
dbContext.Items.FromSqlRaw("SELECT * FROM dbo.Item WHERE Code = '" + code + "'");
dbContext.Database.ExecuteSqlRaw($"DELETE FROM dbo.Item WHERE Code = '{code}'");
```

- Text: raw string literal (`"""`), explicit schema (`dbo.`), explicit columns, never
  `SELECT *` (same as §5.2). With interpolation the SQL goes inline in the method; with `FromSqlRaw` /
  `ExecuteSqlRaw`, in a `const string`.
- Parameters: `FromSql` / `SqlQuery` / `ExecuteSql` with an interpolated string turn each `{x}` into
  `@p0`. `FromSqlRaw` / `ExecuteSqlRaw` only with constant text and `SqlParameter`. Never concatenate
  input (§11). Type and length when the index matters (equivalent to Dapper's `DbString`): interpolate
  a `SqlParameter` with `SqlDbType` and `Size`, like `codeParam` above.
- EF 10 brings an analyzer that warns about concatenation in `FromSqlRaw` / `ExecuteSqlRaw`: treat it as an error and
  fix it, do not suppress it. Sensitive data does not go through `EF.Constant(...)`: it stays inline in the SQL (EF 10 redacts it
  in its logs as `?`, but it travels in the query text).
- Result: mapped entity ⇒ `dbContext.Items.FromSql(...)` + `AsNoTracking()`. Unmapped `Response` ⇒ `Database.SqlQuery<ItemResponse>(...)` (EF Core 8+), columns named like the
  properties, like Dapper's `QueryAsync<ItemResponse>` (§1.2). Scalar ⇒ `SqlQuery<int>`; if LINQ is
  composed on top of it, the column is called `Value` (`SELECT COUNT(*) AS Value ...`).
- Composing: over a `SELECT`, view or function, `Where` / `OrderBy` / `Skip` / `Take` / `FirstOrDefaultAsync`
  are translated to SQL. Over an SP they are **not**: `FirstOrDefaultAsync`, `SingleAsync` or `CountAsync`
  directly over an `EXEC` build invalid SQL. Materialize with `ToListAsync` and continue in memory.
- Dynamic filters and paging: compose LINQ over the base query (instead of `SqlBuilder`), with
  the `OFFSET`/`FETCH` that EF builds. Dynamic ordering only from a whitelist (§15.3). If the SQL text has
  to vary, `FromSqlRaw` with constant fragments chosen from a whitelist + `SqlParameter`;
  never a fragment that comes from the request.
- Stored procedures: `SqlQuery<T>($"EXEC dbo.X @A = {a}")` or `ExecuteSqlAsync($"EXEC dbo.X @A = {a}")`,
  named parameters. Output parameter: `SqlParameter` with `Direction = ParameterDirection.Output`
  and `ExecuteSqlRawAsync("EXEC dbo.X @A, @Total OUTPUT", [aParam, totalParam], cancellationToken)`.
  Do not migrate an SP to LINQ or the other way around without a request.
- Transaction: `ExecuteSql` and `SqlQuery` use the `DbContext` connection and join on their own the
  transaction opened by `IUnitOfWork` (§15.5). `ExecuteSql` runs immediately, does not wait for
  `SaveChangesAsync` and does not go through the change tracker: do not modify the same rows with tracked entities
  and with `ExecuteSql` in the same handler. If it affects cached data, invalidate by hand.
- Dapper over the context (only if the repo already does it): `dbContext.Database.GetDbConnection()` +
  `CommandDefinition` with `transaction: dbContext.Database.CurrentTransaction?.GetDbTransaction()`
  and `cancellationToken:`. The rules of §5.2 apply as they are.
- Bulk: `ids.Contains(x.Id)` in LINQ for lists (EF parameterizes it); TVP with
  `SqlParameter { SqlDbType = SqlDbType.Structured, TypeName = "dbo.IdList" }`; thousands of rows,
  `SqlBulkCopy` over `GetDbConnection()` with the current transaction. Never an `ExecuteSql` per row in a loop.
- Timeout: global with `UseSqlServer(..., o => o.CommandTimeout(seconds))` from Options (§8); a
  specific expensive query, `dbContext.Database.SetCommandTimeout(...)` before running it.
- Errors: `ExecuteSql` / `SqlQuery` / `FromSql` throw `SqlException` directly (not
  `DbUpdateException`, which belongs to `SaveChangesAsync`, §15.6). Same mapping as §5.2: 2627/2601 ⇒
  `SystemValidationException`; cancellation propagates unmapped (same `when` filter as §5.2); the rest of `SqlException`
  ⇒ `CommandException` / `QueryException` with parameters without sensitive data and the original as inner.
- Uniqueness and idempotent `.sql` scripts: same as §5.2.
### 15.5 Writes and transactions

```csharp
internal class CreateItemHandler(IValidator<CreateItemRequest> validator, IUnitOfWork unitOfWork)
    : IRequestHandler<CreateItemRequest, EmptyResult>
{
    public async Task<EmptyResult> Handle(CreateItemRequest request, CancellationToken cancellationToken)
    {
        await Guard.AgainstInvalidSpecification(validator, request);

        unitOfWork.ItemCommandRepository.Add(Item.Create(request.Code, request.Name));
        await unitOfWork.SaveChangesAsync(cancellationToken);   // one implicit transaction
        return new EmptyResult();
    }
}
```

- `IUnitOfWork` wraps the `DbContext`: it exposes the command repos and `SaveChangesAsync`. The command
  repos do **not** call `SaveChangesAsync`; the handler does it once at the end.
- A single `SaveChangesAsync` is already atomic. Explicit transaction (`BeginTransactionAsync` /
  `CommitAsync`) only if there are several `SaveChangesAsync` or hand-written SQL in between, inside the
  execution strategy (§15.1).
- Bulk updates and deletes with `ExecuteUpdateAsync` / `ExecuteDeleteAsync` (one statement, without
  loading entities). Never a loop that loads, modifies and saves row by row. Careful: they run immediately
  and do not go through the change tracker or `SaveChangesAsync`:
  - The auditing of `SaveChangesAsync` and of its interceptors (below) does not run: the audit columns
    go in the same `SetProperty`. If each row has to be audited in another table or
    dispatch a domain event (in a repo that has them), load the entities and save.
  - The entities of those rows already loaded in the `DbContext` keep the old value: do not mix
    the two forms over the same rows in a handler (same as `ExecuteSql`, §15.4).
  - They do not wait for `SaveChangesAsync`: if the handler also saves entities and everything has to be
    atomic, use an explicit transaction (above).
  - They do not trigger cache invalidation: invalidate by hand.

  ```csharp
  await dbContext.Subscriptions
      .Where(x => x.Status == SubscriptionStatus.Trial && x.EndsAt < now)
      .ExecuteUpdateAsync(s => s
          .SetProperty(x => x.Status, SubscriptionStatus.Expired)
          .SetProperty(x => x.UpdatedAt, now), cancellationToken); // manual auditing: the interceptor does not run here
  ```
- Counters, stock and balances: never load, compute in C# and `SaveChangesAsync` (two requests read the same value and one overwrites the other). One atomic statement with the condition in the `WHERE`, checking the affected rows:

  ```csharp
  var rows = await dbContext.Stocks
      .Where(x => x.Id == id && x.Qty >= quantity)
      .ExecuteUpdateAsync(s => s.SetProperty(x => x.Qty, x => x.Qty - quantity), cancellationToken);
  if (rows == 0) throw new SystemValidationException(ErrorMessage.InsufficientStock);
  ```

  Numerators with `SEQUENCE` or `IDENTITY` (never `Max() + 1`); upsert, "check and write" locks and exports: [05](./05-data-access-dapper.md) §5.5 (with `ExecuteSql`, same SQL).
- Large bulk inserts (thousands of rows): `AddRange` + a single `SaveChangesAsync`; beyond that,
  `SqlBulkCopy` as in Dapper ([05](./05-data-access-dapper.md)).
- Update of an entity: load it with tracking (without `AsNoTracking`), modify with methods of the
  entity, `SaveChangesAsync`. Never `dbContext.Update(entityFromRequest)`: it is mass assignment
  (API3, §11.1).
- **Optimistic concurrency (`RowVersion`)**: contract with the front: the `Response` carries `rowVersion` (base64 of the column), the `PUT` / `PATCH` `Request` sends it back in the body and, if it does not match, the API responds **409** (`ConflictException`, §15.6). With a freshly loaded entity EF compares against the `RowVersion` it has just read, which always matches: the client that edited over an old version overwrites someone else's change without noticing. The **original** value has to be overwritten with the one from the request before saving (the validator rejects an invalid base64, 400):

  ```csharp
  // command repository
  public void SetRowVersion(Item item, string rowVersion) =>
      dbContext.Entry(item).Property(x => x.RowVersion).OriginalValue = Convert.FromBase64String(rowVersion);

  // handler: exists (404) -> request version -> modify -> save (the UnitOfWork maps to ConflictException)
  var item = await unitOfWork.ItemCommandRepository.GetByCodeAsync(request.Code, cancellationToken)
      ?? throw new NotFoundException(ErrorMessage.ItemNotFound);
  unitOfWork.ItemCommandRepository.SetRowVersion(item, request.RowVersion);
  item.Rename(request.Name);
  await unitOfWork.SaveChangesAsync(cancellationToken);
  ```

- Auditing (`CreatedAt`, `UpdatedBy`): in the context's `SaveChangesAsync` or an interceptor, with
  `TimeProvider`. Not in each handler.
- User identity toward SQL (`sp_set_session_context` for SPs or triggers that audit): a
  `DbConnectionInterceptor` that sets it on open and clears it on close. Override **all four**
  methods: `ConnectionOpened` / `ConnectionOpenedAsync` / `ConnectionClosing` / `ConnectionClosingAsync`.
  A synchronous open (`Database.OpenConnection()`, `BeginTransaction()`) only fires the sync ones:
  without them the value arrives `NULL` intermittently. It reads the user from `IHttpContextAccessor`
  (register it). With several databases, each `DbContext` gets the `DbContextOptions` of its own database, or the
  second context runs against the first. A connection that does not go through the context (`new SqlConnection(...)`)
  does not carry the identity: in that repo, ban the constructor in `BannedSymbols.txt` (§2)
  (`M:Microsoft.Data.SqlClient.SqlConnection.#ctor(System.String)`), not the type:
  `GetDbConnection()` and `SqlBulkCopy` keep using it.

### 15.6 Errors and concurrency

- `DbUpdateException` with an inner `SqlException` 2627/2601 (duplicate) ⇒ `SystemValidationException`. Uniqueness is guaranteed by `HasIndex(...).IsUnique()`, not by a previous `AnyAsync`: two simultaneous requests both pass it (§5.2).
- `DbUpdateConcurrencyException` (`RowVersion` column, or the row no longer exists) ⇒ `ConflictException` (409) with the message
  "el registro fue modificado por otro usuario" ([07](./07-errors-responses.md)). Tables editable by several users carry
  `RowVersion` and the client sends it back in the `PUT` (§15.5): without that, the exception never fires.
- Deadlock (`SqlException` 1205) or transient connection error: retry the whole operation
  with `CreateExecutionStrategy()` (the same one as the explicit transactions in this file), 2 or 3
  times with a short wait; never retry a single command inside an already open transaction.
  Once the attempts are exhausted, `ConflictException` (409). With Dapper, same criterion by hand: example in
  [05](./05-data-access-dapper.md) §5.5.
- `OperationCanceledException` ⇒ rethrow. The rest ⇒ `CommandException` / `QueryException` with
  parameters **without sensitive data** ([07](./07-errors-responses.md)).
- The mapping of EF exceptions lives in the repository or in the `UnitOfWork`, never in the handler or
  in the controller.

### 15.7 Migrations

- Migrations in the Infrastructure project (`Persistence/Migrations/`), descriptive name
  (`AddItemRowVersion`). One migration per logical change.
- **Never** `Database.Migrate()` / `EnsureCreated()` at app startup. They are deployed as a script:
  `dotnet ef migrations script --idempotent` attached to the PR, like the Dapper `.sql` files.
- A provider other than SQL Server: what in this file is specific to SQL Server (`dbo` schema, `IsUnicode`,
  `EnableRetryOnFailure`, `SqlException` numbers) is translated to the provider. SQLite does not generate an idempotent script
  (`NotSupportedException`): `dotnet ef database update`. The duplicate is recognized by the provider code
  inside the `DbUpdateException`: SQLite `SqliteException.SqliteExtendedErrorCode == 2067`, PostgreSQL
  `PostgresException.SqlState == "23505"`.
- Review the generated SQL before committing: renames that EF interprets as drop + add lose
  data. Destructive migration (drop of a column or table) ⇒ ask first (§13.6).
- First migration after raising to EF 10: read the whole script. It can bring changes nobody asked for: complex type
  columns renamed to the full path (`Complex_NestedComplex_Property`), `nvarchar(max)` with JSON that becomes
  `json` (only with `UseAzureSql` or compatibility 170 or higher; on-prem `UseSqlServer` uses 150 and does not change) and
  all default constraints renamed if `UseNamedDefaultConstraints` was enabled. Do not enable compatibility 170
  or `UseNamedDefaultConstraints` without a request. EF 10 no longer wraps all migrations in a single transaction
  (EF 9 did): a failure midway leaves the previous ones applied.
- Rollback: `Down()` implemented and tested, or a rollback script in the PR.
- A migration already applied to a shared database (test, production) is not deleted or edited: the fix goes
  in a new migration (EF Core doc: historical migrations keep compiling and behaving the same).
  Deleting it prevents reverting it in those databases and can break the following migrations; editing it does not change those
  databases, because EF records the applied ones in `__EFMigrationsHistory` and applies only the new ones.
- **The script runs with the previous version of the API still serving.** It has to be compatible with the old code
  and the new (expand, migrate, contract). `RenameColumn` or `DropColumn` in the same deploy as the code that
  changes the column is an outage, even if the script is idempotent: the old instances fail until the
  rollout finishes. In separate PRs:
  1. New column nullable or with a constant default. The code writes to both and reads from the old one.
  2. Backfill in batches, one transaction per batch ([05](./05-data-access-dapper.md) §5.4).
  3. The code reads from the new one. Then, in another PR, `NOT NULL` and drop of the old one (destructive: ask, §13.6).
- **DDL on a table with traffic**: the PR says what lock the script takes and how long it takes on real volume; if it
  could not be measured, say so. What cannot go in a transaction: `migrationBuilder.Sql(sql, suppressTransaction: true)`.
  - PostgreSQL: a plain `CREATE INDEX` blocks writes during the whole build. `CONCURRENTLY` does not, but it does not run inside
    a transaction and, if it fails, it leaves an `INVALID` index that `IF NOT EXISTS` treats as created: find it, drop it with
    `DROP INDEX CONCURRENTLY` and create it again.

    ```csharp
    // DON'T: migrationBuilder.CreateIndex("ix_orders_customer_id", "orders", "customer_id");
    migrationBuilder.Sql(
        "CREATE INDEX CONCURRENTLY IF NOT EXISTS ix_orders_customer_id ON orders (customer_id);",
        suppressTransaction: true);
    ```

    ```sql
    SELECT indexrelid::regclass FROM pg_index WHERE NOT indisvalid;   -- after the deploy: empty
    ```

  - PostgreSQL: constraint in two steps and a short `lock_timeout`, so the DDL fails fast instead of queuing all
    the requests behind its lock. `NOT NULL` on a large table: `CHECK (col IS NOT NULL) NOT VALID`, `VALIDATE
    CONSTRAINT`, `SET NOT NULL` (skips the scan) and drop the check. `ADD COLUMN` with a volatile default
    (`clock_timestamp()`, `gen_random_uuid()`) rewrites the whole table: nullable column and backfill.

    ```sql
    SET lock_timeout = '5s';
    ALTER TABLE orders ADD CONSTRAINT fk_orders_customer
        FOREIGN KEY (customer_id) REFERENCES customers (id) NOT VALID;
    ALTER TABLE orders VALIDATE CONSTRAINT fk_orders_customer;   -- SHARE UPDATE EXCLUSIVE: does not block writes
    ```

  - SQL Server: `ONLINE = ON` does not exist in all editions: read it (`SELECT SERVERPROPERTY('EngineEdition'),
    SERVERPROPERTY('Edition');`), do not assume it. `RESUMABLE = ON` requires `ONLINE`, applies to `CREATE INDEX` since SQL
    Server 2019 and does not support filtered indexes or `SORT_IN_TEMPDB`. Never inside `BEGIN TRAN ... COMMIT`: the final
    locks are held until the commit.

    ```sql
    CREATE NONCLUSTERED INDEX IX_Orders_CustomerId ON dbo.Orders (CustomerId)
        WITH (ONLINE = ON, RESUMABLE = ON);
    ```

- Database without EF migrations (tables created by scripts): model with `ToTable` and no migrations,
  `.sql` scripts as in Dapper. Do not introduce migrations over an existing database without a request.

### 15.8 In-memory LINQ

Applies to any collection, with or without EF.

- Materialize only once (`ToList()`) if it will be traversed more than once. Never enumerate a deferred
  `IEnumerable` twice.
- `Any()` for existence, not `Count() > 0`. `FirstOrDefault` / `SingleOrDefault` according to the business
  rule: `Single` if more than one is an error.
- Repeated lookups inside a loop ⇒ `ToDictionary` / `ToLookup` / `HashSet` before the loop,
  not `Where` / `First` on every iteration (O(n²)).
- No side effects inside `Select` / `Where`. For that, `foreach`.
- Long queries: one operator per line. If a LINQ chain is not understood at a glance, split it
  into named variables, not into one-line methods used once (§13.7.1).

### 15.9 Tests

- Handlers: mock the repository interfaces and `IUnitOfWork` with Moq, same as with Dapper
  ([10](./10-logging-tests.md) §10.2). Do not mock `DbContext` or `DbSet`.
- Non-trivial LINQ queries of a repository: verify with `ToQueryString()`. Integration test
  against a test SQL Server database only if the user asks for it, like the E2E of §10.2; never with the
  `InMemory` provider (it does not translate SQL or enforce constraints).
- A test that compares the SQL or the textual parameter names breaks when raising to EF 10 (`@__city_0` → `@city`,
  §15.1): update the expected value, do not delete the test.
