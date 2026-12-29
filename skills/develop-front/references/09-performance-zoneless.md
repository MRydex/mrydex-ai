## 9. Performance and Zoneless

**Contents:**

- [9.1 Zoneless: what triggers change detection and what does not](#91-zoneless-what-triggers-change-detection-and-what-does-not)
- [9.2 Typical mistakes when migrating to zoneless](#92-typical-mistakes-when-migrating-to-zoneless)
- [9.3 `@defer` for heavy code and components](#93-defer-for-heavy-code-and-components)
- [9.4 `track` in `@for`](#94-track-in-for)
- [9.5 `NgOptimizedImage`](#95-ngoptimizedimage)
- [9.6 Lazy loading of routes: `loadComponent` / `loadChildren`](#96-lazy-loading-of-routes-loadcomponent--loadchildren)
  - [9.6.1 Recreate component and services when navigating to the same route](#961-recreate-component-and-services-when-navigating-to-the-same-route)
  - [9.6.2 Router resources: route data without resolvers (v22.2+)](#962-router-resources-route-data-without-resolvers-v222)
  - [9.6.3 Browser Navigation API (experimental)](#963-browser-navigation-api-experimental)
  - [9.6.4 Guards and router configuration](#964-guards-and-router-configuration)
  - [9.6.5 Keep a screen when going back and forth (list → detail)](#965-keep-a-screen-when-going-back-and-forth-list--detail)
- [9.7 Incremental hydration and event replay](#97-incremental-hydration-and-event-replay)
  - [9.7.1 SSR: render mode per route, pending tasks and transfer cache](#971-ssr-render-mode-per-route-pending-tasks-and-transfer-cache)
- [9.8 Bundle budgets and analysis](#98-bundle-budgets-and-analysis)
- [9.9 Virtual scroll for long lists](#99-virtual-scroll-for-long-lists)
  - [9.9.1 Lists that grow live (chat, logs, feeds)](#991-lists-that-grow-live-chat-logs-feeds)
- [9.10 Expensive `computed()` and functions called from the template](#910-expensive-computed-and-functions-called-from-the-template)
  - [9.10.1 Heavy computation in a Web Worker](#9101-heavy-computation-in-a-web-worker)
- [9.11 Memory leaks: `DestroyRef` and `takeUntilDestroyed`](#911-memory-leaks-destroyref-and-takeuntildestroyed)
- [9.12 Profiling: Chrome DevTools and Angular DevTools](#912-profiling-chrome-devtools-and-angular-devtools)
- [9.13 Quick checklist](#913-quick-checklist)

### 9.1 Zoneless: what triggers change detection and what does not

Without Zone.js, Angular no longer "knows" that something changed by patching `setTimeout`/`Promise`/DOM events:
it only re-renders when it receives an **explicit notification**. Knowing the exact list is the basis of
everything else in this file.

**Does trigger CD:**

| Trigger                                         | Example                                                 |
|--------------------------------------------------|----------------------------------------------------------|
| A **signal** read in the template changes         | `count.set(count() + 1)` with `{{ count() }}` in the HTML  |
| A **template/host event** runs                    | `(click)="onAddElement()"`, `host: { '(click)': '...' }` |
| `AsyncPipe` receives a new Observable value       | `{{ data$ \| async }}`                                    |
| `ComponentRef.setInput()` (components created from TS) | `ref.setInput('user', u)` |
| `ChangeDetectorRef.markForCheck()`                | Exceptional: only when wrapping a non-reactive third-party API |

**Does not trigger CD by itself** (and in zoneless it is no longer worth trying):

- `setTimeout` / `setInterval`: with Zone.js they "sneaked in" a global check; in zoneless they do nothing.
- A `Promise` resolved outside a signal/resource: the `.then()` runs, but nothing tells
  Angular that it has to repaint.
- Callbacks from third-party libraries that touch the DOM or mutate state outside Angular (a map,
  a chart, a raw WebSocket).
- Mutating a signal **without** calling `set()`/`update()` (in-place mutation, see
  [02-typescript-signals.md](./02-typescript-signals.md) §2.5): the signal compares by reference, so
  if the object/array does not change reference, Angular does not even find out that it "changed".

> **Why it matters**: every `effect()`/`setTimeout` that someone adds "to force the refresh" is a
> sign that the data is missing a model as a signal, `computed()` or resource. The solution is almost always
> reactive, not imperative (see the replacements table in
> [02-typescript-signals.md](./02-typescript-signals.md) §2.7).

### 9.2 Typical mistakes when migrating to zoneless

- **Leaving `zone.js` in `polyfills` of `angular.json`** after migrating: if it is still loaded, the app
  goes back to behaving (and weighing) like a zone-based one, and hides reactivity bugs that later
  blow up in production if someone removes it.
- **Using `setTimeout`/`setInterval` expecting that "something will refresh anyway"**: in zoneless nothing
  happens. Replacement: signal + `computed()`, or `debounced()` for timing (§2.5).
- **Depending on `NgZone.onMicrotaskEmpty` / `onUnstable` / `onStable`**: these observables **never
  emit** in a zoneless application. If legacy code listens to any of them, it has to be migrated to
  `afterNextRender()` / `afterRenderEffect()` or to the corresponding domain signal.
- **Forms that write state outside signals** (`setValue`/`patchValue` of Reactive
  Forms) do not trigger CD by themselves in zoneless. Does not apply if the team already uses only Signal
  Forms (§6), but it is the technical reason why Reactive Forms is forbidden in new code.
  Any legacy Reactive Forms code that coexists with the migration needs to be connected
  manually to a change notification.
- **`ChangeDetectorRef.detectChanges()`/`markForCheck()` scattered "just in case"**: if they have to be
  called often, the state is not well modeled in signals. It is the same red flag as a
  synchronization `effect()` (§2.7).
- **Mutating in place an array or object that is passed as input to a library component**: since
  NG-ZORRO 22 all its components are `OnPush` (like those of Angular Material), so
  `this.rows.push(x)` does not repaint an `nz-table`. Always update immutably:
  `rows.update(f => [...f, x])`.
- **To detect bindings that change without notifying** (the typical bug after migrating), in development:
  `provideCheckNoChangesConfig({ exhaustive: true, interval: 1000 })` (developer preview). It periodically
  checks the whole tree and throws `ExpressionChangedAfterItHasBeenCheckedError` where a value
  changed without a signal. Only in the development `app.config`, never in production.

### 9.3 `@defer` for heavy code and components

`@defer` splits a block from the initial bundle and loads it on demand. Use on heavy components,
modals, charts, below-the-fold content.

```html
@defer (on viewport) {
  <app-heavy-chart [data]="data()" />
} @placeholder (minimum 200ms) {
  <div class="heavy-chart__placeholder">Cargando…</div>
} @loading (after 100ms; minimum 500ms) {
  <app-spinner />
} @error {
  <p>No se pudo cargar el gráfico.</p>
}
```

**Available triggers** (default: `on idle`):

| Trigger                     | Fires when…                                                 |
|------------------------------|--------------------------------------------------------------|
| `on idle` / `on idle(500)`   | The browser becomes idle (with optional timeout in ms)       |
| `on viewport` / `on viewport(ref)` | The block (or the `ref` element) enters the viewport    |
| `on viewport({ trigger: ref, rootMargin: '100px', threshold: 0.5 })` | Same, with the `IntersectionObserver` options (except `root`). Inside a container with its own scroll (table, panel, modal) `rootMargin` does not bring the load forward: use `scrollMargin: '100px'` (v22.3+) |
| `on interaction` / `(ref)`   | Click/keydown on the block or on `ref`                        |
| `on hover`                   | Hover on the block                                            |
| `on timer(500ms)`            | The indicated time passes                                     |
| `on immediate`               | As soon as the initial render resolves (without waiting for idle) |
| `when condicion`             | A custom expression becomes `true`                            |

`prefetch` downloads the code **before** showing it, without rendering it yet: combine "lazy" render
triggers with a more aggressive prefetch:

```html
@defer (on interaction; prefetch on idle) {
  <app-heavy-modal />
}
```

With a button that opens the block, `prefetch on hover(ref)` downloads the code when the pointer reaches the
button and `on interaction(ref)` shows it on click. On touch there is no hover: there it downloads on click.

```html
<button type="button" #open>Ver gráfico de ventas</button>

@defer (on interaction(open); prefetch on hover(open)) {
  <app-sales-chart />
}
```

For heavy services (not components), use `injectAsync()` instead of `@defer` (see
[02-typescript-signals.md](./02-typescript-signals.md) §2.14).

**`@if` is not lazy loading**: it hides the component, but its code already traveled in the initial bundle. For
a heavy block that is shown and hidden (tab, panel), `@defer` inside the `@if`: the `@if` decides
whether it is visible and the `@defer` downloads the chunk the first time. `when` alone is not enough: it fires once and then
does not hide again.

```html
@if (activeTab() === 'charts') {
  @defer (on immediate) {
    <app-analytics [data]="data()" />
  } @placeholder {
    <app-skeleton />
  }
}
```

When `@defer` does **not** split the code (the component ends up in the initial bundle anyway):

- The dependency is used outside the `@defer` in the same file, or in a `viewChild()`.
- It is imported from a barrel (`index.ts`): the bundler treats the barrel as a single module. Import
  from the component file.
- With HMR active (`ng serve` default) all `@defer` chunks are downloaded at startup, without
  respecting triggers. To test triggers: `ng serve --no-hmr`.

### 9.4 `track` in `@for`

`@for` **requires** a `track` expression; there is no way to omit it. Choosing it badly cancels the benefit:

```html
<!-- ❌ BAD — track by index: when inserting/deleting in the middle, Angular reuses the rows wrongly
     and re-renders more than needed (or carries over the wrong row state, e.g. a focused input) -->
@for (item of items(); track $index) {
  <app-item-row [item]="item" />
}

<!-- ✅ GOOD — track by stable identity: Angular reorders the existing DOM instead of recreating it -->
@for (item of items(); track item.id) {
  <app-item-row [item]="item" />
}
```

`track $index` is only acceptable in **truly static** lists (that are never reordered, nor have
intermediate items inserted or removed). For the rest, always a stable identifier of the data
(`id`, `key`), never the whole object (it changes reference on every fetch even if the `id` is
the same, and the reconciliation benefit of `track` is lost).

### 9.5 `NgOptimizedImage`

```ts
import { NgOptimizedImage } from '@angular/common';

@Component({
  imports: [NgOptimizedImage],
})
```

```html
<!-- LCP image (the largest above the fold): priority + explicit dimensions -->
<img ngSrc="hero.jpg" width="800" height="400" priority />

<!-- Rest of the images: lazy by default -->
<img ngSrc="avatar.jpg" width="48" height="48" />

<!-- Dynamic-size container: fill (the parent needs position relative/absolute/fixed) -->
<div class="card__cover-wrapper">
  <img ngSrc="cover.jpg" fill />
</div>
```

- `ngSrc` replaces `src` (Angular needs to control `loading` before the browser starts
  the download; with a normal `src` it would already be too late).
- `priority` on the LCP image: sets `fetchpriority="high"`, `loading="eager"` and generates the `preload`
  link in SSR. **Without this, the largest image of the initial viewport competes for bandwidth with
  everything else** and worsens LCP.
- `width`/`height` always, to reserve the space and avoid layout shift (CLS). Responsive image:
  intrinsic dimensions of the file (the on-screen size comes from CSS). Fixed-size image:
  the rendered size, with the same aspect ratio. With `fill` they are not used (the parent defines the size).
- There can be more than one `priority` image per page if the LCP changes depending on screen size.
- Does not apply to inline base64 images.
- Image created in code (preload before a `src` change in a viewer or carousel): wait for
  `await img.decode()` before showing it. A finished download is not enough: it still has to be decoded, and without
  that a flicker is seen. `decode()` rejects if the image fails: it goes in `try` / `catch`.

**Responsive images and CDN:**

```html
<!-- sizes is required for it to generate the responsive srcset -->
<img ngSrc="banner.jpg" width="1600" height="600" sizes="(max-width: 48em) 100vw, 50vw" placeholder />
```

```ts
// app.config.ts: CDN loader (automatic preconnect to the domain passed as literal)
providers: [provideImgixLoader('https://img.example.com/')],
```

- With a loader, `ngSrcset="100w, 200w"` or `"1x, 2x"` builds the `srcset` (without file names).
- `placeholder` shows a blurred version while loading; it **needs a loader** (without one, pass a
  base64 data URL under 4 KB). `[placeholderConfig]="{ blur: false }"` removes the blur.
- Custom loader: provide a function in the `IMAGE_LOADER` token; `loaderParams` passes it extra data.
  `IMAGE_CONFIG` adjusts `breakpoints` and `placeholderResolution`.
- If the domain goes in a variable, Angular does not generate the `preconnect`: add it by hand in
  `index.html`.

### 9.6 Lazy loading of routes: `loadComponent` / `loadChildren`

```ts
// app.routes.ts
export const routes: Routes = [
  {
    path: 'items',
    loadComponent: () => import('./items/items').then((m) => m.Items),
  },
  {
    path: 'admin',
    loadChildren: () => import('./admin/admin.routes').then((m) => m.ADMIN_ROUTES),
  },
];
```

- `loadComponent` for a single route/component; `loadChildren` for a subtree of routes of a whole
  feature. Both generate a **separate chunk** that is only downloaded when navigating there.
- Any route that is not part of the initial flow (login → dashboard) is a candidate for lazy loading.
- `provideRouter(routes, withComponentInputBinding())` keeps working the same with lazy routes: route
  parameters arrive as `input()` in the loaded component.

#### 9.6.1 Recreate component and services when navigating to the same route

By default the router **reuses** the component instance if the route configuration does not
change (e.g. `/items/1` → `/items/2`, or a link that points to the current route). The previous state
stays alive: signals, forms, component services. **Do not clean that state by hand**
(resets, reset `linkedSignal`, flags). Force Angular to destroy and recreate everything:

```ts
import { Component, DestroyRef, inject } from '@angular/core';
import { Router } from '@angular/router';

@Component({
  selector: 'app-detail-item',
  templateUrl: './detail-item.html',
  providers: [DetailItemStore], // recreated together with the component
})
export class DetailItem {
  private readonly _router = inject(Router);
  private readonly _destroyRef = inject(DestroyRef);

  constructor() {
    this._forceRecreate();
  }

  private _forceRecreate(): void {
    const strategy = this._router.routeReuseStrategy;
    const original = strategy.shouldReuseRoute.bind(strategy); // bind: a custom strategy can use `this`
    strategy.shouldReuseRoute = () => false;

    // The strategy is global to the Router: restore it when leaving this route
    this._destroyRef.onDestroy(() => {
      strategy.shouldReuseRoute = original;
    });
  }
}
```

If the link points to the **exact same URL**, the router ignores the navigation
(`onSameUrlNavigation: 'ignore'` by default) and the component is not recreated. Enable it in the
configuration:

```ts
// app.config.ts
provideRouter(routes, withComponentInputBinding(), withRouterConfig({ onSameUrlNavigation: 'reload' }));
```

What is recreated and what is not:

| Recreated | Not recreated |
| :--- | :--- |
| The route component and its children | `providedIn: 'root'` services |
| Services in the `@Component` `providers` | Services in the `Route` `providers` (its injector is created only once) |

- State that must be reset goes in a service declared in the component's `providers`, never in
  `root` nor in the route's `providers`.
- Capturing and restoring works because in a navigation the router destroys the outgoing **before** creating
  the incoming (`deactivateChildRoutes` and then `activateChildRoutes`, `ActivateRoutes.activate`): the new
  component captures the already restored strategy. With two live instances at the same time (the component in two
  outlets) or a strategy that reuses views (`shouldDetach`) that order does not hold and the strategy can
  end up at `false`: there, the global strategy below.
- `shouldReuseRoute = () => false` applies to the **whole active tree**, including parent layouts: they are also
  recreated while the strategy is active. That is why it is restored in `DestroyRef.onDestroy`.
- If the app has a heavy layout (menu, header with state) or several routes need this
  behavior, use a global strategy that only recreates the marked routes:

```ts
// shared/services/routing/recreate-route-strategy.ts
export class RecreateRouteStrategy extends BaseRouteReuseStrategy {
  override shouldReuseRoute(future: ActivatedRouteSnapshot, current: ActivatedRouteSnapshot): boolean {
    if (future.routeConfig?.data?.['recreate'] === true) return false;
    return future.routeConfig === current.routeConfig;
  }
}

// app.config.ts
{ provide: RouteReuseStrategy, useClass: RecreateRouteStrategy }

// feature.routes.ts
{ path: ':id', loadComponent: () => import('./detail-item/detail-item').then((m) => m.DetailItem), data: { recreate: true } }
```

#### 9.6.2 Router resources: route data without resolvers (v22.2+)

**Developer preview since v22.2.** `resources` on the `Route` replaces resolvers: the router
starts the load before activating the component, in **parallel** between parent and child routes (no
cascade of nested resolvers), and the params arrive as signals. With `nonBlocking()` the page
renders right away and the data arrives later.

```ts
// products.routes.ts
import { nonBlocking, Routes } from '@angular/router';

export const PRODUCTS_ROUTES: Routes = [
  {
    path: ':id',
    loadComponent: () => import('./product-detail/product-detail').then((m) => m.ProductDetail),
    resources: (ctx) => ({
      // Blocking (default): navigation waits; the component receives the value
      product: httpResource<Product>(() => `${environment.API_URL}products/${ctx.params().id}`),
      // Non-blocking: renders now; the component receives the whole Resource
      reviews: nonBlocking(
        httpResource<Review[]>(() => `${environment.API_URL}products/${ctx.params().id}/reviews`),
      ),
    }),
  },
];
```

```ts
// product-detail.ts: requires provideRouter(routes, withRouterResources(), withComponentInputBinding()).
// Without withRouterResources() the router ignores `resources` without error.
export class ProductDetail {
  readonly product = input.required<Product>();
  readonly reviews = input.required<Resource<Review[]>>(); // isLoading() / error() / value() in the template
}
```

- **`nonBlocking` first**: the page appears right away and the component shows the resource's `isLoading()` / `error()`.
  **Blocking** only when the page has nothing to show without the data (the product) or
  an error has to cancel the navigation; secondary things (reviews, recommendations, a
  side card) never block.
- A **blocking** error cancels the navigation (there `RedirectCommand` is useful, e.g. 404 → listing).
  A **non-blocking** error is UI only: the navigation already finished, `RedirectCommand` does nothing;
  handle the `error()` in the template or redirect with `router.navigateByUrl` from the loader.
- Reads only. Mutations with `HttpClient` in the service (§4.12).
- **Reload without renavigating**: the component only receives the value of the blocking resource. To
  `reload()` or read the state: `inject(ActivatedRoute).resources?.['product']`.
- **Inheritance** (v22.3): a child route receives the resources of its ancestors, also
  as inputs. A resource of its own with the same name hides the inherited one.
- **Child resource that depends on one from the parent** (v22.3): `chain()` inside `params`, without waiting
  for the parent to start. If the parent fails, the child fails with `ResourceDependencyError`.

```ts
resources: (ctx) => ({
  permissions: resource({
    // ctx.resources() is read ONLY inside params: in the `resources` body it throws `NG04020` and navigation fails
    params: ({ chain }) => chain(ctx.resources()['user'] as Resource<User>).role,
    loader: ({ params: role }) => loadPermissions(role),
  }),
}),
```

- Since v22.3 the `loadComponent` chunk downloads **in parallel** with the `resources`. With `ResolveFn` it only downloads
  when the guards and resolvers finish: another reason not to use them.
- New code: router resources instead of `ResolveFn`. Existing resolvers are not migrated unless
  that route is touched. It is developer preview: confirm the API on `angular.dev` before using anything
  not covered here.
- If the data is used only by the component and there is no need to bring the load forward, an `httpResource` in the
  component is still the simplest (§4.3).

#### 9.6.3 Browser Navigation API (experimental)

`provideRouter(routes, withExperimentalPlatformNavigation())` (v21.1+) makes the router intercept
the browser's Navigation API: a plain `<a href="/users/5">` navigates as an SPA without `routerLink`,
and the browser restores scroll and focus. The Navigation API is Baseline since Jan 2026; what is experimental is
the router integration.

- **Do not use in production**: the official docs mark it "highly experimental". Known bugs: it intercepts
  `<a download>` (the file is not downloaded) and native POST forms.
- `window.navigation` does not exist on the server: with SSR/prerender it breaks if enabled without checking.
- Until it is stable, keep using `routerLink`.

#### 9.6.4 Guards and router configuration

**Functional** guards (`CanActivateFn`, `CanActivateChildFn`, `CanDeactivateFn`, `CanMatchFn`),
never classes. They are UX: the real authorization is done by the back (15 §15.5).

```ts
// core/guard/auth-guard.ts
export const authGuard: CanActivateFn = (_route, state) =>
  inject(Auth).authenticated() ||
  inject(Router).createUrlTree(['/login'], { queryParams: { returnUrl: state.url } });
```

`authenticated()` is synchronous: it works with the token in memory. With a cookie-only session the front does not know whether
there is a session until it asks the backend: the guard is `async` and waits for `restore()` (15 §15.5).

- To redirect, **return** a `UrlTree` or a `RedirectCommand` (this one accepts navigation
  options: `new RedirectCommand(urlTree, { skipLocationChange: true })`). To show the
  "not found" page **keeping the requested URL in the address bar**:
  `new RedirectCommand(router.parseUrl('/no-encontrado'), { browserUrl: router.currentNavigation()?.finalUrl })`.
  `browserUrl` changes only the address bar; `params` and `data` are those of the real route. Since v22.2 the
  `RedirectCommand` can also be **thrown** (22.2.4+ so that it respects the order of the guards); prefer
  returning it. Throwing it is useful from a nested helper, where a `return` does not reach the guard:

  ```ts
  const requireSession = (url: string): never => {
    throw new RedirectCommand(inject(Router).createUrlTree(['/login'], { queryParams: { returnUrl: url } }));
  };
  ```

  - ❌ `router.navigate()` inside the guard and `return false`.
  - ❌ `alert()` / `confirm()` or touching the DOM (`document.body.innerHTML = ...`) inside the guard: return a
    `UrlTree` to a route that explains (`/tab-limit`, `/no-permission`).
  - `returnUrl` is validated when used (15 §15.7).
- `canActivateChild` runs once for each child route: a single guard on the parent instead of repeating it.
- `canMatch` returns `false` and the router **keeps trying** the following routes: it is useful so that the same
  `path` loads a different component depending on role or feature flag, without downloading the other chunk.
  Third parameter `currentSnapshot` (required in the interface since v22).
- Several guards on a route start **in parallel**; the result of the first one in the array that did not
  return `true` wins. A guard does not depend on another: shared logic goes in a service.

**Unsaved changes** (`canDeactivate`), with the `dirty()` of Signal Forms:

```ts
// shared/guards/unsaved-changes-guard.ts
export interface WithForm {
  readonly form: FieldTree<unknown>;
}

export const unsavedChangesGuard: CanDeactivateFn<WithForm> = (component) =>
  !component.form().dirty() ||
  inject(Confirm).ask('Hay cambios sin guardar. ¿Salir igual?'); // own modal, Promise<boolean>
```

- After saving, `reset()` of the form ([06](./06-signal-forms.md) §6.8) so that the guard does not ask again.
- It does not cover closing the tab or reloading: for that, `beforeunload` only while there are changes
  ([16](./16-websocket-signalr.md) §16.5). Without `effect`: `host: { '(window:beforeunload)': 'onBeforeUnload($event)' }` and, inside,
  `if (this.hasChanges()) event.preventDefault();` (the browser shows its own warning, it is not customizable).
- Back button: `withRouterConfig({ canceledNavigationResolution: 'computed' })` in `provideRouter`, so that the history
  ends up right when the guard cancels. v20 without Signal Forms: `dirty` is the `computed` of the alternative in §6 (intro).

**Configuration** (`app.config.ts`):

```ts
provideRouter(
  routes,
  withComponentInputBinding(),
  withInMemoryScrolling({ scrollPositionRestoration: 'enabled', anchorScrolling: 'enabled' }),
  withPreloading(PreloadAllModules),
),
```

- `withComponentInputBinding()`: by default the router writes `undefined` into **every** input of the
  routed component that is not in params, query params or `data`. An `input('list')` loses its
  default and its type lies. If the routed component has inputs that do not come from the router:
  `withComponentInputBinding({ unmatchedInputBehavior: 'undefinedIfStale' })` (v22+), which writes
  `undefined` only into the inputs that the router had already filled (e.g. a query param that was removed).
- `withInMemoryScrolling`: goes back to the top when navigating and restores scroll with back / forward. Without
  this, the new page opens at the scroll position of the previous one.
- **v22.3**: a link that only changes a query
  param (tabs by `?tab=`, filters) must not jump to the top: `scroll="manual"` on that `routerLink` and
  the rest of the links keep the global restoration. Use it only if the installed `@angular/router`
  has it (otherwise, the template fails to compile).

```html
<a routerLink="." [queryParams]="{ tab: 'reviews' }" scroll="manual">Reseñas</a>
```

- **`focusReset: 'manual'`** (`@experimental 22.3`): only has an effect with
  `withExperimentalPlatformNavigation()`. In that mode the browser moves focus to `<body>` (or to the
  first `autofocus`) at the end of each navigation: a search box that writes the query param while it is
  being typed loses focus on every key. In that navigation:
  `this._router.navigate([], { queryParams: { q }, focusReset: 'manual' })`. Without the Navigation API it is
  not needed.
- **Error boundary per route** (`@developerPreview 22.3`): `errorComponent`
  on the route shows a fallback inside the `<router-outlet>` when the routed component fails
  (constructor, DI, `ngOnInit`, template, loader of a `resource()`); layout, menu and sibling outlets
  stay alive. Use it only if the installed `@angular/router` has it.
  - Without `withErrorBoundaries()` in `provideRouter`, `errorComponent` **is ignored**. That is also where
    `defaultErrorComponent` (routes without their own fallback) and `onError` (telemetry, §5.3) go.
  - The fallback receives the error through `readonly error = input<Error>()` and, with
    `withComponentInputBinding()`, the route params. It is imported eagerly: it does not support `loadComponent`.
  - It does not catch guards or resolvers (that is `NavigationError`: `withNavigationErrorHandler`) or an error
    of the fallback itself. For a part of the template: `@boundary` (§3.12).
  - It has no `reset` like `@boundary`: you leave the fallback by navigating (a link or `router.navigateByUrl`).
  - Fallback text: same rules as §3.12 (no stack or internal details, §15).

```ts
// app.config.ts
provideRouter(routes, withComponentInputBinding(), withErrorBoundaries({ defaultErrorComponent: RouteError }));
// app.routes.ts
{ path: 'inventory/:sku', component: InventoryDetail, errorComponent: InventoryError }
```

- `withPreloading(PreloadAllModules)`: downloads the lazy chunks in the background after
  startup. With many heavy features, a custom `PreloadingStrategy` that preloads only the
  marked routes (`data: { preload: true }`) and does not spend data on data saver or slow network:

```ts
type Connection = { saveData?: boolean; effectiveType?: string };

@Injectable({ providedIn: 'root' })
export class SelectivePreloading implements PreloadingStrategy {
  preload(route: Route, load: () => Observable<unknown>): Observable<unknown> {
    // Chromium only; in Safari and Firefox it is undefined and preloads normally
    const connection = (navigator as Navigator & { connection?: Connection }).connection;
    const limitedNetwork = connection?.saveData || connection?.effectiveType?.includes('2g'); // '2g' and 'slow-2g'
    return route.data?.['preload'] && !limitedNetwork ? load() : of(null);
  }
}
// app.config.ts: withPreloading(SelectivePreloading)
// { path: 'reports', loadComponent: () => import('./reports/reports'), data: { preload: true } }
```

- **v22 (breaking)**: `paramsInheritanceStrategy` becomes `'always'` by default. A child route sees
  the params of all its parents. If a child uses a param with the same name as the parent,
  rename it. Go back to the previous behavior (`withRouterConfig({ paramsInheritanceStrategy:
  'emptyOnly' })`) only when migrating.

**Routes**:

- `redirectTo` accepts a function that receives the partial snapshot (`params`, `queryParams`) and
  returns `string` or `UrlTree`; since v20 also `Promise` or `Observable`. For redirects that
  depend on the URL; if they depend on permissions, it is a guard.
- `matcher` instead of `path` when the URL cannot be expressed with fixed segments and `:param` (a prefix inside the
  segment like `/@user`, or telling a numeric `/:id` from a `/:slug`). It receives the `UrlSegment[]` and returns
  `{ consumed, posParams }` or `null` if it does not match; the `posParams` arrive as normal params (also with
  `withComponentInputBinding()`). It is not combined with `path`, and fixed routes go first in the array:

  ```ts
  // /@ana → Profile with user = 'ana'
  export const userMatcher: UrlMatcher = (segments) => {
    const [first] = segments;
    return segments.length === 1 && first.path.startsWith('@')
      ? { consumed: segments, posParams: { user: new UrlSegment(first.path.slice(1), {}) } }
      : null;
  };
  // { matcher: userMatcher, component: Profile }
  ```

- `loadComponent` / `loadChildren` run in the route's injection context (v20.1+): they can
  use `inject()`.
- `providers` on the `Route` for a service that lives with a lazy feature (created once and not
  recreated when coming back, §9.6.1; except with `withAutoCleanupInjectors()`, [17](./17-microfrontends.md) §17.3). State that resets: component `providers`.
- Nested routes: `children` + `<router-outlet />` in the parent layout. Named outlets only for
  a panel that navigates independently of the page. `routerOutletData` (v19+) passes data from the parent to the
  child route component, which reads it as a signal with `inject(ROUTER_OUTLET_DATA)`, without a service.
- `runGuardsAndResolvers: 'paramsOrQueryParamsChange'` when guards or resources have to
  run again when a query param changes (by default only with route param changes). Since
  v21.1, the function form runs in an injection context.

**Router state in signals**:

- `isActive(url, router, options?)` (v21.1+) returns a `Signal<boolean>`. It is useful for the active
  class outside a link, instead of subscribing to `router.events`:
  `readonly inSettings = isActive('/config', this._router, { paths: 'exact' });`
- `router.lastSuccessfulNavigation()` (signal since v21) and `router.currentNavigation()` (usage example: §10.4)
  replace filtering `router.events` to know where you are or whether a navigation is in progress. To derive
  something from the active route tree (e.g. breadcrumbs from the `title` of each route), a `computed()` that reads
  `lastSuccessfulNavigation()` and walks `routerState.snapshot` ([12](./12-html5-semantics-seo.md) §12.8).
- **"Back" button that does not take the user out of the app**: `location.back()` only if there was a previous navigation
  inside the app; if the screen was opened directly (link, new tab, reload), go to a fixed route. Never
  `history.back()` blindly.

```ts
private readonly _router = inject(Router);
private readonly _location = inject(Location); // from @angular/common
readonly fallback = input('/');

onClickBack(): void {
  // previousNavigation is null on the app's first navigation: there is nowhere to go back to inside.
  if (this._router.lastSuccessfulNavigation()?.previousNavigation) {
    this._location.back();
  } else {
    this._router.navigateByUrl(this.fallback());
  }
}
```
#### 9.6.5 Keep a screen when going back and forth (list → detail)

Going from a list with search, filters and scroll to the detail destroys the list: on return everything
is lost. If the route warrants it, mark it with `data: { keep: true }` and have the `RouteReuseStrategy`
store it instead of destroying it. It is the counterpart of §9.6.1: **one strategy per app**; if
`RecreateRouteStrategy` already exists, add these methods to that class.

```ts
// shared/services/routing/keep-route-strategy.ts
export class KeepRouteStrategy extends BaseRouteReuseStrategy {
  // Key = the Route, not the path: two nested routes with the same path do not collide
  private readonly _stored = new Map<Route, DetachedRouteHandle>();

  override shouldDetach(route: ActivatedRouteSnapshot): boolean {
    return route.routeConfig?.data?.['keep'] === true;
  }

  override store(route: ActivatedRouteSnapshot, handle: DetachedRouteHandle | null): void {
    if (!route.routeConfig) return;
    if (handle) this._stored.set(route.routeConfig, handle);
    else this._stored.delete(route.routeConfig);
  }

  override shouldAttach(route: ActivatedRouteSnapshot): boolean {
    return !!route.routeConfig && this._stored.has(route.routeConfig);
  }

  override retrieve(route: ActivatedRouteSnapshot): DetachedRouteHandle | null {
    return (route.routeConfig && this._stored.get(route.routeConfig)) ?? null;
  }

  // Logout: inject(RouteReuseStrategy) as KeepRouteStrategy → clear()
  // v22.2+: destroyDetachedRouteHandle (@angular/router) destroys the stored component; without it it stays alive
  clear(): void {
    this._stored.forEach((handle) => destroyDetachedRouteHandle(handle));
    this._stored.clear();
  }
}

// app.config.ts
{ provide: RouteReuseStrategy, useClass: KeepRouteStrategy }

// products.routes.ts
{ path: '', loadComponent: () => import('./product-list/product-list').then((m) => m.ProductList), data: { keep: true } }
```

- A stored screen is **not destroyed**: its `DestroyRef.onDestroy`, resources and connections
  stay alive. Mark only list or search screens, never forms with sensitive data.
- On logout, call `clear()` from the logout: otherwise the next user sees the previous user's list.
  Navigate to the login **before** clearing, so the stored screen is no longer mounted.
- On return, the component is not recreated: neither the constructor nor `ngOnInit` runs. If the detail
  can change data of the list, on save bump a `version` signal of the feature service and
  the list includes it in the `params` of its resource (§2.12): it reloads itself, without `effect()`.

### 9.7 Incremental hydration and event replay

Only if the app uses SSR. `provideClientHydration()` enables hydration on the client. **Since v22,
incremental hydration is enabled by default** (to disable it:
`withNoIncrementalHydration()`), and with it **event replay**.

```ts
// app.config.ts
import { provideClientHydration } from '@angular/platform-browser';

export const appConfig: ApplicationConfig = {
  providers: [
    provideClientHydration(), // without withEventReplay(): it is already included
    // ...
  ],
};
```

- **Event replay**: if the user clicks/interacts **before** hydration finishes, the
  event is stored and re-fired as soon as the corresponding component finishes hydrating — it avoids
  "lost" clicks on the initial load. If the project has an explicit `withEventReplay()`, remove it
  ([03](./03-html-templates.md) §3.11).
- **Incremental hydration**: a `@defer` can declare a `hydrate` trigger to tell Angular
  "render this on the server, but leave it **dehydrated** on the client until this happens":

```html
@defer (hydrate on interaction) {
  <app-filters-panel />
} @placeholder {
  <div class="filters-panel__placeholder"></div>
}
```

  Available hydrate triggers: `hydrate on idle`, `on viewport`, `on interaction`, `on hover`,
  `on timer(ms)`, `on immediate`, `hydrate when condición`, and `hydrate never` (the block stays
  dehydrated indefinitely — for purely decorative content or content that needs no client-side
  interactivity).

- **Non-negotiable hydration requirement**: the DOM generated on server and client must be
  **identical**. Direct DOM manipulation (`innerHTML`, manual `appendChild`, third-party
  libraries that touch the DOM) breaks the matching and forces Angular to discard and re-render that
  subtree (it loses the benefit of hydration). If a specific component cannot be fixed,
  `ngSkipHydration` excludes it — but it sacrifices performance for that tree.
- **Never `isPlatformBrowser` in an `@if` of the template**: the server and the client render
  differently and it breaks hydration. Browser-only code goes in `afterNextRender()`; to access the
  document, `inject(DOCUMENT)`, never the global `document`. Rather than runtime checks, prefer a
  different provider per platform (in `app.config.server.ts`).
- **Moving an existing app to SSR**: before enabling it, search for browser globals and review each one, also the
  ones used without a leading `window.`:

  ```bash
  grep -rnE "\b(window|document|navigator|location|history|screen|self|(local|session)Storage|indexedDB|caches|matchMedia|getComputedStyle|getSelection|(request|cancel)AnimationFrame|requestIdleCallback|devicePixelRatio|visualViewport|(inner|outer)(Width|Height)|scroll(X|Y|To|By)|addEventListener|(Intersection|Resize|Mutation)Observer|customElements|DOMParser|FileReader|XMLHttpRequest|Notification|CSS\.|new (Image|Audio|Worker))\b" $(ls -d src projects apps libs 2>/dev/null) --include=*.ts --exclude-dir=node_modules --exclude-dir=dist
  ```

  - The list is not exhaustive and does not look at dependencies: afterwards, with the SSR build running, request each
    route and **read the server log**, which is the only place where the `ReferenceError` shows up. The status code is
    not enough: if it fails while constructing the component the route answers `404` (`Cannot GET`); if it fails in
    `ngOnInit`, in the template, in a `computed` or in an `effect`, it answers `200`, sometimes with an incomplete
    page. `alert()` and `confirm()` also fail; they are not in the pattern because they bring in the `confirm` of
    the modals.
  - There is no need to touch `HTMLElement`, `Element`, `Event` or `CustomEvent`: Angular defines them on the server.
  - `document` → `inject(DOCUMENT)`, imported from `@angular/core`, except `document.cookie`: reading it on the server
    throws `NotYetImplemented`. Angular has no token for `window` or for `navigator`.
  - The rest → `afterNextRender()`, an event handler (none runs on the server) or a provider per platform.
    A stored preference: [02](./02-typescript-signals.md) §2.8.
  - A route that needs the value before rendering (a guard that reads the session from `localStorage` or
    from `document.cookie`) → `RenderMode.Client` (§9.7.1). On the server it does not read it from there: it sends a
    user with a session to the login, or the route answers `404`. To keep SSR on that route, the request cookie arrives
    through `inject(REQUEST)`; the guard runs again in the browser, where `REQUEST` is `null`: if it only looks at
    `REQUEST`, there it sends the user to the login.
  - `inject(DOCUMENT).defaultView` does not replace them: on the server that `window` exists, but without `localStorage`,
    `matchMedia`, `innerWidth`, `scrollTo` or `IntersectionObserver` (tested with `@angular/platform-server` 22.3.4).
  - `typeof navigator !== 'undefined'` does not detect the browser: Node 24 defines it too.

#### 9.7.1 SSR: render mode per route, pending tasks and transfer cache

Only if the app uses SSR (with static hosting on IIS it does not apply: build without SSR).

**Render mode per route** (`@angular/ssr`): each route chooses server, client or prerender.

```ts
// app.routes.server.ts
import { PrerenderFallback, RenderMode, ServerRoute } from '@angular/ssr';

export const serverRoutes: ServerRoute[] = [
  { path: '', renderMode: RenderMode.Client },            // CSR
  { path: 'help', renderMode: RenderMode.Prerender },     // static at build time
  {
    path: 'cases/:id',
    renderMode: RenderMode.Prerender,
    fallback: PrerenderFallback.Server,                  // non-generated ids: SSR
    async getPrerenderParams() {
      const api = inject(CasesApi);                // inject before any await
      const ids = await api.ids();
      // allowlist: the parameter is written into the server manifest (15 §15.4)
      return ids.filter(id => VALID_ID.test(id)).map(id => ({ id }));
    },
  },
  { path: '**', renderMode: RenderMode.Server },         // per-user data: SSR
];

const VALID_ID = /^[a-zA-Z0-9_-]+$/;

// app.config.server.ts
providers: [provideServerRendering(withRoutes(serverRoutes))],
```

- Request data on the server: `REQUEST`, `RESPONSE_INIT` and `REQUEST_CONTEXT` tokens from
  `@angular/core`. They are `null` in the browser and in the build; check before using them.

**Pending tasks in zoneless**: without Zone.js, Angular does not know there is async work in progress and
can serialize the HTML too early. Register what has to appear in the server HTML:

```ts
// service that initializes a third-party library with a callback (not HttpClient)
private readonly _tasks = inject(PendingTasks);

start(): void {
  const done = this._tasks.add(); // the app stays "unstable" until ready() is called
  library.init(() => done());
}
```

An RxJS stream inside a service: `.pipe(pendingUntilEvent())` (`@angular/core/rxjs-interop`)
keeps it pending until it emits, completes or fails.

`HttpClient` (and therefore `httpResource` / `rxResource` on top of it) already registers itself; this is
for your own promises or timers.

**HTTP transfer cache**: GETs made on the server are reused in hydration without repeating the
request (§4.9). By default it excludes POST and requests with `Authorization`. Adjust it with:

```ts
provideClientHydration(
  withHttpTransferCacheOptions({
    includeHeaders: ['ETag'],
    filter: req => !req.url.includes('/api/profile'),
  }),
),
```

Per request: `http.get(url, { transferCache: false })`. Never `includeRequestsWithAuthHeaders: true`
with per-user data: the response ends up serialized in the HTML.

**The entire response is serialized**, even if the template shows a single field: what is left over can be read in the
page source. The trimming goes in the back's `Response`, not in the template: keep the fields the front uses
(also `id` or `rowVersion`, even if they are not shown). If another screen or another app consumes that `Response`, the
endpoint gets its own. If the back cannot be changed, `transferCache: false` removes it from the HTML, but the browser
requests it again and it is fully visible in the Network tab.

**Server data that does not come over HTTP** (`TransferState`): the transfer cache only covers what goes through
`HttpClient`. A value the server reads from its process (a feature flag from `process.env`, a request datum)
travels to the browser with `TransferState`: the server writes it under a key and the browser reads it from there.

```ts
// core/flags.ts
import { inject, InjectionToken, makeStateKey, TransferState } from '@angular/core';

export interface Flags {
  readonly checkoutBeta: boolean;
}

export const FLAGS_KEY = makeStateKey<Flags>('flags');
const NO_FLAGS: Flags = { checkoutBeta: false };

// Server and browser read from the same place: they render the same and hydration does not break
export const FLAGS = new InjectionToken<Flags>('FLAGS', {
  providedIn: 'root',
  factory: () => inject(TransferState).get(FLAGS_KEY, NO_FLAGS),
});

// app.config.server.ts: only exists in the server bundle, `process.env` does not reach the browser
providers: [
  provideServerRendering(withRoutes(serverRoutes)),
  provideAppInitializer(() => {
    inject(TransferState).set(FLAGS_KEY, { checkoutBeta: process.env['CHECKOUT_BETA'] === 'true' });
  }),
],

// component
protected readonly flags = inject(FLAGS);
```

- **What is written is left in plain view**: it goes as JSON in the `<script id="ng-state">` of the HTML. Public data
  only, field by field. Never a secret, a token or the whole `process.env` ([15](./15-security.md) §15.8).
- `process` does not exist in the browser: reading `process.env` in shared code breaks there. That is why it is written in
  `app.config.server.ts` and the rest of the app only reads the token.
- `FLAGS` is not injected from another initializer: if it runs before the one that writes, the token keeps the default.
- Without server rendering there is nothing to read and the default applies: routes with `RenderMode.Client`. With
  `RenderMode.Prerender` the build-time value remains. A flag that has to hold in those routes, or change without
  redeploying, comes from an endpoint.
- It is serialized with `JSON.stringify`: no `Date`, `Map`, `Set` or class instances.
- What comes over `HttpClient` already travels by itself (transfer cache); a custom `resource`, with its `id` (§4.4).

### 9.8 Bundle budgets and analysis

```json
// angular.json
"budgets": [
  { "type": "initial", "maximumWarning": "250kb", "maximumError": "300kb" },
  { "type": "anyComponentStyle", "maximumWarning": "4kb", "maximumError": "8kb" }
]
```

- Team target for the initial route: **< 250 KB gzipped**. The budget above warns before going
  over; adjust it downward, never raise it just to "make it pass" without first trying to reduce the bundle
  (lazy loading, §9.6; `@defer`, §9.3).
- Analyze what takes up space: `ng build --stats-json` generates a `stats.json` (esbuild metafile) in
  `dist/<app>/`. Uploading it to <https://esbuild.github.io/analyze/> (or an equivalent tool) shows
  the dependency tree and which module weighs the most — typically a library imported without tree-shaking
  (import of the whole package instead of the specific function) or a large icon/SVG without lazy load.

### 9.9 Virtual scroll for long lists

For lists of hundreds/thousands of rows, rendering the whole DOM at once is the most common
bottleneck. Angular has no native virtualization in `@for`; it is solved with the CDK or with the UI library.

**Angular CDK** (`@angular/cdk/scrolling`):

```ts
import { ScrollingModule } from '@angular/cdk/scrolling';

@Component({ imports: [ScrollingModule] })
```

```html
<cdk-virtual-scroll-viewport itemSize="48" class="list__viewport">
  <div class="list__item" *cdkVirtualFor="let item of items()">{{ item.name }}</div>
</cdk-virtual-scroll-viewport>
```

> `*cdkVirtualFor` and `<ng-template nz-virtual-scroll>` (below) are the **only** accepted exceptions
> to "native control flow" (§3.4 / checklists): neither the CDK nor NG-ZORRO has an equivalent in
> `@for`, and without them there is no virtualization.

**NG-ZORRO** (`nz-table`), if the table is already `nz-table` (the team's main UI library):

```html
<!-- Virtual scroll is enabled with nzVirtualItemSize; there is no nzVirtualScroll input -->
<nz-table
  [nzData]="items()"
  [nzVirtualItemSize]="54"
  [nzVirtualForTrackBy]="trackById"
  [nzFrontPagination]="false"
  [nzShowPagination]="false"
  [nzScroll]="{ y: '30rem' }"
>
  <thead>
    <tr><th>Nombre</th></tr>
  </thead>
  <tbody>
    <ng-template nz-virtual-scroll let-data let-index="index">
      <tr><td>{{ data.name }}</td></tr>
    </ng-template>
  </tbody>
</nz-table>
```

```ts
protected readonly trackById = (_: number, item: Item) => item.id;
```

For moderate lists that do not justify full virtualization, `content-visibility: auto` on the
container is still a cheap improvement (the browser skips the layout/paint of what is outside the
viewport).

`content-visibility` rules (Baseline since Sep 2025; an older browser ignores it without breaking anything):

- `auto` only on blocks below the fold: on what is visible on load it delays the first render. Always with
  `contain-intrinsic-size: auto <estimated height>`, with the height derived from the content (`lh`, `rem`).
- Views that alternate and are worth preserving (tabs, steps): `content-visibility: hidden` on the inactive one
  keeps its render state, unlike `display: none`. What is hidden leaves the accessibility tree and the
  browser's find-in-page.
- Test with Tab that focus crosses the off-screen blocks correctly.

#### 9.9.1 Lists that grow live (chat, logs, feeds)

Typical symptom: typing in the input gets slow as items arrive. Four fixes, in order:

1. **Stable id on receive.** Item without a server id: assign an incremental one in the service, and `track item.id`
   (never `$index`, §9.4).
2. **Isolate the list in a child.** A template event (each keystroke in the input) refreshes the view of the
   component where it happens. With the list in that same view, each keystroke rechecks all the items.
   The list goes in a child with `input()` (OnPush per rule 4): with the input unchanged, Angular skips it.
   It is a valid reason to split even if the parent is within the line limit (§1.4).
3. **`content-visibility` per item**, with an estimated height so the scroll does not jump.
4. **Window of N items** in the service. It changes what the user sees: ask first. If the height is
   variable and thousands are needed, virtual scroll with `autosize` from `@angular/cdk-experimental` (experimental).

```ts
// Service: stable id on receive; slice only if the user accepted the window
private _nextId = 0;
private readonly _messages = signal<Message[]>([]);
readonly messages = this._messages.asReadonly();

add(received: MessageReceived): void {
  this._messages.update((list) => [...list, { ...received, id: ++this._nextId }].slice(-MAX_MESSAGES));
}
```

**Bursts** (dozens of messages per second): the `update` above copies the array and triggers a render per
message. If measurement shows it, accumulate what is received in a plain array in the service and flush it with **one**
`update` every ~100 ms (`setTimeout`, not `requestAnimationFrame`: it does not run with the tab hidden). It changes when
each message appears: do not add it without measuring.

```html
<!-- chat.html: the input stays in the parent; the list, in the child -->
<app-message-list [messages]="messages()" />
```

```scss
.message-list {
  &__item {
    content-visibility: auto;
    contain-intrinsic-size: auto 4rem; // estimated item height
  }
}
```

**Work when scrolling ends** (load more, compute the visible section): `scrollend` event
(`(scrollend)` in the template; Baseline Dec 2025), not a `setTimeout` that guesses when it stopped. In `scroll` goes
only cheap feedback. In a Safari older than 26.2 the event does not exist: there, a 100 ms debounce on `scroll`.

### 9.10 Expensive `computed()` and functions called from the template

- A `computed()` **memoizes** by its dependencies: if none changed, it returns the cached value without
  recomputing. An "expensive" `computed()` (sorting/filtering a large array, formatting many dates) is still
  valid as long as its dependencies are **fine-grained** — if it depends on a signal that changes
  reference on every tick unnecessarily (for example, an object rebuilt on every render instead of
  only when the real data changes), it loses the memoization benefit and recomputes too much.
- **Never call a `.ts` method directly from the template** (see
  [03-html-templates.md](./03-html-templates.md) §3.5): unlike a `computed()`, a method
  re-runs on **every change detection cycle**, without memoization, even if its data has not
  changed.

```html
<!-- ❌ BAD — formatAmount() runs on every CD, unmemoized -->
<td>{{ formatAmount(item.amount) }}</td>

<!-- ✅ GOOD — derived computed, recomputed only if the source changes -->
<td>{{ item.formattedAmount }}</td>
<!-- formattedAmount comes from a computed()/mapper applied once over the resource (§4.6) -->
```

- Crossing two lists: `find` / `includes` / `some` inside a loop or `filter` is O(n²). Build a
  `Set` (existence) or `Map` (by id) once and query with `has` / `get`, O(n) total. Inside a
  `computed()`, this way it recomputes cheaply.

```ts
// ❌ O(n²): walks orders for every user
readonly withOrders = computed(() =>
  this.users().filter((u) => this.orders().some((p) => p.userId === u.id)),
);

// ✅ O(n): one Set, one pass
readonly withOrders = computed(() => {
  const ids = new Set(this.orders().map((p) => p.userId));
  return this.users().filter((u) => ids.has(u.id));
});
```

**Long task on the main thread** (walking thousands of rows to build something): up to 50 ms, directly; between 50
and 250 ms, chunk the loop and yield the thread every 50 ms; more than that, Web Worker (§9.10.1). Yielding is done with
`scheduler.yield()`, which resumes ahead of the other queued tasks; Safari does not have it, so it goes with a
`setTimeout` fallback. The cutoff is measured with `performance.now()`, not by number of iterations:

```ts
const scheduler = (globalThis as { scheduler?: { yield?: () => Promise<void> } }).scheduler;
const yieldThread = (): Promise<void> =>
  scheduler?.yield ? scheduler.yield() : new Promise((resolve) => setTimeout(resolve));

async function process(rows: Row[]): Promise<void> {
  let limit = performance.now() + 50;
  for (const row of rows) {
    processRow(row);
    if (performance.now() >= limit) {
      await yieldThread();
      limit = performance.now() + 50;
    }
  }
}
```

#### 9.10.1 Heavy computation in a Web Worker

If a computation blocks the UI for more than ~50 ms even when optimized and chunking it is not enough (§9.10) (parsing a large
file, export, computation over thousands of rows, search or filtering over a large in-memory dataset), it goes to a Web
Worker (`ng generate web-worker <name>`). To pair each request with its response, one
**`MessageChannel` per call**: the worker answers on the port it received, without ids, without a `Map` of
pending requests or a `Subject`:

```ts
// shared/services/search/search.worker.ts
addEventListener('message', ({ data, ports }: MessageEvent<Criteria>) => {
  try {
    ports[0].postMessage({ result: searchProducts(data) });
  } catch (e) {
    ports[0].postMessage({ error: String(e) });   // always answer: an unanswered promise hangs
  }
});
```

```ts
// shared/services/search/search-worker.ts
type WorkerResponse = { result: Product[] } | { error: string };

@Service()
export class SearchWorker {
  private readonly _worker = new Worker(new URL('./search.worker', import.meta.url), { type: 'module' });

  constructor() {
    inject(DestroyRef).onDestroy(() => this._worker.terminate());
  }

  search(criteria: Criteria, abortSignal: AbortSignal): Promise<Product[]> {
    const { port1, port2 } = new MessageChannel();
    return new Promise((resolve, reject) => {
      // stale search: the port is released and the promise ends; the worker is not told
      abortSignal.addEventListener('abort', () => {
        port1.close();
        reject(abortSignal.reason);
      }, { once: true });
      port1.onmessage = ({ data }: MessageEvent<WorkerResponse>) => {
        port1.close();
        if ('error' in data) {
          reject(new Error(data.error));
        } else {
          resolve(data.result);
        }
      };
      this._worker.postMessage(criteria, [port2]);   // port2 is transferred, not copied
    });
  }
}
```

```ts
// product-search.ts — state stays in signals
readonly criteria = debounced(signal(''), 300);
readonly results = resource({
  params: this.criteria,
  loader: ({ params, abortSignal }) => this._search.search(params, abortSignal),
});
```

- The component consumes the service with `resource({ params, loader })` (§4) and a `debounced()` in the
  `params` (§2.5): never `onmessage` or loose promises in the component. `resource` discards the
  response of a stale `params`, so there is no need to cancel requests by hand.
- `Worker` does not exist on the server: with SSR, the service is used only in the browser (`@defer`,
  `afterNextRender`) or creates the worker only on the first `search()`.
- An error inside the worker is answered through the port (`try/catch` of the example) and arrives as
  `error()` of the `resource`. `this._worker.onerror` is left only for a worker that died without answering
  (error loading the module): log and recreate the worker.
- `abortSignal` releases the promise and the port of the stale request, but **does not interrupt the computation**: a
  synchronous worker finishes every search even if nobody waits for it, and the queued ones run anyway. If
  searches are slow, `debounced()` is the defense; truly interrupting means `terminate()` and
  recreating the worker (it loses its state), only if measurement justifies it.
- Large data that travels often (thousands of rows on every search): send it **once** to the worker
  (`postMessage({ type: 'load', rows })`) and afterwards only the criteria; or `transfer` the
  `ArrayBuffer`. Copying the dataset on every call cancels the gain.
### 9.11 Memory leaks: `DestroyRef` and `takeUntilDestroyed`

The team's state is signals (§2.5/§2.9), so the surface for subscription leaks is
small — but it still exists at the points where you interoperate with RxJS "at the edge" (a third-party
library that only exposes Observables) or with native browser listeners.

```ts
import { DestroyRef, inject } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';

@Service()
export class GeolocationWatcher {
  private readonly _destroyRef = inject(DestroyRef);

  watch(): void {
    someExternalLibrary
      .streamLocation()
      .pipe(takeUntilDestroyed(this._destroyRef))
      .subscribe((pos) => this._update(pos));
  }
}
```

- `takeUntilDestroyed(destroyRef)` replaces the manual `Subscription` + `unsubscribe()` pattern in
  `ngOnDestroy` (forbidden, see [02-typescript-signals.md](./02-typescript-signals.md) §2.9): it
  unsubscribes by itself when the scoped component/service is destroyed.
- Called inside an injection context (constructor, class field, or with `inject()` as in the
  example) there is no need to pass an explicit `destroyRef` — but passing it explicitly is clearer when the
  `.subscribe()` happens inside a method, as in the example.
- `DestroyRef.onDestroy(callback)` is the lowest-level base: register any cleanup (closing
  a `WebSocket`, a `ResizeObserver`, removing a manually added `addEventListener`) without waiting for an
  explicit `ngOnDestroy`.
- A `resource()`/`httpResource()`/`rxResource()` **needs none of this**: it cleans itself up when the
  context that created it is destroyed (see [04-resource-api.md](./04-resource-api.md) §4.8).

### 9.12 Profiling: Chrome DevTools and Angular DevTools

- **Angular track in Chrome DevTools → Performance**: `enableProfiling()` (from `@angular/core`)
  before `bootstrapApplication`, or `ng.enableProfiling()` in the console. It adds to the timeline which
  components, change detection and hydration consumed each stretch. It only works in development mode.

  ```ts
  // main.ts
  if (isDevMode()) enableProfiling(); // before the bootstrap, to capture startup
  bootstrapApplication(App, appConfig);
  ```

- **Angular DevTools → Profiler tab**: records a session and shows each change detection
  cycle, how long it took and which components were re-evaluated. Warning signs: very frequent cycles
  without user interaction (something triggers extra CD, see §9.1) or a specific component that appears
  in **all** cycles (candidate for its `computed()` not memoizing properly, §9.10). The
  extension must be at **1.21.1 or later** (Chrome: `chrome://extensions` → Update; Firefox: `about:addons` →
  Check for Updates): versions `>= 1.20.0, < 1.21.1` have a local DoS ([15](./15-security.md) §15.10).
- **Chrome DevTools → Performance**: records real browser CPU/paint/layout. Useful to separate
  "Angular re-renders too much" (seen in Angular DevTools) from "the browser is slow to paint/do
  layout" (giant lists without virtualization, §9.9; images without `width`/`height`, §9.5).
- **Lighthouse** (built into Chrome DevTools) for Core Web Vitals metrics (LCP, CLS, INP) on
  a real load — the starting point to know whether `priority`/lazy loading/incremental hydration
  are paying off.
- **Field measurement**: LCP and INP are Baseline since Dec 2025 (Safari 26.2), so real INP is measured in
  the main browsers. Lighthouse is lab data; for user data, the `web-vitals` library,
  only if the project already has a metrics endpoint.
- **Soft navigations (INP, LCP and CLS per route)**: Chrome and Edge 151 measure each route change of an SPA
  as a navigation of its own (user-initiated, changes the URL and produces a paint); Firefox and
  Safari do not. CrUX publishes the `experimental_*_with_softnavs` variants since Oct 2026, with graduation from
  experimental planned for May 2027; the thresholds do not change. It only matters in a public app with
  field data: an internal app behind a login does not appear in CrUX.
  - Public app that already sends metrics: `web-vitals` 6 or later with `reportSoftNavs: true`, reporting the route
    URL and not the initial load URL. `metric.navigationType === 'soft-navigation'` tells the route
    change apart from a full load.

    ```ts
    // ❌ only measures the initial load; in an SPA almost everything is left out
    onINP(sendMetric);

    // ✅ one measurement per route
    onINP(sendMetric, { reportSoftNavs: true });
    onLCP(sendMetric, { reportSoftNavs: true });
    onCLS(sendMetric, { reportSoftNavs: true });
    ```

  - A view that changes entirely without touching the URL is not measured as a navigation: its cost falls on the
    previous route.
  - Heavy synchronous work at the startup of the routed component (resolver, render of a large
    table) counts against the INP and LCP of that route: it goes with `@defer` (§9.3) or paginated / virtualized
    (§9.9).
- **Slow interaction (INP)**: in the Performance panel, separate the three phases: input delay (something already
  occupied the thread), processing (the handler) and presentation (style, layout, paint). High layout with
  geometry reads (`offsetHeight`, `getBoundingClientRect()`) interleaved with writes is
  layout thrashing: group the reads first and then the writes.

### 9.13 Quick checklist

- Does every UI change go through a signal (§2.5), never through `setTimeout`/in-place mutation (§9.1)?
- Are non-critical routes behind `loadComponent`/`loadChildren` (§9.6)?
- Are heavy or below-the-fold components in `@defer` (§9.3)?
- Does every `@for` have a `track` by stable identity, not by index or by whole object (§9.4)?
- Does the LCP image have `NgOptimizedImage` + `priority` (§9.5)?
- Does no template call a component method directly; does everything go through `computed`/`@let`
  (§9.10, [03-html-templates.md](./03-html-templates.md) §3.5)?
- Do long lists use virtual scroll (CDK or `nz-table` with `nzVirtualItemSize`, §9.9)?
- Are arrays and objects that go to library components updated immutably (§9.2)?
- Is the initial bundle within the `angular.json` budget (§9.8)?

---
