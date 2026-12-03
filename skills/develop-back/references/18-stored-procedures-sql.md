## 18. Stored procedures y SQL directo

Llamada a SP con Dapper y ADO.NET, scripts versionados, T-SQL seguro y permisos mínimos. Leer al crear o llamar un stored procedure, o al tocar código ADO.NET existente.

**Cuándo aplica**: el proyecto ya usa stored procedures o ADO.NET crudo (`SqlConnection` / `SqlCommand`), o el usuario pide un SP. Si el proyecto no los usa, no los agregues: el acceso a datos nuevo sigue §5 (Dapper con SQL inline) o §15 (EF Core). Con SPs ya presentes, el código nuevo usa la forma del repo (§5.2, §13.5); no migres SP a inline ni al revés sin pedido.

### 18.1 Llamar un SP con Dapper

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

- `commandType: CommandType.StoredProcedure` y nombre con esquema (`dbo.Order_GetByCode`). Nunca `EXEC dbo.X @a, @b` armado en un string.
- `CommandDefinition` con `transaction:` y `cancellationToken:` igual que el SQL inline (§5.2).
- **`DynamicParameters` con `DbType` y `size` explícitos** en strings y decimales (`DbType.AnsiString` para `varchar`, `DbType.String` para `nvarchar`). Un `string` sin tipo viaja como `nvarchar(4000)`: si la columna es `varchar` fuerza conversión implícita y scan de índice (§5.2, `DbString`).
- `decimal`: `parameters.Add("@Amount", amount, DbType.Decimal, precision: 18, scale: 2)`.
- Nombre de SP y parámetros: constantes del repositorio, nunca de input del usuario.

### 18.2 Parámetros de salida, return y varios resultados

```csharp
var parameters = new DynamicParameters();
parameters.Add("@Code", code, DbType.AnsiString, size: 22);
parameters.Add("@NewId", dbType: DbType.Int32, direction: ParameterDirection.Output);
parameters.Add("@Result", dbType: DbType.Int32, direction: ParameterDirection.ReturnValue);

await dbSession.Connection.ExecuteAsync(new CommandDefinition(
    "dbo.Order_Create", parameters, dbSession.Transaction,
    commandType: CommandType.StoredProcedure, cancellationToken: cancellationToken));

var newId = parameters.Get<int>("@NewId");
var result = parameters.Get<int>("@Result");   // RETURN del SP
```

- Los valores de salida se leen **después** de que termina el `ExecuteAsync`.
- El método que llama al SP es `async` y hace `await`. Un método sin `async` que lanza `ExecuteNonQueryAsync(...)` sin esperarlo y devuelve `Task.FromResult(...)` lee los `OUTPUT` antes de que el SP termine: llegan vacíos y la excepción del SP se pierde.
- Los `OUTPUT` se leen por nombre (`parameters.Get<int>("@NewId")`, `command.Parameters["@NewId"].Value`), no por posición en la lista: agregar un parámetro en el medio corre los índices sin error de compilación.
- Con `ExecuteReaderAsync` (ADO.NET), los `OUTPUT` y el `RETURN` recién tienen valor cuando el reader se cerró.
- `RETURN` del SP es solo un código entero; los datos salen por `SELECT` o `OUTPUT`. No usar `RETURN` para devolver ids o importes.
- Varios `SELECT` en un SP: `QueryMultipleAsync`, leyendo cada resultado en el orden en que el SP los devuelve.

```csharp
await using var grid = await dbSession.Connection.QueryMultipleAsync(new CommandDefinition(
    "dbo.Order_GetDetail", new { OrderId = id }, dbSession.Transaction,
    commandType: CommandType.StoredProcedure, cancellationToken: cancellationToken));

var header = await grid.ReadFirstOrDefaultAsync<OrderHeaderResponse>();
var lines = (await grid.ReadAsync<OrderLineResponse>()).ToList();
```

- El orden y las columnas de cada resultado son contrato entre el SP y el repositorio: cambiar uno sin el otro rompe en runtime. Cambios de SP y de repositorio van en el mismo PR.
- Errores: igual que §5.2 (`SqlException 2627/2601` → `SystemValidationException`; cancelación sin mapear; resto → `CommandException` / `QueryException` sin datos sensibles).

### 18.3 ADO.NET existente

**Cuándo aplica**: repos con `SqlCommand` a mano. No lo reescribas a Dapper fuera de alcance (§13.5); si lo tocás, dejalo correcto.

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
while (await reader.ReadAsync(cancellationToken)) { /* mapear explícito */ }
```

- `await using` en `SqlConnection`, `SqlCommand` y `SqlDataReader`. Nunca una conexión sin liberar.
- **`SqlParameter` tipado** (`SqlDbType`, tamaño, precisión). Nunca `Parameters.AddWithValue`: infiere el tipo del valor, genera conversiones implícitas y planes de ejecución distintos por largo del string.
- Valor opcional: `Value = (object?)x ?? DBNull.Value`. Un `SqlParameter` con `Value = null` (el `null` de C#) no se envía: SQL Server responde `expects parameter '@x', which was not supplied`, o usa el default del SP sin avisar. Agregar el parámetro dentro de un `if (x is not null)` es el mismo error.
- **La lista de parámetros es la firma del SP**: se agregan siempre todos, con el nombre exacto. Uno que el SP no declara falla en runtime con `has too many arguments specified`. Al tocar el SP o el repositorio, se compara la lista contra el `CREATE OR ALTER` (§18.4). Código existente que omite a propósito un parámetro con default y funciona: se deja como está (§13.5).
- Métodos async con `CancellationToken` en `OpenAsync`, `ExecuteReaderAsync`, `ExecuteNonQueryAsync` y `ReadAsync`. Sin `.Result` ni `.Wait()` (§2).
- La connection string viene de config / Key Vault (§8), nunca literal en el código.

### 18.4 Scripts de SP en el repo

- Cada SP es un `.sql` versionado en el repo (ej. `db/procedures/dbo.Order_GetByCode.sql`), un SP por archivo, nombre del archivo = nombre del objeto. Si el repo ya tiene otra carpeta, se usa esa.
- **`CREATE OR ALTER PROCEDURE`**: el script es idempotente, se puede correr dos veces. Cambios de tabla o índice, con `IF NOT EXISTS` (§5.2). Diseño del índice (claves, `INCLUDE`, plan real): §5.4; aislamiento y optimized locking de SQL Server 2025: §5.5.
- El PR incluye el script de rollback (el SP anterior) cuando cambia la base (§5.2, §13.3: DDL es riesgo alto).
- Nada de ejecutar scripts de DDL desde la app al arrancar.
- Convención de nombre: la que ya usa la base (`Entidad_Accion`, `usp_...`). Sin el prefijo `sp_`: SQL Server lo busca primero en `master`.

### 18.5 T-SQL seguro dentro del SP

```sql
CREATE OR ALTER PROCEDURE dbo.Order_Create
    @Code   VARCHAR(22),
    @Amount DECIMAL(18, 2),
    @NewId  INT OUTPUT
AS
BEGIN
    SET NOCOUNT ON;
    SET XACT_ABORT ON;

    -- Abre transacción solo si no hay una: si el SP corre dentro de la del IUnitOfWork, esa la maneja la app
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
        THROW;   -- relanza el error original, con su número
    END CATCH
END;
```

- `SET NOCOUNT ON`: sin el mensaje de filas afectadas por cada sentencia.
- `SET XACT_ABORT ON`: un error de runtime aborta y revierte la transacción; imprescindible si el SP abre una.
- `TRY / CATCH` con **`THROW`** (no `RAISERROR`, no tragarse el error). Así los números 2627/2601 llegan al repositorio (§5.2). El `ROLLBACK` solo si el SP abrió la transacción (`@OwnsTransaction`) y `XACT_STATE() <> 0`. Un `ROLLBACK` incondicional dentro de la transacción del `IUnitOfWork` la revierte entera: el resto de lo que el handler ya hizo se pierde sin aviso y lo que sigue corre fuera de transacción (probado con `XACT_ABORT OFF` y el error atrapado por quien llama: la fila previa desapareció y la posterior se guardó sola).
- Si el SP corre dentro de la transacción del `IUnitOfWork` (§5.1), no abre la suya (el ejemplo lo resuelve con `@@TRANCOUNT`). Con `XACT_ABORT ON`, un error dentro de una transacción ajena la aborta: el rollback y el reintento los decide la capa de aplicación.
- Contadores, numeradores, upsert y locks dentro del SP: mismas reglas de §5.5 (`UPDATE ... SET x = x - @n WHERE ... AND x >= @n`, `SEQUENCE`, `MERGE ... WITH (HOLDLOCK)`, `UPDLOCK, HOLDLOCK` o `sp_getapplock`). Nunca leer a una variable, calcular y escribir.
- Esquema y columnas explícitos, sin `SELECT *`. Fechas en UTC (`SYSUTCDATETIME()`).
- Autorización a nivel objeto: el SP filtra por la entidad / usuario que recibe del token (§11.1 punto 1), no confía en un id que llega solo del request.

### 18.6 SQL dinámico

- **Nunca** concatenar input en un string SQL, ni en C# ni dentro del SP (`'SELECT ... WHERE X = ''' + @x + ''''`).
- Si el SP necesita SQL dinámico (filtros opcionales, columna de orden): `sp_executesql` con parámetros tipados.

```sql
DECLARE @sql NVARCHAR(MAX) = N'SELECT Code, Amount FROM dbo.[Order] WHERE 1 = 1';
IF @Code IS NOT NULL SET @sql += N' AND Code = @Code';

EXEC sys.sp_executesql @sql, N'@Code VARCHAR(22)', @Code = @Code;
```

- Identificadores dinámicos (tabla, columna de `ORDER BY`): **whitelist** primero y `QUOTENAME(@col)` al armar; el nombre no se parametriza. Columna que no está en la lista ⇒ error, no se ejecuta (§5.2).
- Las condiciones opcionales de un SP muchas veces se resuelven sin SQL dinámico (`WHERE (@Code IS NULL OR Code = @Code) OPTION (RECOMPILE)`): preferir esa forma si el costo es aceptable.

### 18.7 Table-valued parameters en vez de N llamadas

Nunca un `ExecuteAsync` por fila en un loop (§5.2). Para lotes, un **TVP**:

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

- El tipo (`CREATE TYPE`) se versiona junto al SP. Cambiarlo exige recrear los SPs que lo usan: coordinar en el mismo script.
- Límite de tamaño del lote (`Max...` en el validador, §6): un TVP sin tope es consumo de recursos (§11.1 punto 4).
- Más de unas miles de filas, `SqlBulkCopy` (§5.2: pasado el tope de `IN @Ids`, TVP o `SqlBulkCopy`).

### 18.8 Timeouts, transacciones y permisos

- **`commandTimeout`** explícito en SPs largos (reportes, procesos) y definido en config, no mágico (`CommandDefinition(..., commandTimeout: seconds)` en Dapper; `CommandTimeout` del `SqlCommand` en ADO.NET). El default de 30 s no se sube "para que ande": primero se mira el plan de ejecución.
- Varios SP en una misma operación de negocio: una sola transacción vía `IUnitOfWork` (§5.1); cada SP recibe `transaction: dbSession.Transaction`. Un SP que abre su propia transacción y hace `ROLLBACK` revierte también la del `IUnitOfWork`.
- **Mínimo privilegio**: el usuario de la app con `GRANT EXECUTE ON dbo.Order_Create TO [AppRole]` por SP, o por esquema (`GRANT EXECUTE ON SCHEMA::app`). Sin `db_owner`, sin `db_datareader` / `db_datawriter` globales si todo pasa por SPs. Los grants van en el mismo script que el SP.
- Sin `EXECUTE AS OWNER` salvo necesidad documentada en el PR (es escalada de privilegios, §11.6).
- SP que accede a otra base o a un linked server: documentarlo y revisarlo como riesgo alto (§13.3).

### 18.9 Checklist de SPs

- [ ] `CommandType.StoredProcedure`, nombre con esquema, parámetros tipados (`DbType` / `SqlDbType` con tamaño).
- [ ] Sin `AddWithValue`, sin `EXEC` concatenado, sin SQL dinámico por concatenación.
- [ ] `await using` en ADO.NET; `CommandDefinition` con transacción y token en Dapper.
- [ ] Script `.sql` en el repo con `CREATE OR ALTER`, idempotente, con rollback en el PR.
- [ ] `SET NOCOUNT ON`; en el SP que escribe, además `SET XACT_ABORT ON` y `TRY / CATCH` con `THROW`.
- [ ] Lotes con TVP o `SqlBulkCopy`, con tope; nunca un SP por fila en loop.
- [ ] `GRANT EXECUTE` mínimo en el mismo script; sin `db_owner`.
- [ ] Cambio de columnas o resultados del SP y su repositorio en el mismo PR.
- [ ] Método que llama al SP con `async` / `await`; `OUTPUT` leídos por nombre y después de terminar; todos los parámetros del SP agregados, con `DBNull.Value` para el nulo. (§18.2, §18.3)
- [ ] SP paginado: tope de `@PageSize` dentro del SP, total por `OUTPUT`, orden con desempate por clave, datos caros solo para la página. (§18.10)

### 18.10 SP paginado

**Cuándo aplica**: el listado ya sale de un SP, o el SQL que arma LINQ se midió y es malo (§15.4). Un listado
que anda bien con LINQ o con `SqlBuilder` (§5.2, §15.3) no se pasa a SP.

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

- **Tope dentro del SP**, además de la validación del request ([06](./06-validation.md)): al SP lo puede llamar otro código. El `OFFSET` se calcula en `BIGINT`: con `INT`, un `@PageNumber` enorme da overflow aritmético.
- Es un SP de solo lectura: lleva `SET NOCOUNT ON`; `SET XACT_ABORT ON` y `TRY / CATCH` (§18.5) son para el SP que escribe. El `GRANT EXECUTE` va en su script como en cualquier SP (§18.8).
- **Orden único**: la última columna del `ORDER BY` es la clave. Sin desempate, dos filas con la misma fecha se repiten o se saltean entre páginas.
- El `COUNT` y la página llevan el mismo `WHERE`. Son dos lecturas sin snapshot: con datos que cambian, el total y la página pueden no coincidir (aceptable en un listado, §15.3).
- El total sale por `OUTPUT` y se lee por nombre después de leer las filas (§18.2).
- Orden dinámico solo desde whitelist y filtros opcionales como en §18.6; nunca el nombre de columna del request.
- **Datos caros por fila** (descripciones que vienen de otro servicio, joins pesados): se resuelven solo para las filas de la página, después de paginar. Nunca para el listado entero.
- Páginas profundas en una tabla grande, con el problema medido: keyset (§15.3) en vez de `OFFSET`.
