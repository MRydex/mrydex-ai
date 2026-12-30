## 5. Data access (Dapper)

Connections, transactions, SQL with Dapper and decorator-based cache. Read when touching repositories, SQL or cache.

Index: [5.1](#51-connections-and-transactions) Connections and transactions ·
[5.2](#52-sql) SQL ·
[5.3](#53-cache) Cache ·
[5.4](#54-slow-queries-plan-first-index-after) Slow queries: plan first, index after ·
[5.5](#55-concurrency-many-requests-several-instances) Concurrency (many requests, several instances).

> In an MVC repo (§23.1), §5.1 to §5.3 are replaced by §23.5; §5.4 and §5.5 still apply.

### 5.1 Connections and transactions

- `DapperContext` (singleton) creates connections per database (e.g. `MainDb`, `LogsDb`). `DbSession` (scoped) opens the
  request's connection. `UnitOfWork` (scoped) exposes the command repos and the transaction.
- Writes: always through `IUnitOfWork` and inside `BeginTransaction` / `Commit` / `Rollback` if they touch more than one
  statement (in async: `BeginTransactionAsync` / `CommitAsync` / `RollbackAsync`, [04](./04-mediator-handlers.md)).
- **No external I/O inside an open transaction**: no `HttpClient`, no queues, no mails, no `Task.Delay`. The transaction
  holds locks and a pool connection the whole time; a slow third-party API turns into blocking and pool exhaustion. Call
  it before opening the transaction or after the `Commit`.
- Pool: every open connection comes from the `SqlClient` pool (`Max Pool Size` = 100 by default, **per API instance**).
  With 100 requests waiting on something with the connection open, the 101st fails with
  `Timeout expired ... obtaining a connection from the pool`. So: open late (right before the first query), close early,
  nothing slow with the connection open. Raising `Max Pool Size` does not fix a connection held too long; instances ×
  pool must fit in the connections the server accepts. When `DbSession` opens depends on the repo (not defined here):
  check it before adding slow work to the handler.
- Reads: query repos injected directly into the handler. New code uses `DbSession`; if another database is needed,
  `using var connection = context.CreateConnectionX();`. Never leave a connection without `using`.
- Default isolation `ReadCommitted`. Changing it is an explicit decision.
- **Runtime role without DDL**: the app connects with a role that only does DML; migrations run with another role.
  Never with the database owner or with a role that can `CREATE` / `ALTER` (in PostgreSQL that is the prerequisite of
  several CVEs, §11.8). In a repo that already connects with the owner, report it and propose the script; do not change
  permissions without a request.
- **Read-only access with its own account**: a reporting tool, a BI connector or an AI agent that runs SQL (an MCP
  server, a console the agent opens) connects with a separate account that only has `SELECT` on the tables it needs,
  never with the runtime role. A read-only session or transaction (`SET TRANSACTION READ ONLY` in PostgreSQL) guards
  against mistakes but does not replace the permissions: an account that can write changes it on the same connection
  (OWASP *Database Security Cheat Sheet*, 28/12/2026).

  ```sql
  -- PostgreSQL
  REVOKE CREATE ON SCHEMA public FROM PUBLIC;
  REVOKE TEMPORARY ON DATABASE app FROM PUBLIC;
  GRANT USAGE ON SCHEMA public TO app_runtime;
  GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO app_runtime;
  ```

### 5.2 SQL

**First, what already exists.** If the repo already has its way of running SQL or SPs (helper, base repository, SP
wrapper), new code uses it even if this section would do it differently (§13.5). What follows applies when there is
no precedent. Exception: what concatenates input or does not parameterize is not copied: it is reported (§11.3). With
EF Core, the equivalent of this section is §15.4.

```csharp
internal class ItemCommandRepository(DbSession dbSession) : IItemCommandRepository
{
    public async Task CreateAsync(string code, string name, CancellationToken cancellationToken)
    {
        const string sql = """
            INSERT INTO dbo.Item (Code, Name, CreatedAt)
            VALUES (@Code, @Name, SYSUTCDATETIME());
            """;
        var parameters = new { Code = code, Name = name };

        try
        {
            await dbSession.Connection.ExecuteAsync(new CommandDefinition(
                sql, parameters, transaction: dbSession.Transaction, cancellationToken: cancellationToken));
        }
        catch (SqlException ex) when (ex.Number is 2627 or 2601)
        {
            throw new SystemValidationException(ErrorMessage.ItemAlreadyExists);
        }
        catch (SqlException ex) when (!cancellationToken.IsCancellationRequested)
        {
            throw new CommandException(ErrorMessage.CommandFailure, ex, parameters);
        }
    }
}
```

- SQL in a `const string` with a raw string literal (`"""`), explicit schema (`dbo.`), explicit columns (never
  `SELECT *`).
- Always `CommandDefinition` with `transaction:` and `cancellationToken:`. Explicit `commandTimeout:` (seconds, from
  Options, §8) on what can take long (reports, processes, batches): the default is 30 s and it is not raised "to make
  it work" (§5.4).
- Parameters: anonymous object or `DynamicParameters`. Strings with type/length when the index matters:
  `new DbString { Value = x, IsAnsi = true, Length = 22 }` (avoids implicit conversions and scans).
- Dynamic filters and paging: `Dapper.SqlBuilder` (`/**where**/`, `/**orderby**/`) with `OFFSET ... FETCH`. Dynamic
  order only from a column whitelist.
- Keyset paging (only with an explicit request or a measured problem on a large table, see
  [15](./15-data-access-ef-core.md) §15.3):
  `WHERE (CreatedAt > @LastCreatedAt OR (CreatedAt = @LastCreatedAt AND Id > @LastId)) ORDER BY CreatedAt, Id OFFSET 0 ROWS FETCH NEXT @PageSize ROWS ONLY`,
  with an index on `(CreatedAt, Id)`. SQL Server does not support `(a, b) > (@a, @b)`.
- Stored procedures: `commandType: CommandType.StoredProcedure`, named parameters. They are used when the logic already
  lives in the database; do not migrate SP to inline or the reverse without a request.
- Bulk: Dapper's `IN @Ids` up to ~1000 values; beyond that, TVP or `SqlBulkCopy`. Never one `ExecuteAsync` per row in a
  loop.
- Uniqueness: the guarantee is the `UNIQUE` index in the database. A prior "does it already exist?" check (validator or
  handler) does not give it: two simultaneous requests both pass the check. That check is optional (clearer message);
  the `INSERT` always handles the duplicate.
- Errors: `SqlException 2627/2601` (duplicate) ⇒ `SystemValidationException`; cancellation ⇒ propagates unmapped
  (`when (!cancellationToken.IsCancellationRequested)`: SqlClient can report it as `SqlException`); deadlock (`1205`) ⇒
  retried or ends in `ConflictException` (§5.5); timeout (`-2`) ⇒ `CommandException` / `QueryException` (500), no
  automatic retry (repeating a query that can no longer cope makes it worse: look at the plan, §5.4); anything else ⇒
  `CommandException` / `QueryException` with parameters **without sensitive data**. Catch `SqlException`, not
  `Exception`, and pass the original as inner: `throw new QueryException(ErrorMessage.QueryFailure, ex, parameters);`.
- Database scripts (tables, indexes, SP) go in the PR as an idempotent `.sql` (`IF NOT EXISTS`) with rollback. The
  script runs while the previous API version is still serving: expand / contract and lock-free DDL in
  [15](./15-data-access-ef-core.md) §15.7, which applies the same without EF.
- Dapper.AOT: only with Native AOT or a measured startup problem; in that case, with its analyzer (Dapper.Advisor).
  Calls with `CommandDefinition` (rule above) run through classic Dapper and generate no AOT code (DapperAOT issue
  #173): measure before promising the benefit. A custom `TypeHandler` is ignored in the intercepted call: test the
  parameter.
- `DateOnly` / `TimeOnly`: native only with Dapper 2.1.86 or higher (`net8.0` and `net10.0` builds; from 2.1.66 to
  2.1.79 the support was disabled) and `Microsoft.Data.SqlClient`, not `System.Data.SqlClient`. Read the version in the
  `.csproj` before writing the mapping. With an earlier version: `DateTime` + `DateOnly.FromDateTime(date)`. In those
  versions a `DateOnly` parameter can throw `NotSupportedException` and a scalar (`QuerySingleAsync<DateOnly>`) can
  return `0001-01-01` without error (third-party measurement, not confirmed here): so the mapping is covered with a
  round-trip test against the real database.
- When upgrading Dapper from 2.1.79 or earlier: look for custom handlers
  (`rg -n 'TypeHandler<(DateOnly|TimeOnly)>' --glob '*.cs'`). With native support they may stop being called; if the
  handler formatted (integer `yyyyMMdd`, string), that format is lost. Same round-trip test before delivering.
- Repo already on Dapper 2.1.86 or higher: floor 2.1.100 (20/11/2026). It fixes 2.1.86 regressions (array columns
  mapped to interface members, `sql_variant` to primitives) and bugs that only appear under load: `QueryMultiple`
  corrupted the `DynamicParameters` of a later `Query`, the command was canceled when `QueryUnbufferedAsync` finished
  fine, `MultiMapAsync` closed the reader before enumerating unbuffered results, there were races in the deserializer
  and type map caches, and the `Size` that a type handler sets on a string parameter was lost. Upgrade within the same
  major and run the round-trip test. On 2.1.99 or lower (and as a habit on any version), one parameter object per
  command:

  ```csharp
  // DON'T: the same DynamicParameters in QueryMultiple and in a later Query
  var p = new DynamicParameters(new { customerId });
  await using (var grid = await cn.QueryMultipleAsync(new CommandDefinition(sqlA, p, tx, cancellationToken: ct)))
  {
      // read all the grid results
  }
  var total = await cn.QuerySingleAsync<int>(new CommandDefinition(sqlB, p, tx, cancellationToken: ct));

  // DO
  var total = await cn.QuerySingleAsync<int>(
      new CommandDefinition(sqlB, new { customerId }, tx, cancellationToken: ct));
  ```

- PostgreSQL: never `dynamic` / `object` over `date` or `time` columns. With Npgsql 10 non-generic reads return
  `DateOnly` / `TimeOnly` (before `DateTime` / `TimeSpan`): the type changes when the driver is upgraded. Always a typed
  DTO. The way back (`LegacyDateAndTimeResolverFactory`) only on request.
- Multi-mapping (`QueryAsync<A, B, A>`): `splitOn` always explicit, with the real name of the first column of each child
  object. The default is `Id`: with another PK Dapper splits wrongly or throws `ArgumentException`, and with two `Id`
  columns it splits at the wrong one. The `SELECT` lists the columns in the order of the types, never `SELECT *` with
  `JOIN`. With `LEFT JOIN` the child arrives `null` and the mapper handles it. A 1:N with `JOIN` returns one row per
  child: group by the parent key. With two or more collections, or many columns in the parent, `QueryMultipleAsync` (one
  result per table) instead of the Cartesian product.

  ```csharp
  // DON'T: implicit splitOn ("Id") and an Order repeated per line
  var orders = await cn.QueryAsync<Order, OrderLine, Order>(
      "SELECT * FROM dbo.[Order] p JOIN dbo.OrderLine l ON l.OrderId = p.OrderId",
      (p, l) => { p.Lines.Add(l); return p; });

  // DO
  const string sql = """
      SELECT p.OrderId, p.OrderDate, l.OrderLineId, l.OrderId, l.Quantity
      FROM dbo.[Order] p
      LEFT JOIN dbo.OrderLine l ON l.OrderId = p.OrderId
      WHERE p.CustomerId = @CustomerId
      ORDER BY p.OrderId;
      """;
  var byId = new Dictionary<int, OrderRow>();
  await dbSession.Connection.QueryAsync<OrderRow, OrderLineRow?, OrderRow>(
      new CommandDefinition(sql, new { CustomerId = customerId },
          transaction: dbSession.Transaction, cancellationToken: cancellationToken),
      (order, line) =>
      {
          if (!byId.TryGetValue(order.OrderId, out var current))
              byId[order.OrderId] = current = order;
          if (line is not null) current.Lines.Add(line);
          return current;
      },
      splitOn: "OrderLineId");
  // the result is byId.Values: the list QueryAsync returns repeats the parent
  ```

- Dapper's MyGet feed in `nuget.config`: it was retired (Dapper publishes only on nuget.org). If it appears, report it
  and propose removing it (it is also a *dependency confusion* surface, §11.4).

### 5.3 Cache

- Cached reads = decorator: `<Entity>CachedQueryRepository : I<Entity>QueryRepository` registered with
  `services.Decorate<IX, XCached>()` (Scrutor). The handler does not know there is a cache.
- Keys in `Domain/Structs/CacheKey.cs`. Every write that affects cached data invalidates the key in its
  `Cached<X>CommandRepository`.
- `IMemoryCache` entries always with `Size` and expiration (`SizeLimit` configured). Never cache per-user data without
  the identity in the key.
- `IMemoryCache` is **per instance**: with several API instances, invalidating on a write does not clear the others.
  They keep serving the stale data until it expires. Data that does not tolerate being stale ⇒ not cached in memory; the
  rest, short TTL (seconds or a few minutes) or distributed cache.
- Stampede: when a key expires, N simultaneous requests recompute the same thing and hit the database at once. On
  `net10.0`, `HybridCache` (`Microsoft.Extensions.Caching.Hybrid` 10.x; 11.x is from .NET 11, `SKILL.md` §0):
  `GetOrCreateAsync` runs the load once per key and the rest wait for that result. On `net8.0`, `SemaphoreSlim` with
  double check (bounded keys; not one per user):

```csharp
// net10.0
var items = await hybridCache.GetOrCreateAsync(CacheKey.Items,
    async token => await inner.GetAllAsync(token), cancellationToken: cancellationToken);

// net8.0: IMemoryCache + SemaphoreSlim (gate: static field of the decorator)
if (cache.TryGetValue(CacheKey.Items, out List<ItemResponse>? cached)) return cached!;
await gate.WaitAsync(cancellationToken);
try
{
    if (cache.TryGetValue(CacheKey.Items, out cached)) return cached!;
    var items = await inner.GetAllAsync(cancellationToken);
    cache.Set(CacheKey.Items, items, new MemoryCacheEntryOptions { Size = 1, AbsoluteExpirationRelativeToNow = TimeSpan.FromMinutes(1) });
    return items;
}
finally { gate.Release(); }
```

  `HybridCache.RemoveAsync(key)` clears the distributed cache (L2) and the local memory, not the memory of the other
  instances: same short TTL.

- `HybridCache` in a new `net10.0` service with no precedent: local expiration (L1) shorter than the distributed one
  (L2) and tags to invalidate by group. Per-user or per-tenant data: the identity goes in the key, same as with
  `IMemoryCache`. Do not mix a hand-rolled `IMemoryCache` and `HybridCache` for the same entity.

```csharp
var item = await hybridCache.GetOrCreateAsync(
    $"item:{tenantId}:{id}",
    async token => await inner.GetByIdAsync(id, token),
    new HybridCacheEntryOptions { Expiration = TimeSpan.FromMinutes(10), LocalCacheExpiration = TimeSpan.FromMinutes(2) },
    tags: [$"item:{id}"],
    cancellationToken: cancellationToken);

await hybridCache.RemoveByTagAsync($"item:{id}", cancellationToken);   // on write
```

- Redis only if the `EnableRedisCache:IsEnable` flag is active; the code must not assume it.

### 5.4 Slow queries: plan first, index after

- A slow query is almost always a missing index, not "the database". Before raising `commandTimeout`, adding cache or
  rewriting the query: actual execution plan (`SET STATISTICS IO, TIME ON` + "Include Actual Execution Plan") on data of
  realistic volume.
- Signals: `Table Scan` / `Clustered Index Scan` on a large table to return few rows; repeated `Key Lookup` (candidate
  for `INCLUDE`); implicit conversion warning (parameter type or length different from the column's: `DbString` above,
  §15); expensive `Sort` from an `ORDER BY` without an index.
- New index: `WHERE` / `JOIN` columns first (equality before range), then `ORDER BY`; `INCLUDE` for those that only go in
  the `SELECT`. `sys.dm_db_missing_index_details` is a hint, not an order: validate against the plan.
- `INCLUDE` columns do not sort: they only avoid the lookup. If a single column of the projection is missing, the lookup
  comes back: the index is validated against the exact projection of the query (minimal `Select`, §15.3), and a
  `SELECT *` breaks coverage. One covering index per query is a smell: cover the measured query, not all of them.

  ```sql
  -- SQL Server
  CREATE NONCLUSTERED INDEX IX_Orders_CustomerId_OrderDate
      ON dbo.Orders (CustomerId, OrderDate) INCLUDE (TotalAmount, Status);

  -- PostgreSQL (>= 11)
  CREATE INDEX ix_orders_customer_id_order_date
      ON orders (customer_id, order_date) INCLUDE (total_amount, status);
  ```

- PostgreSQL: the covering index only avoids going to the table on pages marked *all-visible* in the visibility map,
  which `VACUUM` (autovacuum) maintains. Check it with `EXPLAIN (ANALYZE, BUFFERS)`: it must say `Index Only Scan` with
  `Heap Fetches` at or near 0. If `Heap Fetches` is high, the table receives writes faster than autovacuum passes and
  the `INCLUDE` does not pay off: review that table's autovacuum before adding columns. No wide columns in `INCLUDE`:
  they enlarge the index and, if the index row exceeds the maximum, the `INSERT` fails.
- Partial index (PostgreSQL) / filtered index (SQL Server): for uniqueness only among active rows (soft delete) or
  pending queues. Uniqueness is not validated in C# (§5.5). The index predicate goes **literal** in the query and the
  rest parameterized: with the predicate as a parameter the planner cannot prove the query falls inside the index. It is
  a code constant, not input: it is not injection. In EF Core a global filter (`HasQueryFilter(u => !u.IsDeleted)`) comes
  out as a constant; a captured variable, as a parameter. Validate with the real plan, like any index.

  ```sql
  -- SQL Server: filtered UNIQUE index (there is no filtered UNIQUE constraint; no LIKE or computed columns in the filter)
  CREATE UNIQUE NONCLUSTERED INDEX UX_User_Email_Active ON dbo.[User] (Email) WHERE IsDeleted = 0;
  -- PostgreSQL
  CREATE UNIQUE INDEX ux_user_email_active ON "user" (email) WHERE NOT is_deleted;

  -- DON'T: WHERE Email = @Email AND IsDeleted = @IsDeleted
  -- DO:    WHERE Email = @Email AND IsDeleted = 0
  ```

- SQL Server does not create an index for a `FOREIGN KEY` (it does for the `PRIMARY KEY`): the FK column that is used in
  `JOIN` or in `WHERE`, or whose parent table receives `DELETE` (the database checks that no children remain), is
  indexed in the same script that creates the FK. It is the measured exception to the next rule.
- Do not index "just in case": every index makes `INSERT` / `UPDATE` / `DELETE` more expensive. The PR justifies the
  index with logical reads before / after, and goes as an idempotent `.sql` script (§5.2).
- PostgreSQL 18, only in repos that already use it: after migrating, re-evaluate multicolumn indexes with
  `EXPLAIN (ANALYZE)` (*skip scan* can make an extra index unnecessary; the plan already shows buffers and lookups),
  without dropping any without measuring under real load. New PK in a schema that already uses UUID: `uuidv7()`
  (time-ordered), not random UUID. SCRAM authentication: `md5` is deprecated.
- PostgreSQL 19 (GA 19/11/2026): `INSERT ... ON CONFLICT DO SELECT`, `REPACK` and `pg_plan_advice` only with
  `SHOW server_version` ≥ 19 confirmed in the environment and driver support verified in the Npgsql docs (as of
  28/11/2026 the Npgsql 11.0 release notes do not mention PostgreSQL 19). In a repo that does not declare the server
  version, the PG 15 to 18 pattern still applies (`ON CONFLICT (...) DO UPDATE ... RETURNING`, `VACUUM FULL` /
  `CLUSTER`).
- "Fast in SSMS, slow in the app", or a query that sometimes flies and sometimes does not with no code change, or that
  "gets fixed" on restart: it is *parameter sniffing* (the plan was cached for another parameter value), not a missing
  index. Find the query with Query Store (SQL Server) or `pg_stat_statements` (PostgreSQL), not by guessing, and compare
  the plan with the **same value** and the same `SET`s the app uses (`ARITHABORT` differs between SSMS and SqlClient).
  `OPTION (RECOMPILE)` only on the measured, low-frequency query (a report), never on one that runs hundreds of times
  per second. Never `OPTIMIZE FOR UNKNOWN` or local variables as a general fix (they give a stable and almost always
  bad plan), nor `DBCC FREEPROCCACHE` in production as a solution: it comes back.

  ```sql
  -- DON'T: one recipe applied to everything
  SELECT ... FROM dbo.[Order] WHERE StatusId = @StatusId OPTION (OPTIMIZE FOR UNKNOWN);

  -- DO: first measure which query and with which values (SQL Server, Query Store)
  SELECT TOP (10) q.query_id, rs.avg_duration, rs.max_duration, rs.count_executions
  FROM sys.query_store_runtime_stats rs
  JOIN sys.query_store_plan p ON p.plan_id = rs.plan_id
  JOIN sys.query_store_query q ON q.query_id = p.query_id
  ORDER BY rs.max_duration DESC;
  -- and only then, on that query: OPTION (RECOMPILE) if it runs rarely, or an index that serves all values
  ```

- Mass deletes or loads on heavily indexed tables: in batches (`DELETE TOP (n)` in a loop) or by partition, never one
  giant transaction.
- Applies the same with EF Core (§15): the SQL it generates is analyzed with the same plan.
### 5.5 Concurrency (many requests, several instances)

Requests run in parallel and the API can have several instances: nothing that "reads, computes in C# and saves" or
"checks and then writes" is safe. The guarantee lives in the database (unique index, conditional `UPDATE`, lock), not in
the code or in an instance variable.

- **Lost update (editing on an old version)**: tables editable by several users carry `RowVersion ROWVERSION NOT NULL`.
  Contract with the front: the `Response` returns `rowVersion` (base64 of the column), the `PUT` / `PATCH` `Request`
  sends it back in the body, and if it does not match the API answers **409** (`ConflictException`). The `UPDATE`
  compares against the value the client sent, never against one re-read in the handler (that one always matches). The
  validator rejects an invalid base64 (400).

```csharp
const string sql = """
    UPDATE dbo.Item SET Name = @Name
    WHERE Id = @Id AND RowVersion = @RowVersion;
    """;
var rows = await dbSession.Connection.ExecuteAsync(new CommandDefinition(
    sql, new { Id = id, Name = name, RowVersion = Convert.FromBase64String(rowVersion) },
    transaction: dbSession.Transaction, cancellationToken: cancellationToken));

if (rows == 0)   // 0 rows: it does not exist or it changed
{
    var exists = await dbSession.Connection.QueryFirstOrDefaultAsync<int?>(new CommandDefinition(
        "SELECT 1 FROM dbo.Item WHERE Id = @Id", new { Id = id },
        transaction: dbSession.Transaction, cancellationToken: cancellationToken));
    throw exists is null ? new NotFoundException(ErrorMessage.ItemNotFound) : new ConflictException(ErrorMessage.ItemModified);
}
```

- **Counters, stock, balances**: one atomic statement and look at the affected rows. Never read, compute in C# and save
  (in a test with 50 simultaneous orders over 20 units, that pattern sold all 50). In EF Core, `ExecuteUpdateAsync`
  ([15](./15-data-access-ef-core.md) §15.5).

```csharp
const string sql = "UPDATE dbo.Stock SET Qty = Qty - @N WHERE Id = @Id AND Qty >= @N;";
var rows = await dbSession.Connection.ExecuteAsync(new CommandDefinition(
    sql, new { Id = id, N = quantity }, transaction: dbSession.Transaction, cancellationToken: cancellationToken));
if (rows == 0) throw new SystemValidationException(ErrorMessage.InsufficientStock);
```

- **Numbering**: `SEQUENCE` (`SELECT NEXT VALUE FOR dbo.OrderNumber;`) or `IDENTITY`. Never `SELECT MAX(Number) + 1`:
  two requests read the same maximum. Gaps can remain (a rollback does not give the number back); if the numbering must
  have no gaps, decide it with the user.
- **Upsert**: `MERGE` only with `WITH (HOLDLOCK)` on the target table. The alternative is `UPDATE` and, if it affected 0
  rows, `INSERT` with a unique index and, on `2627` / `2601`, go back to the `UPDATE`.

```sql
MERGE dbo.StockSku WITH (HOLDLOCK) AS t
USING (VALUES (@Sku, @Qty)) AS s (Sku, Qty) ON t.Sku = s.Sku
WHEN MATCHED THEN UPDATE SET Qty = t.Qty + s.Qty
WHEN NOT MATCHED THEN INSERT (Sku, Qty) VALUES (s.Sku, s.Qty);
```

- **"I check and then write"** that a unique index cannot guarantee (e.g. overlapping reservations): inside the
  transaction, `SELECT ... WITH (UPDLOCK, HOLDLOCK)` on the filter columns, with an index on them (without an index it
  scans the table and requests step on each other until deadlock `1205`), or `sp_getapplock` with a business key and
  `@LockOwner = 'Transaction'` (released on `Commit` / `Rollback`). A return `< 0` means it did not get the lock: error,
  do not continue.

```sql
EXEC @Result = sys.sp_getapplock @Resource = @Key, @LockMode = 'Exclusive', @LockOwner = 'Transaction', @LockTimeout = 5000;
IF @Result < 0 THROW 50001, 'No se pudo obtener el lock.', 1;
```

- **Deadlock, prevention**: transactions that touch the same tables do so in the same order (in all of them, header
  first and then detail), and those that touch several rows of a table, in key order. Short transaction with no waits
  inside (§5.1).
- **Deadlock (`1205`)**: the database picks a victim and rolls back its whole transaction. If the whole operation can be
  repeated (idempotent, or everything done was rolled back), retry **the entire transactional block**, 2 or 3 times with
  increasing wait and jitter; never a single command inside an open transaction. Once the attempts are exhausted,
  `ConflictException` (409). If it cannot be repeated, it is not retried and the `1205` also ends in 409. The retry goes
  in the handler, around the transaction; the repos keep mapping as in §5.2 (the `1205` arrives as a `CommandException`
  with the `SqlException` as inner):

```csharp
for (var attempt = 1; ; attempt++)
{
    try
    {
        await ExecuteInTransactionAsync(cancellationToken);   // BeginTransactionAsync ... CommitAsync / RollbackAsync
        break;
    }
    catch (CommandException ex) when (ex.InnerException is SqlException { Number: 1205 })
    {
        if (attempt >= 3) throw new ConflictException(ErrorMessage.ConcurrentOperation);
        await Task.Delay(TimeSpan.FromMilliseconds(100 * attempt + Random.Shared.Next(50)), cancellationToken);
    }
}
```

- **PostgreSQL with `RepeatableRead` / `Serializable`** (only if the isolation was raised explicitly, §5.1): the
  equivalent of `1205` is `SqlState` `40001`. Same loop: retry the entire transactional block, with a cap and jitter,
  never the single statement nor a block with effects outside the database (mail, HTTP). What was read is not valid
  until the commit. The filter: `ex.InnerException is PostgresException { SqlState: PostgresErrorCodes.SerializationFailure }`.
  In `ReadCommitted`, PostgreSQL does not throw an error on a concurrent update: it waits, re-evaluates the `WHERE` on
  the new row and continues; that is why the conditional `UPDATE ... WHERE` with affected rows from above applies.
- **Short transactions**: only the statements that have to be atomic. Big processes, in batches (`DELETE TOP (n)`,
  §5.4), one transaction per batch: thousands of row locks escalate to a table lock (*lock escalation*) and block
  everyone else. `READ_COMMITTED_SNAPSHOT` (reads do not wait for writes) is a database decision, not the agent's: it is
  proposed, not enabled from the app or from a feature script.
- **SQL Server 2025, optimized locking**: it ships off and is enabled per database. Like RCSI, it is **proposed** in the
  PR (RCSI + ADR + `OPTIMIZED_LOCKING`) and the database owner decides. Without RCSI it does not perform fully (*lock
  after qualification*), and code that depends on the strict order of transactions can change behavior: test with
  concurrent requests. The `UPDLOCK` / `HOLDLOCK` hints and every `MERGE` are honored, but that statement loses *lock
  after qualification*: the patterns above remain correct and are kept only where the logic needs them. Before assuming
  how the database locks, look at what it has active:

```sql
SELECT name, is_read_committed_snapshot_on, is_accelerated_database_recovery_on, is_optimized_locking_on
FROM sys.databases WHERE name = DB_NAME();
```

- **Exports and large listings**: do not load everything in memory (`QueryAsync` buffers everything). Dapper's
  `QueryUnbufferedAsync<T>` returns `IAsyncEnumerable<T>` and writes to the response as rows arrive (in EF Core,
  `AsAsyncEnumerable()`, §15.3). It keeps the connection open while the client reads: no transaction around it, with
  `commandTimeout` and an agreed row cap.
