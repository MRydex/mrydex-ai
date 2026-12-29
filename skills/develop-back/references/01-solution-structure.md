## 1. Solution structure

Where each file goes, naming and size limits. Read when creating files or folders, or when something exceeds the line limit.

Index: [1.1](#11-where-each-thing-goes) Where each thing goes ·
[1.2](#12-naming) Naming ·
[1.3](#13-size-limits-and-when-to-split) Size limits and when to split ·
[1.4](#14-dependencies-between-layers-clean-architecture) Dependencies between layers (Clean Architecture) ·
[1.5](#15-which-form-to-use-the-one-in-1-default-or-onion) Which form to use: the one in §1 (default) or Onion.

> Clean form. In an MVC repo (§23.1) [23](./23-arquitectura-mvc.md) rules; from here only the limits of §1.3 apply.

```text
<Solution>/
├── <Api>/                       # Host ASP.NET Core
│   ├── Attributes/              # RoleAuthorizationAttribute
│   ├── Configurations/          # host config classes
│   ├── Controllers/V1/          # one controller per resource
│   ├── Extensions/              # AddKeyVault, AddObservability, ConfigureSwagger, ConfigureVersioning
│   ├── Filters/                 # ValidateTokenFilter, LoggerFilter
│   ├── Middlewares/
│   ├── GlobalUsings.cs
│   └── Program.cs               # in net8: ends with `public partial class Program { }` (E2E); in net10 it is already public
├── <Application>/
│   ├── Configuration/           # Guard, ApplicationConfiguration + IValidateOptions
│   ├── Dtos/<Feature>Dtos/      # <Action><Entity>Request (record) and <Entity>Response
│   │   └── Validators/          # AbstractValidator<TRequest>
│   ├── Exceptions/              # exceptions + Handlers/ + Helpers/ + Resources/ExceptionMessages.resx
│   ├── Interfaces/              # IUnitOfWork, ICacheService, external clients
│   ├── Mediator/                # IMediator + DefaultMediator (not a class named `Mediator`: CS0118, §2)
│   ├── Services/<Feature>Handlers/
│   │   └── Interfaces/          # I<Feature>CommandRepository / I<Feature>QueryRepository
│   └── ApplicationDependency.cs # AddApplicationServices
├── <Domain>/                    # no dependencies
│   ├── Entities/ Enums/ Interfaces/ Models/ Validators/
│   └── Structs/                 # Roles, ErrorMessage, SuccessMessage, CacheKey (constants)
├── <Infrastructure>/
│   ├── Cache/                   # CacheService, RedisConfiguration
│   ├── Clients/<System>/       # typed HttpClients + RetryPolicy
│   ├── DapperRepositories/
│   │   ├── Configuration/       # DapperContext, DbSession, UnitOfWork
│   │   └── <Feature>Repositories/
│   └── InfrastructureDependency.cs
├── Documentation/<Feature>/<Endpoint>.md
└── Tests/
    ├── <X>.UnitTest/<Feature>/
    └── <X>.E2ETest/<Feature>/ + Configuration/
```

### 1.1 Where each thing goes

| What | Where | Visibility |
| :--- | :--- | :--- |
| Input request (`<Action>Request : IRequest<T>`) | `Application/Dtos/<Feature>Dtos/` | `public record` |
| Output response (`<Entity>Response`) | `Application/Dtos/<Feature>Dtos/` | `public class` or `record` |
| Validator | `Application/Dtos/<Feature>Dtos/Validators/<Action>Validator.cs` | `public` |
| Handler | `Application/Services/<Feature>Handlers/<Action>Handler.cs` | `internal` |
| Repository interface | `Application/Services/<Feature>Handlers/Interfaces/` | `public` |
| Repository | `Infrastructure/DapperRepositories/<Feature>Repositories/` (in memory: `InMemoryRepositories/`; EF: §15) | `internal` |
| Table entity | `Domain/Entities/` | `public class` |
| Constants (roles, messages, cache keys) | `Domain/Structs/` | `public const string` |
| External HTTP client | interface in `Application/Interfaces/`, impl in `Infrastructure/Clients/<System>/` | `internal` impl |
| Endpoint documentation | `Documentation/<Feature>/<Action>.md` | — |

### 1.2 Naming

- File = class name. One class/record/interface per file.
- Handlers: `<Verb><Entity>Handler` (`CreateItemHandler`, `GetItemsHandler`). Same-name request: `CreateItemRequest`.
- **Contract with the front: `Request` for what comes in, `Response` for what goes out**, with the same name in C#
  and in TypeScript (frontend skill §2.11), so one `grep` finds the type on both sides.
  - Input: `<Action><Entity>Request` → `CreateItemRequest`, `GetItemsRequest`.
  - Output: `<Entity>Response` → `ItemResponse`. If an operation returns another shape, it gets its own
    action: `CreateItemResponse`. Paged: `PagedResponse<ItemResponse>`.
  - Never the suffix `Dto`, `Model` or `ViewModel` in the contract: the suffix tells the direction.
- **Explicit mapping, no AutoMapper.** The `Domain` entity does not leave `Application`.
  - Project straight to the `Response` in the query: Dapper with columns = properties
    (`QueryAsync<ItemResponse>`), EF with `.Select(x => new ItemResponse(...))` (§15).
  - If the same projection appears a second time, a static method on the `Response`:
    `ItemResponse.From(item)`. No generic `Mapper` or `Helpers` classes.
- Repositories: `<Entity>CommandRepository` (writes) / `<Entity>QueryRepository` (reads) / `<Entity>Cached<Command|Query>Repository` (decorator).
- Asynchronous methods **always** with the `Async` suffix. Interfaces with the `I` prefix.
- Folders in plural and consistent with the namespace (`ThresholdRepositories` → namespace `...ThresholdRepositories`).
- Code (types, methods, variables, files, folders, tables, columns) and comments in **English**, always (`SKILL.md`, Scope). Messages to the user in **Spanish** from `ErrorMessage` / `SuccessMessage` / `.resx`.
- New constants: `public static class` (not `struct`). Existing `struct`s are left as they are.

### 1.3 Size limits and when to split

- Controller 150 lines, handler 150, repository 250, any class 300, method 40.
- If a handler goes over the limit: extract a domain service into `Services/<Feature>Handlers/` with its interface.
- If a repository goes over the limit: split by aggregate or by Command/Query. Never generic "Helpers".
- Minimal APIs: a `Map<Feature>Endpoints` with long lambdas is split by moving each long lambda to a
  named static method in the same class; one-line ones stay inline.
- **Within the limit, do not split**: no extracting methods or classes of 5 lines used once.

### 1.4 Dependencies between layers (Clean Architecture)

References between projects (`<ProjectReference>`) point inward, never the other way:

| Project | References | Does not reference |
| :--- | :--- | :--- |
| `Domain` | no project; only packages without infrastructure (e.g. FluentValidation for `Validators/`) | any other project, Dapper, EF Core, ASP.NET Core |
| `Application` | `Domain`; from ASP.NET Core only what `Exceptions/Handlers` need (`IExceptionHandler`, `ProblemDetails`) | `Infrastructure`, `Api`, the rest of ASP.NET Core (controllers, `HttpContext`), Dapper, EF Core, SignalR, Redis |
| `Infrastructure` | `Application`, `Domain` | `Api` |
| `Api` | `Application`, `Infrastructure` (only to register DI in `Program.cs`) | — |

- The interface lives in `Application` (`I<Feature>QueryRepository`, `ICacheService`, external client); the `internal` implementation in `Infrastructure`.
- If `Application` needs something from `Infrastructure`, move the interface to `Application`; do not add the reference.
- Controllers and filters in `Api` do not use `Infrastructure` types: they talk to `Application` via the mediator.
- Each layer registers its services in its `*Dependency.cs`; `Program.cs` only calls them.
- No new projects or layers (`Shared`, `Common`, `Core`) without an explicit request. Exception: building the structure of §1 in a new repo.

### 1.5 Which form to use: the one in §1 (default) or Onion

First decide between Clean and MVC (§23.1). This section chooses, within Clean, between the one in §1 and Onion.

Decide once, when creating the repo or the module, according to what it is used for. The 4 projects, the mediator,
the controllers, the validation and the errors are the same in both: what changes is where the business rules
and the repository interfaces live.

| Type of use | Form |
| :--- | :--- |
| API over data: CRUD, queries, stored procedures, integrations. The rules are request validations. | The one in §1 (default) |
| Domain with its own rules: invariants, states and transitions, calculations that cross several entities. | Onion |
| The same rules are used by more than one host (API + worker, console, Functions). | Onion |
| Repo that already exists. | The one it already has |

- **Existing repo**: what is there rules. It is Onion if the repository interfaces are in `Domain` or `Domain/Services/`
  exists. Do not migrate from one form to the other without an explicit request, and do not mix them in one feature.
- **New repo and the request is not enough to decide**: the one in §1, and say in one line that it was chosen by default.
- Do not switch to Onion "in case the domain grows": switch when the first rule that is not a request validation appears.

What changes in Onion compared with §1 to §1.4:

| What | In §1 | In Onion |
| :--- | :--- | :--- |
| Business rule | Handler | Entity (methods that guard its invariants) or `Domain/Services/` if it crosses entities |
| Entity | Table class, properties only | With behavior; `private set` and methods named after the business |
| Write repository interface | `Application/Services/<Feature>Handlers/Interfaces/` | `Domain/Interfaces/`; takes and returns entities |
| Read repository interface that projects to `Response` | `Application/Services/<Feature>Handlers/Interfaces/` | Same: `Domain` does not know the `Response`s |
| Handler | Validates, applies the rule, persists | Validates, loads the entity, calls its method or the domain service, persists |
| Unit tests | Of the handler with mocks | Of the entity and the domain service without mocks; of the handler with mocks |

- The dependencies of §1.4 do not change: `Domain` still references no projects and no Dapper, EF Core or ASP.NET Core.
  `Infrastructure` implements interfaces from `Domain` and from `Application`.
- `Domain/Services/` holds only rules: no direct data access, no `HttpClient`, no logging. If it needs
  data, it receives it by parameter or through an interface in `Domain/Interfaces/`.
- Cache interfaces, external clients and `IUnitOfWork` stay in `Application/Interfaces/`.
