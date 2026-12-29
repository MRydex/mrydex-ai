## 16. Real time — SignalR hubs

Hubs, authentication, groups, gateway and deployment. Read when creating or touching a hub. Front counterpart:
skill `develop-front` §16.
Source: ASP.NET Core SignalR docs (security, configuration, scaling, hosting).

Index: [16.1](#161-when-to-use-a-hub) When to use a hub ·
[16.2](#162-typed-thin-hub) Typed, thin hub ·
[16.3](#163-publishing-from-a-handler) Publishing from a handler ·
[16.4](#164-authentication-and-identity) Authentication and identity ·
[16.5](#165-configuration) Configuration ·
[16.6](#166-gateway-iis-and-scaling) Gateway, IIS and scaling ·
[16.7](#167-tests) Tests ·
[16.8](#168-anti-patterns) Anti-patterns.

### 16.1 When to use a hub

- Server that notifies several clients (chat, presence, notifications, boards): **SignalR**.
- Server to client only, with no groups or presence: `TypedResults.ServerSentEvents` (.NET 10) is enough.
- Announcing a deploy or a new front version is **not** a hub case: the front detects it with a Service
  Worker and on reconnect (front skill §10.14). Contract during the deploy and `426`: §17.12.
- **Commands over HTTP, notifications over the hub.** Creating, editing or sending a message goes through
  controller + handler (validation §6, `ProblemDetails` §7); the handler publishes the event through the hub.
  Hub methods only for the connection: joining or leaving a group, presence, typing.

### 16.2 Typed, thin hub

```csharp
public interface INotificationsClient
{
    Task NewNotification(NotificationResponse notification);
    Task NotificationRead(long id);
}

[Authorize]
public sealed class NotificationsHub(IRoomAuthorization authorization) : Hub<INotificationsClient>
{
    public async Task JoinRoom(long roomId)
    {
        if (Context.UserIdentifier is not { } userId
            || !await authorization.CanViewAsync(userId, roomId, Context.ConnectionAborted))
            throw new HubException(ErrorMessage.Forbidden);

        await Groups.AddToGroupAsync(Context.ConnectionId, RoomGroup(roomId), Context.ConnectionAborted);
    }

    private static string RoomGroup(long roomId) => $"room:{roomId}";
}
```

- **Always `Hub<TClient>`** with an interface: event names come from the methods and the compiler checks
  them. The front mirrors them 1:1 in an `as const` object; changing a name is a contract change on both
  sides.
- **Thin hub**: no SQL or business rules. Delegate to Application services.
- **No state in fields**: the hub is transient (one instance per invocation). Connection state goes in a
  singleton service (`IConnectionTracker`).
- Payloads: `*Response` records (§7), never entities. Dates in UTC ISO 8601 (§2).
- `CancellationToken`: `Context.ConnectionAborted` in hub methods.

### 16.3 Publishing from a handler

```csharp
// Application: abstraction, no reference to SignalR
public interface INotifier
{
    Task NotifyAsync(string userId, NotificationResponse notification, CancellationToken cancellationToken);
}

// Api (the hub lives there): implementation with a typed IHubContext
internal sealed class SignalRNotifier(IHubContext<NotificationsHub, INotificationsClient> hub) : INotifier
{
    // Clients.User(...) does not accept CancellationToken: the token is kept for work before sending
    public Task NotifyAsync(string userId, NotificationResponse notification, CancellationToken cancellationToken) =>
        hub.Clients.User(userId).NewNotification(notification);
}
```

- Application does not reference `Microsoft.AspNetCore.SignalR` (§1.4). The handler depends on `INotifier`.
- Publish **after** committing the transaction (`UnitOfWork` §5): if you publish first and the commit fails,
  the client sees a change that does not exist.
- If the process dies between the commit and the publish, the event is lost. If the client recovers it by itself (asks for the state again on reconnect), that is enough. If it cannot be lost, use an **outbox**: the handler inserts an event row in the same transaction as the change and a `BackgroundService` reads it, publishes through the hub and marks it as sent (take the rows atomically with two instances: [08](./08-configuration-di-secrets.md)). Events may arrive duplicated: the client treats them as idempotent.
- `Clients.User(id)` for one user (all their tabs), `Clients.Group(...)` for a room. `Clients.All`
  only if the event is for everyone connected and any of them may see the full payload; never
  with one user's data.

### 16.4 Authentication and identity

```csharp
options.Events = new JwtBearerEvents
{
    OnMessageReceived = context =>
    {
        var token = context.Request.Query["access_token"];
        if (!string.IsNullOrEmpty(token) && context.HttpContext.Request.Path.StartsWithSegments("/api/hubs"))
            context.Token = token;
        return Task.CompletedTask;
    },
};

app.MapHub<NotificationsHub>("/api/hubs/notifications", o => o.CloseOnAuthenticationExpiration = true);
```

- Repo with no authentication configured: the hub follows the §11.2 rule (explicit `[AllowAnonymous]` and a
  blocking pending item in the report), not an `[Authorize]` with no scheme.
- **`[Authorize]` on every hub.** The browser does not send headers on WebSocket: the token arrives in
  `?access_token=` and is read only for the hubs route.
- The scheme validates issuer, audience and expiration (§11.2). Hub used by an embedded microfrontend:
  the token of the app that embeds it arrives, and the audience of that token goes in `ValidAudiences`.
- **Identity only from claims** (`Context.UserIdentifier` via `IUserIdProvider` with
  `NameIdentifier`). **Never** `Query["username"]` / `Query["userId"]` as identity: anyone
  connects as someone else.
- `CloseOnAuthenticationExpiration = true`: the connection closes when the token expires; the client
  reconnects with a new one.
- **Authorize every `UnirseA...`** against the database (BOLA, OWASP API1): being authenticated does not give access to
  any group.
- `ValidateTokenFilter` and `[RoleAuthorization]` (§3) are MVC filters: they do not run on hubs. The token is
  validated with the authentication scheme above; roles per hub or method with
  `[Authorize(Roles = Roles.X)]` or `[Authorize(Policy = ...)]`.

### 16.5 Configuration

```csharp
services.AddSignalR(o =>
{
    o.KeepAliveInterval = TimeSpan.FromSeconds(15);
    o.ClientTimeoutInterval = TimeSpan.FromSeconds(30);       // >= 2 x client keep-alive
    o.MaximumReceiveMessageSize = 32 * 1024;                  // default; do not raise without a reason
    o.EnableDetailedErrors = env.IsDevelopment();
});
```

- Values from validated Options (§8).
- The client's `serverTimeout` must be at least twice the `KeepAliveInterval`. Changing one =
  tell the front.
- `EnableDetailedErrors` only in Development: in production it exposes exceptions to the client.
- Errors for the client: `HubException` with a generic message. Error logging in an `IHubFilter`
  (`SignalRExceptionFilter`), with `ICorpLoggerHandler` (§10).
- Hub CORS: explicit origins + `AllowCredentials()` (§11.2). Never `SetIsOriginAllowed(_ => true)`.
- **CORS does not protect the WebSocket**: the browser does not apply it to the handshake. Validate the `Origin` header
  against the same origins with `app.UseWebSockets(new WebSocketOptions { AllowedOrigins = { ... } })` (exact comparison:
  `https://host[:port]`, no trailing slash)
  before `MapHub` (403 if it does not match; cross-site WebSocket hijacking).
- Short drops without losing messages: `o.AllowStatefulReconnects = true` in `MapHub` (.NET 8+) and
  `withStatefulReconnect()` on the client. It is negotiated in `/negotiate`: it does not work if the client uses
  `skipNegotiation`. Only if needed and with the patched runtime: CVE-2026-56170 (DoS) affects the hubs that
  enable it (§11.8).
- MessagePack protocol: only if the repo already uses it, with the package at the patched version (CVE-2026-45591, §11.8) and
  `MessagePack`, which arrives transitively, at 2.5.303 or 3.1.9 (CVE-2026-92707; `dotnet list package --include-transitive`).
  With that protocol no reachable hub method receives `object` or a DTO with `object` members: about 31.5 KiB of
  input reserve about 114.7 MiB on deserialization.

  ```csharp
  // DON'T
  public Task Send(object payload) => Clients.All.Receive(payload);

  // DO
  public sealed record MessageRequest(Guid RoomId, string Text);
  public Task Send(MessageRequest request) => Clients.Group(request.RoomId.ToString()).Receive(request);
  ```

### 16.6 Gateway, IIS and scaling

- **YARP**: proxies WebSocket by default (`UseWebSockets()` is not needed); route `/api/hubs/{**catch-all}` to
  the backend. Cluster `ActivityTimeout` greater than the keep-alive.
- **Never log `QueryString`** in a gateway or middleware: it carries the `access_token`. Log only `Path`.
  ASP.NET Core logs the full URL at `Information`: category `Microsoft.AspNetCore.Hosting` at
  `Warning`, or filter `access_token`. IIS: remove the `URI Query` field (`cs-uri-query`) from the site's W3C log.
- Middleware that reads or replaces the response body: exclude `/api/hubs` (it breaks streaming).
- IIS: the **WebSocket Protocol** feature installed on the server. Without it, it falls back to long polling or fails if
  the client uses `skipNegotiation`.
- IIS: the `access_token` goes in the query and a JWT with many claims exceeds the default limit of
  `maxQueryString` (2048 bytes): IIS drops the connection with `404.15`. Raise it in the site's `web.config`:

  ```xml
  <system.webServer>
    <security>
      <requestFiltering>
        <requestLimits maxQueryString="32768" maxUrl="32768" />
      </requestFiltering>
    </security>
  </system.webServer>
  ```

  This raises only the allowed size: the log still has no `cs-uri-query`.
- More than one backend instance: the in-memory `IConnectionTracker` stops working. Use a backplane
  (Redis) or Azure SignalR Service (requires `/negotiate`: the front removes `skipNegotiation`), and sticky sessions if the client negotiates. Decide before scaling. Redis backplane: runtime and `Microsoft.AspNetCore.SignalR.StackExchangeRedis` package, both patched (CVE-2026-114147, §11.8).
- `MaximumParallelInvocationsPerClient` at 1 (default) and rate limiting on `UnirseA...` if it can be
  abused.

### 16.7 Tests

- Hub methods with xUnit + Moq: mock `IHubCallerClients<TClient>`, `IGroupManager` and
  `HubCallerContext`; verify `AddToGroupAsync` and that an unauthorized call throws `HubException`.
- Publisher with `IHubContext<THub, TClient>`: mock `IHubClients<TClient>` (`.All`, `.User(...)`, `.Group(...)`).
  If the class is `internal`, `<InternalsVisibleTo Include="<X>.UnitTest" />` also in the Api `.csproj`.
- `INotifier` mocked in handler tests: verify that it publishes only after the commit.
- Manual verification with the front (frontend skill §16.11): reconnection, logout, two users.

### 16.8 Anti-patterns

| Anti-pattern | Instead |
| :--- | :--- |
| `[AllowAnonymous]` + `?username=` as identity | `[Authorize]`, token in `access_token`, claims |
| Untyped `Hub`, `SendAsync("Name", ...)` with strings | `Hub<TClient>` |
| Hub method with an `object` parameter (or DTO with `object` members) and MessagePack protocol | Typed `record` (§16.5) |
| Business logic or SQL in the hub | Application service |
| Command with validation as a hub method | Controller + handler; the handler publishes |
| Publishing before the commit | Publish after `UnitOfWork` |
| `JoinRoom` without authorizing against the database | Per-room check (BOLA) |
| CORS any origin + credentials | Explicit origins from config |
| Gateway that logs `Path + QueryString` | `Path` only |
| In-memory tracker with several instances | Backplane / Azure SignalR |
