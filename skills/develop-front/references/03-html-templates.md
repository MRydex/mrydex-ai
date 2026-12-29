## 3. HTML — Angular Template Conventions

### Index

- 3.1 Accessibility (mandatory)
- 3.2 BEM methodology
- 3.3 Dynamic classes and styles
- 3.4 Native control flow (`@if` / `@for` / `@switch` / `@let`) and `@defer`
- 3.5 Simple templates, logic in `computed`/`@let`
- 3.6 Tables (nzTable / Material / native), row selection, filters in the URL and persisted
- 3.7 Modern two-way binding
- 3.8 Tooltip only when the text is truncated (`appOverflowDetector`)
- 3.9 `nz-select`: dropdown width according to the longest option (`nzDropdownMatchSelectWidth`)
- 3.10 Componentization of HTML templates (avoid kilometric HTMLs)
- 3.11 Incremental hydration with `@defer` (SSR)
- 3.12 Error boundaries with `@boundary` / `@error` (v22.2+)
- 3.13 Content projection before text inputs
- 3.14 Events: `$event.stopPropagation()` in the template, no directive
- 3.15 Directives: selector, input alias and exclusion with `:not()`
- 3.16 NG-ZORRO icons: `<nz-icon>`

### 3.1 Accessibility (mandatory)

- All HTML **must pass AXE** with no errors or critical warnings.
- Meet **WCAG AA** at minimum: contrast, visible focus, ARIA, keyboard navigation.
- Dynamic ARIA attributes with `[attr.aria-*]` — never a bare `[aria-*]`: it is not an Angular
  `@Input()`, it is a plain HTML attribute and needs the `attr.` prefix for the binding to understand it.
- For complex components (combobox, listbox, tabs, accordion, menu, toolbar, tree, grid) use
  **`@angular/aria`** before reinventing the pattern by hand or forcing a `role` onto a `<div>` without
  keyboard support. They are **headless directives**: they solve keyboard navigation, focus management
  and the right `aria-*`; the markup and styling stay 100% in your hands (they ship no CSS). Each
  pattern lives in its own subpath, there is no single import:

  ```ts
  import { Combobox, ComboboxPopup, ComboboxWidget } from '@angular/aria/combobox';
  import { Listbox, Option } from '@angular/aria/listbox';
  import { AccordionGroup, AccordionPanel, AccordionTrigger, AccordionContent } from '@angular/aria/accordion';
  import { Toolbar, ToolbarWidget, ToolbarWidgetGroup } from '@angular/aria/toolbar';
  // + '@angular/aria/tabs', '@angular/aria/menu', '@angular/aria/tree', '@angular/aria/grid'
  ```

  - `combobox` → coordinates a trigger (input, button or `div`) with a popup: it is the base primitive for
    autocomplete, `select` and multiselect.
  - `listbox` → list of selectable options, with keyboard navigation and single or
    multiple selection.
  - `accordion` → panels that expand one at a time to reduce scrolling on dense pages.
  - `toolbar`, `tabs`, `menu`, `tree`, `grid` → same headless approach for each WAI-ARIA pattern.
  - Exports of the other subpaths (read in 22.3.0): `tabs` → `Tabs`, `TabList`, `Tab`, `TabPanel`,
    `TabContent`; `menu` → `Menu`, `MenuBar`, `MenuContent`, `MenuItem`, `MenuTrigger`; `tree` → `Tree`,
    `TreeItem`, `TreeItemGroup`; `grid` → `Grid`, `GridRow`, `GridCell`, `GridCellWidget`; `combobox` adds
    `ComboboxPopup` and `ComboboxWidget`. In another version, confirm the name in
    `angular.dev/guide/aria/<pattern>`. `@angular/aria/private` is not public API: do not import it.
  - If the pattern is not covered by `@angular/aria`, use **Angular CDK** (`@angular/cdk/a11y`,
    `@angular/cdk/overlay`, `@angular/cdk/drag-drop`) before building the keyboard handling by hand.
- **Golden rule:** *"no ARIA is better than bad ARIA"* — a native button badly decorated with
  redundant `role` and `aria-*` is worse than a `<button>` with no ARIA attribute at all (the browser already
  gives it the role, the state and keyboard support for free). See the full rule and examples in
  [12-html5-semantics-seo.md](./12-html5-semantics-seo.md) §12.6.
- Never a positive `tabindex` (it breaks the natural tab order and is almost impossible to keep
  consistent). Handle focus programmatically, not with `tabindex` or by reading the template's DOM:
  - **Angular CDK a11y** (`@angular/cdk/a11y`): `LiveAnnouncer` (announces messages to screen
    readers via an `aria-live` region), `FocusMonitor` (detects whether an element was focused by mouse,
    keyboard, touch or programmatically — useful to show the focus ring only on keyboard
    navigation), `FocusKeyManager` (arrows to move between items of a list/menu) and the
    `cdkTrapFocus` directive (traps focus inside a modal/drawer while it is open).
  - **Angular Material**: `matMenuTriggerFor` already sets `aria-haspopup`, `aria-expanded` and
    `aria-controls` on the trigger, and the panel is `role="menu"`. Do not add those attributes by hand.
    For `MatDialog` accessibility see [02](./02-typescript-signals.md) §2.4.
  - **Signal Forms**: `field().focusBoundControl()` moves focus to the DOM control bound to that
    field — typically to jump to the first invalid field when a submit fails. It accepts
    `{ preventScroll: true }` if the control is already on screen and you do not want the page to scroll.

```html
<!-- ❌ BAD — redundant role/aria-* on an element that is already accessible -->
<button role="button" tabindex="0" aria-label="Guardar">Guardar</button>

<!-- ✅ GOOD — the native element already exposes role, focus and keyboard -->
<button type="button">Guardar</button>
```

### 3.2 BEM methodology

Every CSS class follows **BEM**: `block__element--modifier`.

- Inside the element, `-` separates partitions of the same element.
- The root component is always a `<section>` (or the appropriate landmark) named after the block.

```html
<!-- ✅ GOOD -->
<section class="list" aria-labelledby="list-title">
  <header class="list__header">
    <h1 id="list-title" class="list__header-title">Mis items</h1>
    <p class="list__header-subtitle">Listado de items</p>
  </header>

  <!-- Nested element with partition -->
  <div class="list__sub-header-input-search">...</div>

  <!-- Modifier -->
  <span class="list__sub-header-text--bold">...</span>
</section>
```

**BEM structure:**

- `list` → block
- `list__header` → element
- `list__header-title` → element partition
- `list__sub-header-text--bold` → element with modifier

### 3.3 Dynamic classes and styles

- **Do not use `[ngClass]`** or **`[ngStyle]`**: besides being less readable, they have a higher
  performance cost than native bindings.
- Use **native bindings** `[class]` / `[class.x]` / `[style.x]`.

```html
<!-- ❌ BAD -->
[ngClass]="licenseCircle(dataPending, 1)"
[ngStyle]="{ color: isActive ? 'red' : 'blue' }"

<!-- ✅ GOOD — dynamic class from a computed -->
[class]="featuredIcon()"

<!-- ✅ GOOD — class object -->
[class]="{ isNew: isNew(), isFeatured: isFeatured() }"

<!-- ✅ GOOD — object with spread (v21.1+) -->
[class]="{ ...baseClasses, active: isActive() }"

<!-- ✅ GOOD — individual conditional class -->
[class.list__item--active]="leftListActive() === stage.objectName"

<!-- ✅ GOOD — dynamic style with unit -->
[style.color]="isActive() ? 'red' : 'blue'"
[style.width.px]="columnWidth()"
```

Multiple `[class.x]` and `[style.x]` can be chained on the same element without limit.

A length property (`width`, `padding`, `font-size`) with a number without a unit applies nothing:
`[style.width]="500"` is silently discarded. It takes a unit suffix (`[style.width.px]="500"`) or the full
string (`[style.width]="width() + 'px'"`). Since v22.3 the compiler flags it (`NG8119`,
with `strictTemplates`).

Since v22.3 a handler accepts `++` and `--` (`(click)="page++"`), only on a plain property. A signal
still uses `update()`: `(click)="page.update((n) => n + 1)"`.

### 3.4 Native control flow

- **Forbidden**: `*ngIf`, `*ngFor`, `*ngSwitch`. Use the native syntax.
- In `@for` **always** declare `track` (mandatory at runtime; without `track` the compiler throws an
  error). Prefer a stable identifying property (`id`, `uuid`); use `$index` only with
  static collections that never change order; using the whole object (`track item`) is the last
  resort, because Angular starts comparing by reference (`===`) and cannot map which data
  corresponds to which DOM node if the reference changes — it is the worst-performing option.
- Take advantage of `@empty` for empty states.
- `@for` variables: `$index`, `$count`, `$first`, `$last`, `$even`, `$odd`. In a nested `@for`,
  `$index` is the inner loop's: the outer one is saved with an alias (`@for (fila of filas; track fila.id;
  let i = $index)`).
- Allowed exceptions, only to virtualize long lists: `*cdkVirtualFor` (CDK) and
  `<ng-template nz-virtual-scroll>` (`nz-table`). Neither has an equivalent with `@for`
  (see [09](./09-performance-zoneless.md) §9.9).
- Consecutive `@case` share a block (fall-through, v21.1+): useful to collapse `@case`s that
  render the same thing without duplicating markup.
- `@default never;` (or `@default never(expr);`) forces **exhaustive checking** of unions at
  compile time: if the discriminant's type is extended with a new value and no `@case`
  covers it, the build fails with a TypeScript error (`Type '"x"' is not assignable to type 'never'`)
  instead of rendering a broken state in production.
  - **Important limitation**: exhaustiveness depends on TypeScript's *narrowing*, which only
    applies to **variables**, not to function calls or a directly invoked signal
    (`@switch (status())` does not trigger the check). Solution: assign first with `@let`.

```html
<!-- ✅ GOOD -->
@if (mainSidebar.profiles()?.length === 0) {
  <p class="list__content-left-title">No tiene perfiles disponibles.</p>
} @else if (loading()) {
  <app-spinner />
} @else {
  <ul class="list__content-list">
    @for (profile of mainSidebar.profiles(); track profile.id) {
      <li class="list__content-list-item">{{ profile.name }}</li>
    } @empty {
      <li class="list__content-list-item--empty">Sin resultados</li>
    }
  </ul>
}

<!-- ✅ GOOD — switch with fall-through and exhaustiveness -->
@let currentStatus = status(); <!-- @default never needs a variable, not status() directly -->
@switch (currentStatus) {
  @case ('pending')
  @case ('processing') { <app-loading /> }
  @case ('completed')  { <app-success /> }
  @default never;
}
```

- **`@let`** to name derived values in the template and avoid repeated calls:

```html
@let user = currentUser();
@let fullName = user.firstName + ' ' + user.lastName;

<h1>{{ fullName }}</h1>
@if (user.isAdmin) { <app-admin-badge /> }
```

- **`@defer`** for lazy-loading heavy blocks (`on idle` accepts an optional timeout in ms):

```html
@defer (on viewport) {
  <app-heavy-chart [data]="data()" />
} @placeholder {
  <div class="chart-placeholder">…</div>
} @loading (minimum 500ms) {
  <app-spinner />
} @error {
  <p>No se pudo cargar el gráfico.</p>
}

<!-- With timeout: if the browser is not idle in 2s, it loads anyway (falls back to requestIdleCallback) -->
@defer (on idle(2000)) { <app-heavy-widget /> }
```

  Available triggers for `on`: `idle` (accepts a timeout, e.g. `idle(500)`), `viewport`, `interaction`,
  `hover`, `immediate` and `timer(ms)`. Several can be combined separated by `;` (the first one
  to occur fires). For the **hydration** variant of these same triggers in SSR apps, see
  §3.11.

#### Other available template improvements (v21.1 → v22)

- **Spread / rest in expressions** (v21.1+): `{a: 1, ...foo}` in objects, `[1, ...foo]` in arrays,
  `fn(1, ...foo)` when invoking functions. It replaces helpers that only concatenated arrays/objects before
  passing them to the template.
- **Arrow functions in expressions** (v21.2+): useful to update signals without exposing a new
  method on the class: `(click)="count.update(n => n + 1)"`. **They do not work as a complete event
  handler** — `(click)="() => doSomething()"` is never invoked and the compiler flags it at build:
  *"Arrow function will not be invoked in this event listener. Did you intend to call a method?"*.
  For that, call the method directly: `(click)="doSomething()"`.
- **`instanceof`** in the template (v21.2+): `@if (event instanceof MouseEvent) { ... }`.
- **`@if (expr; as alias)`** to read once a value that may be `null` and use it already narrowed:
  `@if (savedAt(); as time) { <small>Guardado {{ time | date: 'shortTime' }}</small> }`. It avoids
  repeating the call and the `!` inside the block.
- **Real JS semantics of `?.`**: if the chain short-circuits, the result is `undefined`. There is also
  true narrowing after a truthiness check, so later access does not need `?.`.
- **`//` and `/* … */` comments inside an element's attribute list**, useful to
  document long bindings.

### 3.5 Simple templates, logic in `computed`/`@let`

- Templates **do not contain complex logic**: arithmetic, nested ternaries, chains of
  calls. If needed, derive it in a `computed()` or `@let`.
- **Avoid `.ts` functions called directly from the template**: they run on **every**
  change detection cycle, which badly degrades performance. All presentation logic is
  resolved **in the HTML** or, if derived, in a **`computed()`** (which recomputes only when
  its dependencies change).
- Do not assume globals such as `new Date()` — derive them in the component as a signal.

```html
<!-- ❌ BAD — method invoked on every change detection -->
<span>{{ calculateTotal(item) }}</span>

<!-- ✅ GOOD — derived with computed -->
@let total = totalItem();
<span>{{ total }}</span>
```

### 3.6 Tables (nzTable / Material / native)

If `flex` or other block styles have to be applied to `<td>` cells, do it in an inner `<div>`,
**never directly on the `<td>`** (it breaks the table layout).

```html
<!-- ✅ GOOD -->
<td>
  <div class="list__number">
    @if (data?.isReserved) {
      <p class="list__number-reserved">Reservado</p>
    }
    <!-- [innerHTML] goes through Angular's sanitizer (§15.3) -->
    <p class="list__number-text"
       [innerHTML]="data?.idItem | highlightSearch : searchText.value">
    </p>
  </div>
</td>
```

> `highlightSearch` returns HTML: it must escape the text and the search before marking
> matches, and never use `bypassSecurityTrustHtml`. See [15-security.md](./15-security.md) §15.3.

If the back returns the full list, `nz-table` paginates on its own (`nzFrontPagination` by default) and the
page index goes in a `linkedSignal` that goes back to 1 when the search changes.

#### `nz-table` with server-side pagination, sorting and filtering

If the back paginates, the table does not paginate in the front: `[nzFrontPagination]="false"` and the total comes
from the back. `(nzQueryParams)` emits `NzTableQueryParams` (`pageIndex`, `pageSize`, `sort`, `filter`)
every time the page, the size, the sort or a filter changes: it is passed to the resource's `params` signal
([04](./04-resource-api.md)), without calling the back by hand.

```html
<nz-table
  #table
  [nzData]="items()"
  [nzFrontPagination]="false"
  [nzTotal]="total()"
  [nzPageIndex]="page()"
  [nzPageSize]="size()"
  [nzLoading]="itemsResource.isLoading()"
  (nzQueryParams)="onQueryParams($event)">
  <thead>
    <tr>
      <th nzColumnKey="date" [nzSortFn]="true">Fecha</th>
      <th nzColumnKey="status" [nzFilters]="statusFilters" [nzFilterFn]="true">Estado</th>
    </tr>
  </thead>
  <tbody>
    @for (item of table.data; track item.id) {
      <tr>
        <td>{{ item.date | date }}</td>
        <td>{{ item.status }}</td>
      </tr>
    }
  </tbody>
</nz-table>
```

- `[nzSortFn]="true"` and `[nzFilterFn]="true"` tell the table that the back sorts and filters; the
  `nzColumnKey` is the key that arrives in `sort` and `filter`.
- `[nzData]` is replaced with a new array, never mutated: the table is OnPush ([09](./09-performance-zoneless.md) §9.2).

#### Selected rows that survive a refresh

Checkboxes per row: store the **ids** in a `linkedSignal` over the rows. On reload the ones that are still in the
list are kept and the ones that are gone are discarded, without `effect()` or manual cleanup:

```ts
protected readonly selected = linkedSignal<readonly Order[] | undefined, ReadonlySet<number>>({
  // Without a value (loading or error) undefined arrives: the selection is kept until there are new rows
  source: () => (this.ordersResource.hasValue() ? this.ordersResource.value() : undefined),
  computation: (rows, previous) => {
    const ids = previous?.value ?? new Set<number>();
    return rows ? new Set(rows.map((row) => row.id).filter((id) => ids.has(id))) : ids;
  },
});

onToggle(id: number): void {
  this.selected.update((ids) => {
    const next = new Set(ids); // copy: mutating the same Set does not notify
    if (!next.delete(id)) next.add(id);
    return next;
  });
}
```

- With server-side pagination `rows` is only the current page: this pattern erases what was chosen on the others. If
  the selection spans several pages, use a `signal` of ids that is emptied after the bulk action or when the
  filter changes.

#### Filters, sort, page and tab in the URL

What must survive a reload, the back button or a shared link goes in **query params**, not in
a signal or a service. The URL is the only source: the component reads it via `input()` (requires
`withComponentInputBinding()`, [09](./09-performance-zoneless.md) §9.6.4) and, to change it, navigates.

```ts
// /orders?status=pending&page=2
readonly status = input(undefined, {
  transform: (value: string | undefined) => (value !== undefined && isStatus(value) ? value : undefined),
});
readonly page = input(1, {
  transform: (value: string | undefined) => {
    const number = Number(value);
    return Number.isSafeInteger(number) && number > 0 ? number : 1; // discards NaN, Infinity, negatives and decimals
  },
});

onStatus(status: Status | undefined): void {
  // `null` or `undefined` remove the param; 'merge' keeps the rest
  this._router.navigate([], { queryParams: { status, page: null }, queryParamsHandling: 'merge' });
}
```

- The `transform` validates (anyone can edit the URL) with the type guard from [02](./02-typescript-signals.md) §2.15 and
  restores the default: without the param, the router writes `undefined` into the input.
- The resource's `params` reads those inputs: changing the URL reloads the data. No copy in another signal.
- Search box that writes the URL while typing: with the value already debounced and `replaceUrl: true`, so that
  "back" does not walk letter by letter.
- Never personal or sensitive data in the URL: it stays in the history and in the logs
  ([15](./15-security.md) §15.8). Ephemeral state (open modal, hover, half-typed text): local signal.

#### Persisted filters (storage or query params)

By default, the URL (above). Storage only for a person's preference that has to carry over to the next
visit and does not travel in a link (last filter used, page size). In both cases:

- **Stable natural key**: the code the back sends or the normalized text
  (`value.trim().toLowerCase()`). Never the option's index or an id the front generates when
  building the list: it changes between loads and the saved filter points to another option or to none.
- **Order on load: options → reconcile → filter.** The options arrive first; then
  the saved filter is crossed against them and whatever no longer exists is discarded; only then is
  the data filtered or requested from the back. Filtering before having options shows an empty table or a phantom
  filter that the user cannot remove.
- Everything in signals: the saved filter is a `signal` if it comes from storage, or the `input()` above if it comes
  from the URL (without copying it to another signal); the options come from the resource, and a
  `computed` returns the valid filter (intersection); the data resource's `params` reads that
  `computed`, without `effect()`. To force the table to repaint after clearing a filter it is enough to
  change the array (`[nzData]`), not a `key` that remounts the component.
- What is persisted **does not include** sensitive data or PII ([15](./15-security.md) §15.8).

#### `mat-table` (Angular Material)

```html
<table mat-table [dataSource]="dataSource" aria-label="Items asignados">
  <!-- columns -->
</table>
```

- Always `aria-label` or `aria-labelledby`. The default role is `table`; `role="grid"` does not add
  keyboard navigation, so do not use it without implementing it.
- With `MatTableDataSource`, update `dataSource.data = incoming` when new data arrives. Do not
  create another `MatTableDataSource`: the connected `sort` and `paginator` are lost.
- With virtual scroll (`cdk-virtual-scroll-viewport`) the table forces `fixedLayout` and does not support rows
  with `when`.
### 3.7 Modern two-way binding

Use `model()` in child components instead of the `input` + `output` pair.

```ts
// child
readonly value = model<string>('');
```

```html
<!-- parent -->
<app-search [(value)]="searchTerm" />
```

### 3.8 Tooltip only when the text is truncated (`appOverflowDetector`)

For text clipped by CSS (`line-clamp`, `text-overflow: ellipsis`) that must show its full content in a
tooltip **only if it was actually truncated**, use the `OverflowDetector` directive
(`shared/directives/overflow-detector/overflow-detector.ts`).
**Never** measure the overflow in the template.

```html
<h4
  class="content-instruction__title"
  appOverflowDetector
  #title="appOverflowDetector"
  nz-tooltip
  [nzTooltipTitle]="report.title"
  nzTooltipOverlayClassName="tooltip-zorro__library"
  [nzTooltipTrigger]="title.isOverflowing() ? 'hover' : null">
  {{ report.title }}
</h4>
```

```scss
.content-instruction {
  &__title {
    overflow: hidden;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 1;
    line-clamp: 1;
  }
}
```

```ts
imports: [NzTooltipModule, OverflowDetector],
```

#### The directive

```ts
import { afterNextRender, DestroyRef, Directive, ElementRef, inject, signal } from '@angular/core';

@Directive({
  selector: '[appOverflowDetector]',
  exportAs: 'appOverflowDetector',
})
export class OverflowDetector {
  private readonly _el = inject<ElementRef<HTMLElement>>(ElementRef);
  private readonly _destroyRef = inject(DestroyRef);

  private readonly _isOverflowing = signal(false);
  readonly isOverflowing = this._isOverflowing.asReadonly();

  constructor() {
    this._observeOverflow();
  }

  private _observeOverflow(): void {
    afterNextRender(() => {
      const el = this._el.nativeElement;
      const check = () => this._isOverflowing.set(el.scrollHeight > el.clientHeight || el.scrollWidth > el.clientWidth);

      check();

      const observer = new ResizeObserver(check);
      observer.observe(el);
      this._destroyRef.onDestroy(() => observer.disconnect());
    });
  }
}
```

- It measures `scrollHeight > clientHeight || scrollWidth > clientWidth` of the host **outside** change
  detection (`afterNextRender`), once the layout is resolved.
- `ResizeObserver` re-measures only when the element changes size (window resize, content change,
  collapse of a neighboring panel). It disconnects in `DestroyRef.onDestroy`.
- It exposes `isOverflowing: Signal<boolean>`; with `exportAs` it is read from the template via
  `#ref="appOverflowDetector"`. It works for any binding, not only `nzTooltipTrigger`
  (`[class.x--truncated]`, `[attr.title]`, showing a "ver más" button, etc.).
- It is zoneless-friendly with nothing extra: `signal.set()` inside the `ResizeObserver` callback (which
  runs outside Angular) still notifies the signal's consumers and schedules the view update —
  `NgZone.run()` or `ApplicationRef.tick()` is not needed.
- **It does not need `host: {}`**: it sets no classes, attributes or listeners on the host itself, it only
  exposes state via `exportAs`. When a directive does need to bind something to the host (a class, a
  `role`, a keyboard listener), do it with the decorator's `host: {}` block — never with
  `@HostBinding`/`@HostListener` (they are the old API; `host: {}` is flat, everything is seen together and
  it adds no per-member decorator overhead):

```ts
// ✅ GOOD — host: {} instead of @HostBinding/@HostListener
@Directive({
  selector: '[appSomething]',
  host: {
    '[class.is-active]': 'active()',
    '[attr.aria-expanded]': 'active()',
    '(click)': 'onToggle()',
  },
})
export class Something {
  private readonly _active = signal(false);
  readonly active = this._active.asReadonly();

  protected onToggle(): void { this._active.update((v) => !v); }
}
```

#### Measuring layout in the template is forbidden

```html
<!-- ❌ BAD — NG0100 ExpressionChangedAfterItHasBeenCheckedError -->
<h4
  #title
  [nzTooltipTrigger]="title.scrollHeight > title.clientHeight ? 'hover' : null">
```

Why it fails: `scrollHeight` / `clientHeight` are read **during** the change detection cycle, before the
browser finishes the layout. On the first check the element has no final size (`null`); in the dev mode
verification pass it already has it (`'hover'`). Angular sees that the expression changed between the two
passes and throws `NG0100` (the error points to the **parent** that renders the component, not to the
guilty binding). In production it throws no error, but the tooltip keeps the value from the first pass:
it never appears, or it always appears. It also forces a synchronous reflow in every CD cycle for each
measured element.

Same criterion for any read of `offsetWidth` / `offsetHeight`, `getBoundingClientRect()`
or `getComputedStyle()` inside a binding: **never in the template**; always in a directive or in
`afterNextRender` / `afterRenderEffect`, dumped into a signal.

To verify that none slipped in (it must return 0 results):

```bash
grep -rn "scrollHeight\|clientHeight\|scrollWidth\|clientWidth\|offsetWidth\|offsetHeight" src/app --include=*.html
```

---

### 3.9 `nz-select`: dropdown width according to the longest option (`nzDropdownMatchSelectWidth`)

By default NG-ZORRO forces the options panel of `nz-select` to the **exact width of the select**:
an option longer than the control is cut off with an ellipsis. **It is not fixed with SCSS** (do not
touch `.ant-select-dropdown` or `.ant-select-item`): it is an input of the component
(`NzSelectComponent`).

```html
<nz-select
  [formField]="filterForm.expiryType"
  nzPlaceHolder="Tipo"
  [nzDropdownMatchSelectWidth]="false">
  @for (type of types(); track type.id) {
    <nz-option
      [nzValue]="type.id"
      [nzLabel]="type.description" />
  }
</nz-select>
```

With `false`, the select remains the `min-width` of the panel, but the panel **grows up to the
widest option** (the overlay is sized by content). It is the option to use in narrow selects with
long labels (types, priorities, agencies), typically in the narrow columns of a form
grid.

- Keep the default (`true`) when the select is already wide or the labels are short: a panel wider
  than the control breaks the visual alignment.
- If the problem is the **control** (not the panel), then it is CSS: `width: 100%` on the
  `nz-select` (BEM class `&__control`), not on `.ant-*` classes.

#### Server-side search

With many options (people, agencies), the select does not filter in the front: it searches in the back.

```html
<nz-select
  [formField]="filterForm.agency"
  nzShowSearch
  [nzServerSearch]="true"
  [compareWith]="sameId"
  (nzOnSearch)="search.set($event)">
  @for (org of agencies(); track org.id) {
    <nz-option [nzValue]="org" [nzLabel]="org.name" />
  }
</nz-select>
```

- `[nzServerSearch]="true"` turns off the local filter: the options are those the back returns.
- `(nzOnSearch)` writes a signal; the resource reads a `debounced()` version ([02](./02-typescript-signals.md) §2.5), not the
  raw text, so as not to hit the back on every keystroke.
- If the value is an object, `[compareWith]` compares by id (`sameId = (a, b) => a?.id === b?.id`);
  without that, an equal object with a different reference is not selected.
- The list is already virtual. `nzOptionHeightPx` (height of each option) and `nzOptionOverflowSize`
  (visible options) are adjusted only if the options are not the default height.

---

### 3.10 Componentization of HTML Templates (Avoid kilometer-long HTMLs)

> **Golden rule of templates:** No `.html` file may exceed 200 lines (fixed limit, see
> [01-project-structure.md](./01-project-structure.md) §1.4). If it does, **split it into subcomponents**.

#### Warning signs in a template that require splitting it

1. **Page with form + table + modal in the same HTML**:
   - ❌ A single 500-line `.html` with filters, NG-ZORRO table and two `<nz-modal>` embedded at the end.
   - ✅ The main template only composes pieces: `<app-user-filters>`, `<app-user-table>` and `<app-user-modal>`.
2. **Page or detail with complex sections in the same HTML**:
   - ❌ A single 500-line `.html` with header, filters, table and sub-detail forms embedded.
   - ✅ The main template composes nested subcomponents directly: `<app-subdetail>` inside `detail/subdetail/` (never grouped in a `components/` folder; see [01-project-structure.md](./01-project-structure.md) §1 — inside a feature or component, `components/` does not exist, each subcomponent lives in the folder of the parent that uses it).
3. **Long `@if` / `@switch` branches**:
   - If the template exceeds the limit, the long `@if` branches are the first candidates for a subcomponent (`<app-user-empty-state>`, `<app-user-detail-view>`).
4. **Use of `@defer` for subcomponents that are not visible immediately**:
   - Dialogs, detail drawers, audit panels or modals with their own state or logic (a form, data that loads) go in subcomponents and are deferred with `@defer (on interaction)` or `@defer (when isOpen())`. A small markup-only modal (confirm Yes / No) stays in the parent ([01](./01-project-structure.md) §1.4):

   ```html
   <!-- ✅ Deferred load of the heavy subcomponent -->
   @if (showDetails()) {
     @defer (prefetch on idle) {
       <app-user-audit-drawer [userId]="selectedUserId()" (closed)="showDetails.set(false)" />
     } @placeholder {
       <div class="user-page__loading-placeholder">Cargando detalles…</div>
     }
   }
   ```

5. **BEM readability**: If BEM classes start nesting 4 levels of partitions (`block__element-sub-sub-item`), that inner block is begging to be its own component with its own root BEM block.

---

### 3.11 Incremental hydration with `@defer` (SSR)

In apps with **SSR** (`provideClientHydration()`), Angular hydrates the **whole tree** of the page by
default: it downloads and runs the JS of every component to wire up its event listeners, even if the
user never interacts with that part. **Incremental hydration** leaves parts of the page
**dehydrated** (static HTML, no listeners yet) until a trigger fires, so startup runs less JS and
reaches interactive sooner.

- It is **enabled by default** together with `provideClientHydration()`. It automatically enables
  *event replay* (if you already have an explicit `withEventReplay()`, it can be removed). To disable it use
  `withNoIncrementalHydration()`.

```ts
// app.config.ts
import { provideClientHydration, withNoIncrementalHydration } from '@angular/platform-browser';

export const appConfig: ApplicationConfig = {
  providers: [
    provideClientHydration(), // incremental hydration + event replay included by default
    // provideClientHydration(withNoIncrementalHydration()), // to disable it
  ],
};
```

- It is controlled **per block** by adding `hydrate` triggers to the `@defer`, separated with `;` from the
  normal loading triggers (`on ...`). Angular hydrates with whichever happens first:

| Trigger | Fires when |
|---|---|
| `hydrate on idle` | The browser goes idle (`requestIdleCallback`); accepts an optional timeout: `hydrate on idle(500)`. |
| `hydrate on viewport` | The content enters the viewport. |
| `hydrate on interaction` | The user interacts (click/keydown) with the element. |
| `hydrate on hover` | The mouse passes over the area. |
| `hydrate on immediate` | As soon as the non-deferred content finishes rendering. |
| `hydrate on timer(ms)` | After a fixed duration. |
| `hydrate when <expr>` | A custom condition evaluated in the parent component is met. |
| `hydrate never` | The block stays static in the initial render (it never hydrates from SSR). |

```html
<!-- Loads and then hydrates on entering the viewport, or earlier if the user interacts -->
@defer (on viewport; hydrate on interaction) {
  <app-comments-panel [postId]="postId()" />
} @placeholder {
  <div class="post__comments-placeholder">Cargando comentarios…</div>
}

<!-- Decorative content: never needs JS on first render -->
@defer (on viewport; hydrate never) {
  <app-related-articles />
}
```

- `hydrate never` disables hydration of the **whole subtree** nested under that block: do not
  put `hydrate` triggers in `@defer` blocks nested inside, they will not fire.
- `hydrate when` fires only if that block is the **first dehydrated ancestor**: if the parent
  is still dehydrated, the condition expression (defined in the parent) is not resolvable
  yet and the trigger is useless there.
- **Use in**: comment panels, third-party widgets, below-the-fold content that is not critical
  for the LCP or for the first interaction. **Do not use** in *above-the-fold* content the
  user will interact with right away (there it is better to hydrate fast, not defer).

### 3.12 Error boundaries with `@boundary` / `@error` (v22.2+)

**Developer preview since v22.2.** If a component throws an error while rendering (first render or later
change detection), Angular cuts off only that section and shows the `@error`, instead of leaving
the screen blank. It is the equivalent of React's Error Boundaries.

```html
<!-- ✅ GOOD — fallbacks by error type, the last one without `when` catches the rest -->
@boundary {
  <app-payments-widget />
} @error (let err; when isErrorProvider(err)) {
  <p>No se pudieron cargar los medios de pago.</p>
  <button type="button" (click)="$reset()">Reintentar</button>
} @error (when isSessionExpired($error)) {
  <button type="button" (click)="$reset()">Renovar sesión</button>
} @error {
  <p role="alert">{{ $error.message }}</p>
  <button type="button" (click)="$reset()">Reintentar</button>
}
```

- Implicit variables of `@error`: `$error` (anything that is not an `Error` arrives wrapped in
  `ErrorBoundaryWrappedError`, so `$error.message` always exists) and `$reset()`, which discards the
  fallback and **recreates** the main block (the constructor and the resource loaders run again).
- Aliases: only `let err` (for `$error`) and `retry = $reset`. `when` receives an expression: use a
  method or `computed` of the component, not logic in the template (§3.5).
- **Use in**: isolated widgets that can fail without taking the page down (charts, cards of a
  dashboard, third-party components). **Do not wrap** the whole app or every component: the HTTP data
  error still goes through the resource's `error()` state and the interceptor (§4, §5); `@boundary`
  is for render errors. For the entire routed screen: `errorComponent` in the route (§9.6).
- **It does not catch**: errors from projected content (`<ng-content>`) or from the `@error` itself (they bubble up to the
  outer boundary). For components created by code, `createComponent` / `ViewContainerRef`
  accept an `onError` callback.
- Never show stack traces or internal details in the fallback (§15): `$error.message` only if the
  message is suitable for the user; otherwise, a fixed text.
- It is developer preview: the syntax may change. Confirm at `angular.dev/api/core/@boundary`
  before using anything that is not here.

### 3.13 Content projection before text inputs

If every new need of a container component (dialog, card, panel) is one more `input()`
(`title`, `message`, `confirmText`, `showCancel`, `exportLinkText`…), the component ends up being
a "God component" (§1.5). Project the content: the parent decides what goes inside.

```html
<!-- ❌ BAD — one input per text and per variant -->
<app-dialog
  title="¿Eliminar proyecto?"
  message="No se puede deshacer."
  textConfirm="Eliminar"
  [showCancel]="true"
  [showLinkExport]="true"
  (confirm)="delete()" />

<!-- ✅ GOOD — slots with ng-content select -->
<app-dialog>
  <h2 dialogTitle>Eliminar {{ project().name }}</h2>
  <p>Se pierden {{ project().taskCount }} tareas.</p>
  <a dialogActions routerLink="/export">Exportar antes</a>
  <button dialogActions type="button" (click)="delete()">Eliminar</button>
</app-dialog>
```

```html
<!-- dialog.html -->
<section class="dialog" role="dialog" aria-modal="true">
  <header class="dialog__header"><ng-content select="[dialogTitle]" /></header>
  <div class="dialog__body"><ng-content /></div>
  <footer class="dialog__actions"><ng-content select="[dialogActions]" /></footer>
</section>
```

- `input()` for **data and configuration** the component uses in its logic (an id, a mode, a
  list). `<ng-content>` for **content that is displayed** (texts, links, buttons, icons).
- Fallback of an empty slot (v18+): content between the `<ng-content>` tags is shown
  when the parent projects nothing.
- If the slot needs data from the child (e.g. a cell that receives the row), use `TemplateRef` +
  `ngTemplateOutlet` instead of `<ng-content>`. To keep that template typed: §3.15.
- Internal state of a component with slots (e.g. open/closed of a panel): a service in
  `viewProviders`, not in `providers`. That way only the component's own view injects it; the projected
  content does not see it (`NG0201`) and cannot couple to that state.
- Watch out for `@boundary` (§3.12): it does not catch errors from projected content.

### 3.14 Events: `$event.stopPropagation()` in the template, no directive

Do not create a directive (`appStopPropagation`) just to stop propagation: it is an abstraction
for one line, it hides the behavior in another file and the host's listener does **not** stop the
`(click)` of the same element (the element's handlers run first). Do it inline:

```html
<!-- ❌ BAD -->
<button appStopPropagation (click)="delete(item)">Borrar</button>

<!-- ✅ GOOD — explicit, where it matters -->
<button type="button" (click)="delete(item); $event.stopPropagation()">Borrar</button>
```

- Before stopping propagation, ask whether it is needed: a `(click)` on the row plus a button
  inside is usually better solved by separating the clickable zone, and `stopPropagation` breaks
  global listeners (dropdown closing, analytics).
- If a directive is written anyway (reused, non-trivial behavior): follow §3.15.

### 3.15 Directives: selector, input alias and exclusion with `:not()`

```ts
// ✅ GOOD — applies itself to everything that already has the class; can be excluded with an attribute
@Directive({
  selector: '.truncated-text:not([noTooltip])',
  host: {
    '[attr.title]': 'text()',
    '(mouseenter)': 'show()',
  },
})
export class TruncatedText {
  // Alias: in the template it is written appTooltip="…", in the class the name is descriptive
  readonly text = input.required<string>({ alias: 'appTooltip' });
  …
}
```

- **Selector on what already exists** (`input[type=email]`, `.truncated-text`, `a[routerLink]`)
  rather than a new attribute that has to be added by hand in every template.
- **Exclude with `:not([attribute])`**, not with a boolean `input()` that turns the directive off: with the
  boolean the directive is applied anyway and every new listener has to remember the check. The
  selector is evaluated at compile time: if the condition changes at runtime, then an `input()` is right.
- **Input with the same name as the selector**: alias (`input.required({ alias: 'appX' })`) and a
  descriptive name in the class.
- **Styles and listeners via `host: {}`** with `computed()`, never `ElementRef.nativeElement.style`.
- **Directive on more than one tag** (`button[appAction], a[appAction]`): read the tag with
  `inject(HOST_TAG_NAME)` (`@angular/core`), not with `ElementRef.nativeElement.tagName` (it touches the DOM,
  arrives in uppercase). It serves for what changes depending on the element: `disabled` exists on `<button>`
  but not on `<a>`, which takes `aria-disabled` and `preventDefault()` ([12](./12-html5-semantics-seo.md) §12.6):

```ts
@Directive({
  selector: 'button[appAction], a[appAction]',
  host: {
    '[attr.disabled]': '!isLink && inactive() ? "" : null',
    '[attr.aria-disabled]': '(isLink && inactive()) || null',
    '(click)': 'isLink && inactive() && $event.preventDefault()',
  },
})
export class Action {
  protected readonly isLink = inject(HOST_TAG_NAME) === 'a';
  readonly inactive = input(false, { transform: booleanAttribute });
}
```

- **Reusable custom event** (e.g. `(ctrl.click)`): an `EventManagerPlugin` registered in
  `EVENT_MANAGER_PLUGINS`, not a directive with `output()` that has to be imported everywhere.
- No `standalone: true` (default since v19) and no explicit `public` (§2.2).

**Typed context of an `<ng-template>`**: without a guard, `let-row` is `any` and `strictTemplates` checks
nothing inside. A directive on the template declares the type with
`ngTemplateContextGuard`:

```ts
@Directive({ selector: 'ng-template[tableRow]' })
export class TableRow<T> {
  readonly rows = input.required<T[]>({ alias: 'tableRow' }); // only to infer T
  readonly template = inject(TemplateRef);

  static ngTemplateContextGuard<T>(
    _dir: TableRow<T>,
    ctx: unknown,
  ): ctx is { $implicit: T; index: number } {
    return true;
  }
}
```

```html
<app-table [items]="products()">
  <ng-template [tableRow]="products()" let-product let-i="index">
    {{ i + 1 }}. {{ product.name }} <!-- product: Product, i: number -->
  </ng-template>
</app-table>
```

The table picks it up with `readonly row = contentChild.required(TableRow);` and renders it with
`<ng-container [ngTemplateOutlet]="row().template" [ngTemplateOutletContext]="{ $implicit: item, index: $index }" />`.
### 3.16 NG-ZORRO icons: `<nz-icon>`

- Use the element `<nz-icon nzType="search" />` (NG-ZORRO 19+), not `<span nz-icon>` or `<i nz-icon>`.
- Import `NzIconModule` in the component that uses it. Icons are registered once, with
  `provideNzIcons([...])` (or `provideNzIconsPatch` in a lazy route): see
  [10](./10-environment-tooling.md) §10.10.

```html
<!-- ❌ BAD -->
<span nz-icon nzType="search"></span>

<!-- ✅ GOOD -->
<nz-icon nzType="search" nzTheme="outline" />
```
