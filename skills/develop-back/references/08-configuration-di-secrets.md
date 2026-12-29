## 8. Configuration, DI and secrets

Options pattern, DI per layer, lifetimes, secrets in Key Vault and background work. Read when touching `Program.cs`, `appsettings` or DI registrations, or when creating a worker or job.

Index: [Background work and multiple instances](#background-work-and-multiple-instances) ·
[Data Protection with multiple instances](#data-protection-with-multiple-instances).

- Typed settings with the Options pattern: `services.AddOptions<T>().Bind(config.GetSection("X")).ValidateDataAnnotations().ValidateOnStart()` or `IValidateOptions<T>`. Consume with `IOptions<T>` / `IOptionsMonitor<T>`. **No** scattered `configuration.GetValue<>` in new code.
- `appsettings.json`: structure and secret names (`"ConnectionStrings:MainDb": "<secret-name>"`). Sensitive values **only** in Key Vault. Keys without spaces or typos.
- The only exception to "only Key Vault": a repo that already runs in an environment without Key Vault (on-prem, IIS)
  and the user confirms it. It is not an alternative for an API that already has Key Vault. There, sensitive values
  go in an environment variable with `__` as the section separator (`ConnectionStrings__MainDb`), loaded with
  `AddEnvironmentVariables()` after the `appsettings`, so they override them. In IIS, in the app pool or at machine
  level; never in `web.config` nor in a versioned `appsettings.<Environment>.json`.
- Fail-fast: a missing required key stops startup with a message that names the exact variable to set
  (`Falta 'ConnectionStrings:MainDb': setear la variable de entorno 'ConnectionStrings__MainDb'`),
  not at the first query. `ValidateOnStart` covers it for Options; for loose connection strings,
  check them in `Program.cs` before `Build()`. The message names the key, never the value.
- DI per layer with extension methods: `AddApplicationServices` (Application), `AddInfrastructureServices` (Infrastructure), `AddKeyVault` / `AddObservability` / `AddApiDependencies` (Api). Register where the implementation lives.
- Lifetimes: connection contexts `Singleton`; `DbSession`, `UnitOfWork`, services with per-request state `Scoped`; repositories `Transient` (or `Scoped`, consistent with the rest). Never inject `Scoped` into `Singleton`: a `BackgroundService` or `IHostedService` is a singleton, so it does not receive `DbSession`, `UnitOfWork` or handlers by constructor (see "Background work" below).
- Keyed services: resolve with the concrete key (`GetRequiredKeyedService<IPaymentGateway>("card")`). Never `KeyedService.AnyKey` to resolve one or enumerate: in .NET 10 `GetKeyedService(..., AnyKey)` throws `InvalidOperationException` and `GetKeyedServices(..., AnyKey)` no longer returns the `AnyKey` registrations.
- Feature flags by config (`EnableX:IsEnable`), read with Options.
- Validate Options with FluentValidation: a class that is `AbstractValidator<T>` and `IValidateOptions<T>` at once, registered `Singleton` as `IValidateOptions<T>`, plus `.ValidateOnStart()`. Explicit ranges (timeouts, retries) so an out-of-range value does not start the app.
- Environment with `IHostEnvironment` (`IsDevelopment()`, `IsProduction()`), not with a custom key like `AppConfiguration:Environment == "DEV"`.

### Background work and multiple instances

- **One scope per iteration.** `BackgroundService` / `IHostedService` injects `IServiceScopeFactory` and creates the scope inside the loop; it never captures a scoped service. Each iteration has its own `try / catch` with a log and goes on: an uncaught exception in `ExecuteAsync` stops the whole host.

  ```csharp
  internal sealed class PendingWorker(IServiceScopeFactory scopeFactory) : BackgroundService
  {
      protected override async Task ExecuteAsync(CancellationToken stoppingToken)
      {
          using var timer = new PeriodicTimer(TimeSpan.FromSeconds(30));
          while (await timer.WaitForNextTickAsync(stoppingToken))
          {
              try
              {
                  await using var scope = scopeFactory.CreateAsyncScope();     // new scope per iteration
                  await scope.ServiceProvider.GetRequiredService<ProcessPending>().RunAsync(stoppingToken);
              }
              catch (Exception) when (!stoppingToken.IsCancellationRequested)
              {
                  // log with context (§10.1) and continue with the next iteration
              }
          }
      }
  }
  ```

- **Fire-and-forget in a request, never.** `_ = Task.Run(() => service.Do())` uses services whose scope closes when the request ends (they end up `Disposed`) and nobody sees their errors. The work goes to an in-memory queue (bounded `Channel<T>`, singleton) that a `BackgroundService` consumes, with one scope per message: the handler only does `await channel.Writer.WriteAsync(job, cancellationToken)`.

  ```csharp
  builder.Services.AddSingleton(Channel.CreateBounded<SendMailJob>(
      new BoundedChannelOptions(500) { FullMode = BoundedChannelFullMode.Wait, SingleReader = true }));
  builder.Services.AddHostedService<MailWorker>();

  // MailWorker.ExecuteAsync
  await foreach (var job in channel.Reader.ReadAllAsync(stoppingToken))
  {
      try
      {
          await using var scope = scopeFactory.CreateAsyncScope();
          await scope.ServiceProvider.GetRequiredService<IMailSender>().SendAsync(job, stoppingToken);
      }
      catch (Exception) when (!stoppingToken.IsCancellationRequested) { /* log and continue */ }
  }
  ```

  The `Channel` lives in the memory of **one** instance: if the process dies, what was queued is lost. What cannot be lost (payments, mandatory emails) goes to an **outbox** table: it is inserted in the same transaction as the change and a job picks it up as below.
- **`Parallel.ForEachAsync` with scoped services**: one scope per item and explicit `MaxDegreeOfParallelism`. A `DbContext` or `UnitOfWork` shared between the tasks breaks ([02](./02-csharp-design.md)).

  ```csharp
  await Parallel.ForEachAsync(ids, new ParallelOptions { MaxDegreeOfParallelism = 4, CancellationToken = ct },
      async (id, token) =>
      {
          await using var scope = scopeFactory.CreateAsyncScope();
          await scope.ServiceProvider.GetRequiredService<IProcessor>().RunAsync(id, token);
      });
  ```

- **Jobs with two instances run duplicated**: each instance has its own `PeriodicTimer`. The work is taken atomically in the database, never with a `lock` nor by reading "pending" and marking them afterwards. With `READPAST`, two instances receive different batches and do not block each other:

  ```sql
  ;WITH queue AS (
      SELECT TOP (@BatchSize) * FROM dbo.Job WITH (UPDLOCK, READPAST, ROWLOCK)
      WHERE Status = 'Pending' ORDER BY Id)
  UPDATE queue SET Status = 'InProgress', TakenBy = @Instance, TakenAt = SYSUTCDATETIME()
  OUTPUT inserted.Id, inserted.Payload;
  ```

  An old `InProgress` (the instance died) goes back to `Pending` with another `UPDATE ... WHERE Status = 'InProgress' AND TakenAt < @Limit`. If what must run on a single instance is the whole job (daily close), `sp_getapplock` with `@LockOwner = 'Session'` and `@LockTimeout = 0`: it returns `>= 0` if it got the lock and `< 0` if another instance holds it; it holds as long as the same connection stays open during the whole job, and it is released with `sp_releaseapplock` in a `finally`. For something bigger, an outbox in the database or a message queue (Service Bus, the broker the team already uses): without adding libraries because of this rule.

### Data Protection with multiple instances

Applies only if the repo uses auth cookies, antiforgery, Identity tokens (password reset, email confirmation) or `IDataProtector`. An API with only JWT from an external IdP does not need it: add nothing.

- By default the keys live on the machine and that works for **one** instance. With 2 or more, or a container without a volume, what one protected the other cannot open: it fails depending on which instance gets the request and does not reproduce locally.
- Keys persisted outside the instance, encrypted at rest (outside the default location they are not encrypted on their own) and with a fixed application name:

  ```csharp
  // DON'T with 2+ instances: builder.Services.AddDataProtection();

  // Azure: packages Azure.Extensions.AspNetCore.DataProtection.Blobs and .Keys
  builder.Services.AddDataProtection()
      .SetApplicationName("corp-items-api")
      .PersistKeysToAzureBlobStorage(new Uri(settings.KeysBlobUri), credential)
      .ProtectKeysWithAzureKeyVault(new Uri(settings.KeyVaultKeyId), credential);
  ```

- On-premise (IIS, several machines): `PersistKeysToFileSystem` on a share or `PersistKeysToDbContext<T>` (`Microsoft.AspNetCore.DataProtection.EntityFrameworkCore`), always with `ProtectKeysWithCertificate`. Only the app identity reads and writes the store: encrypting at rest does not stop whoever can **write** a new key.
- Never: keys in Redis without persistence (a restart deletes them and all sessions drop); the same store for apps that must not read each other; the old packages `Microsoft.AspNetCore.DataProtection.AzureStorage` / `.AzureKeyVault` (replace them with the `Azure.Extensions.*` ones).
- In a review: `AddDataProtection()` without `PersistKeys*` plus `replicas`, `instances` or a `Dockerfile` without a volume ⇒ `Medium` finding.
