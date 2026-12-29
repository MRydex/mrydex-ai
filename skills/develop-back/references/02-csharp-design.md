## 2. C# and design

C# 14 language rules and class design. Read when writing any C# code.

- **Primary constructors** for injection in controllers, handlers, repositories and services: `internal class CreateItemHandler(IValidator<CreateItemRequest> validator, IUnitOfWork unitOfWork) : IRequestHandler<...>`.
- **`field` (C# 14)** in a property with logic in the accessor, instead of a private field that only that property uses: `get => field ??= new Acceso(this);`. Without logic, auto-property `{ get; set; }`. If another member (constructor, another method) uses the field directly, the explicit field stays. Only on `net10.0`: `net8.0` has no C# 14.
- **Records** for immutable requests and responses; `class` for entities and responses with setters required by Dapper.
- **Real nullable**: no `!` to silence warnings (in tests, `null!` to test a null input is fine); validate or model as `T?`. No new warnings in the build.
- `async`/`await` through the whole chain. **Never** `.Result`, `.Wait()`, `GetAwaiter().GetResult()` or `async void`.
- No pass-through `async`/`await`: if the method only returns another method's `Task` (decorator passthrough), return it directly.
- `ConfigureAwait(false)` is not used in ASP.NET Core application code (there is no `SynchronizationContext`); do not add it.
- Before parallelizing: does the task wait on I/O or compute on CPU? I/O (HTTP, database): `await`; if they are independent, `Task.WhenAll` with a concurrency cap (`SemaphoreSlim`, or `Parallel.ForEachAsync` with `MaxDegreeOfParallelism`), never 1000 tasks at once against a limited resource. CPU: `Parallel.ForEachAsync` bounded to the cores, only with measurement. Never `Task.Run` in controllers or handlers "to avoid blocking": in ASP.NET Core it only moves the work from one pool thread to another.
- A `DbConnection`, a `DbContext` or the `UnitOfWork` is not shared between concurrent tasks: one connection per task, or sequential. Writes that go in the same transaction are always sequential (`foreach` with `await`): `Task.Run` + `Task.WhenAll` on the same connection breaks at runtime, and not on every run.
- **Shared in-process state** (singletons, `static`, `IMemoryCache`; only if there is one instance, `SKILL.md` "Before delivering" 4): never a mutable `Dictionary` / `List` / `HashSet`, which with concurrent writes gets corrupted or loses elements. `ConcurrentDictionary` or `lock` / `Lock` around the access. `GetOrAdd(key, factory)` may run the factory **more than once** and keep only one result: if the factory has effects or is expensive, the value is a `Lazy<T>` (or `Lazy<Task<T>>`), and if it fails it is removed so the error is not cached. `Random.Shared` is thread-safe (a shared `Random` is not); for PIN, OTP or tokens, `RandomNumberGenerator`, never `Random`.

  ```csharp
  private readonly ConcurrentDictionary<string, Lazy<Task<Config>>> cache = new();

  public async Task<Config> GetAsync(string key)
  {
      var lazy = cache.GetOrAdd(key, k => new Lazy<Task<Config>>(() => LoadAsync(k)));   // LoadAsync runs once
      try { return await lazy.Value; }
      catch { cache.TryRemove(KeyValuePair.Create(key, lazy)); throw; }                  // do not cache the failure
  }
  ```

- Repeated lookups inside a loop (`First` / `Any` / `Contains` over another list): a `Dictionary` / `HashSet` built before the loop, not O(n²) ([15](./15-data-access-ef-core.md) §15.8; applies without EF).
- Input collections as `IEnumerable<T>` / `IReadOnlyList<T>`; output materialized (`ToList()`), never a deferred `IEnumerable` over an open connection.
- `DateTime`: store and compare in UTC or with `DateTimeOffset`; serialize ISO 8601. No `DateTime.Now` in logic (inject `TimeProvider` if time needs testing).
- Money and amounts: `decimal`, never `double`.
- `GlobalUsings.cs` per project for cross-cutting usings (FluentValidation, Dapper, Domain.*). Do not duplicate usings in every file.
- **C# 13/14** (only on `net10.0`; not used in `net8.0` repos):
  - `field` in properties with logic in the setter, instead of an explicit backing field: `public string Code { get; set => field = value.Trim(); }`.
  - Null-conditional assignment `customer?.Order = order;` instead of `if (customer is not null)`.
  - `System.Threading.Lock` instead of `lock (new object())` for mutual exclusion. It protects only state of **this process**: with two API instances each has its own lock, so a business rule (counter, quota, attempts) is made atomic in the database (`UPDATE ... WHERE` with affected rows, `SKILL.md` "Before delivering" 2).
  - `params ReadOnlySpan<T>` / `params IEnumerable<T>` instead of `params T[]` in new methods.
  - `extension(...)` blocks only where the repo already uses extension methods for that type. Do not convert the existing ones.
- A type is not named the same as a segment of its namespace (`Infrastructure.Orders.Order`): inside
  that namespace the short name resolves to the namespace (`CS0118`). In a repo that already has it, qualify
  the whole type (`Domain.Orders.Entities.Order`).
- DI cycles: repositories do not depend on services or on permission checks; that avoids most of them.
  If a new port closes a cycle, it goes in a separate interface instead of growing the existing one.
- **A "never use X" rule that matters ⇒ compile error**, not just text: `BannedApiAnalyzers` +
  `BannedSymbols.txt` + `RS0030` at `error`. It goes in `Directory.Build.props`, conditioned on `.csproj`
  (`.sqlproj` do not support Roslyn analyzers):

  ```xml
  <ItemGroup Condition="'$(MSBuildProjectExtension)' == '.csproj'">
    <PackageReference Include="Microsoft.CodeAnalysis.BannedApiAnalyzers" Version="5.6.0" PrivateAssets="all" />
    <AdditionalFiles Include="$(MSBuildThisFileDirectory)BannedSymbols.txt" />
  </ItemGroup>
  ```

  `.editorconfig`: `[*.cs]` + `dotnet_diagnostic.RS0030.severity = error`. `BannedSymbols.txt`, one
  line per symbol with the alternative in the message (`T:` type, `M:` method, `P:` property):

  ```text
  P:System.DateTime.Now;Usar TimeProvider (§2)
  M:System.Net.Http.HttpClient.#ctor;Usar un typed client (§9)
  ```

  Add entries only for what the repo has already broken or what leaves a security hole; with CPM,
  the version goes in `Directory.Packages.props`.
- **What SonarQube / SonarCloud flags in C#** (fix it in the code, do not suppress it):
  - Cognitive complexity ≤ 15 per method (`S3776`). Lower it by splitting by task (one method that
    resolves, another that writes), with guard clauses and expression `switch`; never with helpers that only
    exist to shorten.
  - No nested ternaries (`S3358`): `if` / `else` or expression `switch`.
  - No assignment inside an expression (`S1121`): the assignment goes on its own line.
  - No `==` between calculated `double` / `float` (`S1244`): tolerance, or `decimal` if it is an amount.
  - `Regex` over user input: short pattern, no nested quantifiers and with `matchTimeout`
    or `RegexOptions.NonBacktracking`.
  - Text with backslashes or quotes: raw literal (`"""..."""`) or verbatim (`@"..."`), no
    double escapes.
  - `// NOSONAR` or `#pragma warning disable` only with the reason on the same line and when the rule does not
    apply; never to hide complexity or a security finding.
- No commented-out code, no `TODO` without a ticket, no `#region` inside methods. `#region` only to group registrations in DI.
