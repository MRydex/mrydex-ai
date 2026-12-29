## 23. MVC architecture (Controller → Service → `ICorpDb`)

Second form of the solution, next to the one in §1 (Clean, with Onion as a variant, §1.5). Read before the first
edit in an MVC repo (§23.1) or when MVC is chosen in a new repo.

Index: [23.1](#231-when-it-is-mvc) When it is MVC ·
[23.2](#232-structure) Structure ·
[23.3](#233-flow-of-a-request) Flow of a request ·
[23.4](#234-controller) Controller ·
[23.5](#235-service) Service ·
[23.6](#236-models) Models ·
[23.7](#237-what-of-the-skill-applies-in-mvc) What of the skill applies in MVC ·
[23.8](#238-debt-that-is-not-copied-in-mvc) Debt that is not copied in MVC ·
[23.9](#239-mvc-checklist) MVC checklist.

In an MVC repo this reference **replaces** 01 §1 to §1.2 and §1.4, 03, 04, 05 §5.1 to §5.3, 06 and 07. The rest
of the skill applies as usual (security, workflow, agent, configuration, SPs, contract); what applies and what does
not, in §23.7.

**All the library names are placeholders**: `Corp.Core` and `Corp.Shared` (the company libraries),
`CorpController`, `CorpService`, `RunAsUserAsync`, `CorpResponse<T>`, `CorpException`, `CorpErrorResult`,
`CorpExceptionHandler`, `ICorpDb` with its methods and `CorpParameter`. They name a role, not a real type. Before
writing, read the real names and signatures of each role from the neighboring controller and service, and use
those. With no neighbor (new repo, first controller): ask the user, or read them from another API of the same
system if one is at hand; never write a literal `Corp*`.

**The structure names are also placeholders**: the data project `<Data>`, the folders
`<CommonInput>/` and `<CommonOutput>/`, the registration method `AddAppServices` and its file `<Registry>.cs`, the base `EntityBase`, the
paging models `PageIn` / `PageOut` with `page` / `pageSize`, and the SP output parameters `resultCode` /
`resultMessage`. Each repo has its own: read them from the neighbor and use those, renaming nothing. The same goes for
the ones written without angle brackets (`AddAppServices`, `EntityBase`, `PageIn`, `pageSize`, `resultCode`): none is written literally. `Interfaces/`,
`Service/`, `Models/` and `Base/` are the usual names of those folders; if the repo calls them differently, its
names apply. `<Solution>`, `<Api>`, `<Feature>` and `<Resource>` are blanks filled in with the name of the case.

### 23.1 When it is MVC

A repo is MVC if it has at least two of these signs:

- A data project separate from the host (here `<Data>`) with folders for interfaces, services and models, without
  `Application` or `Domain`.
- Controllers that inherit from a base class of the company library (here `CorpController`), not directly from
  `ControllerBase`, and call an `I<Feature>Service`, without a mediator.
- Services that receive the data access interface of that library (here `ICorpDb`) and run stored procedures.
- Registration of the services in an extension method of the host itself (here `AddAppServices`).

The controllers sign counts if more than half inherit `CorpController`: an existing one that inherits
`Controller` directly does not change the form of the repo and is not migrated without a request; new code inherits `CorpController`.
A repo with an `Application` project or with a mediator has the form of §1 even if it has two of these signs. If it
is still unclear which one it is, ask (§13.6).

| Situation | Form |
| :--- | :--- |
| Existing repo with those signs | MVC (this reference) |
| Existing repo with `Application` / `Domain` / mediator | The one in §1, or Onion (§1.5) |
| New repo | Ask before creating anything (§13.6), with the recommended one according to the table below |
| New repo with no user to answer | The one in §1, listed as an assumption in the report |

What to recommend in a new repo:

| Type of use | Recommended |
| :--- | :--- |
| API of a system that is already MVC: shares its libraries, the database and its SPs, and the authentication of the neighboring APIs | MVC |
| Independent API, rules in C#, integrations, more than one host | The one in §1 (or Onion, §1.5) |

- Forms are not mixed in a repo and it is not migrated from one to the other without an explicit request. A new module in an MVC repo is MVC.
- Hosts that only forward (a BFF that calls the API with an HTTP proxy, a YARP gateway) are outside this
  reference: touch them only if the request names them, following their neighboring file.

### 23.2 Structure

```text
<Solution>/
├── <Api>/                            # Host ASP.NET Core
│   ├── Controllers/                  # one controller per resource, inherits CorpController
│   ├── <Registry>.cs                 # AddAppServices: extension method that registers the services
│   ├── Options/                      # host config classes
│   ├── appsettings.{Config}.json
│   └── Program.cs
└── <Data>/                          # services and models
    ├── Interfaces/                   # I<Feature>Service
    ├── Service/                      # <Feature>Service : I<Feature>Service
    └── Models/
        ├── Base/                     # shared bases (EntityBase, ...)
        ├── <CommonInput>/           # input shared between features: search filters
        ├── <CommonOutput>/            # output shared between features (the generic result of a write)
        └── <Feature>/                # feature models (also create and edit ones), in a folder when there are several
```

The paging models (`PageIn`, `PageOut`) are used from where the repo already has them (the root of
`Models/` or one of these folders): they are not moved or duplicated.

| What | Where |
| :--- | :--- |
| Endpoint | `<Api>/Controllers/<Resource>Controller.cs` |
| Service interface | `<Data>/Interfaces/I<Feature>Service.cs` |
| Service | `<Data>/Service/<Feature>Service.cs`, registered `AddScoped` in the repo's registration method (here `AddAppServices`) |
| `ICorpDb` | Already registered in `Program.cs`: its lifetime is not changed and no other is registered |
| Input or output model | `<Data>/Models/` (or its subfolder), where the neighbor's is |
| SP script | Where the repo versions SPs (§18.4); if it does not version them, say so in one line |

Dependencies: `<Api>` → `<Data>`; `<Data>` → `Corp.Core`, `Corp.Shared`. `<Data>` does not reference the
host or ASP.NET Core MVC (`HttpContext`, `IActionResult`). No new projects are created without a request.

**Naming: the form of the repo, in English.** The form (casing, suffixes, paths) is copied from the neighboring file; new
names go in English even if the repo's are in Spanish (`SKILL.md`, Scope). Properties in camelCase; one that
maps an SP column or a front JSON field that already exist carries that same name. Routes
`get<Thing>/<param>/{param}`; `Async` suffix only if the service already uses it. Existing names are not renamed. New code: one class per file and the limits of
§1.3 (controller 150 lines, class 300, method 40); an existing file that already exceeds them still receives the method
of the same resource and it is reported in one line.

### 23.3 Flow of a request

`Controller` → `RunAsUserAsync(service.Method, args)` → `Service` → `ICorpDb` → SP.
The SP validates and returns `resultCode` / `resultMessage`; the service throws `CorpException`; the action's `catch` turns it
into a response with `CorpErrorResult`. The controller wraps success in `CorpResponse<T>`.

### 23.4 Controller

```csharp
// Auth: the same attributes as the neighboring controller; the example does not show them
[Route("api/items")]
public class ItemsController : CorpController
{
    private readonly IItemsService itemsService;

    public ItemsController(IItemsService itemsService)
    {
        this.itemsService = itemsService;
    }

    [HttpGet, Route("getItemsByArea/areaId/{areaId}")]
    public async Task<IActionResult> GetItemsByArea(int areaId)
    {
        try
        {
            List<Item> res = await RunAsUserAsync<int, List<Item>>(itemsService.GetItemsByArea, areaId);
            return Ok(new CorpResponse<List<Item>>(HttpStatusCode.OK, "Ok", res));
        }
        catch (Exception e)
        {
            return this.CorpErrorResult(e.InnerException ?? e);
        }
    }

    [HttpPost, Route("addItem")]
    public async Task<IActionResult> AddItem([FromBody] ItemCreate data)
    {
        try
        {
            string res = await RunAsUserAsync<ItemCreate, string>(itemsService.AddItem, data);
            return Ok(new CorpResponse<string>(HttpStatusCode.OK, "Ok", res));
        }
        catch (Exception e)
        {
            return this.CorpErrorResult(e.InnerException ?? e);
        }
    }
}
```

- The action calls the service through `RunAsUserAsync`, like the neighbors: it runs with the identity
  of the user. Calling it directly changes the identity the SP runs with and its permissions. It has an
  overload per number of arguments, with the result type last: `<TRes>(service.Method)`,
  `<T1, TRes>(service.Method, a1)`, `<T1, T2, TRes>(service.Method, a1, a2)`. Use the one that matches the signature
  of the service method; a new method with more than two arguments receives them in an input model.
- Success: `Ok(new CorpResponse<T>(HttpStatusCode.OK, "Ok", res))`. Empty list: the same, with the empty list.
- **Every action with `try/catch`**: the body in the `try`; a single `catch (Exception e)` that returns
  `this.CorpErrorResult(e.InnerException ?? e)`. `RunAsUserAsync` wraps the exception
  of the service: without unwrapping `InnerException`, the `CorpException(412, ...)` arrives as another error and the front
  receives another status and another body. It is the form of the repo; it is not replaced by `CorpExceptionHandler` without a request.
- The `catch` does nothing else: no logic, no logs of its own (`CorpErrorResult` or the repo's logger does them),
  no other status built by hand, no empty `catch`.
- No logic, no validation and no parsing: typed route parameters (`int idItem`), never `string` + `TryParse`.
- No `CancellationToken`: `ICorpDb` does not take it.
- Auth: the neighbors'. A new endpoint is at least as protected as they are; never `[AllowAnonymous]` in
  new code (§11.1).

### 23.5 Service

```csharp
public class ItemsService : IItemsService
{
    protected ICorpDb db;

    public ItemsService(ICorpDb db)
    {
        this.db = db;
    }

    public async Task<List<Item>> GetItemsByArea(int areaId) =>
        await this.db.QueryListAsync<Item>(
            "dbo.GetItemsByArea",
            [new CorpParameter(nameof(areaId), ParameterDirection.Input, areaId)]);

    public async Task<string> AddItem(ItemCreate data)
    {
        string resultMessage;
        await db.BeginTransactionAsync();   // outside the try: if it fails, there is nothing to undo
        try
        {
            List<CorpParameter> parameters = [];
            CorpParameter.AddInput(ref parameters, new Dictionary<string, object>()
            {
                { nameof(data.areaId), data.areaId },
                { nameof(data.reason), data.reason ?? (object)DBNull.Value }
            });
            CorpParameter.AddOutput(ref parameters, new Dictionary<string, object>()
            {
                { "resultCode", 0 },
                { "resultMessage", "" }
            });
            await this.db.ExecuteAsync("dbo.AddItem", parameters);
            var resultCode = await this.db.GetOutputAsync<int>("resultCode");
            resultMessage = await this.db.GetOutputAsync<string>("resultMessage");
            if (resultCode != 0)
            {
                throw new CorpException(412, resultMessage);
            }
            await db.CommitTransactionAsync();
        }
        catch
        {
            await this.db.RollbackTransactionAsync();
            throw;
        }
        // effects outside the database (mail, notifications): here, after the try
        return resultMessage;
    }
}
```

- Interface in `Interfaces/`, implementation in `Service/`, `AddScoped` in the repo's registration method.
- The example uses `using System.Data;` (`ParameterDirection`) and C# 12 `[]`; if the neighbor writes
  `new List<CorpParameter>()`, follow its form.
- It receives `ICorpDb` through the constructor. If the repo's services inherit from a base class of the library that already
  stores it (`CorpService`, with `base(db)`), the new service does the same as its neighbor and does not
  declare another field. If the operation already exists in a service of the shared library (`Corp.Shared`), that one is
  used and the SP call is not duplicated: the library service is injected through the constructor, not created with
  `new`. The injected `ICorpDb` is passed to the library; the cast to the concrete class only if its signature requires it.
- Every asynchronous call with `await`, including the library's: without it, the error does not reach the `catch` and the
  commit runs before the operation finishes.
- **Read**: `QueryListAsync<T>` with one `CorpParameter` per parameter, in a single expression if there is no more logic.
- **Write**: `ICorpDb` transaction like the neighbor (`BeginTransactionAsync` → SP → `CommitTransactionAsync`).
  The transaction is opened before the `try`: a rollback with no open transaction hides the original error. Every later
  error does `RollbackTransactionAsync` and is rethrown as is (`catch { ...; throw; }`). If the rollback itself
  fails (dropped connection), that error comes up instead of the original: it is the form of the repo and it is not wrapped in another `try`.
- **Business errors**: the SP returns `resultCode` / `resultMessage` as output; `resultCode != 0` →
  `CorpException(412, resultMessage)`. The first argument is the HTTP status: `412` goes there, never the SP's `resultCode`.
  `resultMessage` is a message written in the SP for the user. Never the message of a `SqlException` or of another
  exception to the client.
- **Validation**: in the SP, like the repo. What the SP cannot validate (format of a text, a range that does not
  reach the database) goes at the start of the service with `CorpException(412, "<message>")`. Never in the controller.
- Effects outside the database (mail, notifications, another API) **after** the commit and outside the transaction's `try`:
  inside, a failure falls to the `catch`, which does a rollback with no open transaction and returns an error with the
  data already saved. If they fail they do not undo the operation; they are logged with the repo's logger.
- SQL: only SPs with `CorpParameter`; never SQL built with input (rule 3, §11). Dynamic SQL inside the SP: §18.6.
  T-SQL of the SP: §18.5.
- Paged lists (here `PageIn`: `page`, `pageSize`): the SP orders by a unique key last (without a stable
  order the pages repeat or skip rows) and the page size has a cap in the service or in the SP (without a cap, one
  request brings the whole table).
- A service that already exceeds 300 lines still receives the method of its feature and it is reported in one line; a new
  feature goes in a new service.

### 23.6 Models

- Classes with `{ get; set; }` and the repo's naming (§23.2), like the neighboring model. No `record` or primary
  constructors if the repo does not use them.
- Input: only the fields the SP receives. Permissions are not decided with an id that comes from the body: the SP
  resolves them with the impersonated identity or the neighboring code (§11, BOLA).
- Output: the feature's model (columns = properties), wrapped in `CorpResponse<T>` by the controller.
- Same model name in C# and in TypeScript when the front types it (frontend skill §2.11).

### 23.7 What of the skill applies in MVC

| Rule or reference | In MVC |
| :--- | :--- |
| Rule 1, thin controllers | Yes, with `RunAsUserAsync` instead of a mediator and the repo's `try/catch` (§23.4) |
| Rule 2, `CancellationToken` | No: `ICorpDb` does not take it |
| Rule 3, parameterized SQL | Yes |
| Rule 4, FluentValidation + `Guard` | No: validation in the SP and in the service (§23.5) |
| Rule 5, typed exceptions + `ProblemDetails` | `CorpException` + `try/catch` with `CorpErrorResult` (§23.4), without `ex.Message` of an inner exception or a stack trace to the client |
| Rule 6, `IUnitOfWork` | `ICorpDb` transaction (§23.5) |
| Rule 7, secrets | Yes |
| Rule 8, sizes and layers | Sizes yes in new code; layers, the ones in §23.2 |
| Rule 9, lists | Stable order and page cap, yes; empty ⇒ `200` with an empty list, like the repo |
| 02 C# | `async` end to end, never `.Result` / `.Wait()`; records and primary constructors, only if the repo uses them |
| 08 Configuration and DI | Yes, with the registration of §23.2 |
| 09, 10 | Yes; the repo's logger. Tests: if the repo has a test project; if not, one is not created without a request |
| 11 Security, 13 Workflow, 14 Agent | Yes, in full |
| 17 OpenAPI contract | Yes, if the API exposes OpenAPI. Errors are declared with the body that `CorpErrorResult` returns, not with `ProblemDetails` |
| 18 Stored procedures | §18.4 to §18.6 and §18.10 yes; §18.7 to §18.9, in what does not name Dapper, `IUnitOfWork` or ADO.NET; §18.1 to §18.3 no (`ICorpDb` is used) |
| 12 Debt | Yes, plus §23.8 |
| checklists | Controller, Handler and Data are replaced by §23.9. In "Structure and C#" the items on layers, on form (§1 or Onion) and on the `Request` / `Response` contract (§1.2, §1.4, §1.5) do not apply: the layers and naming of §23.2 rule. Primary constructors, `record` and the `Async` suffix, only if the repo already uses them (§23.2, §23.6). The other items of that block apply the same. In any other block, an item that names something this reference replaces (mediator or handler, FluentValidation, `ProblemDetails` or `IExceptionHandler`, `IUnitOfWork`, Dapper, `CancellationToken`) is read with its equivalent in this table; when in doubt, this table rules |

### 23.8 Debt that is not copied in MVC

If it appears in the neighboring code, it is not copied into new code or fixed out of scope; it is reported in one line
(same as §12).

- Validation or parsing in the controller (a `string` parameter converted by hand).
- A `catch` that casts the exception to a concrete type to get a code: if it is of another type, the cast fails and hides
  the real error.
- A service that catches everything and returns an error object: the failure goes out with a success status.
- Message of an inner exception in the response (`throw new CorpException(500, e.Message)`).
- SP `resultCode` used as the HTTP status of the `CorpException`.
- `BeginTransactionAsync` inside the `try`; `catch (Exception) { throw; }` that does nothing.
- `.Result` on an asynchronous call; asynchronous call without `await`.
- `new` of a library service instead of injecting it.
- First element of a list (`[0]`) without checking that there is one.
- Controller that inherits `Controller` directly, or with `[AllowAnonymous]`.
- Several classes per file; models duplicated between projects.
- Commented-out code.
- Logging the URL with its query string (rule of §16.6: it applies to any endpoint, not only hubs).

### 23.9 MVC checklist

- [ ] Controller: inherits `CorpController`, action with `RunAsUserAsync` and `CorpResponse<T>` inside
  the `try`, `catch` with `CorpErrorResult(e.InnerException ?? e)` and nothing else, no logic or parsing.
- [ ] Endpoint at least as protected as its neighbors; no `[AllowAnonymous]`.
- [ ] Service with an interface, registered in the repo's registration method; reuses the shared library if it already has the operation.
- [ ] Only SPs with `CorpParameter`; `resultCode != 0` → `CorpException(412, resultMessage)`, with `412` and not the SP's `resultCode`
  as the status; rollback and `throw` on every error.
- [ ] Every asynchronous call with `await`; library service injected, not created with `new`.
- [ ] No `catch` that swallows the error or returns it as success; no `ex.Message` to the client.
- [ ] Mail, notifications and external calls after the commit.
- [ ] List: stable order in the SP and a cap on the page size.
- [ ] SP script versioned where the repo versions them (§18.4).
- [ ] New code within the sizes of §1.3; one class per file.
