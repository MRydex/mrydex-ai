## 18. Stored procedures and direct SQL

Calling an SP with Dapper and ADO.NET, versioned scripts, safe T-SQL and minimum permissions. Read when creating or
calling a stored procedure, or when touching existing ADO.NET code.

**When it applies**: the project already uses stored procedures or raw ADO.NET (`SqlConnection` / `SqlCommand`), or the user asks for an SP. If the project does not use them, do not add them: new data access follows §5 (Dapper with inline SQL) or §15 (EF Core). With SPs already present, new code uses the form of the repo (§5.2, §13.5); do not migrate SPs to inline SQL or the other way around without a request.

### 18.1 Calling an SP with Dapper

```csharp
internal class OrderQueryRepository(DbSession dbSession) : IOrderQueryRepository
{
    public async Task<OrderResponse?> GetByCodeAsync(string code, CancellationToken cancellationToken)
    {
        var parameters = new DynamicParameters();
        parameters.Add("@Code", code, DbType.AnsiString, size: 22);

        return await dbSession.Connection.QueryFirstOrDefaultAsync<OrderResponse>(
            new CommandDefinition(
                "dbo.Order_GetByCode",
                parameters,
                transaction: dbSession.Transaction,
                commandType: CommandType.StoredProcedure,
                cancellationToken: cancellationToken));
    }
}
```

- `commandType: CommandType.StoredProcedure` and a schema-qualified name (`dbo.Order_GetByCode`). Never `EXEC dbo.X @a, @b` built in a string.
- `CommandDefinition` with `transaction:` and `cancellationToken:` just like inline SQL (§5.2).
- **`DynamicParameters` with explicit `DbType` and `size`** on strings and decimals (`DbType.AnsiString` for `varchar`, `DbType.String` for `nvarchar`). A `string` without a type travels as `nvarchar(4000)`: if the column is `varchar` it forces an implicit conversion and an index scan (§5.2, `DbString`).
- `decimal`: `parameters.Add("@Amount", amount, DbType.Decimal, precision: 18, scale: 2)`.
- SP name and parameters: repository constants, never from user input.

### 18.2 Output parameters, return and multiple results

```csharp
var parameters = new DynamicParameters();
parameters.Add("@Code", code, DbType.AnsiString, size: 22);
parameters.Add("@NewId", dbType: DbType.Int32, direction: ParameterDirection.Output);
parameters.Add("@Result", dbType: DbType.Int32, direction: ParameterDirection.ReturnValue);

await dbSession.Connection.ExecuteAsync(new CommandDefinition(
    "dbo.Order_Create", parameters, dbSession.Transaction,
    commandType: CommandType.StoredProcedure, cancellationToken: cancellationToken));

var newId = parameters.Get<int>("@NewId");
var result = parameters.Get<int>("@Result");   // RETURN of the SP
```

- Output values are read **after** `ExecuteAsync` finishes.
- The method that calls the SP is `async` and does `await`. A method without `async` that launches `ExecuteNonQueryAsync(...)` without awaiting it and returns `Task.FromResult(...)` reads the `OUTPUT` values before the SP finishes: they arrive empty and the SP exception is lost.
- `OUTPUT` values are read by name (`parameters.Get<int>("@NewId")`, `command.Parameters["@NewId"].Value`), not by position in the list: adding a parameter in the middle shifts the indexes with no compile error.
- With `ExecuteReaderAsync` (ADO.NET), `OUTPUT` and `RETURN` only have a value once the reader is closed.
- The SP `RETURN` is only an integer code; data comes out through `SELECT` or `OUTPUT`. Do not use `RETURN` to return ids or amounts.
- Several `SELECT`s in an SP: `QueryMultipleAsync`, reading each result in the order the SP returns them.

```csharp
await using var grid = await dbSession.Connection.QueryMultipleAsync(new CommandDefinition(
    "dbo.Order_GetDetail", new { OrderId = id }, dbSession.Transaction,
    commandType: CommandType.StoredProcedure, cancellationToken: cancellationToken));

var header = await grid.ReadFirstOrDefaultAsync<OrderHeaderResponse>();
var lines = (await grid.ReadAsync<OrderLineResponse>()).ToList();
```

- The order and columns of each result are a contract between the SP and the repository: changing one without the other breaks at runtime. SP changes and repository changes go in the same PR.
- Errors: same as §5.2 (`SqlException 2627/2601` → `SystemValidationException`; cancellation unmapped; the rest → `CommandException` / `QueryException` with no sensitive data).

### 18.3 Existing ADO.NET

**When it applies**: repos with hand-written `SqlCommand`. Do not rewrite it to Dapper out of scope (§13.5); if you touch it, leave it correct.

```csharp
await using var connection = new SqlConnection(connectionString);
await connection.OpenAsync(cancellationToken);

await using var command = new SqlCommand("dbo.Order_GetByCode", connection)
{
    CommandType = CommandType.StoredProcedure,
    CommandTimeout = 30
};
command.Parameters.Add(new SqlParameter("@Code", SqlDbType.VarChar, 22) { Value = code });

await using var reader = await command.ExecuteReaderAsync(cancellationToken);
while (await reader.ReadAsync(cancellationToken)) { /* explicit mapping */ }
```

- `await using` on `SqlConnection`, `SqlCommand` and `SqlDataReader`. Never a connection left undisposed.
- **Typed `SqlParameter`** (`SqlDbType`, size, precision). Never `Parameters.AddWithValue`: it infers the type from the value, generates implicit conversions and different execution plans per string length.
- Optional value: `Value = (object?)x ?? DBNull.Value`. A `SqlParameter` with `Value = null` (the C# `null`) is not sent: SQL Server answers `expects parameter '@x', which was not supplied`, or silently uses the SP default. Adding the parameter inside an `if (x is not null)` is the same error.
- **The parameter list is the SP signature**: all of them are always added, with the exact name. One the SP does not declare fails at runtime with `has too many arguments specified`. When touching the SP or the repository, compare the list against the `CREATE OR ALTER` (§18.4). Existing code that deliberately omits a parameter with a default and works: leave it as is (§13.5).
- Async methods with `CancellationToken` in `OpenAsync`, `ExecuteReaderAsync`, `ExecuteNonQueryAsync` and `ReadAsync`. No `.Result` or `.Wait()` (§2).
- The connection string comes from config / Key Vault (§8), never a literal in the code.

### 18.4 SP scripts in the repo

- Each SP is a versioned `.sql` in the repo (e.g. `db/procedures/dbo.Order_GetByCode.sql`), one SP per file, file name = object name. If the repo already has another folder, use that one.
- **`CREATE OR ALTER PROCEDURE`**: the script is idempotent, it can run twice. Table or index changes, with `IF NOT EXISTS` (§5.2). Index design (keys, `INCLUDE`, actual plan): §5.4; isolation and optimized locking of SQL Server 2025: §5.5.
- The PR includes the rollback script (the previous SP) when it changes the database (§5.2, §13.3: DDL is high risk).
- No running DDL scripts from the app at startup.
- Naming convention: the one the database already uses (`Entity_Action`, `usp_...`). Without the `sp_` prefix: SQL Server looks it up in `master` first.

### 18.5 Safe T-SQL inside the SP

```sql
CREATE OR ALTER PROCEDURE dbo.Order_Create
    @Code   VARCHAR(22),
    @Amount DECIMAL(18, 2),
    @NewId  INT OUTPUT
AS
BEGIN
    SET NOCOUNT ON;
    SET XACT_ABORT ON;

    -- Open a transaction only if there is none: if the SP runs inside the IUnitOfWork one, the app handles that one
    DECLARE @OwnsTransaction BIT = IIF(@@TRANCOUNT = 0, 1, 0);

    BEGIN TRY
        IF @OwnsTransaction = 1 BEGIN TRANSACTION;

        INSERT INTO dbo.[Order] (Code, Amount, CreatedAt)
        VALUES (@Code, @Amount, SYSUTCDATETIME());

        SET @NewId = SCOPE_IDENTITY();

        IF @OwnsTransaction = 1 COMMIT TRANSACTION;
    END TRY
    BEGIN CATCH
        IF @OwnsTransaction = 1 AND XACT_STATE() <> 0 ROLLBACK TRANSACTION;
        THROW;   -- rethrow the original error, with its number
    END CATCH
END;
```

- `SET NOCOUNT ON`: no affected-rows message for each statement.
- `SET XACT_ABORT ON`: a runtime error aborts and rolls back the transaction; essential if the SP opens one.
- `TRY / CATCH` with **`THROW`** (not `RAISERROR`, do not swallow the error). That way the numbers 2627/2601 reach the repository (§5.2). `ROLLBACK` only if the SP opened the transaction (`@OwnsTransaction`) and `XACT_STATE() <> 0`. An unconditional `ROLLBACK` inside the `IUnitOfWork` transaction rolls it back entirely: the rest of what the handler already did is lost silently and what follows runs outside a transaction (tested with `XACT_ABORT OFF` and the error caught by the caller: the earlier row disappeared and the later one was saved on its own).
- If the SP runs inside the `IUnitOfWork` transaction (§5.1), it does not open its own (the example solves it with `@@TRANCOUNT`). With `XACT_ABORT ON`, an error inside a foreign transaction aborts it: the rollback and the retry are decided by the application layer.
- Counters, numbering, upsert and locks inside the SP: same rules as §5.5 (`UPDATE ... SET x = x - @n WHERE ... AND x >= @n`, `SEQUENCE`, `MERGE ... WITH (HOLDLOCK)`, `UPDLOCK, HOLDLOCK` or `sp_getapplock`). Never read into a variable, compute and write.
- Explicit schema and columns, no `SELECT *`. Dates in UTC (`SYSUTCDATETIME()`).
- Object-level authorization: the SP filters by the entity / user it receives from the token (§11.1 point 1), it does not trust an id that comes only from the request.

### 18.6 Dynamic SQL

- **Never** concatenate input into a SQL string, neither in C# nor inside the SP (`'SELECT ... WHERE X = ''' + @x + ''''`).
- If the SP needs dynamic SQL (optional filters, sort column): `sp_executesql` with typed parameters.

```sql
DECLARE @sql NVARCHAR(MAX) = N'SELECT Code, Amount FROM dbo.[Order] WHERE 1 = 1';
IF @Code IS NOT NULL SET @sql += N' AND Code = @Code';

EXEC sys.sp_executesql @sql, N'@Code VARCHAR(22)', @Code = @Code;
```

- Dynamic identifiers (table, `ORDER BY` column): **whitelist** first and `QUOTENAME(@col)` when building; the name cannot be parameterized. A column that is not in the list ⇒ error, it is not executed (§5.2).
- The optional conditions of an SP can often be solved without dynamic SQL (`WHERE (@Code IS NULL OR Code = @Code) OPTION (RECOMPILE)`): prefer that form if the cost is acceptable.

### 18.7 Table-valued parameters instead of N calls

Never one `ExecuteAsync` per row in a loop (§5.2). For batches, a **TVP**:

```sql
CREATE TYPE dbo.OrderLineType AS TABLE (ProductCode VARCHAR(22) NOT NULL, Quantity INT NOT NULL);
```

```csharp
var table = new DataTable();
table.Columns.Add("ProductCode", typeof(string));
table.Columns.Add("Quantity", typeof(int));
foreach (var line in lines) table.Rows.Add(line.ProductCode, line.Quantity);

var parameters = new DynamicParameters();
parameters.Add("@OrderId", orderId, DbType.Int32);
parameters.Add("@Lines", table.AsTableValuedParameter("dbo.OrderLineType"));
```

- The type (`CREATE TYPE`) is versioned together with the SP. Changing it requires recreating the SPs that use it: coordinate in the same script.
- Batch size limit (`Max...` in the validator, §6): a TVP with no cap is resource consumption (§11.1 point 4).
- More than a few thousand rows, `SqlBulkCopy` (§5.2: past the cap of `IN @Ids`, TVP or `SqlBulkCopy`).

### 18.8 Timeouts, transactions and permissions

- **`commandTimeout`** explicit on long SPs (reports, processes) and defined in config, not magic (`CommandDefinition(..., commandTimeout: seconds)` in Dapper; `CommandTimeout` of the `SqlCommand` in ADO.NET). The 30 s default is not raised "to make it work": look at the execution plan first.
- Several SPs in one business operation: a single transaction via `IUnitOfWork` (§5.1); each SP receives `transaction: dbSession.Transaction`. An SP that opens its own transaction and does `ROLLBACK` also rolls back the `IUnitOfWork` one.
- **Least privilege**: the app user with `GRANT EXECUTE ON dbo.Order_Create TO [AppRole]` per SP, or per schema (`GRANT EXECUTE ON SCHEMA::app`). No `db_owner`, no global `db_datareader` / `db_datawriter` if everything goes through SPs. The grants go in the same script as the SP.
- No `EXECUTE AS OWNER` except for a need documented in the PR (it is privilege escalation, §11.6).
- An SP that accesses another database or a linked server: document it and review it as high risk (§13.3).

### 18.9 SP checklist

- [ ] `CommandType.StoredProcedure`, schema-qualified name, typed parameters (`DbType` / `SqlDbType` with size).
- [ ] No `AddWithValue`, no concatenated `EXEC`, no dynamic SQL by concatenation.
- [ ] `await using` in ADO.NET; `CommandDefinition` with transaction and token in Dapper.
- [ ] `.sql` script in the repo with `CREATE OR ALTER`, idempotent, with rollback in the PR.
- [ ] `SET NOCOUNT ON`; in the SP that writes, also `SET XACT_ABORT ON` and `TRY / CATCH` with `THROW`.
- [ ] Batches with TVP or `SqlBulkCopy`, with a cap; never one SP per row in a loop.
- [ ] Minimum `GRANT EXECUTE` in the same script; no `db_owner`.
- [ ] Change of SP columns or results and its repository in the same PR.
- [ ] Method that calls the SP with `async` / `await`; `OUTPUT` read by name and after finishing; all SP parameters added, with `DBNull.Value` for null. (§18.2, §18.3)
- [ ] Paginated SP: `@PageSize` cap inside the SP, total through `OUTPUT`, order with a key tiebreaker, expensive data only for the page. (§18.10)

### 18.10 Paginated SP

**When it applies**: the listing already comes from an SP, or the SQL that LINQ builds was measured and is bad (§15.4). A listing
that works fine with LINQ or with `SqlBuilder` (§5.2, §15.3) is not moved to an SP.

```sql
CREATE OR ALTER PROCEDURE dbo.Order_GetPage
    @CustomerId INT,
    @PageNumber INT = 1,
    @PageSize   INT = 20,
    @TotalCount INT OUTPUT
AS
BEGIN
    SET NOCOUNT ON;

    IF @PageNumber < 1 SET @PageNumber = 1;
    IF @PageSize < 1 SET @PageSize = 20;
    IF @PageSize > 100 SET @PageSize = 100;

    SELECT @TotalCount = COUNT(*) FROM dbo.Orders WHERE CustomerId = @CustomerId;

    SELECT Id, Code, CreatedAt, TotalAmount
    FROM dbo.Orders
    WHERE CustomerId = @CustomerId
    ORDER BY CreatedAt DESC, Id DESC
    OFFSET CAST(@PageNumber - 1 AS BIGINT) * @PageSize ROWS FETCH NEXT @PageSize ROWS ONLY;
END
```

- **Cap inside the SP**, in addition to the request validation ([06](./06-validation.md)): other code can call the SP. The `OFFSET` is computed in `BIGINT`: with `INT`, a huge `@PageNumber` causes an arithmetic overflow.
- It is a read-only SP: it carries `SET NOCOUNT ON`; `SET XACT_ABORT ON` and `TRY / CATCH` (§18.5) are for the SP that writes. The `GRANT EXECUTE` goes in its script as in any SP (§18.8).
- **Unique order**: the last column of the `ORDER BY` is the key. Without a tiebreaker, two rows with the same date repeat or get skipped between pages.
- The `COUNT` and the page carry the same `WHERE`. They are two reads without a snapshot: with changing data, the total and the page may not match (acceptable in a listing, §15.3).
- The total comes out through `OUTPUT` and is read by name after reading the rows (§18.2).
- Dynamic order only from a whitelist and optional filters as in §18.6; never the column name from the request.
- **Expensive data per row** (descriptions that come from another service, heavy joins): resolved only for the rows of the page, after paginating. Never for the whole listing.
- Deep pages in a large table, with the problem measured: keyset (§15.3) instead of `OFFSET`.
