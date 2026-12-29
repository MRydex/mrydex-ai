## 5. HTTP interceptors — spinner, errors and cross-cutting concerns

Index: [5.1](#51-why-not-the-effect-per-resource-pattern-resourceerrorhandler) Why not `effect` per resource ·
[5.2](#52-spinner--interceptor--service-with-a-request-counter) Spinner · [5.3](#53-errors--interceptor--library-agnostic-modal-facade) Errors (§5.3.1 `ErrorHandler`, §5.3.2 exit telemetry with `keepalive`) ·
[5.4](#54-per-request-opt-out-with-httpcontext-tokens) `HttpContext` opt-out · [5.5](#55-registration-in-appconfigts-order-matters) Registration and order ·
[5.6](#56-how-it-combines-with-the-resource-api) Combination with the Resource API · [5.7](#57-retries) Retries (§5.7.1 `Idempotency-Key`) ·
[5.8](#58-functional-vs-class-based-di) Functional vs. class-based (DI) · [5.9](#59-withxhr-vs-fetch-and-upload-progress) `withXhr` vs. fetch ·
[5.10](#510-date-interceptor-only-if-the-contract-asks-for-it) Date interceptor

> **Team rule:** global spinner, global error handling, auth headers, retries and logging
> are **cross-cutting concerns** and go in **functional interceptors** (`HttpInterceptorFn`),
> registered only once. They are **not** solved with `effect()` per resource nor with logic repeated in
> each service/component.

### 5.1 Why NOT the "effect per resource" pattern (`resourceErrorHandler(...)`)

The anti-pattern to eradicate is a helper that, for **each** resource, sets up an `effect` that watches
`isLoading()` / `error()` and turns the spinner on/off and opens the error modal:

```ts
// ❌ BAD — one effect per resource, called by hand in each service's constructor
resourceErrorHandler(service) {
  effect(() => {
    const error = service.error();
    const loading = service.isLoading();
    if (loading) this.spinnerService.show(); else this.spinnerService.hide();
    if (!error) return;
    if (error instanceof HttpErrorResponse) {
      this.showMessage({ title: ERROR.ERROR_500.TITLE, message: ERROR.ERROR_500.MESSAGE });
    }
  });
}
constructor() {
  this.utils.resourceErrorHandler(this.itemsResource);
  this.utils.resourceErrorHandler(this.itemsResourceSearch);     // you must ALWAYS remember
}
```

What is **wrong**:

1. **Manual, fragile wiring:** the helper must be called for each resource. If you forget one,
   that resource has no spinner or error handling. It does not scale.
2. **The spinner flickers with concurrent requests:** each effect calls `hide()` on its own. If
   resource A finishes while B is still loading, A's `hide()` turns the spinner off. **An active-request
   counter is missing.**
3. **Scattered cross-cutting concern:** spinner and errors end up spread across effects inside
   services; each service ends up coupled to `spinner` + `message`.
4. **Same message for everything:** it always shows `ERROR_500`, ignoring the real status (404, 403,
   timeout). Bad UX.
5. **It does not cover the "bare" `HttpClient`:** an `http.post(...)` of a mutation is left without spinner or
   error handling.

An **interceptor** solves all 5 points at once: it applies to **all** HTTP requests
(including those that `httpResource`/`rxResource` make underneath, see [04-resource-api.md](./04-resource-api.md)),
with a counter and with status mapping.

### 5.2 Spinner — interceptor + service with a request counter

```ts
// shared/services/spinner-state.ts
@Service()
export class SpinnerState {
  private readonly _activeRequests = signal<number>(0);
  readonly isVisible = computed(() => this._activeRequests() > 0);

  show(): void { this._activeRequests.update((n) => n + 1); }
  hide(): void { this._activeRequests.update((n) => Math.max(0, n - 1)); }
}
```

```ts
// interceptors/spinner-interceptor.ts
export const spinnerInterceptor: HttpInterceptorFn = (req, next) => {
  const spinner = inject(SpinnerState);

  if (req.context.get(SKIP_SPINNER)) return next(req);   // opt-out per request (§5.4)

  spinner.show();
  return next(req).pipe(finalize(() => spinner.hide())); // finalize runs on success, error and cancellation
};
```

```html
<!-- shared/components/spinner/spinner.html — global overlay mounted once in app.html -->
@if (spinner.isVisible()) {
  <div class="spinner" role="status" aria-live="polite" aria-label="Cargando">
    <div class="spinner__circle"></div>
  </div>
}
```

### 5.3 Errors — interceptor + library-agnostic modal facade

The interceptor maps the **real status** to a message and delegates presentation to a **facade**
service (`ErrorNotifier`). **Which modal library is used depends on the project** (NzModal,
SweetAlert2, `MatDialog`, a custom toast…): the interceptor **must not know it**. Only
`ErrorNotifier` imports it; changing library means touching a single file.

```ts
// shared/services/error-notifier.ts — the only class that knows the UI library
const NOTICE_WINDOW_MS = 5_000; // the same notice is not repeated within this window

@Service()
export class ErrorNotifier {
  private readonly _modal = inject(NzModalService);   // or MatDialog / MessageService / Swal...
  private _last = { title: '', at: 0 };

  handle(error: HttpErrorResponse): void {
    const { title, message } = this._mapError(error);
    // With the API down, N requests fail together: without this, N identical stacked modals.
    const now = Date.now();
    if (this._last.title === title && now - this._last.at < NOTICE_WINDOW_MS) return;
    this._last = { title: title, at: now };
    this._modal.error({ nzTitle: title, nzContent: message });
  }

  private _mapError(error: HttpErrorResponse): { title: string; message: string } {
    switch (error.status) {
      case 0:   return { title: 'Sin conexión', message: 'No se pudo contactar al servidor.' };
      case 400: return { title: 'Solicitud inválida', message: error.error?.message ?? 'Revisá los datos.' };
      // 401 does not go through here: the authInterceptor handles it (renew token or sign out, [15](./15-security.md) §15.5.3)
      case 403: return { title: 'Sin permisos', message: 'No tenés acceso a este recurso.' };
      case 404: return { title: 'No encontrado', message: 'El recurso no existe.' };
      case 500: return { title: 'Error del servidor', message: 'Ocurrió un error inesperado.' };
      default:  return { title: 'Error', message: 'Ocurrió un error. Intentá de nuevo.' };
    }
  }
}
```

```ts
// interceptors/error-interceptor.ts
// 401: handled by the authInterceptor, once per burst (own modal per request = N "Sesión expirada").
// 409: edit conflict (`rowVersion`) or Idempotency-Key in progress: it must reach the caller,
// who shows "otro usuario modificó este registro". A generic modal would cover it.
const HANDLED_ELSEWHERE = [401, 409];

export const errorInterceptor: HttpInterceptorFn = (req, next) => {
  const notifier = inject(ErrorNotifier);

  return next(req).pipe(
    catchError((error: HttpErrorResponse) => {
      if (!req.context.get(SKIP_ERROR_HANDLER) && !HANDLED_ELSEWHERE.includes(error.status)) notifier.handle(error);
      return throwError(() => error);   // re-propagates: the resource still sees error() for inline UI
    }),
  );
};
```

The caller of a create/edit with `rowVersion` ([04](./04-resource-api.md)) or `Idempotency-Key` (§5.7.1)
handles the `409` in its `error:` (`error.status === 409`); the `retryInterceptor` does not retry it either
(it is not in `RETRYABLE`).

#### 5.3.1 Errors outside HTTP: global `ErrorHandler`

The interceptor covers HTTP. Everything else (render errors not caught by `@boundary`, promises without
`catch`, third-party scripts) reaches the `ErrorHandler`. A single handler, filtering by type:

```ts
// shared/services/app-error-handler.ts
@Service({ autoProvided: false })
export class AppErrorHandler implements ErrorHandler {
  handleError(error: unknown): void {
    // HTTP was already notified by the errorInterceptor: do not duplicate the modal
    if (error instanceof HttpErrorResponse) return;
    console.error(error); // or the project logger, if any
  }
}

// app.config.ts
provideBrowserGlobalErrorListeners(), // window.onerror + unhandledrejection to the ErrorHandler (v20+)
{ provide: ErrorHandler, useClass: AppErrorHandler },
```

- **Filter by type**: the handler receives any error. Without a filter, an already notified `HttpErrorResponse`
  shows a second modal. With `provideBrowserGlobalErrorListeners()` errors from outside Angular also arrive
  (an image that fails to load, harmless errors from a library): filter them before
  reporting or notifying the user.
- Log without PII or tokens (§15). Never show the stack to the user.
- API that responds 200 with `{ success: false }`: normalize it only once in an interceptor that throws an
  `HttpErrorResponse`, so the rest of the app sees a real error.

#### 5.3.2 Exit telemetry and crash reporting (`pagehide` + `keepalive`)

**When**: telemetry on leaving the page (time on screen, last route), crash reporting
from the `ErrorHandler` of §5.3.1 and usage auditing. A singleton `@Service()` registers the listener
only once and lives for the whole app: it does not need `removeEventListener`.

```ts
// shared/services/telemetry.ts
@Service()
export class Telemetry {
  private readonly http = inject(HttpClient);
  private exitSent = false;

  constructor() {
    if (!('addEventListener' in globalThis)) return; // SSR
    // pagehide: bfcache compatible ([16](./16-websocket-signalr.md) §16.5). visibilitychange → hidden:
    // the last thing that fires reliably on mobile when the OS kills the process.
    globalThis.addEventListener('pagehide', () => this.reportExit());
    document.addEventListener('visibilitychange', () => {
      if (document.visibilityState === 'hidden') this.reportExit();
      else this.exitSent = false; // came back (tab or bfcache): it can go out again
    });
  }

  send(event: string, data: string): void {
    // keepalive (v20.1+, only with FetchBackend): the request survives navigation. Max body 64 KiB.
    // `error: () => {}`: if the POST fails it does NOT throw; if it threw, ErrorHandler → send('crash') → fails → loop.
    this.http
      .post<void>(`${environment.API_URL}telemetry`, { event, data }, { keepalive: true })
      .subscribe({ error: () => {} });
  }

  private reportExit(): void {
    if (this.exitSent) return;
    this.exitSent = true;
    this.send('page_exit', location.pathname); // route without query string: it may carry ids or tokens
  }
}

// shared/services/app-error-handler.ts (extends §5.3.1)
const MAX_CRASHES_PER_SESSION = 10; // a render error in a loop would fire one POST per frame

@Service({ autoProvided: false })
export class AppErrorHandler implements ErrorHandler {
  private readonly telemetry = inject(Telemetry);
  private readonly _crashesSent = new Set<string>();

  handleError(error: unknown): void {
    if (error instanceof HttpErrorResponse) return; // already notified by the errorInterceptor
    console.error(error);
    const message = (error instanceof Error ? `${error.name}: ${error.message}` : String(error)).slice(0, 2_000);
    // the same message is sent once, and capped per session
    if (this._crashesSent.has(message) || this._crashesSent.size >= MAX_CRASHES_PER_SESSION) return;
    this._crashesSent.add(message);
    this.telemetry.send('crash', message); // no stack: it often carries URLs with data
  }
}
```

- `keepalive` goes through the interceptors (auth, XSRF): the telemetry endpoint may require auth.
  With `withXhr()` (§5.9) it is ignored and `NG02813` is raised. Do not read the response: the page is gone.
- Delivery is **not guaranteed** (`pagehide` does not fire if the OS kills the process; that is why
  `visibilitychange` too). The reliable exit data is held by the backend (session, `OnDisconnectedAsync`).
- `navigator.sendBeacon` only if the endpoint is anonymous and headerless (it does not go through interceptors
  nor send `Authorization` / XSRF). With your own endpoint, `HttpClient` + `keepalive`.
- Never `unload` (takes the page out of the bfcache) nor `beforeunload` as an exit signal
  ([16](./16-websocket-signalr.md) §16.5). Never `effect()` for this: it is a DOM listener in a service ([02](./02-typescript-signals.md) §2.13).
- Security ([15](./15-security.md) §15.8, §15.11): never PII, tokens, request bodies or full stack
  in the payload; same-origin endpoint, with auth and rate limit on the backend.

### 5.4 Per-request opt-out with `HttpContext` tokens

`HttpContextToken<T>` is the typed way to pass per-request metadata through the interceptor
chain, without polluting headers or the URL. It is declared with a default value (`() => T`):

```ts
// interceptors/http-context.ts
export const SKIP_SPINNER = new HttpContextToken<boolean>(() => false);
export const SKIP_ERROR_HANDLER = new HttpContextToken<boolean>(() => false);
export const SKIP_AUTH = new HttpContextToken<boolean>(() => false); // login and token renewal ([15](./15-security.md) §15.5.3)

// usage on a one-off request (silent polling, error shown inline, etc.)
this._http.get<Data>('/api/poll', {
  context: new HttpContext().set(SKIP_SPINNER, true).set(SKIP_ERROR_HANDLER, true),
});
```

Screen that shows the error inline (with Retry) in a repo whose interceptor already opens a modal:
if the token does not exist, the error gets notified twice. Propose the token in one line and do not add it
unrequested if it touches a shared interceptor.

### 5.5 Registration in `app.config.ts` (order matters)

Since v21 `HttpClient` is injected without registering anything. `provideHttpClient(...)` is only needed to
configure it: interceptors, `withXhr()`, XSRF. With interceptors (this case), always:

```ts
export const appConfig: ApplicationConfig = {
  providers: [
    provideRouter(routes, withComponentInputBinding()),
    provideHttpClient(
      // fetch is HttpClient's default backend: no withFetch() (§5.9)
      withInterceptors([
        authInterceptor,      // 1) adds the token to the outgoing request
        spinnerInterceptor,   // 2) turns the overlay on/off during the WHOLE cycle, retries included
        errorInterceptor,     // 3) catches the final failure (after retries are exhausted)
        retryInterceptor,     // 4) the closest to the backend: retries before anyone else finds out
      ]),
    ),
  ],
};
```

> **How the chain runs.** For the **outgoing request**, interceptors run in the configured order
> (`authInterceptor` first). For the **incoming response** the opposite happens: the
> **last** interceptor in the list is the closest to the backend, so it is the **first** to see the raw
> response/error, and each earlier interceptor sees them afterwards (because its `next(req)` is,
> literally, the call to the next interceptor wrapped in its own `.pipe(...)`).
>
> That is why the order above is not arbitrary:
>
> - `retryInterceptor` goes **last** (the closest to the backend): it retries the failed request
>   before `errorInterceptor` finds out, so the user does not see an error modal for each attempt.
> - `errorInterceptor` goes **before** `retry`: it only acts on the **final** failure, once the retries
>   are exhausted.
> - `spinnerInterceptor` goes **before** both (further from the backend, more "outside"): its
>   `finalize()` wraps the whole retry sequence, so the spinner does not flicker between one attempt and
>   the next.
> - `authInterceptor` goes first: it adds the header to the outgoing request and, being the outermost, sees the
>   401 **after** `error` and `retry`. There it renews the token and retries the request once
>   ([15](./15-security.md) §15.5.3); `errorInterceptor` ignores the 401 so as not to open one modal per request.

### 5.6 How it combines with the Resource API

With the interceptors in place, `httpResource` / `rxResource` **already have** a global spinner and error modal
**without** wiring anything. The resource's `error()` is still available for **contextual /
inline UI** (showing the error inside a specific section, with a retry button).

| Concern                                            | Where it is solved                                                   |
|----------------------------------------------------|------------------------------------------------------------------------|
| Global spinner overlay                             | `spinnerInterceptor` + `SpinnerState`                              |
| Generic modal/toast for an unexpected error        | `errorInterceptor` + `ErrorNotifier`                                 |
| **Inline** error ("this list failed, retry")       | `resource.error()` / `resource.status()` in the template (see [04-resource-api.md](./04-resource-api.md) §4.7) |
| Inline only, no global modal                       | `SKIP_ERROR_HANDLER` + `resource.error()`                            |
| Mutations (POST/PUT/DELETE)                        | `HttpClient` directly → spinner/errors via interceptor, automatic    |

### 5.7 Retries

Retrying failed requests (timeouts, one-off `502`/`503`) is also a cross-cutting concern: it goes
in an interceptor, not repeated with RxJS's `retry` operator in each service.

```ts
// interceptors/retry-interceptor.ts
// Only what can fix itself is retried: no network (0), timeout (408), limit (429) and 5xx.
// A 400/401/403/404 does not change by waiting: fails right away.
const RETRYABLE = (status: number) => status === 0 || status === 408 || status === 429 || status >= 500;
const MAX_WAIT_MS = 10_000; // if the server asks to wait longer, no retry: the spinner does not hang that long

// `Retry-After`: seconds ("120") or HTTP date ("Wed, 21 Oct 2026 07:28:00 GMT"). null if missing or not understood.
const retryAfterMs = (error: HttpErrorResponse): number | null => {
  const value = error.headers?.get('Retry-After');
  if (!value) return null;
  const ms = /^\d+$/.test(value.trim()) ? Number(value) * 1000 : Date.parse(value) - Date.now();
  return Number.isNaN(ms) ? null : Math.max(0, ms);
};

export const retryInterceptor: HttpInterceptorFn = (req, next) => {
  // Retry only safe idempotent methods by default: GET (and HEAD, if it applies).
  // PUT/DELETE are idempotent in theory, but here they are NOT retried: add them to this condition
  // explicitly only if the backend guarantees real idempotency.
  if (req.method !== 'GET') return next(req);

  return next(req).pipe(
    retry({
      count: 3, // always bounded
      delay: (error: HttpErrorResponse, attempt) => {
        if (!RETRYABLE(error.status)) return throwError(() => error);
        const wait = retryAfterMs(error) ?? 2 ** attempt * 500; // exponential backoff: 1 s, 2 s, 4 s
        if (wait > MAX_WAIT_MS) return throwError(() => error);
        return timer(wait + Math.random() * 500); // jitter: without it, synchronized clients retry together
      },
    }),
  );
};
```

> Cutting off at `status < 500` leaves `0` (no network) without a retry, which is exactly the case that most often
> fixes itself: the list of retryable statuses is explicit.
>
> `Retry-After` takes precedence over the backoff (the server knows when it frees up). Across a different origin, the
> browser only lets it be read if the backend sends `Access-Control-Expose-Headers: Retry-After`.
>
> **Never** blindly retry POST/PUT/PATCH/DELETE: if the first request did reach the
> server but the response was lost, an automatic retry can duplicate the operation (double create,
> double payment). If a mutation must be retried, that goes explicitly in the service, with an
> idempotency key or backend confirmation (§5.7.1), not in the global interceptor.

#### 5.7.1 `Idempotency-Key` on creates that do not admit duplicates

**Only** for creates where a duplicate does harm (payments, orders, procedure submissions). An ordinary
create, an edit or a delete does not carry it: it is complexity for no reason. Contract with the backend:
`Idempotency-Key` header; if the same key is still in progress it responds `409`; if it already finished, it returns the
stored result (the retry creates nothing new).

The key is generated **once per user intent** (one form submission), not per click nor per
request, and is **reused** if that same intent is retried, also with the "Retry" button
after a network error. A new intent carries a new key.

```ts
export class NewOrder {
  private readonly _http = inject(HttpClient);
  private _submitKey: string | null = null;    // one per intent; null = the next one is a new intent

  send(order: OrderRequest): void {
    const key = (this._submitKey ??= crypto.randomUUID());      // the retry reuses the same one
    this._http
      .post<OrderResponse>(`${environment.API_URL}orders`, order, { headers: { 'Idempotency-Key': key } })
      .subscribe({
        next: () => { this._submitKey = null; },    // fulfilled: the next intent uses another key
        error: (e: HttpErrorResponse) => {
          // the key is kept: retrying is the same intent. 409 = already being processed.
          if (e.status === 409) this._notifyInProgress();
        },
      });
  }
}
```

- If the user **changes the data** after an error, it is another intent: `this._submitKey = null`.
  The same key with another body is a usage error (the backend may reject it).
- `crypto.randomUUID()` only in a secure context (HTTPS or `localhost`).
- `errorInterceptor` lets the `409` through to the caller (§5.3); automatic retry is still `GET` only.
### 5.8 Functional vs. class-based (DI)

`HttpClient` supports two interceptor forms: **functional** (`HttpInterceptorFn`, with
`withInterceptors([...])`) and **class-based** (`HttpInterceptor`, with
`HTTP_INTERCEPTORS`/`withInterceptorsFromDi()`). The team **always uses functional**: they have a
predictable execution order (the array order), while the order of class-based ones
depends on the DI tree and is hard to predict in apps with hierarchical injection. Class
`HttpInterceptor`s only appear if a third-party library that already ships that way must be integrated.

### 5.9 `withXhr` vs. fetch, and upload progress

`HttpClient` uses **`fetch`** as its default backend (no `withFetch()` needed). If the project
needs file **upload progress** (`reportUploadProgress`), `withXhr()` must be added,
because `fetch` does not support upload progress events:

```ts
export const appConfig: ApplicationConfig = {
  providers: [provideHttpClient(withXhr(), withInterceptors([...]))],
};
```

For **download** progress, `reportDownloadProgress` with the default (`fetch`) is enough, without `withXhr()`.

If the project does not upload files with a progress bar, leave the default (`fetch`): it is the more
modern API and the one `httpResource`/`rxResource` use internally.

With SSR, never `withXhr()` on the server: it is deprecated and removed in v23 (it may forward the
`Authorization` header on cross-origin redirects). If upload progress is needed, register
`withXhr()` only in the browser's `app.config.ts`.

JSONP (`HttpClient.jsonp`, `HttpClientJsonpModule`) is deprecated since v22.1: do not use it in
new code, nor `withJsonpSupport()`, which is only good for that. A third-party API that only offers JSONP is consumed through
the .NET backend, which calls it and exposes JSON with CORS.

### 5.10 Date interceptor (only if the contract asks for it)

**Applies only if** the contract with the backend expects **local dates without offset**
(`yyyy-MM-ddTHH:mm:ss`), agreed with the backend team. If the API uses ISO UTC or `DateTimeOffset`
(the `Date` serializes by itself with `toISOString()`), **do not add this interceptor**.

`JSON.stringify` converts a `Date` to UTC (`toISOString()`), and a backend that expects local time
receives an offset. The interceptor converts the body's `Date`s **before** serializing:

```ts
// interceptors/date-interceptor.ts
const pad = (n: number): string => String(n).padStart(2, '0');

const toLocalIso = (d: Date): string =>
  `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}` +
  `T${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;

const isPlain = (v: unknown): v is Record<string, unknown> =>
  v !== null && typeof v === 'object' && Object.getPrototypeOf(v) === Object.prototype;

const convert = (value: unknown): unknown => {
  if (value instanceof Date) return toLocalIso(value);
  if (Array.isArray(value)) return value.map(convert);
  if (isPlain(value)) {
    return Object.fromEntries(Object.entries(value).map(([k, v]) => [k, convert(v)]));
  }
  return value;   // dayjs, Luxon, classes with toJSON, etc.: as is, JSON.stringify decides
};

const isPlainJsonBody = (body: unknown): boolean => Array.isArray(body) || isPlain(body);
// only plain objects and arrays: skips FormData, Blob, ArrayBuffer, typed arrays, streams,
// HttpParams, URLSearchParams and strings

export const dateInterceptor: HttpInterceptorFn = (req, next) => {
  const hasBody = req.method === 'POST' || req.method === 'PUT' || req.method === 'PATCH';
  if (!hasBody || !isPlainJsonBody(req.body)) return next(req);
  return next(req.clone({ body: convert(req.body) }));   // copy: never mutates the original body
};
```

- **Only POST / PUT / PATCH with a JSON body.** `FormData`, `Blob`, `ArrayBuffer`,
  `HttpParams` and `URLSearchParams` are skipped (uploads, downloads, `x-www-form-urlencoded` forms).
- **Recursive copy, no mutation**: the component's object (and the `model` of a Signal Forms) keeps
  its `Date`s.
- **Position in the order** (§5.5): before the ones that look at the body (logging) and independent of the
  rest; typically after `authInterceptor`. Register it in `withInterceptors([...])` like the
  others.
- **The backend's `DateOnly` (`yyyy-MM-dd`) travels as a `string`**, never as a `Date`: the interceptor
  would send it as `...T00:00:00` and `System.Text.Json` rejects it. Neither `new Date('yyyy-MM-dd')`: it is
  midnight UTC and in UTC-3 it shows the previous day. If a `Date` is needed for display, build it from
  components: `new Date(y, m - 1, d)`. Only if the backend contract uses `DateOnly`.
- It only touches **sending**. Dates arriving in the response are `string`: convert them in the Response-to-model
  mapping ([02](./02-typescript-signals.md) §2.11), not in this interceptor.
- For `GET`, dates in query params are formatted where the URL is built, not here.

---
