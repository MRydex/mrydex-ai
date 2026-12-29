## 2. TypeScript — Conventions

**Index**: [2.1](#21-strict-typing) Strict typing · [2.2](#22-components--general-rules)
Components ([2.2.1](#221-strict-componentization-and-logic-extraction-anti-monolith-rule)
Anti-monoliths) · [2.3](#23-visibility-and-naming) Visibility and naming ·
[2.4](#24-dependency-injection) Dependency injection ·
[2.5](#25-state--signals-as-the-single-source-of-truth) Signals as state ·
[2.6](#26-order-of-declarations-and-of-imports) Order of declarations and imports ·
[2.7](#27-effects--forbidden) Effects forbidden · [2.8](#28-constructor-vs-ngoninit-vs-afternextrender)
Constructor vs `ngOnInit` vs `afterNextRender` · [2.9](#29-rxjs--outside-the-application-code) RxJS
outside the app · [2.10](#210-services) Services · [2.11](#211-null-safety-contract-with-the-backend-and-mapping)
Null safety, contract with the back end and mapping · [2.12](#212-communication-between-sibling-components--service-with-signals)
Communication between siblings · [2.13](#213-browser-apis-in-services-example-notifications)
Browser APIs in services (and `BroadcastChannel`, §2.13.1) · [2.14](#214-lazy-services-with-injectasync) Lazy services with
`injectAsync` · [2.15](#215-language-and-platform-satisfies-set-intl) Language and platform ·
[2.16](#216-ngrx-only-if-the-repo-already-uses-it) NgRx (only if the repo already uses it) ·
[2.17](#217-domain-constants-permissions-and-routes) Domain constants, permissions and routes.

### 2.1 Strict typing

- `strict: true`, `noImplicitAny: true`, `strictTemplates: true` always on. `strict` already includes
  `strictNullChecks`, `strictFunctionTypes`, `strictPropertyInitialization` and `noImplicitThis`: no need
  to list them; never set them to `false` to silence errors (not even in `tsconfig.app.json`). If the
  project has `strict: false`, do not change it without a request; turning it on is part of the migration
  ([20](./20-migracion-angular.md) §20.3, Step 1).
- **v22.3+**, in `angularCompilerOptions`: `strictUnknownElements: true` (flags `NG8001` on a component that is not
  imported but passes today because an attribute directive matches, e.g. `<app-selector formControlName="x">`) and
  `strictNgTemplateTypes: true` (flags `NG8002` on an unknown `<ng-template>` binding, e.g. a typo in
  `ngTemplateOutlet`). Both default to `false`; they are expected to become `true` in v23. Turn them on in a
  new project or when migrating; in an existing one, not without a request.
- If the project builds with the new `ngp` compiler (v22.3, written in Rust), templates do not go through the
  TypeScript type checker: it does not warn about a signal or a function left uncalled (`{{ total }}` instead of
  `{{ total() }}`). Check it by hand in every template you touch.
- **TypeScript stays on 6.0.x** (`"typescript": "~6.0.3"`) until Angular publishes support for TS 7.1.
  TS 7.0 (Jul 2026, native compiler in Go) ships no programmatic API: Angular and typescript-eslint cannot
  use it, and a `^7` gives `ERESOLVE` or breaks the build. TS 7.1 restores it, but as of 25/11/2026 there is only a beta. The
  peer of `@angular/compiler-cli` 22.3.0 is `typescript >=6.0 <6.1`. To try `tsc` 7 in CI without touching
  the Angular compiler: alias `@typescript/typescript6` (6 stays as `typescript`, 7 as
  `@typescript/native`); it does not replace the template type-check of `ngc`.
- Prefer **inference** when the type is obvious (do not annotate `: string` if the assignment says it).
- **Never use `any`**. If the type is uncertain, use `unknown` and narrow with type guards. Not `$any()` in the template either: the value of an `<input>` is read with a template variable (`#searchInput` → `searchInput.value`).
- Every variable that **cannot** be inferred gets an explicit type.
- Generics of signals/resources are always declared: `signal<number>(0)`, `httpResource<User[]>`.

```ts
// ❌ BAD
filterSelectIsOpen: boolean = false;  // redundant annotation
let data: any;

// ✅ GOOD
filterSelectIsOpen = false;           // inferred
let data: unknown;                    // uncertain type
```

### 2.2 Components — general rules

- **Standalone always**. **Do not use NgModules**.
- **`standalone` and `changeDetection` depend on the project's Angular version.** Before creating
  or reviewing a component, read the version of `@angular/core` in `package.json` (major = first
  number of the version, without `^` / `~`):

  | `@angular/core` version | `standalone` | `changeDetection` |
  | :--- | :--- | :--- |
  | **22 or higher** | Do not declare (default since v19) | **Do not declare**: `OnPush` is the default |
  | **19 to 21** | Do not declare (default since v19) | **Always** `ChangeDetectionStrategy.OnPush` |
  | **18 or lower** | **Always** `standalone: true` | **Always** `ChangeDetectionStrategy.OnPush` |

  Why: the skill requires OnPush on every component. In v22 it already is the default; before v22 the
  default was to check the whole tree on every cycle, so it has to be forced.

  ```typescript
  // Angular 19-21: force OnPush
  @Component({
    selector: 'app-user-card',
    changeDetection: ChangeDetectionStrategy.OnPush,
    templateUrl: './user-card.html',
  })
  export class UserCard {}
  ```

- In v22+, declare `ChangeDetectionStrategy.Eager` only on legacy components that still depend
  on full-tree checking, and with a comment that justifies it.
- When updating a project to v22, remove the `changeDetection: ChangeDetectionStrategy.OnPush`
  that are now redundant.
- `input()` / `input.required()` / `model()` / `output()` instead of `@Input` / `@Output`.
- **Mark `readonly`** every property that Angular initializes: `input()`, `model()`,
  `output()`, `viewChild()`, `contentChild()`.
- **Mark `protected`** the members that only the template consumes (they are not public API of the
  component).
- **Never** `@HostBinding` or `@HostListener` → use the `host: {}` property in `@Component` /
  `@Directive`.
  - Keyboard shortcuts with Angular's pseudo-events (`keydown.enter`, `keydown.escape`,
    `keydown.control.s`), not by comparing `event.key` by hand. Outside the component, with a prefix:
    `(document:keydown.control.s)`, `(window:resize)`. A "system" shortcut (save, search) covers
    Ctrl and Cmd (`keydown.control.s` + `keydown.meta.s`) and calls `event.preventDefault()` so
    the browser does not open its own dialog.
- Use `NgOptimizedImage` for all static images (does not apply to inline base64).
- **External** templates and styles (`templateUrl` / `styleUrl`) with paths relative to the `.ts`. Inline
  only for trivial components (< 5 lines of template).
- Root element of the template: always a `<section>` (or the right landmark) with the BEM class of the
  block (see §3).
- Small components with a single responsibility; logic that is not UI is factored out.

```ts
// ✅ GOOD — Angular 22
@Component({
  selector: 'app-users',
  templateUrl: './users.html',
  styleUrl: './users.scss',
  // no changeDetection: OnPush is already the default in v22+ (in v19-21, declare it)
  host: {
    '[class.users--loading]': 'isLoading()',
    '(document:keydown.escape)': 'onEscape()',
  },
  imports: [NgOptimizedImage, /* other standalone */],
})
export class Users {
  readonly userId = input.required<number>();      // typed required input
  readonly showAvatar = input<boolean>(true);      // optional input with default
  readonly searchTerm = model<string>('');         // modern two-way binding
  readonly userSelected = output<User>();          // output as a function

}
```

#### 2.2.1 Strict componentization and logic extraction (Anti-Monolith Rule)

> A component `.ts` must focus exclusively on binding state to the view. If it exceeds
> the 200-line limit, repeats, or has logic of its own (see "When to split" in
> [01-project-structure.md](./01-project-structure.md) §1.4), it is split. If not, it **stays as is**:
> do not componentize what is simple.

1. **Extract Dumb (Presentational) Subcomponents Nested Directly**:
   - If the template **exceeds the limit** and has secondary blocks (filters, table, modals, tabs), the large blocks are extracted into a child subcomponent nested **directly** inside the folder of the component that contains it (e.g. `detail/subdetail/subdetail-header/`). **Never inside a `components/` folder** (that folder exists only in `shared/components/`, see [01-project-structure.md](./01-project-structure.md) §1.2).
   - The child subcomponent receives data with `input()` / `input.required()`, does not inject business services, and notifies events with `output()`.
2. **Extract Modal Forms**:
   - If the screen opens a modal to create/edit records, **do not put the form inside the main component**.
   - Create a dedicated nested subcomponent (e.g. `detail/form-modal/`), with its own Signal Form (see [06-signal-forms.md](./06-signal-forms.md)). The parent only controls its visibility (`isOpen()`) and receives the `onSave` event.
3. **Extract Transformations and Calculations to Pure Functions**:
   - Array mappings, complex filters, accounting calculations or string formatting **never go in component methods**.
   - They are extracted to a utilities/mappers file of the feature (`[feature]-mappers.ts`) as stateless pure functions.
4. **Extract Orchestration to a Feature Service**:
   - If the component starts accumulating 4 or more state signals, multiple resources and API coordination, move that logic to a local service (`[feature].ts`). The component only consumes the signals the service exposes.

---

### 2.3 Visibility and naming

- **Do not declare `public`** explicitly (it is the default and adds noise).
- Always declare `private` or `protected` when it applies.
- `private` properties take the **prefix `_`**.
- Use `protected` for what only the template reads; `private _` for what is internal. If the template
  reads it, it is `protected` (since v22.2 it also compiles with `private`, with no compiler warning: the rule
  is about readability and the `guard-rules` hook warns about an `_x` read in an `.html`).
- **Encapsulation of writable state** (the team's golden rule): what must be protected is
  kept in a **writable** `private _signal`, a derived **`readonly`** is exposed
  (`asReadonly()` / `computed`), and a **public method** is offered to mutate it (`setX()` /
  `updateX()` / `addX()`). Never expose the writable directly.

```ts
// ❌ BAD
public displayedColumns = Object.values(matColumnDef);
private getLocalStorageItemsPerPage() { ... }

// ✅ GOOD
displayedColumns = Object.values(matColumnDef);
private _getLocalStorageItemsPerPage() { ... }

// ✅ GOOD — writable state encapsulation
private _count = signal<number>(0);
readonly count = this._count.asReadonly();   // public read

increment(): void {                          // only way to mutate
  this._count.update(v => v + 1);
}
```

#### Naming prefixes that already exist in the project

If the project **already uses** a consistent prefix convention for signals or private members
(for example `$$items` for signals, `_service` for injected services), **follow it in new code**
even if it differs from this file. **Do not introduce it** in projects that do not use it and **do not
rename** existing code: renaming pollutes the diff and is not the request. If two
conventions coexist in the same file, report it; do not unify on your own.

#### Naming of event handlers: `on` prefix

Every function (public or private) **bound to a user event** starts with `on`, so it is
identifiable at a glance as an event handler and not as a business method. When it adds
clarity, also include the **event type**.

| Event (template)       | Function name             |
|------------------------|---------------------------|
| `(click)`              | `onAddElement()`          |
| `(change)`             | `onChangeElement()`       |
| `(click)` save         | `onClickSave()`        |
| `(keyup)` search       | `onKeyupSearch()`         |
| `(submit)`             | `onSubmitForm()`    |

```html
<!-- ✅ GOOD — the name shows it is a user handler -->
<button class="list__add" (click)="onAddElement()">Agregar</button>
<input class="list__search" (keyup)="onKeyupSearch($event)" />
```

```ts
// ✅ GOOD — user handler, separate from the private logic
onAddElement(): void {
  this._addElement();        // delegates to the private logic
}

private _addElement(): void { /* ... */ }
```

> **Conscious divergence from the official style guide**: angular.dev suggests naming the handler for
> what it does (`saveUserData()`) and not for the event. The team prioritizes being able to tell at a
> glance which methods are user entry points. **The descriptive suffix is still mandatory**:
> `onClickSaveItem()`, not `onClick()`.

### 2.4 Dependency injection

- **Always** `inject()`. **Never** inject through the constructor.
- Configuration with a reasonable default (page size, timeouts): `InjectionToken` with `factory`
  (`new InjectionToken<number>('PAGE_SIZE', { factory: () => 20 })`). It works without registering
  anything, and a route or a component overrides it with `providers: [{ provide: PAGE_SIZE, useValue: 100 }]`.
  Mandatory config, with no default: token without `factory`, so a forgotten provider fails at startup.
- New singleton services: **`@Service()`** decorator (v22+), which is equivalent to
  `@Injectable({ providedIn: 'root' })` but without the repeated configuration.
  - `@Service({ autoProvided: false })` if the service is going to be provided by hand (in `app.config.ts`,
    in a component or in a route).
  - `@Injectable()` is still valid and necessary when other provider configuration
    is needed. There is no need to migrate existing services all at once.
- `useClass: X` creates a new instance of `X` for that token; `useExisting: X` points the token at the
  instance that already exists. An auto-provided service must not also go in a `useClass`: if someone injects it
  directly there are two instances with different state, with no error. Library contracts and what to do with code
  that already exists: [18](./18-librerias-angular.md) §18.5.1.
- Lazy loading of heavy services: **`injectAsync()`** (+ `prefetch: onIdle` when it is worth
  prefetching the bundle in an idle gap of the browser). A service injected this way must be
  auto-provided (`@Service()` or `providedIn: 'root'`). When yes and when no, loaders and prefetch:
  §2.14.

```ts
// ❌ BAD
constructor(private itemsService: ItemsService, private router: Router) {}

// ✅ GOOD
private readonly _items = inject(Items);
private readonly _router = inject(Router);
protected readonly mainSidebar = inject(MainSidebar);  // the template uses it
```

```ts
// ✅ GOOD — v22 singleton service
import { Service } from '@angular/core';

@Service()
export class ItemsHttp { /* ... */ }
```

```ts
// ✅ GOOD — heavy dependency, loaded only when used
private readonly _pdfExporter = injectAsync(
  () => import('./pdf-exporter').then(m => m.PdfExporter),
  { prefetch: onIdle },
);

async onClickExport(): Promise<void> {
  const exporter = await this._pdfExporter();
  exporter.export(this.items());
}
```

#### Sharing the providers' state with a modal created from TS

When a modal is opened **programmatically** (for example `NzModalService.create()`), the modal's component
is instantiated **outside** the injection tree of the component that opens it, so it **does not see
its providers** (services provided at component or route level, tokens, etc.). For it to
share them, pass it the `ViewContainerRef` of the component that creates it:

```ts
// in the component that opens the modal
private readonly _viewContainerRef = inject(ViewContainerRef);

onClickOpenModal(): void {
  this._modalService.create({
    nzTitle: 'Editar item',
    nzContent: EditItem,
    nzViewContainerRef: this._viewContainerRef,   // ← shares the injector / the providers
    nzData: { idItem: this.idItem() },
  });
}
```

- Without `nzViewContainerRef`, any service provided at component/route level is resolved
  against the root injector and the modal gets **another instance** (or fails with `NullInjectorError`).
- `@Service()` / `providedIn: 'root'` services do not need this: they are already global singletons.
- The Angular Material equivalent is the `viewContainerRef` option of `MatDialog.open()`.

#### Modal data and closing (NG-ZORRO)

```ts
// in the modal component
private readonly _data = inject<EditItemData>(NZ_MODAL_DATA);
private readonly _modalRef = inject(NzModalRef);

onClickSave(): void {
  this._modalRef.close(true);   // the opener receives the value in afterClose
}
```

- `nzData` is read with `inject(NZ_MODAL_DATA)`, typed. It is not passed through `@Input`.
- `nzOnOk` can return a `Promise`: the modal shows loading on the button and closes when it
  resolves; if it resolves `false`, it stays open (useful to validate before closing).
- Since NG-ZORRO 22, `nzOnOk` / `nzOnCancel` are no longer inputs of `<nz-modal>`: in the template they are
  listened to as outputs (`(nzOnOk)`), and the function with a `Promise` goes in `NzModalService.create()`.
- **A modal does not carry state between openings.** The page, search results or selection
  live in the modal's component (it is born and dies with it), not in the one that opens it. If something
  has to stay outside, it is reset to its initial value in `afterClose`; otherwise the second opening
  shows the data of the first.

#### `MatDialog` accessibility

- Pass `ariaLabelledBy` (id of the title) or `ariaLabel`, and `ariaDescribedBy` if there is explanatory
  text.
- `role: 'alertdialog'` for confirmations that interrupt (delete, discard changes).
- `autoFocus` accepts `'first-tabbable'` (default), `'first-heading'`, `'dialog'` or a selector: in
  destructive confirmations, focus the title or the cancel button, not the confirm one.
- On close, focus returns to the element that opened the dialog. If that element no longer exists (dialog
  opened from a menu), move focus by hand in `afterClosed()`.

### 2.5 State — Signals as the single source of truth

- Before creating a signal or a service: if the data has to survive a reload, the back button or a shared
  link (filters, page, tab), it goes in the URL ([03](./03-html-templates.md) §3.6).
- Local component state: **signals**.
- Derived state: `computed()`.
- State derived from **several** reactive sources that must also stay writable:
  `linkedSignal()`.
- Writing: `set()` or `update()`.
- **Never** mutate the contents of a signal (they compare by **reference**). For arrays and objects,
  **always return a new reference**.
- Async-derived state: `resource()` / `httpResource()` / `rxResource()` (see §4).
- Debouncing on signals: `debounced(signal, ms)` (`@angular/core`, **experimental** since v22) —
  it returns a `Resource`; its `status()` tells whether the value is still inside the wait
  window. No hand-written `debounceTime`. Example combined with `httpResource` in §2.9. In v21 or lower,
  the alternative in §20.8.

```ts
// ✅ GOOD — writable state encapsulation (§2.3): private writable + derived readonly
private readonly _count = signal<number>(0);
readonly count = this._count.asReadonly();
readonly double = computed(() => this._count() * 2);

increment(): void {
  this._count.update(v => v + 1);
}

// ❌ BAD — in-place mutation
addItem(item: Item): void {
  this.items().push(item);                   // ❌ does not trigger reactivity
  this.items.mutate(arr => arr.push(item));  // ❌ mutate() no longer exists
}

// ✅ GOOD — new reference, and same encapsulation as above
private readonly _items = signal<readonly Item[]>([]);
readonly items = this._items.asReadonly();
addItem(item: Item): void {
  this._items.update(arr => [...arr, item]);
}

// ✅ GOOD — linkedSignal: reactive default value but editable by the user
protected readonly selectedId = linkedSignal(() => this.options()[0]?.id);
// v22.1+: custom `set` on linkedSignal to also write to the source (e.g. other tabs), without effect: §2.13.1

// ✅ GOOD — tabs by projection: contentChildren() + linkedSignal, no @ContentChildren or QueryList
// <app-tabs> <app-tab label="Perfil">...</app-tab> <app-tab label="Ajustes">...</app-tab> </app-tabs>
protected readonly tabs = contentChildren(Tab);
protected readonly active = linkedSignal<readonly Tab[], Tab | undefined>({
  source: this.tabs,
  // If the active tab is still projected it is kept; if it disappeared, back to the first
  computation: (tabs, previous) => (previous?.value && tabs.includes(previous.value) ? previous.value : tabs[0]),
});
// Several selected rows (Set of ids) that survive a refresh: 03 §3.6
// Template: @for (tab of tabs(); track tab) { <button type="button" (click)="active.set(tab)">{{ tab.label() }}</button> }
// `track tab` is fine here: they are component instances, stable reference and no id.

// ✅ GOOD — debouncing without RxJS
protected readonly filter = signal<string>('');
protected readonly filterDebounced = debounced(this.filter, 300);

// ✅ GOOD — untracked: read a signal without making it a dependency of the computed
// Editing the company description does not recompute the filter: only its id matters
protected readonly companyEmployees = computed(() => {
  const companyId = untracked(this.company).id;
  return this.employees().filter((e) => e.companyId === companyId);
});
```

- Review every read inside a `computed()`: if a change of that signal must not recompute,
  read it with `untracked()`. Otherwise every new reference of the object recomputes needlessly.
- A `computed()` of your own that calls code that can throw: catch inside and return a default
  value (the template has no `try`/`catch`). Do not use it to hide a bug: fix the cause.
- `equal` on a `computed()`: only if it compares everything its consumer reads. With `a?.id === b?.id && a?.name ===
  b?.name`, a change of `email` does not propagate and the view goes stale. To react to fewer fields, one
  `computed()` per primitive field: one that builds an object creates a new reference and notifies anyway.
### 2.6 Order of declarations (and of imports)

**Mandatory order inside the class:**

```text
1.  inject() of services
2.  input() / model() / output() / viewChild() / contentChild()
3.  Variables and constants (includes readonly URLs, enums, columns)
4.  Signals: signal() / computed() / linkedSignal() / httpResource() / rxResource() / form()
5.  constructor()
6.  ngOnInit() (only if strictly necessary; prefer the constructor)
7.  Other lifecycle hooks (afterNextRender / afterRenderEffect / ngOnDestroy if needed)
8.  Public functions — event handlers (onXxx) first, then the rest
9.  Private functions (with the _ prefix)
```

> There is no "effects" step: **effects are forbidden** (§2.7).

**Order of the file's imports** (blocks separated by a blank line):

```ts
// 1. Angular core / framework
import { Component, computed, inject, input, signal } from '@angular/core';
import { httpResource } from '@angular/common/http';
import { form, FormField, required } from '@angular/forms/signals';

// 2. Third-party libraries (NG-ZORRO, etc.)
import { NzTableModule } from 'ng-zorro-antd/table';

// 3. Own code with @/ alias (from most general to most local): environments → shared → module
import { environment } from '@/environments/environment';
import { SpinnerState } from '@/app/shared/services/spinner-state';
import { ItemsHttp } from './services/items-http';
import { Item } from './models/item';
```

With `"source.organizeImports": "explicit"` in VS Code (see §10.5) the alphabetical order inside each
block is kept automatically.

### 2.7 Effects — FORBIDDEN

> **Team rule: do not write `effect()`.** If you are about to write one, there is a declarative API
> that solves the case better. An `effect` is imperative code hanging off the reactive graph: it runs
> at moments that are hard to reason about, re-fires on its own, and hides dependencies.

| What you were going to do with `effect`         | What to use instead                                      |
|-------------------------------------------------|----------------------------------------------------------|
| Derive a value from other signals               | `computed()`                                             |
| Derive a value that must also be editable       | `linkedSignal()`                                         |
| Load data when a signal changes                 | `httpResource()` / `rxResource()` (§4)                   |
| Map / filter / sort the `value()` of a resource | `computed()` over `value()` (§4.6)                |
| Show or hide the spinner                        | `spinnerInterceptor` + `SpinnerState` (§5.2)           |
| Open the error modal                            | `errorInterceptor` + `ErrorNotifier` (§5.3)              |
| React to what a sibling component did           | Service with signal + `linkedSignal` (§2.12)             |
| Share a signal between tabs (logout)            | `broadcastSignal()` with the custom `set` of `linkedSignal` (§2.13.1, v22.1+) or the service in 15 §15.5: the method that writes the signal also does `postMessage`; `onmessage` writes the signal |
| Refresh after a mutation                        | Change the `params` signal, or `resource.reload()`       |
| Debouncing                                      | `debounced()` (§2.5)                                     |
| Transform a whole resource                      | `snapshot` + `resourceFromSnapshots()` (experimental, §4.10) |
| Touch the DOM after the first render            | `afterNextRender()` / `afterRenderEffect()`              |
| Clear a form field when another changes         | Derived options with `computed()` that only offer compatible values; if it can still end up invalid, `validate()` / `validateTree()` in the schema (06 §6.10) |
| Show/hide or enable a form field                | `hidden()` / `disabled()` / `readonly()` in the schema (06 §6.3) |

```ts
// ❌ BAD — anonymous effect in the constructor, deriving state
constructor() {
  effect(() => {
    if (this.mainSidebar.selectedProfile()?.id !== 0) {
      this.renderDataTable();
    }
  });
}

// ❌ BAD (less bad, but still an effect)
renderDataTableEffect = effect(() => { /* ... */ });

// ✅ GOOD — pure derivation
filteredItems = computed(() =>
  this._items().filter(j => j.profileId === this.mainSidebar.selectedProfile()?.id)
);

// ✅ GOOD — declarative reactive load (re-triggers and cancels itself)
itemsResource = httpResource<Item[]>(() => {
  const profileId = this.mainSidebar.selectedProfile()?.id;
  return profileId ? `${environment.API_URL}items/${profileId}` : undefined;
});
```

**Accepted exceptions** (documented in the PR), the same ones the official documentation accepts:
synchronizing with something external that is **non-reactive and has no declarative alternative**:

- Feeding a third party's imperative library (charts, maps).
- Persisting a signal to `localStorage`, `sessionStorage` or a cookie when it changes. **Not with SSR**: the effect
  also runs on the server, and in the browser it runs before `afterNextRender()`, so it saves the default
  over the preference that §2.8 has not read yet. There, write in the method that changes the signal.
- Logging or analytics of state changes.

In those cases the effect goes **as a class property, with a descriptive name**, never anonymous
inside the constructor, and it never writes signals that it reads itself.

- An effect or a `computed` tracks only synchronous reads: a signal read after an `await` is not
  a dependency and its change does not run it again. Read it before the `await` and pass it as an argument.
- A timer, listener or subscription that the effect opens: close it with `onCleanup`, which runs before the
  next execution and on destroy (`effect((onCleanup) => { const t = setTimeout(...);
  onCleanup(() => clearTimeout(t)); })`).

### 2.8 Constructor vs ngOnInit vs afterNextRender

- `ngOnInit` is **almost obsolete** with signals. Rules:
  - Variable assignment / initial configuration → in the field **initializer** (`= signal(0)`).
  - Reading `localStorage`, initial setup that does not depend on inputs → **constructor**.
    **With SSR** the constructor also runs on the server, where `localStorage` does not exist and the route fails (`404`):
    the signal starts with the default and the method the constructor calls reads inside `afterNextRender()`
    (example below, [09](./09-performance-zoneless.md) §9.7).
  - Logic that needs resolved inputs → a `computed`/`resource` that reads them (inputs are
    signals); **not** an `effect`.
  - DOM manipulation after the first render → `afterNextRender()` / `afterRenderEffect()`.
- **The constructor only calls named private methods** (`this._readPreferences()`,
  `this._listenToOtherTabs()`): never inline logic or callbacks (`onmessage`, `afterNextRender`)
  written there. The name says what the startup does without reading the body.

```ts
// With SSR: the server renders the default and the browser applies the preference after the first render
protected readonly theme = signal<'light' | 'dark'>('light');

constructor() {
  this._readPreferences();
}

private _readPreferences(): void {
  afterNextRender(() => {
    if (localStorage.getItem('theme') === 'dark') this.theme.set('dark');
  });
}

// Saved here, not in an effect (§2.7): the effect would overwrite the preference before reading it
protected changeTheme(theme: 'light' | 'dark'): void {
  this.theme.set(theme);
  localStorage.setItem('theme', theme);
}
```

- `afterNextRender()` / `afterRenderEffect()` accept phases that Angular runs in this order:
  `earlyRead` → `write` → `mixedReadWrite` → `read`. Without a phase, everything runs in `mixedReadWrite`, which
  mixes layout reads and writes and can force reflows. Separate them: read in `earlyRead` or
  `read`, write in `write`. Each phase receives what the previous one returned as a signal.
- A chat that scrolls to the last message only if the user was already at the bottom (it does not steal the scroll if they are
  reading old messages):

  ```ts
  // Template: <ul #list class="chat__list" (scroll)="onScroll()">
  private readonly _list = viewChild.required<ElementRef<HTMLElement>>('list');
  private _stuckToEnd = true;

  constructor() {
    this._scrollToEnd();
  }

  private _scrollToEnd(): void {
    afterRenderEffect({
      earlyRead: () => {
        this.messages(); // dependency: runs when a message arrives
        return this._list().nativeElement.scrollHeight;
      },
      write: (height) => {
        if (this._stuckToEnd) this._list().nativeElement.scrollTop = height();
      },
    });
  }

  protected onScroll(): void {
    const el = this._list().nativeElement;
    this._stuckToEnd = el.scrollHeight - el.scrollTop - el.clientHeight < 80;
  }
  ```

- To react to changes in size, content or visibility, use `ResizeObserver`,
  `MutationObserver` or `IntersectionObserver` rather than an `afterRenderEffect` that measures on every
  render.
- If `ngOnInit` is still needed, keep it **short**: calls to well-named methods, and
  `implements OnInit`.

```ts
// ❌ BAD
ngOnInit() {
  this.getLocalStorageShort();
  this.getLocalStorageItemsPerPage();
}

// ✅ GOOD
constructor() {
  this._getLocalStorageShort();
  this._getLocalStorageItemsPerPage();
}
```

### 2.9 RxJS — outside the application code

> **Team rule: state is always signals. No `Observable`, `Subject`,
> `BehaviorSubject`, `ReplaySubject` or `subscribe()` to manage state.**

**Forbidden:**

- `BehaviorSubject` / `Subject` / `ReplaySubject` as shared state or as an event bus between
  components → use a service with signals (§2.12).
- `subscribe()` stored in a `Subscription` variable + `unsubscribe()` in `ngOnDestroy`.
- `switchMap` / `debounceTime` / `combineLatest` to orchestrate requests → the Resource
  API does that (reactive `params`, automatic cancellation) and `debounced()`.
- `forkJoin` to gather requests → one resource per request and a `computed()` that combines them. Besides
  being orchestration with streams, it fails silently: one request that errors takes down the whole batch, and a
  source that never completes (a `BehaviorSubject`, an event stream) leaves it hanging without emitting.
- `valueChanges` / `statusChanges` of forms → with Signal Forms the state is already signals (§6).
- `toSignal()` / `toObservable()` as a patch to keep modeling state with streams.

**Only accepted use of RxJS:**

1. Inside the **functional interceptors** (`catchError`, `finalize`, `retry`) — §5.
2. As **transport** of a one-off `HttpClient` call, because `HttpClient` returns an
   `Observable`. That call is always wrapped in an `rxResource` (reads) or consumed just once
   for a **mutation** (§4.1).
3. Interoperability with a third-party library that only exposes Observables — it is converted to a signal
   with `toSignal()` **at the edge** and from there inward everything is signals.
4. **Time over DOM events** (inactivity, "no activity for X"): `fromEvent` + `merge` +
   `switchMap` + `timer`, converted with `toSignal()`. `switchMap` cancels the previous timer on
   every event (it replaces the manual `setTimeout` / `clearTimeout`) and `toSignal` unsubscribes when
   the component is destroyed. It is a signal derived from events, not state modeled with streams.
5. **Event stream with no state to keep** (a `fromEvent` that only triggers an action and a `host`
   listener is not enough): it is not converted with `toSignal()`; it stays in RxJS with `takeUntilDestroyed()`.
   State = signal, events = RxJS.

```ts
// ✅ GOOD — inactivity notice: any event restarts the count
// pointerdown / wheel / touchstart: the user did something. No pointermove (hundreds per second) nor
// scroll (does not bubble: an inner list's scroll does not reach document).
const ACTIVITY_EVENTS = ['pointerdown', 'keydown', 'wheel', 'touchstart'] as const;

export class App {
  private readonly _document = inject(DOCUMENT); // not the global `document`: SSR and tests
  protected readonly inactive = toSignal(
    merge(...ACTIVITY_EVENTS.map(e => fromEvent(this._document, e, { passive: true }))).pipe(
      startWith(null),                                   // the count starts on load
      switchMap(() => timer(10 * 60_000).pipe(map(() => true), startWith(false))),
      distinctUntilChanged(),                            // does not notify `false` on every movement
    ),
    { initialValue: false },
  );
}
```

> **Inactivity and several tabs**: the example measures **one tab**. If the notice ends in a logout that
> is broadcast through `BroadcastChannel` ([15](./15-security.md) §15.5), an unused tab would close the session
> of another one the user is using. Today the example does not log out, but if it gets wired up: each
> tab's activity is published on the channel (a timestamp, at most once per minute) and the timer
> runs on the last activity of **any** tab.

```ts
// ❌ BAD — state with BehaviorSubject
private _profile$ = new BehaviorSubject<Profile | null>(null);
profile$ = this._profile$.asObservable();

// ❌ BAD — manual saved subscription
public getProfilesSub: Subscription;
this.getProfilesSub = this._itemsService.getProfiles().subscribe(...);
ngOnDestroy() { this.getProfilesSub.unsubscribe(); }

// ❌ BAD — Subject + switchMap to search
private _search$ = new Subject<string>();
this._search$.pipe(switchMap(t => this._http.search(t))).subscribe(r => this.results = r);

// ✅ GOOD — state with signals
private _profile = signal<Profile | null>(null);
readonly profile = this._profile.asReadonly();

```

> **Reactive search with automatic cancellation** (`debounced()` + `httpResource` + conditional fetch
> `undefined ⇒ idle`): see the full example in [04-resource-api.md](./04-resource-api.md) §4.13.

**Mutations (POST/PUT/DELETE)**: they are the only call where the Observable is consumed directly.
It is done just once, without storing a `Subscription` (the `HttpClient` observable completes by itself), and the
result is poured into signals or the resource is refreshed (never a resource for the mutation itself,
see [04-resource-api.md](./04-resource-api.md) §4.9).

```ts
protected readonly saving = signal(false);

// ✅ GOOD — one-off mutation, blocked while in flight
onClickSave(): void {
  if (this.saving()) return; // double click = two requests
  this.saving.set(true);
  this._itemsHttp
    .update(this.form().value())
    .pipe(finalize(() => this.saving.set(false))) // also if it fails: the button does not stay stuck
    .subscribe({ next: () => this.itemsResource.reload() });
}

// ✅ GOOD — async/await alternative, no RxJS in the view
async onClickSave(): Promise<void> {
  if (this.saving()) return;
  this.saving.set(true);
  try {
    await firstValueFrom(this._itemsHttp.update(this.form().value()));
    this.itemsResource.reload();
  } finally {
    this.saving.set(false);
  }
}
```

The button carries `[disabled]="saving()"`. The failure is not swallowed: the `errorInterceptor` ([05](./05-http-interceptors.md)
§5.3) notifies and the `finally` / `finalize` only releases the button. Same rule for every one-click action that
writes (export, send, approve); per item of a list: §4.12.

### 2.10 Services

- A service = **one responsibility**.
- Pure HTTP goes in `*-http.ts`. Logic/orchestration goes in `*.ts`.
- New singletons: `@Service()` (v22+; before that, `@Injectable({ providedIn: 'root' })`). Location per §1.1 (scope).
- `inject()` inside services too, never constructor injection.
- State shared between components → **service with signals** (`asReadonly()` to expose).
- Services **do not** know the UI library (modals, toasts): that is isolated in a facade
  (§5.3). Components can inject the library's modal or message service.

```ts
// users-http.ts — HTTP only
@Service()
export class UsersHttp {
  private readonly _http = inject(HttpClient);
  private readonly _URL = `${environment.API_URL}users`;

  // with envelope: unwrapped here (§2.11)
  list(): Observable<UserResponse[]> {
    return this._http
      .get<ApiResponse<UserResponse[]>>(this._URL)
      .pipe(map((response) => response.data ?? []));
  }

  // direct
  create(request: CreateUserRequest): Observable<UserResponse> {
    return this._http.post<UserResponse>(this._URL, request);
  }
}

// users.ts — orchestration + signals
@Service()
export class Users {
  private readonly _selectedId = signal<number | null>(null);
  readonly selectedId = this._selectedId.asReadonly();

  // Reactive resource: automatic re-fetch when _selectedId changes
  readonly selectedUser = httpResource<UserResponse>(() => {
    const id = this._selectedId();
    return id ? `${environment.API_URL}users/${id}` : undefined;   // undefined => idle
  });

  select(id: number): void {
    this._selectedId.set(id);
  }
}
```

#### Parameters in GET/POST/PUT/PATCH/DELETE

Query parameters are built with `HttpParams` (never by concatenating strings by hand), respecting
**exactly** the casing the backend expects:

```ts
getItems(request: GetItemsRequest): Observable<ItemResponse[]> {
  const parameters = new HttpParams()
    .set('Text', request.text)
    .set('Page', request.page)
    .set('PageSize', request.pageSize);

  return this._http
    .get<ApiResponse<ItemResponse[]>>(this._URL, { params: parameters })
    .pipe(map((response) => response.data ?? []));
}
```

With `httpResource` in its object form, the params are declarative and reactive:

```ts
readonly items = httpResource<ItemResponse[]>(() => ({
  url: this._URL,
  params: { Text: this.text(), Page: this.page() },
}));
```

### 2.11 Null safety, contract with the backend and mapping

- **The backend returns default values, never `null`.** If a variable can be chosen from the
  back end, it must arrive with its default value (`0`, `''`, `false`, `[]`). That way the front always knows
  the possible values of the object.
- **Contract with the back end: `Request` for what is sent, `Response` for what comes back**, with the same name
  as the C# record (backend skill §1.2), so the same `grep` finds the type on both sides.
  - What is sent (body or params): `<Action><Entity>Request` → `CreateItemRequest`,
    `UpdateItemRequest`, `DeleteItemRequest`, `GetItemsRequest` (filters of a GET).
  - What comes back: `<Entity>Response` → `ItemResponse`. If an operation returns another shape, it
    gets its own action: `CreateItemResponse`.
  - One type per operation: that way each one says which fields travel and which are mandatory.
  - Derive, do not duplicate: when a type is a subset or variant of another (create without `id`, partial
    edit, read-only view), derive it with `Pick` / `Omit` / `Partial` / `Required` /
    `Readonly` instead of copying the interface (`type UpdateItemRequest = Partial<Omit<ItemResponse, 'id'>>`).
    A single source of truth: if the base changes, the derived ones change. Custom mapped types
    (`{ [K in keyof T]-?: T[K] }`) only if no utility type is enough. The name and the fields still
    mirror the C# record: if deriving does not give exactly those fields, the type is written by hand.
  - The generic of `HttpClient` / `httpResource` is the real contract of the endpoint, and the `T` of that
    contract is always the `Response`.
- **The back end responds in two ways, and the front supports both**: the `Response` direct
  (`ItemResponse`) or wrapped in the team contract (`ApiResponse<ItemResponse>`, data in
  `data`). The HTTP service types what that endpoint sends and, if it comes wrapped, unwraps right
  there: outward it always returns `Observable<ItemResponse>`. That way services and components do not
  know whether there was an envelope, and if an endpoint changes shape only one method is touched.
- **Decimals that can be `null`:** control them in the front **before any calculation**. A
  calculation with `null` propagates `NaN` or breaks silently.

```ts
// models/dtos/ — contract with the back, one type per operation
export interface CreateItemRequest { name: string; amount: number; }
export interface UpdateItemRequest { id: number; name: string; amount: number; }
export interface DeleteItemRequest { id: number; }
export interface GetItemsRequest   { text: string; page: number; pageSize: number; }
export interface ItemResponse      { id: number; name: string; amount: number; createdAt: string; }

// items-http.ts — outward, always the Response
// Endpoint that responds directly
create(request: CreateItemRequest): Observable<ItemResponse> {
  return this._http.post<ItemResponse>(this._URL, request);
}

// Endpoint that responds with envelope: unwrapped here
list(): Observable<ItemResponse[]> {
  return this._http
    .get<ApiResponse<ItemResponse[]>>(this._URL)
    .pipe(map((response) => response.data ?? []));
}

// httpResource with envelope: `parse` unwraps
readonly items = httpResource(() => this._URL, {
  parse: (raw) => (raw as ApiResponse<ItemResponse[]>).data ?? [],
});
```

#### To map or not: the `Response` reaches the view only if its shape fits

If the view can use the `Response` as is, use it directly: a model identical to the `Response` is
code to maintain with nothing gained. Map to a front-end model when the view needs
another shape:

- types the JSON does not carry (`createdAt: string` ISO → `Date`);
- computed fields or labels (`balance`, `statusText`);
- data from several `Response`s together;
- back-end names that make no sense in the front.

How, so that a back-end change is fixed in a single place:

- **Front-end model** in `models/`, no suffix (§1.3): `Item`.
- **Mapper** = pure function in `[feature]-mappers.ts`, named `to<Destination>`: `toItem(response)`
  for what comes back, `toCreateItemRequest(formValue)` when the form does not have the shape of the request.
- **The feature service applies it** with a `computed` over the resource (§4.6). The component
  receives the already mapped model and does not know the `Response`.

```ts
// models/item.ts — shape the view needs
export interface Item { id: number; name: string; amount: number; createdAt: Date; }

// items-mappers.ts — pure functions
// Dates with time: new Date(iso). `DateOnly` (yyyy-MM-dd) stays a string; if a Date is needed,
// new Date(y, m - 1, d): new Date('yyyy-MM-dd') is midnight UTC (previous day in UTC-3). See 05 §5.10.
export const toItem = (response: ItemResponse): Item => ({
  ...response,
  createdAt: new Date(response.createdAt),
});

export const toCreateItemRequest = (form: ItemForm): CreateItemRequest => ({
  name: form.name.trim(),
  amount: form.amount ?? 0,
});

// items.ts — feature service
readonly items = computed(() => this._itemsResource.value()?.map(toItem) ?? []);
```

```ts
// ✅ GOOD — null guard before operating with decimals
readonly total = computed(() => {
  const amount = this._amount() ?? 0;   // null => 0 before the calculation
  const rate  = this._rate()  ?? 0;
  return amount * (1 + rate / 100);
});
```
### 2.12 Communication between sibling components — service with signals

When two **sibling** components (same parent, no direct `input`/`output` relation) have to
coordinate, the solution is a **service with state in signals**, not a parent `viewChild` that
reaches a child method and invokes it imperatively (nor a `Subject` that emits events).

**Why NOT `output` + `viewChild` + imperative method**

```ts
// ❌ BAD — the parent orchestrates imperatively and reaches a child method
export default class Admin {
  private readonly _historic = viewChild.required(AdminAreaHistoric);

  onAreaChanged(user: User): void {
    this._historic().showMovementsByUser(user);        // imperative call to the child
  }
}

// ❌ BAD — imperative method in the child + manual reload()
showMovementsByUser(user: User): void {
  const sameUser = this.selectedUser()?.userId === user.userId;
  this.selectedUser.set(user);
  if (sameUser) this.movementsResource.reload();       // manual refetch
}
```

- **Coupling through the parent**: the parent has to know the child's internal API. If a third
  component appears that must also react, the parent has to be touched again.
- **Imperative, not reactive**: goes against the signals model. The refetch should happen on its own
  when the resource `params` change.
- **`viewChild` for business logic**: `viewChild` is for interacting with a child's DOM/UI (focus,
  measure, scroll, `.showModal()`), not for passing domain data between siblings.

**How to do it RIGHT — service with signal + `linkedSignal` in the consumer**

The **producer** writes to a service (encapsulated state: `private _signal` + `readonly` + mutator
method). The **consumer** derives its state with `linkedSignal`, so it reacts to the change but
**keeps local editing**. When the `linkedSignal` changes, the resource `params` change and the
refetch happens on its own — **without `reload()`**.

```ts
// admin/services/admin-area.ts — state shared between siblings
@Service()
export class AdminArea {
  private readonly _userChanged = signal<User | null>(null);
  readonly userChanged = this._userChanged.asReadonly();

  notifyAreaChange(user: User): void {
    this._userChanged.set(user);
  }
}

// admin-area-change.ts (PRODUCER) — writes to the service after the successful mutation
private readonly _adminArea = inject(AdminArea);

protected readonly saving = signal(false);

private _setUserIdArea(user: User, areaId: number): void {
  if (this.saving()) return; // double click = two area changes
  this.saving.set(true);
  this._areasHttp
    .setUserIdArea(user, areaId, user.userId)
    .pipe(finalize(() => this.saving.set(false)))
    .subscribe({
      next: (user) => this._adminArea.notifyAreaChange(user),     // notifies; does not know the sibling
    });
}

// admin-area-historic.ts (CONSUMER) — linkedSignal: reacts but stays editable
private readonly _adminArea = inject(AdminArea);

// Reacts to the notified user, and the dropdown can keep setting it with .set()
protected readonly selectedUser = linkedSignal<User | null>(() => this._adminArea.userChanged());

protected readonly movementsResource = rxResource({
  params: () => ({
    userId: this.selectedUser()?.userId ?? 0,
    dateFrom: this._toApiDate(this.dateRange()?.[0]),
    dateTo: this._toApiDate(this.dateRange()?.[1]),
  }),
  stream: ({ params }) => this._movementsHttp.getMovements(params),
});
```

The **parent stays clean** (no `viewChild` or handlers): the siblings do not know each other, they only
know the service.

| Point                          | Imperative `viewChild`            | Service + `linkedSignal`                         |
|--------------------------------|-----------------------------------|--------------------------------------------------|
| Coupling                       | Siblings via the parent           | Decoupled; they only depend on the service       |
| Model                          | Imperative (`reload()`, method)   | Reactive (`params` change ⇒ automatic refetch)   |
| Scaling to N consumers         | Touch the parent every time       | Each consumer injects the service and derives    |
| Consumer's local editing       | Overwritten by hand               | `linkedSignal` keeps it (`.set` is still valid)  |

**Key detail: the "same value" case.** With `linkedSignal` there is no need for `reload()` even
when the action repeats on the same record: if the backend returns a new object on every
response (the usual case), the signal changes **reference**, the `linkedSignal` recomputes, `params`
changes and the resource refetches. If your source could emit the **same reference**, only then
add an explicit trigger (a `version` counter signal included in `params`).

**When to use `viewChild`**: to interact with a child's **UI** — give focus, measure the DOM,
scroll, call `.showModal()` of a `<dialog>`. For domain data between siblings, always a
service with signals.

### 2.13 Browser APIs in services (example: Notifications)

When wrapping a browser API, do it in a **service** following the conventions:
`inject()`, public methods as handlers (`onXxx`) and internal logic in private methods with `_`.
Availability guards with `globalThis` (zoneless-safe, without assuming `window`).

```ts
@Service()
export class DesktopNotifier {
  // Trigger ALWAYS from a user gesture: browsers block the prompt otherwise.
  onRequestNotification(): void {
    if (!('Notification' in globalThis)) {
      globalThis.alert?.('Este navegador no soporta notificaciones de escritorio.');
      return;
    }

    switch (Notification.permission) {
      case 'granted':
        this._createNotification();
        break;
      case 'denied':
        console.warn('Notificaciones bloqueadas: restablecer desde el candado de la barra de URL.');
        break;
      default:
        Notification.requestPermission().then((permission) => {
          if (permission === 'granted') this._createNotification();
          else console.warn(`Permiso no otorgado (estado: ${permission}).`);
        });
    }
  }

  private _createNotification(): void {
    new Notification('¡Hola!', {
      body: 'Esta es una notificación de escritorio simple.',
      icon: 'assets/icon.png',
    });
  }
}
```

> Requirements: **HTTPS** context, **user gesture** to ask for permission, optional icon in
> `assets/`. Do not use `setTimeout` to "force" the prompt: in zoneless it adds nothing and the browser
> still requires the gesture.

#### 2.13.1 Signal shared between tabs (`BroadcastChannel`)

**When**: state that must look the same in all tabs of the same origin: logout in all
([15](./15-security.md) §15.5), a "there is a new version" notice dismissed in one tab
([10](./10-environment-tooling.md) §10.14), filters or preferences of a shared list.
**No `effect()`**: the custom `set` of `linkedSignal` (**v22.1+**, stable) writes the local source and
notifies the channel; `onmessage` writes the source. `set` intercepts `.set()` and `.update()`. In v21 or
lower the option does not exist (it does not compile): use the service from [15](./15-security.md) §15.5.

```ts
// shared/utils/broadcast-signal.ts
import { DestroyRef, inject, linkedSignal, signal, type WritableSignal } from '@angular/core';

/** Writable signal synced between tabs of the same origin. `isValid` filters what arrives. */
export function broadcastSignal<T>(name: string, initial: T, isValid: (data: unknown) => data is T): WritableSignal<T> {
  const channel = new BroadcastChannel(name);
  const incoming = signal<T>(initial);

  // Another tab wrote: this one adopts the value and the linkedSignal recomputes
  channel.onmessage = (event: MessageEvent<unknown>) => {
    if (isValid(event.data)) incoming.set(event.data);
  };
  inject(DestroyRef).onDestroy(() => channel.close());

  return linkedSignal(() => incoming(), {
    // set() and update() write the local source and notify the other tabs
    set: (value) => {
      incoming.set(value);
      channel.postMessage(value);
    },
  });
}
```

```ts
// Usage in a singleton service
@Service()
export class VersionNotice {
  readonly dismissed = broadcastSignal('version-notice-dismissed', false, (d): d is boolean => typeof d === 'boolean');
}
// Template: <button type="button" (click)="versionNotice.dismissed.set(true)">Más tarde</button>
```

- Only tabs and workers of the **same origin** (scheme + host + port); it does not work across domains.
- `postMessage` **does not reach the sending tab**: that is why `set` writes `incoming` by hand.
- The value travels by **structured clone**: plain objects, arrays, `Date`, `Map`, `Set`; never
  functions, class instances or signals. Prefer a string, a boolean or a small object.
- `inject(DestroyRef)` requires an **injection context**: call the function in a field initializer
  or in the constructor, never inside a handler. In a root singleton the channel lives as long as the app
  (the `close()` runs when it is destroyed; it does not contradict 15 §15.5).
- Without `isValid` any script of the same origin can push garbage into the signal: always validate.
- **A tab opened later does not receive the current state**: `BroadcastChannel` does not replay old
  messages, it only delivers those sent while the tab is already open, and it starts with `initial`. If the
  value must also hold for new tabs (the dismissed notice), also store it in
  `localStorage` (with `try/catch`) and read it as `initial` (with SSR, `initial` is the
  default and the stored value comes in with `.set()` inside `afterNextRender()`, §2.8); if it does not matter (a UI filter),
  leave `initial`. For session and logout the source is the one in [15](./15-security.md) §15.5, not this signal.

> **Security**: never tokens, user data or anything sensitive through the channel; only events or UI
> values. The channel name is visible to any script of the same origin (extensions, injected third
> parties): the receiver validates the payload and never uses it to authorize.

---

### 2.14 Lazy services with `injectAsync`

`inject()` requires a static `import`: the service and everything it imports travel in the
component's chunk, even if the route is lazy. `injectAsync()` replaces that import with a dynamic
`import()`: the service ends up in a separate chunk that is downloaded the first time the function is called; later
calls reuse the same promise.

| Use `injectAsync` | Use `inject` |
| :--- | :--- |
| Service with a heavy library (PDF, Excel, markdown, charts, editor) | Small service used across the app |
| Action used by a minority (export, preview, print) | Service needed in the first render |
| Shrink the initial bundle | State read synchronously (stores, spinner, error notifier) |

Do not apply it to everything: if the service is needed synchronously or in the initial render, it only adds an
`await` with no gain.

**Rules**

- It returns a **function** `() => Promise<T>`, not the service: `await this._exporter()` before
  using it. It is called in an injection context (field initializer or constructor), just like
  `inject()`.
- The service must be auto-provided: `@Service()` or `@Injectable({ providedIn: 'root' })`. With
  `@Service({ autoProvided: false })`, `@Injectable()` without `providedIn` or provided in `providers`,
  Angular cannot build it after downloading the chunk.
- No other file imports it statically: a single static `import` merges it into the
  bundle. If only the type is needed, `import type`.
- The load is triggered by an `on*` handler or by `prefetch`, never an `effect()` (§2.7).
- Check in the build that the separate chunk appears.

**Loader by export**

| Export | Loader |
| :--- | :--- |
| Named | `() => import('./report-exporter').then((m) => m.ReportExporter)` |
| `export default` | `() => import('./report-exporter')` (Angular takes `default`) |

**Prefetch**: brings the download forward without putting the service in the initial bundle. `onIdle` waits until
the browser is idle; on pages that are never idle, bound the wait:

```ts
import { injectAsync, onIdle } from '@angular/core';

private readonly _exporter = injectAsync(
  () => import('./report-exporter'),
  { prefetch: () => onIdle({ timeout: 1_000 }) },
);
```

A trigger (`PrefetchTrigger`) is any function that returns a `Promise`; when it resolves,
Angular fires the loader. Custom trigger, for example on pointer hover:

```ts
import { PrefetchTrigger } from '@angular/core';

export function onPointerEnter(el: HTMLElement): PrefetchTrigger {
  return () =>
    new Promise<void>((resolve) => {
      el.addEventListener('pointerenter', () => resolve(), { once: true });
    });
}
```

**What to lazy-load with what**: partial views → `@defer` (§9.3); services → `injectAsync`;
functions, classes or constants without DI → standard dynamic `import()`.

---

### 2.15 Language and platform (`satisfies`, `Set`, `Intl`)

- **`satisfies`** for configuration objects, route maps or constant dictionaries: it validates
  the shape without widening the type, and the literals are kept (autocomplete and narrowing). `: T`
  only when the wide type is precisely what you want.

```ts
type Status = 'active' | 'inactive';

// ❌ BAD — the annotation widens: STATUSES.active.color is string | undefined
const STATUSES: Record<Status, { label: string; color?: string }> = { /* ... */ };

// ✅ GOOD — validates that all statuses are present and keeps each one's type
const STATUSES = {
  active: { label: 'Activo', color: 'green' },
  inactive: { label: 'De baja' },
} satisfies Record<Status, { label: string; color?: string }>;
```

- **List of literals → union → type guard**: the `as const` list defines the type, and a type guard
  turns the `string` that comes from outside (query param, back, storage, `postMessage`) into the union.
  `ROLES.includes(value)` with `value: string` does not compile (the array is of literals): widen the array
  in the check, never cast the value (`value as Role` lies). It is the field validation that the
  external-data parser requires (§2.11).

```ts
const ROLES = ['admin', 'editor', 'reader'] as const;
type Role = (typeof ROLES)[number];

function isRole(value: string): value is Role {
  return (ROLES as readonly string[]).includes(value);
}

// in the component, with `private readonly _route = inject(ActivatedRoute)`
const role = this._route.snapshot.queryParamMap.get('role') ?? 'reader';
if (isRole(role)) this.openPanel(role); // here role is Role
```

- **Set operations** (permissions, roles, selected ids): `Set` with `difference`,
  `intersection`, `union`, `isSubsetOf`, `isSupersetOf`, `isDisjointFrom`, instead of `filter` +
  `includes` over arrays. They require `lib` with `ESNext` (TS 5.x: `esnext.collection`; TS 6:
  `ES2025`) in `tsconfig.json` and Baseline 2024 browsers (Chrome 122, Safari 17, Firefox 127). If the
  repo's `lib` does not include them, adding it is a configuration change: it goes with a request or with a notice.

```ts
const missing = pagePermissions.difference(userPermissions);   // what it still lacks to enter
const canEnter = pagePermissions.isSubsetOf(userPermissions);
```

- **Dates, numbers, lists and plurals with `Intl`** (`DateTimeFormat`, `RelativeTimeFormat`,
  `NumberFormat`, `ListFormat`, `PluralRules`) and the Angular pipes (`date`, `number`,
  `currency`), with the app's `LOCALE_ID`. Do not add `moment`, `dayjs` or `date-fns` to format
  (if the repo already uses one, keep using it). "Hace 3 días" / "ayer": `Intl.RelativeTimeFormat` with
  `numeric: 'auto'`, in a pure pipe. A pure pipe does not update by itself as time passes: if the
  text has to age on screen (an open chat), pass it a "now" signal that advances with
  an interval, do not make it impure.

```ts
@Pipe({ name: 'timeAgo' })
export class TimeAgoPipe implements PipeTransform {
  private readonly _format = new Intl.RelativeTimeFormat(inject(LOCALE_ID), { numeric: 'auto' });

  transform(date: Date, now = Date.now()): string {
    // For something that already happened: a slightly future date (server clock ahead) is "now", not "in 1 minute"
    const seconds = Math.min(0, (date.getTime() - now) / 1000);
    const [unit, size] = UNITS.find(([, t]) => Math.abs(seconds) >= t) ?? ['second', 1];
    // trunc, not round: 59 min 40 s is "59 minutes ago", not "60 minutes ago"
    return this._format.format(Math.trunc(seconds / size), unit);
  }
}

const UNITS = [
  ['year', 31_536_000], ['month', 2_592_000], ['day', 86_400],
  ['hour', 3_600], ['minute', 60],
] as const satisfies readonly (readonly [Intl.RelativeTimeFormatUnit, number])[];
```

Currency: in the template, the `currency` pipe; in TS (text for an export, a `title`, a message),
`Intl.NumberFormat` with `style: 'currency'`. The separator, the decimals and the symbol's position are
set by the locale: do not build them by hand with `toFixed` + `replace`. The formatter is created once and
reused, not one per call.

```html
{{ total() | currency: 'ARS' }}
```

```ts
private readonly _currency = new Intl.NumberFormat(inject(LOCALE_ID), { style: 'currency', currency: 'ARS' });

readonly totalText = computed(() => this._currency.format(this.total())); // es-AR: "$ 1.234,50"
```

**What SonarQube flags in TS / JS** (besides the above; it applies equally to the repo's Node scripts):

- **Cognitive complexity ≤ 15 per function** (`S3776`). Lower it by splitting by task (one function that
  resolves, another that writes, another that reports), never by splitting by number of lines or with
  helpers that only exist to shorten.
- **No nested ternaries** (`S3358`): `if` / `else`, a small function or a map of values.
- **No template literal inside another** (`S4624`): the inner part goes to a named `const`.
- **No assignment inside an expression** (`S1121`): `while ((m = re.exec(s)))` becomes
  `for (const m of s.matchAll(re))`; otherwise, the assignment on its own line.
- **`replaceAll('a', 'b')`** and not `replace(/a/g, 'b')` when searching for fixed text (`S7781`).
- **`String.raw`** for text with backslashes (`S7780`): ``String.raw`\"` `` and not `'\\"'`.
- **`sort` always with a comparator** (`S2871`): without an argument it sorts as text (`[10, 9]` stays
  the same). Text for the user: `localeCompare` or `Intl.Collator`. Text that has to sort the same on
  any machine (keys, paths): comparison with `<` / `>`.
- **Copy instead of mutate.** In `update()` and `computed()`: `toSorted`, `toReversed`, `toSpliced`, `with`
  (Baseline since 2023). Never `sort`, `reverse` or `splice` on a signal's array: they mutate in place and
  the view does not find out. Deep copy of plain data (DTO, no methods): `structuredClone(x)`, never
  `JSON.parse(JSON.stringify(x))` (it loses `Date`, `Map`, `undefined`); with functions it throws `DataCloneError` and a class
  instance loses its prototype. Grouping: `Object.groupBy(items, fn)` (Baseline 2024), not a hand-written
  `reduce`. They require `lib` `ES2023` (`toSorted` and siblings) and `ES2024` (`Object.groupBy`) in `tsconfig`: check
  before using them.

  ```ts
  // DON'T: mutates the array inside the signal; computed and OnPush do not see it
  protected readonly sorted = computed(() => this.rows().sort((a, b) => a.date.localeCompare(b.date)));
  remove(i: number): void { this.rows().splice(i, 1); }

  // DO
  protected readonly sorted = computed(() => this.rows().toSorted((a, b) => a.date.localeCompare(b.date)));
  remove(i: number): void { this.rows.update(rows => rows.toSpliced(i, 1)); }
  protected readonly byStatus = computed(() => Object.groupBy(this.rows(), f => f.status));
  ```

- **`Number.parseInt` / `Number.parseFloat` / `Number.isNaN`** and not the globals (`S7773`).
- **Short regexes** (`S5843`, complexity ≤ 20): a long alternation is built from a named list
  (`new RegExp(PARTS.join('|'))`) or split into two checks. No nested quantifiers or
  overlapping alternatives on user input (`S8786`, backtracking: [15](./15-security.md)).
- **No `===` between computed decimals** (`S1244`): compare with a tolerance, or work in integers
  (cents).
- **No objects in a template or concatenation** (`S6551`): it comes out as `[object Object]`. Name the
  field or use `JSON.stringify`.
- **Promises always handled** (`S9383`): `await`, `return` or `.catch`. Several independent ones:
  `Promise.all`, not `await` inside the loop (`S9382`).
- Node scripts: imports with the `node:` prefix (`S7772`); in ESM, top-level `await` instead
  of `main().catch()` (`S7785`).
- **`// NOSONAR: <reason>`** only when the rule does not apply and the reason fits on the line (CommonJS does not
  support top-level `await`; the command is looked up in the `PATH` on purpose). Never to hide
  complexity or a security finding.
### 2.16 NgRx (only if the repo already uses it)

The default shape of shared state is a service with signals (§2.12): NgRx is not added without a
request. If the repo already has NgRx:

- **`@ngrx/signals` (SignalStore)**: new state with `signalStore` + `withState` / `withComputed` /
  `withMethods`; logic repeated across stores goes in `signalStoreFeature()`. Injected services and
  store constants go once in `withProps(() => ({ api: inject(TodosApi), pageSize: 20 }))`
  (v19+), before `withMethods`, which reads them as `store.api`; not a repeated `inject()` in each
  `withMethods` / `withComputed`. If the team wants the
  events → reducer → effects pattern, the events plugin (`@ngrx/signals/events`) covers it without `@ngrx/store`.
- **Classic `@ngrx/store`**: new code follows its pattern. Migrate to SignalStore only on request,
  feature by feature, with this equivalence:

| `@ngrx/store` | SignalStore + events plugin |
| :--- | :--- |
| `createActionGroup()` | `eventGroup({ source, events: { cargado: type<Item[]>() } })` |
| `createReducer()` + `on()` | `withReducer(on(event, ({ payload }) => ({ ... })))` |
| `createEffect()` | `withEventHandlers((store, events = inject(Events)) => ({ ... }))` |
| `createSelector()` | `withComputed()` |
| `store.dispatch()` | `injectDispatch(events)` or `inject(Dispatcher).dispatch()` |

### 2.17 Domain constants, permissions and routes

The three bugs that come back most often in production: a state id compared against the wrong
field, a button visible to someone who should not see it and a route that broke when a screen was moved.

- **Domain ids** (state, type, area, role, character) **never loose** in the code:
  ❌ `data.statusId == 3`, `item.typeId === 7 || item.typeId === 8`, `user.areaId === 12`. A
  single `as const` object per entity, in the feature's `models/` (or in
  `shared/models/` if several features read it), named after the domain; the comparison reads itself:

  ```ts
  // feature/orders/models/order-status.ts
  export const ORDER_STATUS = { pending: 1, sent: 2, canceled: 3 } as const;
  export type OrderStatus = (typeof ORDER_STATUS)[keyof typeof ORDER_STATUS];

  // usage
  readonly canceled = computed(() => this.order().statusId === ORDER_STATUS.canceled);
  ```

  - Defined **once**: two copies (`CANCELADO: 2` in one file, `3` in another) fall out of sync.
  - When changing a value, `grep` all the usages: an id that changes on one screen and not on another
    leaves the two inconsistent.
  - If the backend already exposes the catalog (parametric-data endpoint), the constant only names the ids
    that the front needs to decide; the rest is shown as it arrives.

- **Permissions never by hardcoded user id or area id.** ❌ In the template:
  `user?.userId == 1001 || user?.userId == 1002 || ...` or `user.areaId === 12`. Every
  new user is a deploy and the list ends up in several back-and-forth commits.
  - The backend decides and sends the permission as a **flag** (`canDelete`, `canEdit`), in the
    entity's `Response` or in the authenticated user. The front only shows it; the real validation
    stays in the endpoint ([15](./15-security.md) §15.5).
  - **A single `computed`** with that permission, in the feature's service or in the parent component;
    the children receive it via `input()` or inject the service. Never recompute the condition in each
    tab or child (`enabledAreas?.some(a => a.id === user.areaId)` repeated in each one):
    when the rule changes, one gets forgotten.
  - If the flag does not exist yet in the contract, ask the back for it and leave the `computed` as the only
    point to touch; the provisional rule lives there, never in the template.

- **Routes in a single place.** Paths are written once (`app.routes.ts` and, if they are navigated from
  code, a `ROUTES` object with functions for the parameters: `ROUTES.orderDetail(id)`);
  `router.navigate` and `routerLink` use it. When moving or renaming a screen, `grep` the old path
  in `.ts` and `.html`: the build does not detect a broken route.
