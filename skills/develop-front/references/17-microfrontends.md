## 17. Microfrontends — Native Federation

### Index

- 17.1 When yes and when no
- 17.2 Tool and version
- 17.3 Create shell and remotes, `main.ts` and DI
- 17.4 `federation.config.mjs`: what is shared
- 17.5 Runtime manifest and same origin
- 17.6 Expose and load routes (with fallback)
- 17.6.1 Expose an embedded component (widget)
- 17.7 Communication and state between microfrontends
- 17.8 Auth, HTTP and interceptors
- 17.9 Styles and component library
- 17.10 Versions and updates
- 17.11 Deployment on IIS: cache and CORS
- 17.12 Security
- 17.13 Diagnosis by symptom
- 17.14 Manual verification
- 17.15 Antipatterns

Sources: Native Federation v4 docs (native-federation.com, Manfred Steyer / angulararchitects.io),
Angular docs (router, DI, `createComponent`). Criterion: microfrontends only for large,
independent teams; otherwise lazy loading is enough. Example of the snippets:
a shell that embeds a chat as a remote (`./EmbeddedChat`, floating panel).
What apps share goes in their own npm library **if one exists** (in the examples,
`@corp/ui-shared`). Each rule that uses it says what to do without it. CDK and NG-ZORRO are the skill's
stack (`SKILL.md` §0); with another component library, apply its equivalent.

---

### 17.1 When yes and when no

**By default, no.** A microfrontend adds a deploy, a manifest, versions to coordinate, CORS and one more
runtime failure point. It is justified only if at least two of these hold:

| Signal | Example |
| :--- | :--- |
| Different teams own different parts | One team for orders, another for notifications |
| Real need for independent deploy | Notifications ships every week, the rest every month |
| App that integrates modules from several systems in one portal | Chat embedded in a management portal |
| Build or app so large it slows everyone down | Build of several minutes with features that do not touch each other |

| Need | Instead of a microfrontend |
| :--- | :--- |
| Reuse components between apps | npm library (`@corp/ui-shared`) |
| Organize a large app | Lazy features with clear boundaries ([01](./01-project-structure.md), [09](./09-performance-zoneless.md) §9.6) |
| Have a part load late | `loadChildren` / `@defer` |

Decision to adopt: ADR with the reason (skill `documentation-and-adrs`). Granularity: **one remote
per business domain**, never per component.

### 17.2 Tool and version

- **Native Federation** (`@angular-architects/native-federation`): Angular esbuild builder, ES
  modules and import maps. **Never webpack Module Federation** in new projects: it forces going back to the
  webpack builder.
- **Package version = same major as Angular** (22.x for Angular 22), the latest of that major;
  `ng update` aligns them. Angular 22+ uses
  Native Federation v4 with the *Orchestrator* runtime.
- Angular 20/21: v4 is installed as `@angular-architects/native-federation-v4` (builder
  `@angular-architects/native-federation-v4:build`); the package without suffix is v3, with the classic
  runtime deprecated. New project or migration: v4. Moving to Angular 22: `ng update
  @angular-architects/native-federation`.
- Shell and remotes on the **exact same version** of Angular and of everything shared (§17.10), and zoneless.

### 17.3 Create shell and remotes, `main.ts` and DI

```bash
npm i -D @angular-architects/native-federation
ng g @angular-architects/native-federation:init --project orders --port 4201 --type remote
ng g @angular-architects/native-federation:init --project portal --port 4200 --type dynamic-host
```

The schematic switches `build` and `serve` in `angular.json` to the federation builder (which wraps the
original) and splits `main.ts` (builds the import map) from `bootstrap.ts` (starts Angular). Do not merge them: the
import map has to exist before Angular loads. Each of the project's own configurations
(`production`, `dev`, `uat`...) has to exist at both levels; if one is missing, `ng build -c` fails.

```ts
// shell's main.ts
initFederation('federation.manifest.json', { hostRemoteEntry: { url: './remoteEntry.json' } })
  .then((nf) => import('./bootstrap').then((m) => m.bootstrap(nf)))
  .catch((err) => console.error(err));

// remote's main.ts: no manifest
initFederation()
  .then(() => import('./bootstrap'))
  .catch((err) => console.error(err));
```

```ts
// shell's app.config.ts: the initFederation result enters via DI
import { NativeFederationResult } from '@angular-architects/native-federation';
export const MODULE_LOADER = new InjectionToken<NativeFederationResult>('MODULE_LOADER');

export const appConfig = (nf: NativeFederationResult): ApplicationConfig => ({
  providers: [
    { provide: MODULE_LOADER, useValue: nf },
    provideRouter(routes(nf), withAutoCleanupInjectors()),
    // ...rest of providers
  ],
});
```

- **`loadRemoteModule` comes from the `initFederation` result**, provided via DI (`MODULE_LOADER`).
  The `loadRemoteModule` imported from the package is deprecated in v4. Provide the whole object, not just the
  function: it also carries `initRemoteEntry` and `as<T>()` (typing).
- `hostRemoteEntry`: the shell's versions win over the remotes'.
- `withAutoCleanupInjectors()` (stable since 22.2; in 21.1 to 22.1, `withExperimentalAutoCleanupInjectors()`;
  with CDK / NG-ZORRO see angular/components#33919, NG0205): destroys a route's
  injector on leaving it. Without this, the `providers` of a remote route live until the
  app closes.
- A remote also runs on its own (`ng serve orders`). Its `app.config.ts` is used only that way: when loaded
  by the shell, the shell's providers apply (§17.8). The remote's README documents what it exposes, its
  inputs / outputs and which libs it shares.
- Repos: one per remote if there are different teams (that is the reason to adopt). Monorepo if a single
  team maintains everything.

### 17.4 `federation.config.mjs`: what is shared

```js
// remote's federation.config.mjs (v4: ESM, import / export default)
import { withNativeFederation, fromPackageJson } from '@angular-architects/native-federation/config';

export default withNativeFederation({
  name: 'orders',
  exposes: {
    './routes': './src/app/app.routes.ts',          // expose routes, not the app
  },
  shared: fromPackageJson({ singleton: true, strictVersion: true, requiredVersion: 'auto', build: 'package' })
    .patch(['@angular/*'], { includeSecondaries: { keepAll: true } })
    .get(),
  skip: ['rxjs/ajax', 'rxjs/fetch', 'rxjs/testing', 'rxjs/webSocket'],
  features: { ignoreUnusedDeps: true },
});
```

- **Start from what the schematic generates** and touch the minimum. `shareAll({...})` is equivalent to
  `fromPackageJson(...)` (old configs).
- **`singleton: true` on `@angular/*`, CDK, NG-ZORRO, the auth client, `@microsoft/signalr` and the shared library (if any)**: two copies of `@angular/core` break DI and signals (two root injectors,
  duplicated services).
- **`ignoreUnusedDeps: true`**: shares only what the code imports, `@angular/common` locales
  included. In v4 it is on by default: declaring it only documents the intent.
- **`skip`**: unused secondaries and the project's own `tsconfig` aliases (`/^@\//`). Each shared
  package is one more request.
- **Shell and remotes with the same `shared` strategy**, ideally `fromPackageJson` / `shareAll` in
  both. For the remote to use the shell's instance (its DI tokens), the package has to be
  in the shell's `shared`. If it is not, the remote uses its own copy even if it declares it shared.
- Explicit list in the shell (`share({...})`) only with the reason written in the config. The list carries
  **every package with DI tokens or state, and its dependency chain**. Example: all of `@angular/*`,
  CDK, the component library, the auth client and the shared library, if any.
  If one is missing, with a token the shell provides (`provide*()`), the remote fails with
  `NG0201` when creating the exposed component. With a `providedIn: 'root'` service, it creates another instance
  with no error (§17.13).
- Check in the shell's build: the `shared` of `dist/<app>/browser/remoteEntry.json` lists each
  package the remote needs shared.
- With `ignoreUnusedDeps`, what only the remote imports (e.g. `@microsoft/signalr`) does not enter the shell's
  `shared`, even if declared explicitly. If it has DI or state, the shell imports it or turns off the pruning
  (`features: { ignoreUnusedDeps: false }`). Verify in its `remoteEntry.json`.
- **Small `exposes`**: routes (§17.6) or an entry component (§17.6.1). Shared services and models
  go to the library, not to `exposes`.

### 17.5 Runtime manifest and same origin

```json
{
  "chat": "/chat/remoteEntry.json"
}
```

- **`federation.manifest.json` is replaced per environment at deploy**, like `appsettings.json`
  ([10](./10-environment-tooling.md) §10.4). Never remote URLs in `environment.*.ts` or in code.
- **Same origin with a prefix per remote** (`/chat/`): the remote's bundle, API and hub hang
  off the prefix and the proxy resolves them. No CORS (§17.11). In development, the shell's `proxy.conf.*.json`,
  from the most specific rule to the most general:

```json
{
  "/chat/api":  { "target": "https://<backend-chat>", "changeOrigin": true, "pathRewrite": { "^/chat": "" } },
  "/chat/hubs": { "target": "https://<backend-chat>", "changeOrigin": true, "ws": true, "pathRewrite": { "^/chat/hubs": "/api/hubs" } },
  "/chat":      { "target": "https://localhost:4300", "changeOrigin": true, "pathRewrite": { "^/chat": "" } }
}
```

  On the server, the same mapping in the reverse proxy (IIS / YARP). The remote builds its URLs relative to the
  prefix, never with the backend's host.

### 17.6 Expose and load routes (with fallback)

```ts
// remote's app.routes.ts: what it exposes as './routes'
export const routes: Routes = [
  {
    path: '',
    providers: [OrdersStore],                        // domain's own providers
    loadComponent: () => import('./orders-list/orders-list').then((m) => m.OrdersList),
  },
  { path: ':id', loadComponent: () => import('./order-detail/order-detail').then((m) => m.OrderDetail) },
];

// shell's app.routes.ts: function that receives the initFederation result
export const routes = ({ loadRemoteModule }: NativeFederationResult): Routes => [
  {
    path: 'orders',
    canMatch: [canViewOrders],
    loadChildren: () =>
      loadRemoteModule<{ routes: Routes }>('orders', './routes')
        .then((m) => m.routes)
        .catch(() => [{ path: '**', component: RemoteUnavailable }]),
  },
];
```

- **Expose routes, load with `loadChildren`.** The remote owns its internal navigation; the shell
  only knows the prefix. `routes` is a function because when the routes are built there is no injector yet.
- **Always a fallback.** Remote down or with a broken deploy: the shell shows `RemoteUnavailable`
  ("Pedidos no está disponible, reintentá en unos minutos") and the rest of the portal keeps working. Without
  `catch`, the whole navigation fails.
- Domain providers in the route (`providers: [...]`), not in the remote's `app.config.ts`, which the
  shell does not run. They are released on leaving only with `withAutoCleanupInjectors()` (§17.3).
- Access guards on the shell's route (`canMatch`): a remote the user has no access to is not
  downloaded.
- Remote that registers only on navigation: `initRemoteEntry(url, name)` in the `loadChildren`. By
  default, if the registration fails it does not reject (it warns in the console and the error shows up on the next
  `loadRemoteModule`); with `strict: { strictRemoteEntry: true }` in `initFederation` it rejects right away.

### 17.6.1 Expose an embedded component (widget)

When the remote is not a section but something that lives on every screen (chat, notifications),
an entry component is exposed and the shell creates it with `createComponent`.

```ts
// shell: chat-remote.ts
private readonly _nf = inject(MODULE_LOADER);

protected readonly chat = resource({
  params: () => this.user() || undefined,            // loaded only with a session
  loader: async ({ abortSignal }): Promise<true> => {
    const { EmbeddedChat } = await this._nf
      .as<{ EmbeddedChat: Type<unknown> }>()
      .loadRemoteModule('chat', './EmbeddedChat');
    if (abortSignal.aborted) return true;            // the user changed during the download
    const container = this._container();
    container.clear();
    container.createComponent(EmbeddedChat, {
      bindings: [
        inputBinding('user', this.user),
        inputBinding('visible', this.open),
        outputBinding<number>('unread', (n) => this.unread.set(n)),
      ],
    });
    return true;
  },
});
```

```html
<ng-container #container />
@if (chat.error()) {
  <p role="alert">No se pudo cargar el chat. Probá de nuevo más tarde.</p>
} @else if (chat.isLoading()) {
  <p>Cargando chat…</p>
}
```

- **`resource` + `loadRemoteModule`**: loading and error states with no extra code (the fallback from
  §17.6) and it reloads on its own if the user changes. With `params` at `undefined` (logout) the loader does not run and
  the previous widget stays mounted: logout calls `container.clear()`.
- **`createComponent` with `inputBinding` / `outputBinding`** when outputs need to be listened to.
- **Contract = inputs and outputs of the exposed component**, documented in the remote's README. The
  widget does not read shell services.
- **The remote is self-sufficient**: any app embeds it without declaring the remote's own styles or code.
  The only things the shell supplies:
  - the manifest entry and the proxy prefix (§17.5);
  - the `shared` (§17.4);
  - the theme and the component library (§17.9);
  - the token and the error exclusion (§17.8).
- Output from a remote's signal: `outputFromObservable(toObservable(signal))`, no `effect()`.
- Panel hidden without destroying: the widget stays alive to receive events (unread badge). The `visible`
  input tells it; destroying it on close would cut the socket.
- **Hidden with `display: none`.** With only `opacity` / `visibility`, the panel stays in the layout:
  `@defer (on viewport)`, `loading="lazy"` and `IntersectionObserver` see it as visible and download images with
  the panel closed.
- Animations are kept: `transition: opacity 0.2s, transform 0.2s, display 0.2s allow-discrete`
  for closing, plus `@starting-style` for opening ([13](./13-css3-layouts-animations.md) §13.19).
- **Embedded mode with `InjectionToken`** (`EMBEDDED_CHAT`, `factory: () => false`; the exposed
  component provides it as `true`): when embedded, the remote does not touch what belongs to the shell (title, favicon,
  theme on `<html>`, session storage, logout).
- Layout with `@container` and not `@media`: the width that matters is the panel's, not the screen's.
  Height from a custom property that the exposed component defines (`--chat-height`).

### 17.7 Communication and state between microfrontends

Base rule: **each microfrontend owns its business state.** Between microfrontends, only
identity and context (user, permissions, chosen unit) and one-off notices are shared. Each shared datum
is a contract between teams: the less, the better. Use the first mechanism that is enough:

| Mechanism | For | Condition |
| :--- | :--- | :--- |
| **URL** (params, query params) | What is being viewed: id, filters, tab | None; survives a refresh and a shared link |
| **Inputs / outputs** of the exposed component | Embedded widget (§17.6.1) | The shell creates the component |
| **Singleton service in the shared library**, state in signals (`UserSession`, `PortalContext`) | Live state that several read: session, permissions | The library in `shared` as a singleton and **exact same version** in all apps (§17.10). Monorepo lib: `sharedMappings` / `mappingsFromWorkspace` |
| **Events**: `CustomEvent` on `window`, or Native Federation v4's *Event Registry* (opt-in, typed streams with replay) | One-off notices between remotes that do not share a library | Typed payload (in the shared library or, without it, the same type in each app) and validated on receipt |
| `BroadcastChannel` | Notices between tabs (logout in all) | Same origin; validate the payload |

- **Signals for state, events for events.** A signal keeps only the last value: an event that
  arrives twice in a row is lost. What happens (message received, saved OK) travels as an event;
  what is (current user) lives in a signal.
- **A shared store** (signals or NgRx Signal Store) goes in the shared library, as a singleton,
  with writes through that store's methods. Never one store per microfrontend synchronized with another.
  Without a shared library there is no shared store: the shell passes state through inputs and listens to outputs.
- A remote **never imports code from another remote** or from the shell. What is common goes to a shared library; without it, each
  app has its own copy.
- Never `effect()` to synchronize state between microfrontends (rule 1): the state lives in a single
  service and the others read it.
- No global `window.myStatus` or `localStorage` as a bus: no types, no owner and readable by any
  script.

### 17.8 Auth, HTTP and interceptors

- **The shell owns the login.** It provides `provideHttpClient(withInterceptors([...]))`, the token and the
  global error handling. Remotes loaded as routes use the shell's injector: they inherit
  interceptors, spinner and errors ([05](./05-http-interceptors.md)) without declaring them.
- The remote does **not** call `provideHttpClient` again in its routes: it creates another `HttpClient` without the
  shell's interceptors.
- A component embedded with `createComponent` also goes through the shell's interceptors.
  **The remote's errors are excluded from the shell's global handling**: from the error modal and from the 401 that
  sends to "sesión vencida". A 401 from the remote does not close the shell's session.
- They are excluded with an `HttpContextToken` from the shared library ([05](./05-http-interceptors.md)) or,
  without a shared library, by their prefix. Here `startsWith` is fine: it only skips the handling, it does not add the
  token
  ([15](./15-security.md) §15.5). Never silence errors by status in general.
- Interceptor from a library: it is wrapped, and the wrapper goes **in place of** the original in
  `withInterceptors([...])`. It goes before any interceptor that prepends the host to the URL: with
  the URL already absolute, the `startsWith` excludes nothing.

```ts
const CHAT_URL = '/chat/';
const authErrorWithoutChat: HttpInterceptorFn = (req, next) =>
  req.url.startsWith(CHAT_URL) ? next(req) : authErrorInterceptor(req, next);
```

- The remote shows its own error (e.g. photo 404 = no photo; 401 = "no se pudo cargar el chat"). If
  the session really expired, the shell's next request detects it.
- **Identity**: the remote receives the token or session from the shell (shared singleton service), never
  reads it from the URL or from the shell's storage. A username passed without a token leaves identity in the
  client's hands ([16](./16-websocket-signalr.md) §16.9).
- Without a shared auth service: the widget exposes a function input (`getToken: () =>
  Promise<string>`) that the shell implements with its auth client. The widget uses it in its hub and in
  what the shell's interceptor does not cover.
- `authInterceptor` compares origin with `URL` ([15](./15-security.md) §15.5): the token goes only to the
  own APIs, never to a remote on another origin or to third parties.
- The remote's API under the same-origin prefix (`/chat/api/`) is own. When embedded, the remote's
  `app.config.ts` does not run (§17.3) and the shell's interceptor decides.
- With the `authInterceptor` from [15](./15-security.md) §15.5, the remote's API is a second own
  destination: same origin as the shell **and** path under `/chat/api/`, compared with `URL`. Without that second
  destination, if the shell's API is on another origin, the remote does not get the Bearer and "sesión vencida" appears.
- OIDC client: prefer its function-based validation (in angular-oauth2-oidc,
  `resourceServer.customUrlValidation`) and compare with `URL`, like §15.5.
- If the list is used (`allowedUrls`), the library compares with `startsWith`: each entry ends in
  `/`, relative (`/chat/api/`) or with origin (`https://api.example.com/`). Without the slash,
  `https://api.example.com.evil.com` receives the Bearer.
- Never `sendAccessToken: true` without a list or validation: the Bearer goes to every URL.
- A relative entry only matches if the URL arrives relative: same order as the wrapper above.
- The remote's back end accepts the shell's audience explicitly, without turning off audience
  validation.
- **When embedded, the remote does not offer "Cerrar sesión"**: the session belongs to the shell (with shared auth, its
  logout closes it entirely). It is hidden with the embedded-mode token (§17.6.1), like the theme.
- SignalR hub that several remotes use: it lives in the shared library as a singleton (one connection
  per tab, [16](./16-websocket-signalr.md) §16.2). Without a shared library, each remote has its own.
### 17.9 Styles and component library

- **Global theme and NG-ZORRO only once, in the shell.** The remote's `styles` in `angular.json` are not
  loaded when the shell loads it: the remote cannot depend on them.
- Remote styles in its components (emulated encapsulation, BEM, [07](./07-styles-scss.md)).
- **`ViewEncapsulation.None` only on the exposed component**, with everything nested under its host class
  (`.embedded-chat { ... }`) and as a documented exception: it is needed for resets and for what the
  remote draws in the CDK overlay (NG-ZORRO modals). Never loose global selectors, except
  `:root` with the `--chat-*` tokens, `@keyframes` and `@font-face` (see below).
- **Remote tokens with their own prefix** (`--chat-*`) in `:root`: the CDK overlay uses them, and it is
  drawn outside the component. Overlay classes also with a prefix (`.chat-modal`).
- The overlay class goes on **every** overlay of the remote, with each one's class input. E.g.:
  `nzClassName` (modal), `nzOverlayClassName` (dropdown, autocomplete), `nzPopoverOverlayClassName`,
  `nzTooltipOverlayClassName`, `nzPopconfirmOverlayClassName`, `nzDropdownClassName` (select,
  date-picker, tree-select), `nzWrapClassName` (drawer), `nzPopupClassName` (time-picker),
  `nzMenuClassName` (cascader) and `nzClass` (message, notification). An overlay without it ends up outside the
  scoped styles.
- Overlay without a class input (e.g. `NzContextMenuService`): the class goes on the content root
  (`<div class="chat-menu">`) and is added to the list of scoped selectors.
- **Whatever global the remote needs travels in the exposed component's styles**: tokens, icons,
  animations and utilities. It never depends on the shell loading them.
- The remote's own stuff goes in a separate partial (`_chat-global.scss`) used by the exposed component and
  by the standalone app's `styles.scss`. It goes with `@use` at root level, not nested: its `:root` with the tokens
  has to stay global. It carries only tokens in `:root`, `@keyframes` / `@font-face` and already
  prefixed rules (`.chat-*`).
- If there is a shared library, what comes from it (icons, animations) is loaded **scoped** with
  `meta.load-css`, under the host class and the overlay class. That way its class rules do not override the shell,
  which may have another version:

```scss
@use 'sass:meta';

.embedded-chat,
.chat-modal {
  interpolate-size: allow-keywords; // inherited (see below)
  @include meta.load-css('@corp/ui-shared/styles/icons');
  @include meta.load-css('@corp/ui-shared/styles/animations');
}
```

- Nested with `meta.load-css`, the library's `:root` and `html` match nothing: what is needed
  and inherited goes on the host class.
- `@keyframes` and `@font-face` always come out global: with the same name, the last one loaded wins
  in the shell too. With another library version, rename them with the remote's prefix or accept the
  override and note it.
- The full icon set weighs tens of kB: the remote's `anyComponentStyle` budget goes up, with the
  reason in the PR.
- Scoping adds one class of specificity. A remote adjustment on a library class is
  also written under the host class (`.embedded-chat .button .icon`), and tested embedded, not
  only standalone (§17.14).
- With icons via `mask` (the base class paints `background-color: currentColor` and the icon's class sets
  the mask), a class that does not arrive shows as a **filled square**.
- **New icon or utility that several apps use: to the shared library**, never a copy with
  extras in the remote. While the version is pending, the extra goes in a remote partial with a comment
  saying when it gets deleted.
- Without a shared library, the icons belong to the remote: classes with its prefix (`.chat-icon--*`) in its
  partial, or nested under its host class and the overlay class.
- What cannot be scoped is a contract with the shell: the CSS of the component library and of the
  CDK overlay. Loading it from the remote would override the shell's theme.
- The shell's NG-ZORRO reset prevails (e.g. `h1..h6` with color): fix it inside the exposed component's
  class, not by touching the shell.
- SCSS tokens and common partials from the shared library, if any (`@use` with `includePaths`,
  [07](./07-styles-scss.md) §7.1).
- Same component library and same version across the whole portal (§0: never mix two).

### 17.10 Versions and updates

- **Exact same version (patch too)** of Angular, CDK, NG-ZORRO, `@microsoft/signalr`, the auth
  client and the shared library (if any) in shell and remotes. A mismatch fails neither at
  compile time nor at load time:
  - v3 (classic runtime): deduplicates by exact `package@version` and does not evaluate `strictVersion`,
    `singleton` or `requiredVersion`. Every mismatch is two copies, with no warning.
  - v4: if the shell's version satisfies the remote's `requiredVersion`, the shell's is used. If it does not
    (with `strictVersion: true`), the remote downloads its own copy and warns in the console
    (`is islanded: its range rejects ...`).
  - Two copies of `@angular/core` are two Angulars on the page.
- **The installed version counts, not the range.** `^21.10.0` in one `package.json` and `^21.11.0` in another
  are compatible for npm, but may install different versions: in v3 they are two copies.
- Compare what is installed in shell and remotes before testing:

```bash
SHELL_DIR=../portal; REMOTE_DIR=../chat   # path to each repo
v() { node -p "require('$1/node_modules/$2/package.json').version" 2>/dev/null || echo '-'; }
# Add the auth client (e.g. angular-oauth2-oidc); `@corp/ui-shared` only if it exists.
for p in @angular/core @angular/common @angular/router @angular/cdk ng-zorro-antd @microsoft/signalr @corp/ui-shared; do
  echo "$p shell=$(v "$SHELL_DIR" "$p") remote=$(v "$REMOTE_DIR" "$p")"
done
```

- So that a mismatch fails at load and not in production midway through a flow (v4 only):
  `initFederation(manifest, { strict: { strictExternalCompatibility: true } })`.
- v4: `shareScope: autoShareScope()` in the config limits sharing to remotes with the same declared minor of `@angular/core` (default `level: 'minor'`).
- Diagnosis: Chrome's *Native Federation DevTools* extension (which version was chosen and why).
- **Bulk update**: shared library (if any) → remotes → shell, each with build and
  test against the shell.
- Multi-version (a remote on another major) only as a web component: `createApplication` +
  `createCustomElement`, a URL prefix of its own per remote so the routers do not collide. High
  cost: prefer the bulk update.

### 17.11 Deployment on IIS: cache and CORS

Start from the base `web.config` ([10](./10-environment-tooling.md) §10.2) and add, on each app's site:

```xml
<!-- No hash in the name: no cache, or the shell keeps loading the previous version
     after a deploy. `path` is relative to web.config: one per folder. -->
<location path="remoteEntry.json">
  <system.webServer>
    <staticContent>
      <clientCache cacheControlMode="DisableCache" />
    </staticContent>
  </system.webServer>
</location>
<location path="federation.manifest.json">
  <system.webServer>
    <staticContent>
      <clientCache cacheControlMode="DisableCache" />
    </staticContent>
  </system.webServer>
</location>
```

- Hashed chunks keep the long cache from §10.2.
- The Orchestrator also caches `remoteEntry.json` in memory: `hostRemoteEntry: { url, cacheTag:
  BUILD_HASH }` forces the new version after a deploy.
- **Remote on a different origin** than the shell: the ES modules are loaded with CORS. The remote's site responds
  `Access-Control-Allow-Origin` with the **exact origin of the shell**, never `*`. Better: same site
  with subfolders (`/orders/`) and no CORS.
- Exclude `remoteEntry.json` from the rewrite-to-`index.html` rule, like API routes.
- `<base href>` and `--base-href` of each remote according to its subfolder.

### 17.12 Security

- **Remote URLs only from the deploy's manifest.** Never built from query params, `localStorage`
  or user data: loading a remote means running its code with the user's session.
- Integrity: the v4 Orchestrator accepts SRI hashes per manifest entry. Use them when the remote
  is published on another site.
- Shell CSP: `script-src` with the remotes' origins, nothing more. With Trusted Types, allow the
  Orchestrator's `nfo` policy ([15](./15-security.md) §15.4).
- Each remote goes through its own audit (`npm audit`, §15.10): a vulnerable dependency in a remote
  runs with the session of the whole portal.
- `CustomEvent` / `postMessage` between remotes: validate shape and, in `postMessage`, `event.origin`
  (§15.7).

### 17.13 Diagnosis by symptom

Almost every integration error is a duplicated package or remote configuration that does not run when embedded
(`app.config.ts`, `styles`).

| Symptom | Cause | Fix |
| :--- | :--- | :--- |
| `Could not find the '@angular-architects/native-federation:build' builder's node package` (or `-v4:build`) | Dependencies not installed (e.g. after switching branches) | `npm i` |
| A change in `federation.config.*` or in a shared version is not reflected | `ng serve` does not hot-reload it, or the federation cache stayed | Restart `ng serve`; if it persists, delete `node_modules/.cache/native-federation` |
| `NG0201: No provider found for X. Source: Standalone[<Exposed>]` | The remote uses its own copy of the library that declares `X` (or that `X` depends on), and the providers are the shell's | Identical installed version (§17.10) and the package in the shell's `shared` (§17.4) |
| The `NG0201` changes token when fixing one | A library from the chain was shared but another is still duplicated | Walk the whole chain: each token in the error's `Path:` and the package that declares it |
| Remote with empty session or context (user `null`), with no error | Duplicated library: its `providedIn: 'root'` service is another instance | Same as `NG0201` |
| `NG0912` with shared library components (`lib-*`) | Duplicated library (same cause as `NG0201`) | Same as `NG0201` |
| `NG0912` only with internal classes (`_Something`, selector `ng-component`) and the library already in `shared` | Probable: internal chunk bundled once per entry point | Harmless if there is no `NG0201` and the component works; if not, treat it like the previous row |
| "sesión vencida" screen when opening the remote | 401 from the remote's API: the Bearer does not reach it or the shell's 401 interceptor does not exclude it | §17.8: Bearer to the remote's prefix and exclusion from the 401 interceptor |
| `@defer (on viewport)` or `loading="lazy"` load with the panel closed | Panel hidden with `opacity` / `visibility`: it stays in the layout | `display: none` (§17.6.1) |
| Icon as a filled square | The remote depends on global styles that do not travel when embedded | §17.9: load them scoped in the exposed component |
| `404` in the console for optional resources (photos) | The back end responds 404 when there is no data; the browser logs every 4xx and it cannot be silenced | Expected if the remote handles it (§17.8). If it bothers, agree with the back end on a `204` (contract change) |
| The remote loads standalone but not embedded | It depends on its `app.config.ts` or its global `styles`, which do not run when embedded | Providers in the exposed component or in the library; styles per §17.9 |

### 17.14 Manual verification

1. Shell with all the remotes: navigate to each one, refresh on an internal route (deep link). Widget:
   appears on login, survives navigation and closing the panel does not cut the socket.
2. Turn off a remote: the shell shows the fallback and the rest keeps working.
3. DevTools → Network: `@angular/core` and each shared package download only once. In v4,
   console with no version warnings (Native Federation DevTools to see what was chosen); in v3 the only
   proof is Network. In both, console with no `NG0201` / `NG0912` from the library.
4. Deploy of a remote: the open shell picks up the new version on reload (manifest and
   `remoteEntry.json` without cache).
5. Logout in the shell: the remotes lose the session (shared singleton service) and so do the other
   tabs (`BroadcastChannel`). A 401 from the remote's API does not log the user out of the shell.
6. Styles: no shell screen changes when a remote loads; the remote's modals and icons
   look right, and the embedded remote looks the same as standalone.
7. Each build configuration compiles with the federation builder.
8. The remote still works standalone (`ng serve` on its port).

### 17.15 Antipatterns

| Antipattern | Instead |
| :--- | :--- |
| Microfrontend to reuse components | Shared npm library |
| One remote per component or per screen | One remote per business domain |
| webpack Module Federation in a new project | Native Federation |
| Remote URLs in `environment.ts` | `federation.manifest.json` per environment |
| `loadRemoteModule` imported from the package (v4) | The one from `initFederation`, via DI |
| `loadRemoteModule` without `catch` | `RemoteUnavailable` fallback |
| `provideHttpClient` / own login in the remote | It inherits them from the shell |
| Remote that imports code from another remote | What is common to a shared library; without it, each remote has its own copy |
| Business state shared between remotes | URL, inputs / outputs or minimal context service |
| One store per microfrontend synchronized with another | Singleton store in the shared library; without it, inputs / outputs |
| Events as signals | `CustomEvent` / Event Registry; signals for state |
| Relying on `strictVersion` to detect mismatches | Exact versions + `strictExternalCompatibility` (v4) |
| Same range (`^x.y`) in `package.json` as proof of same version | Compare what is installed (§17.10) |
| Shell that shares a short list and remote with `shareAll` | Same strategy; list only with the complete chain (§17.4) |
| Remote with its own copy of the library's icon set | New icon to the library |
| Remote that needs the shell to load its global styles | In the exposed component: own partial with `@use` and the library with scoped `meta.load-css` (§17.9) |
| Shell 401 interceptor that also acts on the remote's API | Exclude the remote's prefix |
| Remote's "Cerrar sesión" visible when embedded | Hidden in embedded mode |
| Global theme or loose global selectors in the remote | Theme in the shell; `None` only on the exposed component, under its class |
| Remote widget destroyed when the panel closes | Alive and hidden, `visible` input |
| Remote that touches the shell's title, favicon or theme | Embedded-mode `InjectionToken` |
| Identity by username passed from the shell without a token | Shell's token or session, identity in the back end |
| `remoteEntry.json` or manifest with long cache | `DisableCache` in `web.config` + `cacheTag` |
