## 15. Acceso a datos con Entity Framework Core y LINQ

`DbContext`, entidades y configuración, consultas LINQ, escrituras, transacciones, migraciones y
errores con EF Core. Leer al tocar repositorios, consultas o migraciones en un repo que usa EF Core.

**Cuándo aplica.** Dapper es el default del equipo ([05-data-access-dapper.md](./05-data-access-dapper.md)).
EF Core se usa **solo** en repos o bounded contexts que ya lo usan (hay un `DbContext` en
Infrastructure). No migrar de Dapper a EF ni al revés sin pedido. No mezclar los dos en el mismo
repositorio de un feature; si un caso puntual necesita SQL a mano dentro de un repo EF, usar
`FromSql` / `SqlQuery` (§15.4) o Dapper sobre la conexión del mismo `DbContext`, documentado en el PR.

Las reglas de la skill no cambian con EF: controllers delgados, handlers `internal`, validación con
`Guard`, excepciones tipadas, `CancellationToken` de punta a punta y repositorios Command / Query.

Índice: [15.1](#151-versión-y-registro) Versión y registro ·
[15.2](#152-entidades-y-configuración) Entidades y configuración ·
[15.3](#153-consultas-linq) Consultas LINQ ·
[15.4](#154-sql-a-mano-con-ef-equivalente-a-52) SQL a mano ·
[15.5](#155-escrituras-y-transacciones) Escrituras y transacciones ·
[15.6](#156-errores-y-concurrencia) Errores y concurrencia ·
[15.7](#157-migraciones) Migraciones ·
[15.8](#158-linq-en-memoria) LINQ en memoria ·
[15.9](#159-tests) Tests.

### 15.1 Versión y registro

- **EF Core 10** (`Microsoft.EntityFrameworkCore.SqlServer` 10.x) sobre `net10.0`. En repos que
  siguen en `net8.0`: EF Core 8.x, sin subir de versión mayor sin decisión explícita (`SKILL.md` §0).
- EF Core 10 (solo sobre `net10.0`): `LeftJoin` / `RightJoin` en LINQ en vez de
  `GroupJoin` + `SelectMany` + `DefaultIfEmpty`; `ExecuteUpdateAsync` acepta un lambda común (setters
  condicionales sin armar expresiones); filtros de consulta con nombre (`HasQueryFilter("Nombre", ...)`)
  para desactivar uno solo con `IgnoreQueryFilters(["Nombre"])`.
- **Nada de EF Core 11 en un proyecto `net10.0`**: `FullJoin`, `MaxBy` / `MinBy` traducidos, `HasVectorIndex` y
  `ExcludeForeignKeyFromMigrations()` exigen SDK y runtime de .NET 11; no compilan ni corren en EF Core 10. EF Core 11
  además cambia el nivel de compatibilidad por defecto de `UseSqlServer` a 160 (SQL Server 2022): al migrar (solo con
  pedido, [19](./19-migracion-dotnet.md)) se deja explícito el nivel del servidor real. Con PostgreSQL vale lo mismo:
  `Npgsql.EntityFrameworkCore.PostgreSQL` 11.0.0 exige `net11.0` y EF Core 11; un proyecto `net10.0` sigue en la línea
  10.0.x del provider. Al migrar a `net11.0`, Npgsql 11.0 rompe cuatro cosas: `Npgsql.DependencyInjection` pasa a venir
  dentro de `Npgsql` (se quita la referencia al paquete); se quita el modo multiplexing y sus claves de connection
  string (`Multiplexing`, `Write Coalescing Buffer Threshold Bytes`); se quitan `NpgsqlLargeObjectManager` y
  `NpgsqlLargeObjectStream` (en su lugar, las funciones `lo_get` / `lo_put`); y la métrica del pool usa
  `Application Name` como `db.client.connection.pool.name` si el data source no tiene nombre
  (`NpgsqlDataSourceBuilder.Name` explícito si hay tableros sobre esa etiqueta).
- Al migrar a EF Core 11 (solo con pedido, [19](./19-migracion-dotnet.md) §19.6), además:
  - Trae la línea 7.x de `Microsoft.Data.SqlClient` (piso: 7.0.4 o 7.1.2, §11.8; la 8.0 sigue sin subirse sin
    pedido, §11.4): con autenticación Entra ID se agrega el paquete `Microsoft.Data.SqlClient.Extensions.Azure`.
  - Una split query que detecta escrituras concurrentes lanza `DbQueryConcurrencyException`; antes devolvía la
    colección vacía en silencio. No se traga: se reintenta la consulta. Si el resultado tiene que ser consistente,
    `AsSingleQuery()` o una transacción snapshot.
  - `Migrate()` / `MigrateAsync()` lanzan si el ensamblado no tiene migraciones. Si el esquema se maneja por otro
    medio, se quita la llamada.
  - Con un snapshot creado por una mayor anterior, `Migrate()` registra `OldMigrationVersionWarning` en vez de
    lanzar: después de subir de versión se agrega una migración para regenerar el snapshot, y su script se lee
    entero (§15.7). En SQL Server el cambio de un índice puede salir como `DROP_EXISTING` en una sola sentencia.
  - `ChangeTracker.GetEntriesForState(...)` no llama a `DetectChanges`: en una auditoría dentro de
    `SaveChanges` no reemplaza a `Entries()` sin revisar quién detecta los cambios.
  - Las clases de migración nuevas llevan el id en el nombre (`_20261118152232_AddBlog`): con CA1707 como error no
    compilan. Se reporta; `.editorconfig` no se toca sin pedido.
  - `Property()` ya no configura colecciones primitivas: va `PrimitiveCollection()`. `OwnsMany(...).ToJson()` sin
    clave explícita queda obsoleto: va `ComplexCollection(b => b.Posts, b => b.ToJson())`.
  - El snapshot del modelo guarda el id de la última migración (`LastMigrationId`): dos ramas con una migración
    cada una chocan en esa línea al mergear. El conflicto no se resuelve eligiendo un lado: se descarta la migración
    de una rama y se vuelve a generar sobre la otra (doc *Migrations in team environments*, 10/12/2026).
  - `dotnet ef` acepta `--context "*"` en `database update`, `migrations script` y `database drop`. Nunca
    `dotnet ef database drop --context "*" --force`: borra la base de cada contexto del proyecto sin confirmar y
    `--dry-run` no lo previsualiza. Antes, `dotnet ef database drop --dry-run --context <Contexto>` por contexto.
  - `ExcludeForeignKeyFromMigrations()` solo saca la constraint del esquema: una relación requerida sigue saliendo
    con `INNER JOIN` y las filas huérfanas no aparecen. Si la base puede tener huérfanas, va `IsConstrained(false)`
    (`LEFT JOIN`; el borrado en cascada de las entidades trackeadas no cambia).
  - Tests que reemplazan el proveedor registrado en DI: `services.RemoveDbContext<TContext>()` antes del
    `AddDbContext` del test (registrar un segundo proveedor no quita el primero).
  - La misma instancia owned en dos navegaciones lanza. `EFOptimizeContext` se quitó (quedan `EFScaffoldModelStage`
    y `EFPrecompileQueriesStage`). `Microsoft.EntityFrameworkCore.Tools` ya no trae
    `Microsoft.EntityFrameworkCore.Design`: se referencia directo. Las propiedades `SqlVector<T>` no se cargan al
    materializar la entidad: se leen con una proyección explícita, o se vuelve a la carga automática con
    `Property(b => b.Embedding).Metadata.IsAutoLoaded = true`.
- EF Core 10 cambia SQL y conexión respecto de 8 y 9. Al subir de versión (solo con pedido, [19](./19-migracion-dotnet.md)):
  - **`Application Name` explícito** en la connection string si el repo mezcla EF con Dapper o ADO.NET, y una sola
    string para todos. EF 10 lo agrega cuando falta (no pisa el que está): con strings distintas SqlClient usa otro
    pool y un `TransactionScope` compartido puede escalar a transacción distribuida.
  - Los parámetros pasan a llamarse `@city` (antes `@__city_0`): el deploy recompila casi todos los planes cacheados
    (pico de CPU en la base). Avisarlo en el reporte y desplegar fuera de hora pico. Rompe tests e interceptors que
    leen `CommandText` o `ParameterName`.
  - `Contains` sobre una colección se traduce distinto y puede haber regresiones (§15.3).
  - `Microsoft.Data.SqlClient` con versión explícita (§11.4, mínimos en §11.8).
  - Migraciones: §15.7.
- `DbContext` en `Infrastructure/Persistence/<Nombre>DbContext.cs`, `internal`, con primary
  constructor (`(DbContextOptions<XDbContext> options) : DbContext(options)`).
- Registro en `InfrastructureDependency.cs` con `AddDbContext<XDbContext>` (lifetime `Scoped`).
  Connection string por nombre desde Key Vault ([08](./08-configuration-di-secrets.md)). Nunca en
  `OnConfiguring`.
- `EnableRetryOnFailure()` del proveedor SQL Server para errores transitorios. Con retry activo, las
  transacciones explícitas van dentro de `Database.CreateExecutionStrategy().ExecuteAsync(...)`.
- `EnableSensitiveDataLogging()` y `EnableDetailedErrors()` **solo** en Development. Nunca en otros
  ambientes: loguean valores de parámetros (§11).
- Sin lazy loading (`UseLazyLoadingProxies` prohibido): genera N+1 invisibles.
- `AddDbContextPool`: solo con un problema de asignaciones medido. El contexto se reutiliza entre requests: nada
  de estado por request en el `DbContext` (tenant, usuario) ni en `OnConfiguring`, que corre una vez. Si se abrió
  la conexión o se cambió estado de ADO.NET a mano, se restaura antes de devolverlo. Un contexto con pooling
  tiene un solo constructor público, que recibe `DbContextOptions`: con otro parámetro (un `ITenant`) falla al
  resolverlo. Nunca `EnableThreadSafetyChecks(false)`.

  ```csharp
  // DON'T: pooling + estado por request en el contexto (queda pegado al request siguiente)
  builder.Services.AddDbContextPool<AppDbContext>(o => o.UseSqlServer(cs));
  public sealed class AppDbContext(DbContextOptions<AppDbContext> o) : DbContext(o)
  {
      public string? TenantId { get; set; }   // lo asigna un middleware; el pool no lo limpia
  }
  ```

- `DbContext` nunca se inyecta en controllers ni en handlers: solo en repositorios y en `UnitOfWork`.

### 15.2 Entidades y configuración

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

- `RowVersion` es lo que detecta el lost update, pero solo si el cliente la devuelve: ver §15.5 (el `Response` la lleva, el `PUT` la manda de vuelta). Una `RowVersion` releída en el handler siempre coincide.
- Entidades en `Domain/Entities/` sin atributos de EF ni referencias a EF. El mapeo vive en
  `Infrastructure/Persistence/Configurations/`, una `IEntityTypeConfiguration<T>` por entidad,
  cargadas con `modelBuilder.ApplyConfigurationsFromAssembly(...)`.
- Fluent API, no data annotations de mapeo. Esquema explícito (`dbo`), largo y `IsUnicode` en todo
  string (evita `nvarchar(max)` y conversiones implícitas en índices). `decimal` con
  `HasPrecision(p, s)` siempre.
- Las entidades no salen del repositorio hacia el controller: el handler devuelve DTOs ([04](./04-mediator-handlers.md)).
- Enums: `HasConversion<string>()` solo si la columna ya es texto; si no, el valor numérico.
- JSON y table splitting en código nuevo sobre EF 10: complex types (`ComplexProperty(...).ToJson()`); owned entities
  solo si el repo ya las usa. Una consulta con tracking que proyecta una entidad owned sin su dueño lanza
  ("A tracking query projects owned entity without corresponding owner"): va `AsNoTracking()` o se proyecta el
  dueño; proyectar propiedades sueltas no lo necesita. `ExecuteUpdateAsync` sobre JSON funciona con complex types, no con `OwnsOne(...).ToJson()`:

  ```csharp
  modelBuilder.Entity<Blog>().ComplexProperty(b => b.Details, d => d.ToJson());
  await dbContext.Blogs.ExecuteUpdateAsync(s =>
      s.SetProperty(b => b.Details.Views, b => b.Details.Views + 1), cancellationToken);
  ```

### 15.3 Consultas LINQ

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

- `CountAsync` y `ToListAsync` del paginado son dos lecturas sin snapshot: con datos que cambian, el total y la página pueden no coincidir (aceptable en un listado; no usarlo para cuadrar cuentas).
- Entidad con `RowVersion` que se edita después: el `Response` la devuelve como `rowVersion` (`Convert.ToBase64String(x.RowVersion)` dentro del `Select`; se evalúa en el cliente sin problema porque va en la proyección final).
- Lecturas **siempre** con `AsNoTracking()` y proyección con `Select` al `Response`. Nunca traer la entidad
  entera para usar dos columnas.
- Siempre la variante async con `CancellationToken` (`ToListAsync`, `FirstOrDefaultAsync`,
  `AnyAsync`, `CountAsync`). Nunca `ToList()` / `First()` sincrónicos sobre un `IQueryable`.
- `IQueryable` **no sale** del repositorio. La interfaz devuelve `Task<T>`, `Task<List<T>>` o
  `Task<PagedResponse<T>>`, ya materializado.
- Filtros dinámicos componiendo `Where` sobre el `IQueryable`. Orden dinámico solo desde una
  whitelist (`switch` sobre un enum → `OrderBy` con la columna), nunca con el nombre de columna del
  request (§11).
- Paginado siempre con `OrderBy` estable + `Skip` / `Take` y `PageSize` máximo ([06](./06-validation.md)).
- Paginado por keyset (seek): solo con pedido explícito o problema medido (tabla grande con páginas
  profundas, scroll infinito, export por lotes). `Skip` hace que la base lea y descarte todas las filas
  anteriores; keyset filtra desde la última fila vista. Requiere orden único (columna + `Id` de desempate)
  y un índice con esas columnas en ese orden:

  ```csharp
  query
      .Where(x => x.CreatedAt > lastCreatedAt || (x.CreatedAt == lastCreatedAt && x.Id > lastId))
      .OrderBy(x => x.CreatedAt).ThenBy(x => x.Id)
      .Take(request.PageSize)
  ```

  No permite saltar a la página N ni devuelve total: no reemplaza a `PagedResponse<T>` en listados con
  paginador (§17.7). El response lleva los ítems y la clave de la última fila (`CreatedAt` + `Id`), que el
  cliente manda en el pedido siguiente.
- Export o listado grande: no `ToListAsync` de todo. `AsAsyncEnumerable()` (con `AsNoTracking()` y orden estable) entrega fila a fila a la respuesta; mantiene la conexión abierta mientras el cliente lee, así que sin transacción alrededor y con un tope de filas acordado.
- Nunca `ToAsyncEnumerable()` sobre una consulta de EF: es el método de `System.Linq.AsyncEnumerable` de .NET 10 para
  cualquier `IEnumerable<T>`, compila sobre un `IQueryable` y la recorre **sincrónicamente**, bloqueando el hilo durante
  la E/S de la base (doc de EF Core, *Asynchronous programming*, 10/12/2026). Va `AsAsyncEnumerable()`. EF Core 11 trae
  el analyzer `EF1004` que lo marca; en EF Core 10 no avisa nadie: `grep -rn "ToAsyncEnumerable()"` en el repo.

  ```csharp
  // DON'T: recorre la consulta en forma sincrónica
  await foreach (var item in db.Items.AsNoTracking().ToAsyncEnumerable().WithCancellation(ct)) { }
  // DO
  await foreach (var item in db.Items.AsNoTracking().AsAsyncEnumerable().WithCancellation(ct)) { }
  ```

- Existencia con `AnyAsync`, no `CountAsync() > 0` ni `FirstOrDefaultAsync() != null`.
- **N+1 prohibido**: nada de consultas dentro de un `foreach`. Usar `Select` con navegaciones
  (EF arma el join), `Include` solo cuando se necesita la entidad para modificarla, y `Contains`
  sobre una lista de ids (`ids.Contains(x.Id)`) para lotes.
- `Contains` con una lista en EF 10: N parámetros escalares con padding (en 8 y 9, un array JSON + `OPENJSON`). En
  listas chicas se deja el default. Si tras subir de versión una consulta con lista grande empeora, se elige el modo
  **en esa consulta** (`EF.Parameter(ids)`: un parámetro JSON como antes; `EF.Constant(ids)`: valores inline;
  `EF.MultipleParameters(ids)`) y se mide con `ToQueryString()` y el plan real. No cambiar el modo global
  (`UseParameterizedCollectionMode`) sin medir.

  ```csharp
  .Where(x => EF.Parameter(ids).Contains(x.Id))
  ```

- Varias colecciones incluidas en la misma consulta ⇒ `AsSplitQuery()` para evitar el producto
  cartesiano.
- Cuidado con la evaluación en cliente: métodos propios dentro de `Where` / `Select` no se traducen.
  Si EF lanza `could not be translated`, reescribir la consulta; nunca `AsEnumerable()` antes del
  filtro para "arreglarlo" (trae la tabla entera a memoria).
- Consultas de solo lectura caras y repetidas: cache por decorator igual que en Dapper
  ([05](./05-data-access-dapper.md) §5.3).
- Revisar el SQL generado en consultas no triviales (`ToQueryString()` en Development o el log de EF).
- `EF.CompileAsyncQuery`: solo en una consulta caliente y medida. La guía oficial la trata como micro-optimización:
  la red y la base pesan más. Parámetros escalares simples, un solo modelo, delegate estático.

  ```csharp
  private static readonly Func<AppDbContext, string, CancellationToken, Task<ItemResponse?>> PorCodigo =
      EF.CompileAsyncQuery((AppDbContext db, string code, CancellationToken ct) =>
          db.Items.AsNoTracking()
              .Where(x => x.Code == code)
              .Select(x => new ItemResponse(x.Code, x.Name, x.IsActive))
              .FirstOrDefault());
  ```

### 15.4 SQL a mano con EF (equivalente a §5.2)

**Primero, lo que ya hay.** Si el repo ya tiene su forma de ejecutar SQL o SPs con EF (extension
method, repositorio base, helper de SPs, Dapper sobre la conexión del `DbContext`), el código nuevo
la usa aunque esta sección lo haría distinto (§13.5). Lo de abajo aplica cuando no hay precedente.
Excepción: si lo existente concatena input o no parametriza, eso no se copia: se reporta (§11.3) y
el código nuevo parametriza.

**Cuándo.** LINQ primero (§15.3). SQL a mano cuando la lógica ya vive en un SP, se lee una vista o
función, o el SQL que genera LINQ es malo y se midió (`ToQueryString()`).

```csharp
internal class ItemQueryRepository(AppDbContext dbContext) : IItemQueryRepository
{
    // SELECT: EF lo envuelve en subconsulta, se puede componer (FirstOrDefault, Where, paginado)
    public Task<ItemResponse?> GetByCodeAsync(string code, CancellationToken cancellationToken) =>
        dbContext.Database
            .SqlQuery<ItemResponse>($"""
                SELECT Code, Name, IsActive
                FROM dbo.Item
                WHERE Code = {code}
                """)
            .FirstOrDefaultAsync(cancellationToken);

    // SP: no se compone. Materializar primero; el resto, en memoria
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

// ❌ Inyección SQL: concatenación, o un string interpolado pasado a un método Raw
dbContext.Items.FromSqlRaw("SELECT * FROM dbo.Item WHERE Code = '" + code + "'");
dbContext.Database.ExecuteSqlRaw($"DELETE FROM dbo.Item WHERE Code = '{code}'");
```

- Texto: raw string literal (`"""`), esquema explícito (`dbo.`), columnas explícitas, nunca
  `SELECT *` (igual que §5.2). Con interpolación el SQL va inline en el método; con `FromSqlRaw` /
  `ExecuteSqlRaw`, en `const string`.
- Parámetros: `FromSql` / `SqlQuery` / `ExecuteSql` con string interpolado convierten cada `{x}` en
  `@p0`. `FromSqlRaw` / `ExecuteSqlRaw` solo con texto constante y `SqlParameter`. Nunca concatenar
  input (§11). Tipo y largo cuando el índice importa (equivalente a `DbString` de Dapper): interpolar
  un `SqlParameter` con `SqlDbType` y `Size`, como `codeParam` arriba.
- EF 10 trae un analyzer que avisa por concatenación en `FromSqlRaw` / `ExecuteSqlRaw`: se trata como error y se
  corrige, no se suprime. Datos sensibles no van por `EF.Constant(...)`: quedan inline en el SQL (EF 10 los redacta
  en sus logs como `?`, pero viajan en el texto de la consulta).
- Resultado: entidad mapeada ⇒ `dbContext.Items.FromSql(...)` + `AsNoTracking()`. `Response` sin
  mapear ⇒ `Database.SqlQuery<ItemResponse>(...)` (EF Core 8+), columnas con el nombre de las
  propiedades, como `QueryAsync<ItemResponse>` de Dapper (§1.2). Escalar ⇒ `SqlQuery<int>`; si se le
  compone LINQ encima, la columna se llama `Value` (`SELECT COUNT(*) AS Value ...`).
- Componer: sobre un `SELECT`, vista o función, `Where` / `OrderBy` / `Skip` / `Take` / `FirstOrDefaultAsync`
  se traducen a SQL. Sobre un SP **no**: `FirstOrDefaultAsync`, `SingleAsync` o `CountAsync`
  directo sobre un `EXEC` arman SQL inválido. Materializar con `ToListAsync` y seguir en memoria.
- Filtros dinámicos y paginado: componer LINQ sobre la consulta base (en vez de `SqlBuilder`), con
  `OFFSET`/`FETCH` que arma EF. Orden dinámico solo desde whitelist (§15.3). Si el texto SQL tiene
  que variar, `FromSqlRaw` con fragmentos constantes elegidos de una whitelist + `SqlParameter`;
  nunca un fragmento que venga del request.
- Stored procedures: `SqlQuery<T>($"EXEC dbo.X @A = {a}")` o `ExecuteSqlAsync($"EXEC dbo.X @A = {a}")`,
  parámetros con nombre. Parámetro de salida: `SqlParameter` con `Direction = ParameterDirection.Output`
  y `ExecuteSqlRawAsync("EXEC dbo.X @A, @Total OUTPUT", [aParam, totalParam], cancellationToken)`.
  No migrar un SP a LINQ ni al revés sin pedido.
- Transacción: `ExecuteSql` y `SqlQuery` usan la conexión del `DbContext` y entran solos en la
  transacción abierta por `IUnitOfWork` (§15.5). `ExecuteSql` corre en el momento, no espera a
  `SaveChangesAsync` y no pasa por el change tracker: no modificar las mismas filas con entidades
  trackeadas y con `ExecuteSql` en el mismo handler. Si afecta datos cacheados, invalidar a mano.
- Dapper sobre el contexto (solo si el repo ya lo hace): `dbContext.Database.GetDbConnection()` +
  `CommandDefinition` con `transaction: dbContext.Database.CurrentTransaction?.GetDbTransaction()`
  y `cancellationToken:`. Las reglas de §5.2 aplican tal cual.
- Bulk: `ids.Contains(x.Id)` en LINQ para listas (EF lo parametriza); TVP con
  `SqlParameter { SqlDbType = SqlDbType.Structured, TypeName = "dbo.IdList" }`; miles de filas,
  `SqlBulkCopy` sobre `GetDbConnection()` con la transacción actual. Nunca un `ExecuteSql` por fila en loop.
- Timeout: global con `UseSqlServer(..., o => o.CommandTimeout(seconds))` desde Options (§8); una
  consulta cara puntual, `dbContext.Database.SetCommandTimeout(...)` antes de ejecutarla.
- Errores: `ExecuteSql` / `SqlQuery` / `FromSql` lanzan `SqlException` directo (no
  `DbUpdateException`, que es de `SaveChangesAsync`, §15.6). Mismo mapeo que §5.2: 2627/2601 ⇒
  `SystemValidationException`; la cancelación sube sin mapear (mismo filtro `when` que §5.2); resto de `SqlException`
  ⇒ `CommandException` / `QueryException` con parámetros sin datos sensibles y la original como inner.
- Unicidad y scripts `.sql` idempotentes: igual que §5.2.

### 15.5 Escrituras y transacciones

```csharp
internal class CreateItemHandler(IValidator<CreateItemRequest> validator, IUnitOfWork unitOfWork)
    : IRequestHandler<CreateItemRequest, EmptyResult>
{
    public async Task<EmptyResult> Handle(CreateItemRequest request, CancellationToken cancellationToken)
    {
        await Guard.AgainstInvalidSpecification(validator, request);

        unitOfWork.ItemCommandRepository.Add(Item.Create(request.Code, request.Name));
        await unitOfWork.SaveChangesAsync(cancellationToken);   // una transacción implícita
        return new EmptyResult();
    }
}
```

- `IUnitOfWork` envuelve el `DbContext`: expone los repos de comando y `SaveChangesAsync`. Los repos
  de comando **no** llaman a `SaveChangesAsync`; lo hace el handler una sola vez al final.
- Un `SaveChangesAsync` ya es atómico. Transacción explícita (`BeginTransactionAsync` /
  `CommitAsync`) solo si hay varios `SaveChangesAsync` o SQL a mano en el medio, dentro de la
  execution strategy (§15.1).
- Updates y deletes masivos con `ExecuteUpdateAsync` / `ExecuteDeleteAsync` (una sentencia, sin
  cargar entidades). Nunca un loop que carga, modifica y guarda fila por fila. Ojo: corren en el momento
  y no pasan por el change tracker ni por `SaveChangesAsync`:
  - No corre la auditoría de `SaveChangesAsync` ni de sus interceptores (abajo): las columnas de
    auditoría van en el mismo `SetProperty`. Si cada fila tiene que auditarse en otra tabla o
    despachar un evento de dominio (en un repo que los tiene), cargar las entidades y guardar.
  - Las entidades de esas filas ya cargadas en el `DbContext` quedan con el valor viejo: no mezclar
    las dos formas sobre las mismas filas en un handler (igual que `ExecuteSql`, §15.4).
  - No esperan al `SaveChangesAsync`: si el handler además guarda entidades y todo tiene que ser
    atómico, transacción explícita (arriba).
  - No disparan la invalidación de cache: invalidar a mano.

  ```csharp
  await dbContext.Subscriptions
      .Where(x => x.Status == SubscriptionStatus.Trial && x.EndsAt < now)
      .ExecuteUpdateAsync(s => s
          .SetProperty(x => x.Status, SubscriptionStatus.Expired)
          .SetProperty(x => x.UpdatedAt, now), cancellationToken); // auditoría a mano: acá no corre el interceptor
  ```
- Contadores, stock y saldos: nunca cargar, calcular en C# y `SaveChangesAsync` (dos requests leen el mismo valor y uno pisa al otro). Una sentencia atómica con la condición en el `WHERE`, mirando las filas afectadas:

  ```csharp
  var rows = await dbContext.Stocks
      .Where(x => x.Id == id && x.Qty >= quantity)
      .ExecuteUpdateAsync(s => s.SetProperty(x => x.Qty, x => x.Qty - quantity), cancellationToken);
  if (rows == 0) throw new SystemValidationException(ErrorMessage.InsufficientStock);
  ```

  Numeradores con `SEQUENCE` o `IDENTITY` (nunca `Max() + 1`); upsert, locks de "verifico y escribo" y exports: [05](./05-data-access-dapper.md) §5.5 (con `ExecuteSql`, mismo SQL).
- Altas masivas grandes (miles de filas): `AddRange` + un `SaveChangesAsync`; más que eso,
  `SqlBulkCopy` como en Dapper ([05](./05-data-access-dapper.md)).
- Update de una entidad: cargarla con tracking (sin `AsNoTracking`), modificar con métodos de la
  entidad, `SaveChangesAsync`. Nunca `dbContext.Update(entidadDelRequest)`: es mass assignment
  (API3, §11.1).
- **Concurrencia optimista (`RowVersion`)**: contrato con el front: el `Response` lleva `rowVersion` (base64 de la columna), el `Request` de `PUT` / `PATCH` la devuelve en el body y, si no coincide, la API responde **409** (`ConflictException`, §15.6). Con la entidad recién cargada EF compara contra la `RowVersion` que acaba de leer, que siempre coincide: el cliente que editó sobre una versión vieja pisa el cambio ajeno sin enterarse. Hay que pisar el valor **original** con el del request antes de guardar (el validador rechaza un base64 inválido, 400):

  ```csharp
  // repositorio de comando
  public void SetRowVersion(Item item, string rowVersion) =>
      dbContext.Entry(item).Property(x => x.RowVersion).OriginalValue = Convert.FromBase64String(rowVersion);

  // handler: existe (404) -> versión del request -> modificar -> guardar (el UnitOfWork mapea a ConflictException)
  var item = await unitOfWork.ItemCommandRepository.GetByCodeAsync(request.Code, cancellationToken)
      ?? throw new NotFoundException(ErrorMessage.ItemNotFound);
  unitOfWork.ItemCommandRepository.SetRowVersion(item, request.RowVersion);
  item.Rename(request.Name);
  await unitOfWork.SaveChangesAsync(cancellationToken);
  ```

- Auditoría (`CreatedAt`, `UpdatedBy`): en `SaveChangesAsync` del contexto o un interceptor, con
  `TimeProvider`. No en cada handler.
- Identidad del usuario hacia SQL (`sp_set_session_context` para SPs o triggers que auditan): un
  `DbConnectionInterceptor` que la setea al abrir y la limpia al cerrar. Overridear los **cuatro**
  métodos: `ConnectionOpened` / `ConnectionOpenedAsync` / `ConnectionClosing` / `ConnectionClosingAsync`.
  Una apertura sincrónica (`Database.OpenConnection()`, `BeginTransaction()`) solo dispara los sync:
  sin ellos el valor llega `NULL` de forma intermitente. Lee el usuario de `IHttpContextAccessor`
  (registrarlo). Con varias bases, cada `DbContext` con las `DbContextOptions` de su propia base, o el
  segundo contexto corre contra la primera. Una conexión que no pasa por el contexto (`new SqlConnection(...)`)
  no lleva la identidad: en ese repo, prohibir el constructor en `BannedSymbols.txt` (§2)
  (`M:Microsoft.Data.SqlClient.SqlConnection.#ctor(System.String)`), no el tipo:
  `GetDbConnection()` y `SqlBulkCopy` lo siguen usando.

### 15.6 Errores y concurrencia

- `DbUpdateException` con `SqlException` 2627/2601 interna (duplicado) ⇒ `SystemValidationException`. La unicidad la garantiza `HasIndex(...).IsUnique()`, no un `AnyAsync` previo: dos requests simultáneos lo pasan los dos (§5.2).
- `DbUpdateConcurrencyException` (columna `RowVersion`, o la fila ya no existe) ⇒ `ConflictException` (409) con mensaje de
  "el registro fue modificado por otro usuario" ([07](./07-errors-responses.md)). Tablas editables por varios usuarios llevan
  `RowVersion` y el cliente la devuelve en el `PUT` (§15.5): sin eso, la excepción nunca se dispara.
- Deadlock (`SqlException` 1205) o error transitorio de conexión: reintentar la operación completa
  con `CreateExecutionStrategy()` (la misma de las transacciones explícitas de este archivo), 2 o 3
  veces con espera corta; nunca reintentar un comando suelto dentro de una transacción ya abierta.
  Agotados los intentos, `ConflictException` (409). Con Dapper, mismo criterio a mano: ejemplo en
  [05](./05-data-access-dapper.md) §5.5.
- `OperationCanceledException` ⇒ relanzar. Resto ⇒ `CommandException` / `QueryException` con
  parámetros **sin datos sensibles** ([07](./07-errors-responses.md)).
- El mapeo de excepciones de EF vive en el repositorio o en el `UnitOfWork`, nunca en el handler ni
  en el controller.

### 15.7 Migraciones

- Migraciones en el proyecto Infrastructure (`Persistence/Migrations/`), nombre descriptivo
  (`AddItemRowVersion`). Una migración por cambio lógico.
- **Nunca** `Database.Migrate()` / `EnsureCreated()` al arrancar la app. Se despliegan como script:
  `dotnet ef migrations script --idempotent` adjunto al PR, igual que los `.sql` de Dapper.
- Otro proveedor que SQL Server: lo de este archivo que es propio de SQL Server (esquema `dbo`, `IsUnicode`,
  `EnableRetryOnFailure`, números de `SqlException`) se traduce al proveedor. SQLite no genera script idempotente
  (`NotSupportedException`): `dotnet ef database update`. El duplicado se reconoce por el código del proveedor
  dentro de la `DbUpdateException`: SQLite `SqliteException.SqliteExtendedErrorCode == 2067`, PostgreSQL
  `PostgresException.SqlState == "23505"`.
- Revisar el SQL generado antes de commitear: renombres que EF interpreta como drop + add pierden
  datos. Migración destructiva (drop de columna o tabla) ⇒ preguntar antes (§13.6).
- Primera migración después de subir a EF 10: leer el script completo. Puede traer cambios que nadie pidió: columnas
  de complex types renombradas al path completo (`Complex_NestedComplex_Property`), `nvarchar(max)` con JSON que pasa
  a `json` (solo con `UseAzureSql` o compatibilidad 170 o superior; `UseSqlServer` on-prem usa 150 y no cambia) y
  todos los default constraints renombrados si se activó `UseNamedDefaultConstraints`. No activar compatibilidad 170
  ni `UseNamedDefaultConstraints` sin pedido. EF 10 ya no envuelve todas las migraciones en una sola transacción
  (EF 9 sí): una falla a mitad deja aplicadas las anteriores.
- Rollback: `Down()` implementado y probado, o script de vuelta en el PR.
- Una migración ya aplicada en una base compartida (test, producción) no se borra ni se edita: la corrección va
  en una migración nueva (doc de EF Core: las migraciones históricas siguen compilando y comportándose igual).
  Borrarla impide revertirla en esas bases y puede romper las migraciones siguientes; editarla no cambia esas
  bases, porque EF registra las aplicadas en `__EFMigrationsHistory` y aplica solo las nuevas.
- **El script corre con la versión anterior de la API todavía atendiendo.** Tiene que ser compatible con el código
  viejo y con el nuevo (expandir, migrar, contraer). `RenameColumn` o `DropColumn` en el mismo deploy que el código que
  cambia de columna es un corte, aunque el script sea idempotente: las instancias viejas fallan hasta que termina el
  rollout. En PRs separados:
  1. Columna nueva nullable o con default constante. El código escribe en las dos y lee de la vieja.
  2. Backfill por lotes, una transacción por lote ([05](./05-data-access-dapper.md) §5.4).
  3. El código lee de la nueva. Después, en otro PR, `NOT NULL` y drop de la vieja (destructivo: se pregunta, §13.6).
- **DDL sobre una tabla con tráfico**: el PR dice qué lock toma el script y cuánto tarda sobre volumen real; si no se
  pudo medir, se dice. Lo que no puede ir en transacción: `migrationBuilder.Sql(sql, suppressTransaction: true)`.
  - PostgreSQL: `CREATE INDEX` común bloquea escrituras durante todo el build. `CONCURRENTLY` no, pero no corre dentro
    de una transacción y, si falla, deja un índice `INVALID` que `IF NOT EXISTS` da por creado: se busca, se borra con
    `DROP INDEX CONCURRENTLY` y se vuelve a crear.

    ```csharp
    // DON'T: migrationBuilder.CreateIndex("ix_orders_customer_id", "orders", "customer_id");
    migrationBuilder.Sql(
        "CREATE INDEX CONCURRENTLY IF NOT EXISTS ix_orders_customer_id ON orders (customer_id);",
        suppressTransaction: true);
    ```

    ```sql
    SELECT indexrelid::regclass FROM pg_index WHERE NOT indisvalid;   -- después del deploy: vacío
    ```

  - PostgreSQL: constraint en dos pasos y `lock_timeout` corto, para que el DDL falle rápido en vez de encolar a todos
    los requests detrás de su lock. `NOT NULL` en tabla grande: `CHECK (col IS NOT NULL) NOT VALID`, `VALIDATE
    CONSTRAINT`, `SET NOT NULL` (saltea el scan) y drop del check. `ADD COLUMN` con default volátil
    (`clock_timestamp()`, `gen_random_uuid()`) reescribe la tabla entera: columna nullable y backfill.

    ```sql
    SET lock_timeout = '5s';
    ALTER TABLE orders ADD CONSTRAINT fk_orders_customer
        FOREIGN KEY (customer_id) REFERENCES customers (id) NOT VALID;
    ALTER TABLE orders VALIDATE CONSTRAINT fk_orders_customer;   -- SHARE UPDATE EXCLUSIVE: no frena escrituras
    ```

  - SQL Server: `ONLINE = ON` no existe en todas las ediciones: se lee (`SELECT SERVERPROPERTY('EngineEdition'),
    SERVERPROPERTY('Edition');`), no se asume. `RESUMABLE = ON` exige `ONLINE`, vale para `CREATE INDEX` desde SQL
    Server 2019 y no soporta índices filtrados ni `SORT_IN_TEMPDB`. Nunca dentro de `BEGIN TRAN ... COMMIT`: los locks
    finales se sostienen hasta el commit.

    ```sql
    CREATE NONCLUSTERED INDEX IX_Orders_CustomerId ON dbo.Orders (CustomerId)
        WITH (ONLINE = ON, RESUMABLE = ON);
    ```

- Base sin migraciones de EF (tablas creadas por scripts): modelo con `ToTable` y sin migraciones,
  scripts `.sql` como en Dapper. No introducir migraciones sobre una base existente sin pedido.

### 15.8 LINQ en memoria

Aplica a cualquier colección, con EF o sin EF.

- Materializar una sola vez (`ToList()`) si se va a recorrer más de una vez. Nunca enumerar dos
  veces un `IEnumerable` diferido.
- `Any()` para existencia, no `Count() > 0`. `FirstOrDefault` / `SingleOrDefault` según la regla de
  negocio: `Single` si más de uno es un error.
- Búsquedas repetidas dentro de un loop ⇒ `ToDictionary` / `ToLookup` / `HashSet` antes del loop,
  no `Where` / `First` en cada vuelta (O(n²)).
- Sin efectos secundarios dentro de `Select` / `Where`. Para eso, `foreach`.
- Consultas largas: un operador por línea. Si una cadena LINQ no se entiende de un vistazo, partirla
  en variables con nombre, no en métodos de una línea usados una vez (§13.7.1).

### 15.9 Tests

- Handlers: mockear las interfaces de repositorio y `IUnitOfWork` con Moq, igual que con Dapper
  ([10](./10-logging-tests.md) §10.2). No mockear `DbContext` ni `DbSet`.
- Consultas LINQ no triviales de un repositorio: verificar con `ToQueryString()`. Test de integración
  contra una base SQL Server de test solo si el usuario lo pide, como los E2E de §10.2; nunca con el
  proveedor `InMemory` (no traduce SQL ni respeta restricciones).
- Un test que compara el SQL o los nombres de parámetros textuales se rompe al subir a EF 10 (`@__city_0` → `@city`,
  §15.1): se actualiza el valor esperado, no se borra el test.
