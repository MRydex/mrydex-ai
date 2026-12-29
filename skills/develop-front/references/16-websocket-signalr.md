## 16. Real time — WebSocket with SignalR

### Index

- 16.1 When to use real time and which technology
- 16.2 One service per hub, one connection per tab
- 16.3 Build the connection (`HubConnectionBuilder`)
- 16.4 State in signals and zoneless
- 16.5 Lifecycle: start, stop, clean up
- 16.6 Reconnection: state, groups and lost data
- 16.7 Contract with the hub: events, payloads, `invoke` vs `send`
- 16.8 Data by parameter: `resource({ stream })`
- 16.9 Authentication and security
- 16.10 Native WebSocket (backend that is not SignalR)
- 16.11 Manual verification
- 16.12 Anti-patterns

Sources: Angular docs (Resource API, signals, zoneless), ASP.NET Core SignalR docs (JavaScript client,
configuration, security), web.dev and developer.chrome.com (bfcache, Page Lifecycle) and Manfred
Steyer (*streaming resources* with WebSockets).

---

### 16.1 When to use real time and which technology

| Need | Use |
| :--- | :--- |
| The server notifies changes to several users (chat, presence, notifications, boards) with a .NET backend | **SignalR** (`@microsoft/signalr`), team standard |
| Server → client only, no groups or presence, no existing hub | SSE (`EventSource`) or the existing hub if there is one |
| Data that changes little and is not urgent (minutes) | `httpResource` + periodic `reload()`, no socket |
| Notify that there is a new version of the front (deploy) | Service Worker + own check ([10](./10-environment-tooling.md) §10.14), never a hub for that; if there is already a hub, `onreconnected` triggers `verify(true)` |
| Backend that is not SignalR (third-party raw WebSocket) | RxJS `webSocket()` inside the service (§16.10) |

- **Commands over HTTP, notices over the socket.** Anything that validates data or returns `ProblemDetails`
  (create, edit, delete, send a message) goes through `HttpClient`: it inherits the auth, spinner and error
  interceptors ([05](./05-http-interceptors.md)). The hub only pushes events.
- `invoke` on the hub only for operations that belong to the connection: joining or leaving a group,
  marking presence, typing.

### 16.2 One service per hub, one connection per tab

- **One singleton service per hub** (`@Service()` in v22+, `providedIn: 'root'` before), in the feature folder or in `shared/` if
  several features use it ([01](./01-project-structure.md) §1.1). The name says the hub: `ChatHub`,
  `NotificationsHub`, `PresenceHub`.
- **A single connection per hub and per tab.** Never provide the service in the `providers` of a component
  that appears on several screens: each instance opens a new socket and navigating between screens
  reconnects. If the connection only makes sense in one feature, the service starts when entering the route
  and stops when leaving (§16.5), but it is still one. Each open tab is another connection: with many
  users and several tabs each, the server holds a multiple of sockets (tell the back to size for it). Sharing
  a socket between tabs is a separate topic and is not done on your own initiative. A service in the route's
  `providers` is not destroyed on leaving except with `withAutoCleanupInjectors()` in `provideRouter`:
  without that, explicit `stop()`.
- **The component never sees `HubConnection`.** The service exposes read-only signals and methods with
  business names (`joinRoom(id)`), not raw `on` / `invoke`.
- Service over 250 lines ([01](./01-project-structure.md) §1.4): split by domain. Example:
  `chat-hub.ts` holds the connection and `chat-group-events.ts` registers the group events with
  `register(hub)`.

### 16.3 Build the connection (`HubConnectionBuilder`)

```ts
const BASE_MS = 5_000;
const CAP_MS = 30_000;
const FLOOR_MS = 1_000;

/** Full jitter: random between FLOOR_MS and a ceiling that doubles per attempt (5, 10, 20, 30 s). Never 0. */
export function retryDelayMs(attempt: number): number {
  const ceiling = Math.min(CAP_MS, BASE_MS * 2 ** attempt);
  return FLOOR_MS + Math.random() * (ceiling - FLOOR_MS);
}

private _createHub(): HubConnection {
  return new HubConnectionBuilder()
    .withUrl(`${this._settings.apiUrl()}hubs/notifications`, {
      transport: HttpTransportType.WebSockets,
      skipNegotiation: true,                        // valid only with the WebSockets transport
      // validToken() waits for the renewal in progress: never reconnects with an expired token (§16.9)
      accessTokenFactory: () => this._auth.validToken().then((token) => token ?? ''),
    })
    .withAutomaticReconnect({
      // Never gives up. The jitter is proportional to the delay: after a deploy thousands of clients
      // reconnect at the same time, and a fixed 1 s jitter does not spread them.
      nextRetryDelayInMilliseconds: ({ previousRetryCount }) => retryDelayMs(previousRetryCount),
    })
    .withServerTimeout(60_000)                      // >= 2 x the server's KeepAliveInterval
    // .withStatefulReconnect(): only without skipNegotiation (negotiated at /negotiate)
    .configureLogging(environment.production ? LogLevel.Warning : LogLevel.Information)
    .build();
}
```

- **URL from the runtime configuration** (`appsettings.json`, [10](./10-environment-tooling.md) §10.4),
  never hardcoded and never with an environment's host in `environment.*.ts`. Same origin as the API
  (behind the gateway): `/api/hubs/...`. Hub of an embedded microfrontend: relative to the remote's
  prefix (`/chat/hubs/...`), which the shell's proxy resolves ([17](./17-microfrontends.md) §17.5).
- **`transport: WebSockets` + `skipNegotiation: true`** when the gateway and IIS support WebSocket
  (YARP supports it by default; IIS WebSocket Protocol feature installed). Saves the `POST /negotiate`. If a
  long polling fallback is needed, remove both. With `skipNegotiation`, the `connectionId` of
  `onreconnected` arrives `undefined` and does not work with Azure SignalR Service.
- **`withAutomaticReconnect` with its own policy.** The default (0, 2, 10, 30 s) gives up after 4
  attempts and leaves the socket dead. Team rule: the same policy in all hubs. It does not cover the
  first `start()` (§16.5).
- **`withStatefulReconnect()`** (.NET 8+, with `AllowStatefulReconnects` in `MapHub`; negotiated at
  `/negotiate`, so with `skipNegotiation: true` it stays inactive with no warning: pick one): on short
  outages the server resends what was lost. It does not replace the HTTP reload for long outages (§16.6).
- `withServerTimeout` (default 30 s) must be at least double the server's `KeepAliveInterval`
  (default 15 s). If the back raises the keep-alive, raise this value.
- Logging: `Warning` in production. `Information` or `Trace` log URLs with the `access_token`.

### 16.4 State in signals and zoneless

```ts
type StatusHub = 'disconnected' | 'connecting' | 'connected' | 'reconnecting';

private readonly _status = signal<StatusHub>('disconnected');
private readonly _notifications = signal<Notification[]>([]);

readonly status = this._status.asReadonly();
readonly notifications = this._notifications.asReadonly();
readonly unread = computed(() => this._notifications().filter((n) => !n.read).length);
```

- **All state is a private signal exposed with `asReadonly()`.** Never `Subject` /
  `BehaviorSubject` as state (rule 2), never `effect()` to react to an event (rule 1): the
  event handler does `set` / `update` and what is derived goes in `computed()`.
- **Zoneless**: SignalR callbacks run outside any zone and do not schedule change detection.
  Inside a callback, the view finds out through a signal `set` / `update`; assigning a plain field
  (`this.list.push(x)`) does not update it ([09](./09-performance-zoneless.md) §9.1).
- **State in signals, events in lists.** A signal keeps only the last value: two messages in a row
  with a single `set` lose the first. Accumulate in an array with `update`.
- **Bounded lists.** One event per second over a working day is memory with no ceiling. Cut with
  `slice(-N)` in the `update` or paginate the history over HTTP.
- **Immutable**: never mutate the signal's array. And **deduplicate by id**: the server may resend
  (`withStatefulReconnect`) and the HTTP reload (§16.6) brings messages the socket already delivered.

```ts
/** Order of `base`, then the new ones; a repeated id is replaced in place. */
function merge<T extends { id: number }>(base: T[], incoming: T[], max = 200): T[] {
  const byId = new Map(base.map((x) => [x.id, x] as const));
  for (const n of incoming) byId.set(n.id, n);
  return [...byId.values()].slice(-max);
}
```

- **Bursts**: each event is an `update` with a copy of at most `max` elements; being bounded, there is no
  need to batch. If you measure hundreds of events per second, collect them in a buffer and flush them with a
  short `setTimeout` (not `requestAnimationFrame`: it pauses with the tab hidden).

### 16.5 Lifecycle: start, stop, clean up

```ts
private _hub: HubConnection | null = null;
private _queue: Promise<void> = Promise.resolve();
private _manuallyStopped = false; // onclose also runs after stop(): do not reconnect
private _retryTimer?: ReturnType<typeof setTimeout>;
private _failures = 0;               // consecutive attempts without connecting; _onConnected resets it to 0
private readonly _destroyRef = inject(DestroyRef);

constructor() {
  this._stopOnDestroy();
}

private _stopOnDestroy(): void {
  this._destroyRef.onDestroy(() => void this.stop());
}

/** Idempotent: calling twice does not open two connections. */
start(): Promise<void> {
  return this._enqueue(async () => {
    this._manuallyStopped = false;
    this._hub ??= this._createHub();
    if (this._hub.state !== HubConnectionState.Disconnected) return;
    this._registerEvents(this._hub);     // once per hub instance (internal guard)
    this._status.set('connecting');
    try {
      await this._hub.start();
    } catch {
      this._status.set('disconnected');
      this._scheduleRetry();             // withAutomaticReconnect does not cover the first start
      return;
    }
    await this._onConnected(this._hub);  // same routine as onreconnected
  });
}

stop(): Promise<void> {
  return this._enqueue(async () => {
    this._manuallyStopped = true;
    clearTimeout(this._retryTimer);    // a pending retry does not reopen after logout
    await this._hub?.stop();
    this._status.set('disconnected');
  });
}

// Serializes start/stop: a stop during a start in progress fails without the queue.
private _enqueue(step: () => Promise<void>): Promise<void> {
  this._queue = this._queue.then(step, step);
  return this._queue;
}

private _scheduleRetry(): void {
  clearTimeout(this._retryTimer);
  this._retryTimer = setTimeout(() => {
    if (!this._manuallyStopped) void this.start();
  }, retryDelayMs(this._failures++));        // same policy as withAutomaticReconnect (§16.3)
}
```

- **Who starts**: the route or the layout of the feature that needs it (the chat layout calls `start()`), or the login if the hub is global. **Who stops**: logout (always: the socket carries
  the previous user's identity; also empty `_rooms`, which `pagehide` does keep) and leaving the
  feature if the connection belongs to that feature.
- **`joinRoom` / `leaveRoom`** update `_rooms` before the `invoke` and only invoke with the hub in
  `Connected`; otherwise the room stays recorded and `_onConnected` joins it on connecting. Both go through `_enqueue`
  (§16.6): joining and leaving the same room in a burst runs in the order of the calls.
- **The scheduled retry checks `_manuallyStopped`** before calling `start()`, and `stop()` cancels
  the pending timer. Otherwise, a retry after logout reopens the socket with no user (endless 401).
- **`hub.on` only once per hub instance.** Registering on every `start()` duplicates the handlers
  and each event is processed N times.
- **`window` listeners with `AbortController`** (`{ signal: this._abort.signal }`) and `abort()` in
  `onDestroy`.
- **bfcache**: `pagehide` → `stop()`; `pageshow` with `event.persisted` → `start()` if there is a session.
  Never `hub.stop()` directly: `onclose` would take it as an outage and retry. An open WebSocket
  still takes the page out of the bfcache in some browsers. With an idempotent `start()`,
  listening to several events does not open two connections.
- **Never `unload`**: it takes the page out of the bfcache. `beforeunload` only while there are unsaved changes.
- Announce leaving in `pagehide` with `send` (it does not wait for a response), not `invoke`. It may not arrive: the
  reliable leave notice is the server's `OnDisconnectedAsync`. Without a hub, the same notice goes over HTTP with
  `keepalive` ([05](./05-http-interceptors.md) §5.3.2).
- Frozen tab (Page Lifecycle): `freeze` → `stop()`, `resume` → `start()` if there is a session.
- **Connectivity**: `online` event → `start()` right away if there is a session, without waiting for the next backoff
  (speeds up the scheduled retry; during `Reconnecting` it does nothing).
- Presence: use `visibilitychange` (`document.visibilityState`), not `blur` / `focus`. `blur` fires
  when switching to another window with the page still visible and marks absent someone who is still looking.

### 16.6 Reconnection: state, groups and lost data

```ts
private readonly _rooms = new Set<number>();   // joinRoom / leaveRoom keep it
private _registeredEvents = false;

private _registerEvents(hub: HubConnection): void {
  if (this._registeredEvents) return;
  this._registeredEvents = true;
  hub.onreconnecting(() => this._status.set('reconnecting'));
  hub.onreconnected(() => void this._onConnected(hub));
  hub.onclose(() => {
    this._status.set('disconnected');
    if (!this._manuallyStopped) this._scheduleRetry();      // the server closed; logout does not reconnect
  });
  // hub.on(...) for each event (§16.7)
}

// New connection (start or reconnection): the server forgot the groups.
private async _onConnected(hub: HubConnection): Promise<void> {
  this._status.set('connected');
  this._failures = 0;
  // allSettled: a room that fails does not leave the rest unreloaded
  await Promise.allSettled([...this._rooms].map((id) => hub.invoke(HubMethods.JOIN, id)));
  void this._refresh();              // what was emitted during the outage does not arrive
}

// Merges, does not replace: what the socket delivered while the GET was running is kept and not duplicated.
private async _refresh(): Promise<void> {
  try {
    const raw = await firstValueFrom(this._http.get<unknown[]>(`${this._settings.apiUrl()}notifications`));
    const server = raw.map(parseNotification).filter((n): n is Notification => n !== null);
    this._notifications.update((current) => merge(server, current));       // §16.4
  } catch {
    // no network yet: the next reconnection or the next event fixes it
  }
}

joinRoom(id: number): Promise<void> {
  this._rooms.add(id);
  return this._enqueue(() => this._invokeRoom(HubMethods.JOIN, id));
}

leaveRoom(id: number): Promise<void> {
  this._rooms.delete(id);
  return this._enqueue(() => this._invokeRoom(HubMethods.LEAVE, id));
}

private async _invokeRoom(method: string, id: number): Promise<void> {
  if (this._hub?.state === HubConnectionState.Connected) await this._hub.invoke(method, id);
}
```

- **Reconnecting = new connection** (new `connectionId`). The server forgot the groups: join
  each one again from the service's state (`_rooms`).
- **What happened during the outage was lost.** On reconnecting, bring it over HTTP and **merge it** with what
  is already there. Not `resource.reload()` nor `set` with the response: replacing discards the events that
  arrived while the GET was running. With `withStatefulReconnect` the server also resends messages: that is
  why `merge` deduplicates by id.
- **Joining and leaving a room go through the queue (`_enqueue`).** If the "leave" ran outside it, in A, B, A
  (quick room switch) the "leave" of the first A would arrive after the "join" of the second and would leave
  the user out of A. In the queue, the order of the calls is the order on the server and `_rooms` stays right.
  If two consumers use the same room at once, a count per room is needed.
- **Connection-state UI** with `@switch (hub.status())`, in an `aria-live="polite"` region
  ([12](./12-html5-semantics-seo.md) §12.6). Show "reconnecting" and a "retry" button; "reconnected"
  for a few seconds and then it disappears. Never a spinner that blocks the screen.

```html
<p class="connection-status" aria-live="polite">
  @switch (hub.status()) {
    @case ('reconnecting') { Reconectando… }
    @case ('disconnected') {
      Sin conexión. <button type="button" (click)="hub.start()">Reintentar</button>
    }
    @default {}
  }
</p>
```

### 16.7 Contract with the hub: events, payloads, `invoke` vs `send`

```ts
// 1:1 with the backend's INotificationsClient (typed hub). Change both sides.
export const NotificationEvents = {
  NEW: 'NewNotification',
  READ: 'NotificationRead',
} as const;

hub.on(NotificationEvents.NEW, (raw: unknown) => {
  const notification = parseNotification(raw);     // mapper: guard + ISO string -> Date
  if (!notification) return;                       // invalid payload: discarded, does not break
  this._notifications.update((l) => merge(l, [notification]));       // dedupe by id (§16.4)
});
```

- **Event and method names in an `as const` object**, never loose strings. SignalR does not warn
  if the name does not match: the event simply does not arrive.
- **Payload as `unknown` + parser**, like a Response from the back
  ([02](./02-typescript-signals.md), Request / Response mapping). The socket is external input: validate
  the shape before using it.
- **`invoke`** when the response is needed or you need to know if it failed (joining a group). **`send`** when
  not (announcing leaving in `pagehide`, typing). Wrap `invoke` errors in `try/catch`: the hub returns
  `HubException`, not `ProblemDetails`.
- Dates in ISO 8601 UTC, same as the API ([10](./10-environment-tooling.md) §10.3).

### 16.8 Data by parameter: `resource({ stream })`

When the component needs a stream tied to a parameter (room, order), the service exposes
`listen()`, which returns the unsubscribe function, and the component builds a resource with `stream`. The
`abortSignal` fires when `params` changes, on `reload()` and when the component is destroyed: that is where it
unsubscribes. When `params` becomes `undefined` it does not fire: the previous stream keeps listening until the
next value or destruction, so do not use `undefined` to "pause" a stream.

```ts
// service
listen<T>(event: string, parse: (raw: unknown) => T | null, handler: (x: T) => void): () => void {
  const fn = (raw: unknown): void => {
    const x = parse(raw);
    if (x) handler(x);
  };
  const hub = (this._hub ??= this._createHub());  // on() is valid before start()
  hub.on(event, fn);
  return () => hub.off(event, fn);
}

// component
protected readonly messages = resource({
  params: () => this.roomId(),
  stream: async ({ params, abortSignal }) => {
    const items = signal<ResourceStreamItem<Message[]>>({ value: [] });
    const unsubscribe = this._chat.listen(ChatEvents.MESSAGE, parseMessage, (m) => {
      if (m.roomId === params) items.update((i) => ('value' in i ? { value: merge(i.value, [m]) } : i));
    });
    // Before the await: if the room changes during joinRoom, the leave still runs.
    const join = this._chat.joinRoom(params);
    abortSignal.addEventListener(
      'abort',
      () => {
        unsubscribe();
        // leaveRoom goes through the same queue as joinRoom: it runs after the join and before the
        // join of the next room. A late `join.then(leave)` would overwrite when joining the same room again.
        void this._chat.leaveRoom(params).catch(() => {});
      },
      { once: true },
    );
    await join;
    return items;
  },
});
```

- Handler registered from a consumer that gets destroyed = **`off` mandatory**. The hub outlives
  the component.
- If the data is global (the user's notifications), no resource is needed: the service's signal
  is enough.
### 16.9 Authentication and security

- **Identity only from the token.** `accessTokenFactory` returns the in-memory token
  ([15](./15-security.md) §15.5). It is called on every connection and reconnection: always return the
  current token, never one captured at build time. It can return `string | Promise<string>`: use
  `validToken()` of `Auth` ([15](./15-security.md) §15.5.3), which waits for the renewal in progress. Reading
  the signal synchronously reconnects with an expired token and gives 401 on every attempt.
- Hub of an embedded remote: the token comes from the auth service of the shared library (singleton in
  `shared`), the same one the shell's interceptor uses. Without a shared library, from a
  `getToken` input that the shell passes ([17](./17-microfrontends.md) §17.8). With the auth library duplicated, the widget
  fails on creation (`NG0201`) or connects without a token ([17](./17-microfrontends.md) §17.13).
- **Never `?username=` / `?userId=` as identity.** Anyone can open the console and connect as
  someone else. If an existing hub does it, do not copy it into new code and report it.
- The browser does not allow headers on WebSocket: SignalR sends the token in `?access_token=`. The back
  reads it only for the hub route, and **neither the gateway nor IIS log the query string**. If the
  connection fails with `404.15` in IIS, the token exceeded the query string limit: raise
  `maxQueryString` ([10](./10-environment-tooling.md) §10.2).
- **CORS does not protect a WebSocket.** The back validates the handshake's `Origin` header (cross-site
  WebSocket hijacking) in addition to the CORS policy of the `negotiate`.
- `wss://` always (same HTTPS origin). Never `ws://` outside localhost.
- Messages with user text: `{{ }}` interpolation, never `[innerHTML]` without sanitizing
  ([15](./15-security.md) §15.3).
- Red Team review: the socket is one more API (OWASP API Top 10). Go deeper with
  `offensive-api-security` (WebSocket section: cross-site WebSocket hijacking, origin, message
  injection).

### 16.10 Native WebSocket (backend that is not SignalR)

Only if the server is not SignalR. Use `webSocket()` from `rxjs/webSocket` inside the service and
bring it to a signal with `rxResource` (RxJS only as a stream, rule 2):

```ts
private readonly _settings = inject(AppSettings);
private readonly _http = inject(HttpClient);
private readonly _status = signal<'connecting' | 'connected' | 'reconnecting'>('connecting');
readonly status = this._status.asReadonly(); // the connection indicator reads this signal

private readonly _socket = webSocket<unknown>({
  url: this._settings.quotesWsUrl(),
  // invalid JSON does not cut the connection: null arrives and parseQuote discards it
  deserializer: ({ data }) => { try { return JSON.parse(data); } catch { return null; } },
  openObserver: { next: () => this._status.set('connected') },
  // also runs on unsubscribe (destroy, reload): the status is only shown while the view lives
  closeObserver: { next: () => this._status.set('reconnecting') },
});

readonly quotes = rxResource({
  stream: () =>
    // defer: each (re)connection requests the snapshot again over HTTP (as §16.6) besides opening the socket.
    // The snapshot goes through the same scan, which dedupes by id what the socket already delivered.
    defer(() =>
      merge(
        this._http.get<unknown[]>(`${this._settings.apiUrl()}quotes`).pipe(mergeMap((l) => l)),
        this._socket,
      ),
    ).pipe(
      map(parseQuote),
      filter((c): c is Quote => c !== null),
      // retry before scan: reconnecting does not empty the list. Same jitter as §16.3 (retryDelayMs).
      retry({ delay: (_, attempt) => timer(retryDelayMs(attempt - 1)), resetOnSuccess: true }),
      // Clean server close: the subject completes without error and retry does not act; repeat reconnects anyway
      repeat({ delay: () => timer(retryDelayMs(0)) }),
      scan((acc, c) => merge(acc, [c], 100), [] as Quote[]),
    ),
  defaultValue: [],
});
```

- Never `new WebSocket(...)` in the constructor with a fixed URL and `onmessage` + `JSON.parse` without
  validating: no reconnection, no validation, no unsubscribe. In a reconnection or message bug, moving to
  `webSocket()` fixes the root cause (§11.7), it does not widen the scope. In a request that does not touch the
  connection, do not migrate on your own initiative: add what was asked and propose the migration in one line.
- Sending: `this._socket.next(msg)` with the socket closed is buffered and goes out on reconnecting. Only
  send with `_status()` at `connected`; what the server needs on connecting (identify, join
  groups) goes in `openObserver`, which also runs on every reconnection.
- Lists that grow with each message (chat, feed): stable id on receipt, list isolated in a child and
  bounded window only if the user accepts it (§9.9.1).
- `scan` is not emptied on reconnecting: if the list has to be emptied (logout, user change),
  `params: () => this._user()` in the `rxResource`: if it changes, the stream restarts and `scan` starts empty.

### 16.11 Manual verification

No test files ([08](./08-sin-tests.md)), but tested. Before declaring done:

1. DevTools → Network → WS: a single connection per hub, also when navigating between screens.
2. Network on *Offline* for 40 s and back: "reconnecting" state, reconnects, rejoins the groups and
   reloads what was lost.
3. Shut down the backend: retries with backoff without giving up; when it returns, reconnects on its own.
4. Logout: the socket closes and does not reconnect on its own. Login with another user: new connection with the new identity.
5. Two tabs and two users: the event reaches whoever it belongs to and no one else.
6. Go to another page and come back with "back" (bfcache): reconnects.
7. Invalid payload from the back (or a mock): discarded without breaking the view.

With native WebSocket (§16.10), steps 1, 2, 3, 6 and 7 apply, without groups or hub.

Without a browser (agent with no browser): Node script with `rxjs` against a server mock for
steps 2, 3 and 7, and the report says which steps were left untested (§11.3).

### 16.12 Anti-patterns

| Anti-pattern | Instead |
| :--- | :--- |
| Hub service in the `providers` of a repeated component | Singleton (`@Service()` in v22+, `providedIn: 'root'` before), one connection per tab |
| Default `withAutomaticReconnect()` | Own policy that never gives up, with jitter (§16.3) |
| `hub.on` on every `start()` | Register once per hub instance |
| Component handler without `off` | `listen()` returns the unsubscribe (§16.8) |
| `Subject` / `effect()` for events | `signal.update` in the handler + `computed()` |
| Identity through `?username=` | Token in `accessTokenFactory`, identity from claims in the back |
| Hub URL hardcoded per environment | Runtime config, same origin |
| Reconnecting without rejoining groups or reloading | `onreconnected`: groups + HTTP reload merged by id (§16.6) |
| Leaving a room outside the queue, or a reload that replaces the list | `_enqueue` for joining / leaving; `merge` by id |
| `blur` / `focus` for presence, `unload` to leave | `visibilitychange`, `pagehide` / `pageshow` |
| Commands with validation through `invoke` | `HttpClient` (interceptors, `ProblemDetails`) |
