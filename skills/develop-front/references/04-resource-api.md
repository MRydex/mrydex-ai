## 4. Async data — Resource API (`httpResource` / `rxResource` / `resource`)

Index: [4.1](#41-when-to-use-each) When to use each · [4.2](#42-states-and-members-of-the-resource) States and members ·
[4.3](#43-httpresource--reactive-get-by-url) `httpResource` · [4.4](#44-rxresource--wrapping-a-service-observable-params--stream) `rxResource` ·
[4.5](#45-conditional-fetch-undefined--idle) Conditional fetch · [4.6](#46-deriving--mapping-the-value-with-computed) Deriving with `computed` ·
[4.7](#47-in-the-template) In the template · [4.8](#48-migration-from-subject--switchmap--rxresource) Migration from `Subject` ·
[4.9](#49-golden-rules-of-resource) Golden rules · [4.10](#410-composing-resources-snapshot--resourcefromsnapshots) Composition with `snapshot` ·
[4.11](#411-resource--custom-loader-no-http-and-cancellation-with-abortsignal) Custom `resource()` and cancellation ·
[4.12](#412-mutations-httpclient--reloadupdate-never-a-resource-for-writing) Mutations · [4.13](#413-params-debounce) Debounce of `params` ·
[4.14](#414-polling-a-long-job-export-import-report) Polling a long job

The **Resource API is stable since Angular 22** (`resource`, `rxResource`, `httpResource`). It is the
**only** accepted way to bring async reads into the signals model: a resource takes an
**input signal (params)**, runs a **loader** when that signal changes, **automatically cancels**
the previous in-flight request (same effect as `switchMap`, but without hand-written streams) and
exposes the result as state signals. API differences by version: §20.8.

### 4.1 When to use each

| Case                                            | Recommended API                       |
|-------------------------------------------------|---------------------------------------|
| Simple reactive GET (by URL)                    | `httpResource()`                      |
| GET with reactive method/headers/body/params    | `httpResource()` in object form       |
| Your service already returns an `Observable`    | `rxResource()` (`params` + `stream`)  |
| Data the route loads before the component (ex resolver) | `resources` in the `Route` + `nonBlocking()` for the secondary ([09](./09-performance-zoneless.md) §9.6.2) |
| Custom fetch logic (non-HTTP, e.g. IndexedDB)   | `resource()` (async `loader`, §4.11)  |
| **POST / PUT / DELETE / PATCH (mutations)**     | **`HttpClient` directly**, NOT resource (§4.12) |

> `httpResource` and `rxResource` use `HttpClient` underneath ⇒ they **automatically inherit the
> interceptors** (spinner, errors, auth). This is key: the spinner and the global error handling
> of [05-http-interceptors.md](./05-http-interceptors.md) cover the resources **without** wiring anything per resource.

### 4.2 States and members of the resource

| Member           | Type                          | What for                                                                    |
|------------------|--------------------------------|-----------------------------------------------------------------------------|
| `isLoading()`    | `Signal<boolean>`              | A request is in flight (`loading` or `reloading`).                          |
| `error()`        | `Signal<Error \| undefined>`   | Error of the last load. In `httpResource` it is usually an `HttpErrorResponse` (subclass of `Error`); in `resource`/`rxResource` it is whatever the `loader`/`stream` throws. |
| `value()`        | `Signal<T>`                    | The value. **Throws** if the resource is in error → read after `hasValue()`. |
| `hasValue()`     | `Signal<boolean>`              | Safe guard before `value()`. It also acts as a *type guard* (`this is ResourceRef<Exclude<T, undefined>>`). |
| `status()`       | `Signal<ResourceStatus>`       | `'idle' \| 'loading' \| 'reloading' \| 'resolved' \| 'error' \| 'local'`.   |
| `snapshot()`     | `Signal<ResourceSnapshot<T>>`  | Full state (status + value/error) as an object, for composition (§4.10).    |
| `reload()`       | `() => boolean`                | Re-runs the loader manually. Returns `false` if there was no valid request to reload (e.g. the resource is `idle`). |
| `set(value)`     | `(value: T) => void`           | Sets the value **locally**, without going through the loader. The resource goes to `status() === 'local'`. |
| `update(fn)`     | `(updater: (value: T) => T) => void` | Same as `set`, but from the previous value (local update after a mutation, §4.12). |

`defaultValue` keeps the component from seeing `undefined` at startup:

```ts
readonly flights = httpResource<Flight[]>(() => `${environment.API_URL}flight`, { defaultValue: [] });
```

### 4.3 `httpResource` — reactive GET by URL

```ts
export class UserDetail {
  readonly userId = input.required<number>();

  // Reactive: when userId() changes, it re-fetches and the previous request is canceled.
  protected readonly user = httpResource<User>(() => `${environment.API_URL}users/${this.userId()}`);
}
```

**Object** form (reactive method, headers, body or params):

```ts
protected readonly results = httpResource<Result[]>(() => ({
  url: `${environment.API_URL}search`,
  method: 'POST',
  body: { query: this.query(), page: this.page() },
}));
```

**Since v22.3**: HTTP method `QUERY` (RFC 10008, June
2026). It is a read like `GET` (safe, idempotent, cacheable) that carries the filters in the body: it replaces the
search `POST` above when the filters do not fit in the URL. In the service, `this._http.query<Result[]>(url,
filtros)`; in `httpResource`, `method: 'QUERY'` (with `body`; it compiles in 22.3.0, untested against a backend).
Use it only if all three hold:

- the installed `@angular/common` has `HttpClient.query()` (otherwise it does not compile);
- the backend already exposes that endpoint with `QUERY` (in .NET 10 there is no `[HttpQuery]` and it does not show up in the OpenAPI: agree
  it with the back, do not assume it);
- IIS, the proxy and CORS let it through: `QUERY` triggers a preflight and needs `Access-Control-Allow-Methods: QUERY`.

If any is missing, keep using `GET` + query params, or `POST` if the filters do not fit in the URL.

**Response parsing.** By default `httpResource` parses the response as **JSON**. For other
formats there are the variants `httpResource.text()`, `httpResource.blob()` and
`httpResource.arrayBuffer()`, with the same signature (`url`/`request`, `options`):

```ts
protected readonly reportCsv = httpResource.text(() => `${environment.API_URL}reports/export`);
protected readonly avatar = httpResource.blob(() => `${environment.API_URL}users/${this.userId()}/photo`);
```

**Options (`HttpResourceOptions`)**:

| Option        | What for                                                                              |
|---------------|-----------------------------------------------------------------------------------------|
| `parse`       | Transforms/validates the `raw` before exposing it (Zod/Valibot, or mapping `Response`→model).        |
| `defaultValue`| Value while `idle`/`loading`, instead of `undefined`.                                   |
| `equal`       | Custom equality function: avoids recomputing `computed()`/re-rendering if the new value is "equal" to the previous one (useful with large arrays/objects). |
| `injector`    | Explicit injector if the resource is created outside an injection context.              |
| `debugName`   | Name visible in Angular DevTools.                                                         |

```ts
readonly user = httpResource<User>(
  () => `${environment.API_URL}users/${this.userId()}`,
  { parse: userSchema.parse },
);
```

### 4.4 `rxResource` — wrapping a service `Observable` (`params` + `stream`)

When the service already returns an `Observable` (the norm with `HttpClient`), `rxResource` is the
best fit: `params` declares **what is observed** and `stream` produces the Observable. When the params change →
it cancels the previous request and fires a new one. **It replaces the `Subject` + `switchMap` +
`subscribe`/`unsubscribe` pattern.**

```ts
@Service()
export class Items {
  private readonly _http = inject(HttpClient);
  private readonly _GET_ITEMS = `${environment.API_URL}items`;

  // Reactive input: the selected "tray" / filter.
  private readonly _data = signal<string | undefined>(undefined);

  readonly itemsResource = rxResource({
    params: () => ({ data: 0 }),
    stream: ({ params }) =>
      this._http
        .get<ApiResponse<ItemResponse[]>>(`${this._GET_ITEMS}/${params.data}`)
        .pipe(map((res) => res.data ?? [])),
  });

  // CONDITIONAL fetch: if there is no data, params returns undefined ⇒ the loader does NOT run (idle).
  readonly itemsResourceSearch = rxResource({
    params: () => {
      const data = this._data();
      return data ? { data } : undefined;      // undefined => idle
    },
    stream: ({ params }) =>
      this._http
        .get<ApiResponse<ItemResponse[]>>(`${this._GET_ITEMS}/${params.data}`)
        .pipe(map((res) => res.data ?? [])),
  });

  search(data: string): void { this._data.set(data); }
}
```

> **Frequent mistake**: forgetting to **invoke** the signal inside `params` (writing
> `this._data` instead of `this._data()`). Without the invocation there is no reactive dependency and the resource
> never fires again.

> The `stream` `Observable` **must** emit at least one value or an error before completing. If it
> completes without emitting anything (e.g. `catchError(() => EMPTY)`), Angular throws `NG0991`
> (`RESOURCE_COMPLETED_BEFORE_PRODUCING_VALUE`): it has nothing to show. Let the error propagate
> (`catchError(() => throwError(() => err))`) and handle it with `error()` or with the error interceptor.

> **SSR**: `rxResource`/`resource` accept an `id` (string) to cache the result in the
> `TransferState` and not repeat the request when hydrating in the browser. It must be the same value on
> server and client (e.g. derived from the `userId`, not a `Math.random()`).

### 4.5 Conditional fetch: `undefined` ⇒ `idle`

If the `params` (or the `httpResource` callback) returns `undefined`, the loader **does not run** and the
resource stays `idle`. It is the standard pattern for "do not request until there is a valid value".

```ts
readonly statuses = httpResource(() => {
  const profileId = this.mainSidebar.selectedProfile()?.id;
  if (profileId === 0) return undefined;       // no profile ⇒ idle (does not hit)
  return `${environment.API_URL}Items/GetStatuses/${profileId}`;
}, {
  parse: (raw) => (raw as ApiResponse<StatusResponse[]>).data ?? [],   // envelope ⇒ unwrapped here (§2.11)
});
```

**Resource that depends on another resource** (v22+): `chain()`, which arrives in the context of `params` and
of the `httpResource` callback. It returns the other resource's value only once it has resolved and, otherwise,
passes its state to this one: `idle` ⇒ `idle`, loading ⇒ `loading` (no request), error ⇒ `error()` with
`ResourceDependencyError`. It replaces reading `other.value()` by hand and returning `undefined`, which leaves the
dependent in `idle` while the other loads and does not propagate its error.

```ts
readonly user = httpResource<User>(() => `${environment.API_URL}users/me`);

readonly orders = httpResource<Order[]>(
  ({ chain }) => {
    const user = chain(this.user); // only returns when `user` has already resolved
    return user ? `${environment.API_URL}users/${user.id}/orders` : undefined;
  },
  { defaultValue: [] },
);
```

The `usuario ?` is not redundant: without `defaultValue`, the type of `value()` includes `undefined` and `chain()` keeps
it. If the data already comes in the same response, do not chain: a single request.

In the `resources` of a route ([09](./09-performance-zoneless.md) §9.6), a child route chains with the
resource of an ancestor route the same way, taking it from `ctx.resources()`. It comes typed as
`Resource<unknown>`, so it is cast; and it is read inside `params` or the callback, not in the body of
`resources`, because the ancestor may still be initializing:

```ts
resources: (ctx) => ({
  orders: httpResource<Order[]>(({ chain }) => {
    const user = chain(ctx.resources()['user'] as Resource<User>);
    return user ? `${environment.API_URL}users/${user.id}/orders` : undefined;
  }),
}),
```

### 4.6 Deriving / mapping the `value()` with `computed`

To transform the response (map `Response`→model, filter, sort) use a `computed` that
reads `value()` with `?.` and a fallback, in the feature's service. **Never an `effect`.** When to
map and with which names: §2.11.

```ts
// ✅ GOOD — mapping derived from the resource (single source of truth); toItem lives in items-mappers.ts
readonly items = computed<Item[]>(() => this.itemsResource.value()?.map(toItem) ?? []);
```

### 4.7 In the template

```html
@if (user.isLoading()) {
  <app-spinner />
} @else if (user.error()) {
  <p class="error">No se pudo cargar el usuario.</p>
} @else if (user.hasValue()) {
  <app-user-card [user]="user.value()" />
}
```

Over a `value()` already mapped with `computed` (§4.6) you iterate directly:

```html
@for (item of items(); track item.id) {
  <app-card [data]="item" />
} @empty {
  <p>Sin resultados.</p>
}
```

### 4.8 Migration from `Subject` + `switchMap` → `rxResource`

| What you did by hand                               | What `rxResource` gives you for free                               |
|----------------------------------------------------|--------------------------------------------------------------------|
| `switchMap` to cancel                              | Automatic cancellation of the previous request when the signal changes |
| Manual `isLoading`, `errorMsg`                     | `isLoading()`, `error()`, `value()`, `hasValue()`, `status()`    |
| `subscribe` / `unsubscribe` / `takeUntilDestroyed` | The resource cleans itself up when its context is destroyed       |
| Imperative re-fetch                                | `resource.reload()`                                               |
| `debounceTime`                                     | Debounce of the input signal (§4.13)                               |

> **Refactor note**: migrating a large service that today mixes filters + messages + spinner +
> imperative state is a major change; it is not needed to fix a one-off bug. To
> modernize the whole flow, `rxResource` + interceptors ([05-http-interceptors.md](./05-http-interceptors.md)) is the way.

### 4.9 Golden rules of Resource

- **Always read `value()` behind `hasValue()`** (or the `@else if (hasValue())` block):
  `value()` **throws** if the resource is in error. With `defaultValue` the risk drops, but the guard
  is still the rule.
- **Do not use resources for mutations.** POST/PUT/DELETE go through `HttpClient`; then reload with
  `.reload()` or adjust the `params` signal (see §4.12 for the full pattern).
- **Do not derive state with `effect`**: mapping/filtering the `value()` goes in a `computed` (§4.6).
- **Same `params` value ⇒ no reload.** A signal with the same id (going back to a detail that is
  already open, re-selecting the same row) does not fire the loader. For fresh data: explicit
  `reload()`; never `set(undefined)` + `set(id)` to "force it".
- **Periodic refresh** (badge, counter, list that other users change) when there is no hub
  ([16](./16-websocket-signalr.md) §16.1): in the **service**, a `timer` with `takeUntilDestroyed()` that
  calls `reload()`; interval as a named constant. Never a loose `setInterval` or polling from the
  component: it gets duplicated per instance and stays alive when navigating. Three details: the first tick
  waits the interval plus a random offset (with `interval` all clients hit at once); a
  tick with the tab hidden is skipped (on return, the refresh below reloads); and the resource carries
  `SKIP_SPINNER` ([05](./05-http-interceptors.md) §5.4) in its `context`, because a background refresh must not
  open the global overlay (use the local `isLoading()` for that).
- **Refresh on returning to the tab** (data that goes stale with the tab in the background):
  `visibilitychange` + `reload()`, with a minimum between reloads as a named constant. It goes where the
  resource is declared. No `effect()` on a visibility signal: that `effect` also runs on the
  first render and duplicates the initial load.

```ts
const ORDERS_POLL_MS = 5 * 60_000;
const REFRESH_MIN_MS = 60_000;
const NO_SPINNER_CONTEXT = new HttpContext().set(SKIP_SPINNER, true);

readonly orders = httpResource<Order[]>(
  () => ({ url: `${environment.API_URL}orders`, context: NO_SPINNER_CONTEXT }),
  { defaultValue: [] },
);

constructor() {
  this.refreshPeriodically();
  this.refreshOnReturn();
}

private refreshPeriodically(): void {
  // timer, not interval: the first tick waits the interval + a random offset, and each client gets its own
  timer(ORDERS_POLL_MS + Math.random() * ORDERS_POLL_MS * 0.2, ORDERS_POLL_MS)
    .pipe(
      filter(() => this._document.visibilityState === 'visible'), // hidden: skipped; on return it reloads the one below
      takeUntilDestroyed(), // no argument: only inside the constructor
    )
    .subscribe(() => this.orders.reload());
}

private refreshOnReturn(): void {
  fromEvent(this._document, 'visibilitychange') // _document = inject(DOCUMENT)
    .pipe(
      filter(() => this._document.visibilityState === 'visible'),
      throttleTime(REFRESH_MIN_MS), // going back and forth several times in a row reloads only once
      takeUntilDestroyed(), // no argument: only inside the constructor
    )
    .subscribe(() => this.orders.reload());
}
```

- **Paginated table without flicker**: while the next page loads, keep the previous one with
  `linkedSignal` instead of showing empty:

```ts
readonly page = linkedSignal<PagedResult<Item> | undefined, PagedResult<Item>>({
  source: () => (this.itemsResource.hasValue() ? this.itemsResource.value() : undefined),
  computation: (next, previous) => next ?? previous?.value ?? EMPTY_PAGE,
});
```

- **Cancellation is automatic**: when `params`/the URL change, the resource cancels the in-flight request
  (via `AbortSignal` internally) before launching the next one. `switchMap` or manual flags are not
  needed (§4.11 shows how to use that `AbortSignal` in a custom `resource()`).
- Validate the shape with `parse:` (Zod / Valibot) when it applies (§4.3).
- In SSR, resources preloaded on the server integrate with the **HTTP Transfer State**: the request is
  not repeated on the browser's first render (use `id` in `rxResource`/`resource`, §4.4).
  Requests with `Authorization` or POST are not cached by default; adjustments in
  [09-performance-zoneless.md](./09-performance-zoneless.md) §9.7.1.

### 4.10 Composing resources: `snapshot` + `resourceFromSnapshots`

To **derive one resource from another** (filter, transform, or keep the previous value while
reloading) without touching the original loading logic, use the resource's `snapshot()` and
`resourceFromSnapshots()` (**experimental** in v22; `snapshot()` is stable). `ResourceSnapshot<T>` is a union discriminated by `status`:

```ts
type ResourceSnapshot<T> =
  | { readonly status: 'idle'; readonly value: T }
  | { readonly status: 'loading' | 'reloading'; readonly value: T }
  | { readonly status: 'resolved' | 'local'; readonly value: T }
  | { readonly status: 'error'; readonly error: Error };
```

> Only the `'error'` branch has `error`; the rest have `value` (in `loading`/`reloading` it is the previous
> value, if any). That is why composition code always checks `status` before reading.

```ts
// Filter a resource's result without duplicating the load
export function withMinWeight(
  input: Resource<Luggage[]>,
  minWeight: Signal<number>,
): Resource<Luggage[]> {
  const derived = linkedSignal<
    { snap: ResourceSnapshot<Luggage[]>; min: number },
    ResourceSnapshot<Luggage[]>
  >({
    source: () => ({ snap: input.snapshot(), min: minWeight() }),
    computation: ({ snap, min }) =>
      snap.status === 'resolved'
        ? { ...snap, value: snap.value.filter((item) => item.weight >= min) }
        : snap,
  });

  return resourceFromSnapshots(derived);
}

// Keep the last loaded value while reloading (instead of showing undefined)
export function withPreviousValue<T>(input: Resource<T>): Resource<T> {
  const derived = linkedSignal<ResourceSnapshot<T>, ResourceSnapshot<T>>({
    source: input.snapshot,
    computation: (snap, previous) => {
      // `previous` is { source, value } of the linkedSignal: previous.value is the previous ResourceSnapshot.
      if (snap.status === 'loading' && previous && previous.value.status !== 'error') {
        return { status: 'loading' as const, value: previous.value.value };
      }
      return snap;
    },
  });

  return resourceFromSnapshots(derived);
}
```

```ts
@Component({ /* ... */ })
export class AwesomeProfile {
  userId = input.required<number>();
  user = withPreviousValue(httpResource(() => `/user/${this.userId()}`));
  // When userId changes, user.value() keeps the previous user until the new one arrives.
}
```
### 4.11 `resource()` — custom loader (no HTTP) and cancellation with `AbortSignal`

`resource()` is the base of `httpResource`/`rxResource`: use it when the data source is not HTTP
(IndexedDB, a custom SDK, async `localStorage`, etc.). Its `loader` receives `{ params, previous,
abortSignal }`:

```ts
const userId: Signal<string> = getUserId();

const userResource = resource({
  params: () => ({ id: userId() }),
  loader: ({ params, abortSignal }): Promise<User> => {
    // `fetch` cancels the in-flight HTTP request when `abortSignal` fires
    // (the resource fires it on its own when `params` change or on destroy).
    return fetch(`users/${params.id}`, { signal: abortSignal }).then((r) => r.json());
  },
});
```

If the async source is **not** one-shot (WebSocket, Server-Sent Events, Firestore `onSnapshot`), use
`stream` instead of `loader`: `stream` returns a signal that can keep updating, instead of resolving
once.

### 4.12 Mutations: `HttpClient` + `reload()`/`update()` (never a resource for writing)

Mutations are done with `HttpClient` directly in the service (see
[02-typescript-signals.md](./02-typescript-signals.md) for the single-subscription pattern). After
the mutation resolves, there are two ways to reflect it in the UI:

```ts
@Service()
export class Users {
  private readonly _http = inject(HttpClient);
  private readonly _BASE = `${environment.API_URL}users`;

  readonly users = httpResource<User[]>(() => this._BASE, { defaultValue: [] });

  private readonly _saving = signal<ReadonlySet<number>>(new Set());
  readonly saving = this._saving.asReadonly();
  private readonly _conflict = signal<number | undefined>(undefined); // id with unresolved 409
  readonly conflict = this._conflict.asReadonly();

  // Option A — simple reload: hit the backend again, source of truth = server.
  delete(id: number): Promise<void> {
    return this._withLock(id, async () => {
      await firstValueFrom(this._http.delete<void>(`${this._BASE}/${id}`));
      this.users.reload();
    });
  }

  // Option B — local update with what the mutation returned: no extra GET to the server.
  // The resource goes to status() === 'local' until the next reload/params change.
  rename(user: User, name: string): Promise<void> {
    return this._modify(user, { name });
  }

  changeActive(user: User, active: boolean): Promise<void> {
    return this._modify(user, { active });
  }

  reload(): void {    // the user accepted losing what was edited
    this._conflict.set(undefined);
    this.users.reload();
  }

  keepEditing(): void {
    this._conflict.set(undefined);
  }

  // rowVersion = the one that came in the Response, as is. 409 = another user saved first (see "Edit conflicts").
  private _modify(user: User, changes: Partial<Pick<User, 'name' | 'active'>>): Promise<void> {
    return this._withLock(user.id, async () => {
      try {
        const updated = await firstValueFrom(
          this._http.patch<User>(`${this._BASE}/${user.id}`, { ...changes, rowVersion: user.rowVersion }),
        );
        this.users.update((list) => list.map((u) => (u.id === user.id ? updated : u)));
      } catch (error) {
        if (error instanceof HttpErrorResponse && error.status === 409) this._conflict.set(user.id);
        else throw error;
      }
    });
  }

  // One mutation per item at a time: if one is already in flight, the call is ignored.
  private async _withLock(id: number, mutation: () => Promise<void>): Promise<void> {
    if (this._saving().has(id)) return;
    this._saving.update((ids) => new Set(ids).add(id));
    try {
      await mutation();
    } finally {
      this._saving.update((ids) => new Set([...ids].filter((other) => other !== id)));
    }
  }
}
```

Use a **local update** only when the backend returns the updated resource (or it can be derived
unambiguously); when in doubt, `reload()` is simpler and less prone to going out of sync.

`set` / `update` while a load is in progress (`loading` or `reloading`, e.g. the polling of §4.9 or the
refresh on visibility) **cancel that load**: the resource aborts the request and discards its response
(verified in v22.2). The old response does not overwrite the local change, but it does not arrive
either: the data it carried is lost until the next `reload()`.

**Repeated mutation on the same item** (like, activate / deactivate, favorite, rename, delete). Each
call is its own request, so one item's call never cancels another's. The problem is two consecutive
clicks on the **same** item: two requests go out and the order in which they reach the server is not
guaranteed (two renames: the last to arrive wins; two `delete`: the second gets a 404). It is solved by
locking that item while its request is in flight, with the ids in a signal: the example's `_withLock`,
which **all** the service's mutations use.

```html
@for (user of users.users.value(); track user.id) {
  <button
    type="button"
    [disabled]="users.saving().has(user.id)"
    (click)="users.changeActive(user, !user.active)"
  >
    {{ user.active ? 'Desactivar' : 'Activar' }}
  </button>
}
```

- The body carries the final value (`{ active: true }`), not "invert": repeating it gives the same result.
- A write is not canceled: aborting the request in the browser does not undo what the server already
  applied. That is why there is no `switchMap` here, nor `Subject` + `groupBy` + `mergeMap` to cancel per item.
- The `finally` releases the item also if the request fails; the error keeps going to the caller.

**Edit conflicts (two users on the same record).** Without control, the second to save overwrites the
first without knowing. The backend sends `rowVersion` (base64 string) in the Response (field `rowVersion: string` of the model); the front
stores it **as is** (does not parse or modify it) and returns it in the **body** of the PUT / PATCH, like
`_modify`. If it does not match, the backend responds **409**. On a 409:

- **Do not** retry on its own or resend with the new `rowVersion`: that would overwrite the other's change.
- Warn "otro usuario modificó este registro" and offer to **reload** (what was edited is lost) or
  **keep editing**; the user decides. The service exposes the `conflict` as a signal and does not know the
  UI (§2.10).
- The `errorInterceptor` lets the 409 through without a modal ([05](./05-http-interceptors.md) §5.3): the notice
  is this one, only one. If the repo's one shows a modal for every error, `SKIP_ERROR_HANDLER` on that request
  (§5.4).
- On reload, the form resets with the new value; the old `rowVersion` is not reused.

```html
@if (users.conflict()) {
  <p role="alert">Otro usuario modificó este registro. Si recargás, se pierde lo que editaste.</p>
  <button type="button" (click)="users.reload()">Recargar</button>
  <button type="button" (click)="users.keepEditing()">Seguir editando</button>
}
```

**Optimistic update** (show the change before the response). The default is still to lock the item until
the request finishes. The optimistic one is justified only for one-click actions that almost never fail
and where the wait is noticeable (favorite, like, activate): save the previous value, apply the local
`update` right away, **keep locking the item** while it is in flight and, in the `catch`, restore the
saved value (do not "invert") and let the error keep going. Do not use it on records with editable
`rowVersion` nor when the backend may reject for business rules: the 409 or the validation would make
the false value flicker. Without a concrete reason, do not add it.

### 4.13 `params` debounce

The resource does **not** debounce by itself: if `params` changes on every keystroke, the loader runs on every
keystroke (the previous one is canceled, but one request per letter still goes out). Debounce is applied **to the
input signal**, before it reaches `params`, with `debounced()` from `@angular/core` (experimental in v22; it returns a `Resource`, read with `.value()`; see
[02-typescript-signals.md](./02-typescript-signals.md) §2.5):

```ts
protected readonly term = signal('');
protected readonly termDebounced = debounced(this.term, 300);

protected readonly results = httpResource<Result[]>(() => {
  const t = this.termDebounced.value();
  return t ? `${environment.API_URL}search?q=${encodeURIComponent(t)}` : undefined;
});
```

Do not mix the debounce with load logic inside the `loader`/callback of `httpResource`: the resource
must react to an already stable signal, not decide when to fire. In v21 or lower there is no `debounced()`: §20.8.

**Standalone search box (a single control, no form)**: template variable and handler; a Signal Form is not
needed for a single `<input>`. So that the list does not flicker on every search, show the previous
result with `linkedSignal` (§4.9) and `isLoading()` as a separate notice, not in place of the list:

```html
<label for="searchInput">Buscar</label>
<input #searchInput id="searchInput" type="search" [value]="term()" (input)="onInputSearch(searchInput.value)" />
@if (resultsRes.isLoading()) { <p role="status">Buscando...</p> }
<ul>
  @for (r of results(); track r.id) { <li>{{ r.name }}</li> } @empty { <li>Sin resultados.</li> }
</ul>
```

```ts
protected readonly resultsRes = httpResource<Result[]>(() => {
  const q = this.termDebounced.value().trim();
  return { url: `${environment.API_URL}search`, params: q ? { q } : undefined }; // without text it does not send `q`
});

// While the new search arrives the previous one stays visible
protected readonly results = linkedSignal<Result[] | undefined, Result[]>({
  source: () => (this.resultsRes.hasValue() ? this.resultsRes.value() : undefined),
  computation: (incoming, previous) => incoming ?? previous?.value ?? [],
});

onInputSearch(value: string): void {
  this.term.set(value);
}
```

### 4.14 Polling a long job (export, import, report)

The backend starts the job with a POST and returns an id; the front queries the status until it
finishes. If there is a SignalR hub, progress arrives by push and there is no polling ([16](./16-websocket-signalr.md)).

- The POST is a mutation: `HttpClient` and, on response, the id is stored in a signal (§4.12).
- The polling is a read: `rxResource` with that id in `params` (`undefined` ⇒ `idle`, §4.5). Each
  emission of the `stream` updates `value()`.
- The polling `Observable` lives in the HTTP service, not in the component.

```ts
// exports-http.ts
const EXPORT_POLL_MS = 2_000;
const EXPORT_POLL_MAX = 150; // 5 min: always bounded
// No global overlay on every round (§5.4): progress is shown on the screen
const NO_SPINNER_CONTEXT = new HttpContext().set(SKIP_SPINNER, true);

follow(id: string): Observable<Export> {
  return timer(0, EXPORT_POLL_MS).pipe(
    take(EXPORT_POLL_MAX),
    // exhaustMap: if a GET takes longer than the interval, no other is canceled or queued.
    exhaustMap(() =>
      this._http.get<Export>(`${environment.API_URL}exports/${id}`, { context: NO_SPINNER_CONTEXT }),
    ),
    // true (inclusive): also emits the final state, which is the one carrying the link or the error.
    takeWhile((job) => job.status === 'in-progress', true),
  );
}

// export.ts
private readonly _exportId = signal<string | undefined>(undefined);

protected readonly exportJob = rxResource({
  params: () => this._exportId(),
  stream: ({ params: id }) => this._exportsHttp.follow(id),
});

protected readonly starting = signal(false);

protected async startExport(): Promise<void> {
  if (this.starting()) return; // double click: without this two exports go out and the polling id jumps to the second
  this.starting.set(true);
  try {
    const { id } = await firstValueFrom(this._exportsHttp.start());
    this._exportId.set(id);
  } finally {
    this.starting.set(false); // also if the POST fails: the button does not stay stuck
  }
}
```

```html
<button type="button" [disabled]="starting() || exportJob.value()?.status === 'in-progress'" (click)="startExport()">
  Exportar
</button>
```

- **No** `switchMap` inside the `timer`: with a GET slower than the interval, each tick cancels the
  previous one and the status does not arrive until the cap cuts it off.
- **No** `Subject` + `toSignal` for the whole flow: an error from the POST or from a GET kills the stream and the
  button stops responding. With the resource, the failure stays in `error()` and is retried with `reload()`.
- Without an inclusive `takeWhile` the last value (`done` / `failed`) is lost and the UI stays on "in progress".
- The POST (`start()`) does **not** carry `SKIP_SPINNER`: it is the user's action. If it fails, the error reaches
  the caller (the error interceptor already notifies; see §4.12); the `finally` only releases the button.
- If the cap cuts off with the job still `in-progress`: warn that it is still in process and offer `reload()`.

---
